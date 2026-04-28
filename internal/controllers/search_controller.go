package controllers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"maas-proxy/internal/dtos"
	"maas-proxy/internal/geocoding"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// SearchAutocompleteController returns an echo.HandlerFunc that proxies autocomplete requests
// to the primary geocoding provider, falling back to the secondary provider on failure.
func SearchAutocompleteController(primary, fallback geocoding.GeocodingProvider, logger *zap.Logger) echo.HandlerFunc {
	return func(c echo.Context) error {
		q := c.QueryParam("q")
		if len(q) < 2 {
			return c.JSON(http.StatusBadRequest, dtos.Error{Code: 400, Message: "Query must be at least 2 characters"})
		}

		lang := resolveLanguage(c.QueryParam("lang"))

		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		results, err := primary.Autocomplete(ctx, q, lang)
		if err != nil {
			logger.Warn("primary geocoding provider failed", zap.Error(err))
			if fallback != nil {
				results, err = fallback.Autocomplete(ctx, q, lang)
			}
		}
		if err != nil {
			return c.JSON(http.StatusBadGateway, dtos.Error{Code: 502, Message: "Geocoding service unavailable"})
		}

		return c.JSON(http.StatusOK, results)
	}
}

// SearchReverseController returns an echo.HandlerFunc that proxies reverse geocoding requests
// to the primary geocoding provider, falling back to the secondary provider on failure.
func SearchReverseController(primary, fallback geocoding.GeocodingProvider, logger *zap.Logger) echo.HandlerFunc {
	return func(c echo.Context) error {
		latStr := c.QueryParam("lat")
		lonStr := c.QueryParam("lon")
		if latStr == "" || lonStr == "" {
			return c.JSON(http.StatusBadRequest, dtos.Error{Code: 400, Message: "Invalid lat/lon parameters"})
		}

		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, dtos.Error{Code: 400, Message: "Invalid lat/lon parameters"})
		}
		lon, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, dtos.Error{Code: 400, Message: "Invalid lat/lon parameters"})
		}

		lang := resolveLanguage(c.QueryParam("lang"))

		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		result, err := primary.Reverse(ctx, lat, lon, lang)
		if err != nil {
			logger.Warn("primary geocoding provider failed", zap.Error(err))
			if fallback != nil {
				result, err = fallback.Reverse(ctx, lat, lon, lang)
			}
		}
		if err != nil {
			return c.JSON(http.StatusBadGateway, dtos.Error{Code: 502, Message: "Geocoding service unavailable"})
		}

		return c.JSON(http.StatusOK, result)
	}
}

// SearchPlaceController returns an echo.HandlerFunc that proxies place details requests
// to the primary geocoding provider. No fallback is used — place details are Google-only.
func SearchPlaceController(primary geocoding.GeocodingProvider, logger *zap.Logger) echo.HandlerFunc {
	return func(c echo.Context) error {
		placeId := c.Param("placeId")
		lang := resolveLanguage(c.QueryParam("lang"))

		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		result, err := primary.PlaceDetails(ctx, placeId, lang)
		if err != nil {
			if errors.Is(err, geocoding.ErrPlaceDetailsNotSupported) {
				return c.JSON(http.StatusNotFound, dtos.Error{Code: 404, Message: "Place details not available with current provider"})
			}
			logger.Warn("geocoding place details failed", zap.Error(err))
			return c.JSON(http.StatusBadGateway, dtos.Error{Code: 502, Message: "Geocoding service unavailable"})
		}

		return c.JSON(http.StatusOK, result)
	}
}

// resolveLanguage returns the given lang string, or "it" as the default if empty.
func resolveLanguage(lang string) string {
	if lang == "" {
		return "it"
	}
	return lang
}
