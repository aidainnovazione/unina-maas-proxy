package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"

	"maas-proxy/internal/config"
	"maas-proxy/internal/dtos"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

//write a function that receie

func ApplyMultiRevProxyMiddleware(e *echo.Echo, conf map[string]config.ClientConfig, logger *zap.Logger) {
	for _, clientConfig := range conf {
		ApplyRevProxyMiddleware(e, clientConfig, logger)
	}
}

func ApplyRevProxyMiddleware(e *echo.Echo, conf config.ClientConfig, logger *zap.Logger) {

	// Validate path prefix
	if !regexp.MustCompile(`^/`).MatchString(conf.PathPrefix) {
		logger.Sugar().Fatal("Path prefix must start with '/'")
	}

	// Parse the target URL
	target, err := url.Parse(conf.Url)
	if err != nil {
		logger.Sugar().Fatalf("Error parsing URL: %s", err.Error())
	}

	pathPrefix := conf.PathPrefix
	rewritePattern := fmt.Sprintf("%s/*", pathPrefix)

	// Set up the proxy middleware
	e.Group(pathPrefix, middleware.ProxyWithConfig(
		middleware.ProxyConfig{
			ErrorHandler: func(c echo.Context, e error) error {
				logger.Sugar().Errorf("Error: %s", e.Error())
				return c.JSON(500, dtos.Error{
					Code:    500,
					Message: "Internal Server Error",
				})
			},
			Balancer: middleware.NewRoundRobinBalancer(
				[]*middleware.ProxyTarget{
					{
						URL: target,
					},
				},
			),
			Rewrite: map[string]string{
				rewritePattern: "/$1",
			},
			ModifyResponse: func(res *http.Response) error {
				res.Header.Del("Access-Control-Allow-Origin")
				res.Header.Del("Access-Control-Allow-Methods")
				res.Header.Del("Access-Control-Allow-Headers")
				res.Header.Del("Access-Control-Allow-Credentials")
				res.Header.Del("Access-Control-Expose-Headers")
				res.Header.Del("Access-Control-Max-Age")
				return nil
			},
		},
	))
}
