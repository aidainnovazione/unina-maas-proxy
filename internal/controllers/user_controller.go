package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"maas-proxy/internal/models"

	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// getUserFromClaims looks up a Casdoor user via the admin API using the
// owner and name claims from the JWT, bypassing the hardcoded org in GetUser().
func getUserFromClaims(claims jwt.MapClaims) (*casdoorsdk.User, error) {
	owner, _ := claims["owner"].(string)
	name, _ := claims["name"].(string)
	if owner == "" || name == "" {
		return nil, fmt.Errorf("missing owner or name in JWT claims")
	}
	url := casdoorsdk.GetUrl("get-user", map[string]string{"id": owner + "/" + name})
	bytes, err := casdoorsdk.DoGetBytes(url)
	if err != nil {
		return nil, err
	}
	var user casdoorsdk.User
	if err = json.Unmarshal(bytes, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserInfoController() echo.HandlerFunc {
	return func(c echo.Context) error {
		logger := c.Logger()

		// Get JWT token from context
		tokenInterface := c.Get("user")
		if tokenInterface == nil {
			logger.Errorf("Missing JWT token in context")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}

		token, ok := tokenInterface.(*jwt.Token)
		if !ok {
			logger.Errorf("Invalid token type: %T", tokenInterface)
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token type"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			logger.Errorf("Failed to parse JWT claims")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claims"})
		}

		user, err := getUserFromClaims(claims)
		if err != nil || user == nil {
			logger.Errorf("Failed to get user from Casdoor: %v", err)
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}

		// User has a settable password only if they are a local (non-SSO) user.
		// Casdoor sets the "provider" claim in the JWT for OAuth/SSO users.
		provider, _ := claims["provider"].(string)
		isPasswordSettable := provider == ""

		resp := models.UserInfoResponse{
			Username:           user.Name,
			Email:              user.Email,
			Phone:              user.Phone,
			DisplayName:        user.DisplayName,
			IsPasswordSettable: isPasswordSettable,
		}

		logger.Debugf("Returning info for user: %s", user.Name)
		return c.JSON(http.StatusOK, resp)
	}
}

func UpdateProfileController() echo.HandlerFunc {
	return func(c echo.Context) error {
		logger := c.Logger()

		var req models.UpdateProfileRequest
		if err := c.Bind(&req); err != nil {
			logger.Errorf("Failed to bind UpdateProfileRequest: %v", err)
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		// Remove non-digit characters from phone number
		digitsOnly := regexp.MustCompile(`\D`).ReplaceAllString(req.Phone, "")
		if len(digitsOnly) != 10 {
			logger.Errorf("Invalid phone number after cleanup: %s", digitsOnly)
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Phone number must have exactly 10 digits"})
		}
		req.Phone = digitsOnly

		tokenInterface := c.Get("user")
		if tokenInterface == nil {
			logger.Errorf("Missing JWT token in context")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}

		token, ok := tokenInterface.(*jwt.Token)
		if !ok {
			logger.Errorf("Invalid token type: %T", tokenInterface)
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token type"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			logger.Errorf("Failed to parse JWT claims")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claims"})
		}

		name, ok := claims["name"].(string)
		if !ok {
			logger.Errorf("Missing 'name' claim in JWT")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claim"})
		}

		logger.Debugf("Updating profile for user: %s", name)

		user, err := getUserFromClaims(claims)
		if err != nil || user == nil {
			logger.Errorf("Failed to get user '%s' from Casdoor: %v", name, err)
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}

		user.Name = req.Username
		user.Phone = req.Phone
		user.Email = req.Email
		user.DisplayName = req.DisplayName

		success, err := casdoorsdk.UpdateUser(user)
		if err != nil || !success {
			logger.Errorf("Failed to update user '%s': success=%v, err=%v", name, success, err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user"})
		}

		logger.Debugf("Successfully updated profile for user: %s", name)
		return c.JSON(http.StatusOK, map[string]string{"status": "success"})
	}
}

func ChangePasswordController() echo.HandlerFunc {
	return func(c echo.Context) error {
		logger := c.Logger()

		var req models.ChangePasswordRequest
		if err := c.Bind(&req); err != nil {
			logger.Errorf("Failed to bind ChangePasswordRequest: %v", err)
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		token, ok := c.Get("user").(*jwt.Token)
		if !ok || token == nil {
			logger.Errorf("Missing or invalid JWT token in context")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			logger.Errorf("Invalid JWT claims structure")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claims"})
		}

		name, ok := claims["name"].(string)
		if !ok {
			logger.Errorf("Missing 'name' in JWT claims")
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claim"})
		}

		logger.Debugf("Changing password for user: %s", name)

		user, err := getUserFromClaims(claims)
		if err != nil || user == nil {
			logger.Errorf("Failed to get user '%s': %v", name, err)
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}

		success, err := casdoorsdk.SetPassword(user.Owner, name, req.OldPassword, req.NewPassword)
		if err != nil {
			errMsg := err.Error()

			if strings.Contains(errMsg, "password or code is incorrect") {
				re := regexp.MustCompile(`you have (\d+) remaining chances`)
				matches := re.FindStringSubmatch(errMsg)
				remaining := 0
				if len(matches) == 2 {
					remaining, _ = strconv.Atoi(matches[1])
				}

				if remaining > 0 {
					logger.Errorf("Incorrect old password for user '%s', %d remaining attempts", name, remaining)
					return c.JSON(http.StatusBadRequest, map[string]interface{}{
						"error": "Password or code is incorrect, you have " + strconv.Itoa(remaining) + " remaining attempts",
					})
				}
			}

			lockRe := regexp.MustCompile(`please wait for (\d+) minutes`)
			lockMatches := lockRe.FindStringSubmatch(errMsg)
			if len(lockMatches) == 2 {
				lockDuration, _ := strconv.Atoi(lockMatches[1])
				logger.Errorf("User '%s' account locked for %d minutes", name, lockDuration)
				return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
					"error": "Too many failed attempts, please wait for " + strconv.Itoa(lockDuration) + " minutes and try again",
				})
			}

			logger.Errorf("Unknown error changing password for user '%s', '%s'", name, errMsg)
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "Something went wrong. Please try again.",
			})
		}

		if !success {
			logger.Errorf("Password change failed for user '%s': no error, but success=false", name)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to change password"})
		}

		logger.Debugf("Password successfully changed for user: %s", name)
		return c.JSON(http.StatusOK, map[string]string{"status": "password changed"})
	}
}
