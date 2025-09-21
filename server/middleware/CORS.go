package middleware

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func CORS() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(
		middleware.CORSConfig{
			Skipper:      nil,
			AllowOrigins: nil,
			AllowOriginFunc: func(origin string) (bool, error) {
				return true, nil
			},
			AllowMethods:                             nil,
			AllowHeaders:                             nil,
			AllowCredentials:                         true,
			UnsafeWildcardOriginWithAllowCredentials: false,
			ExposeHeaders:                            nil,
			MaxAge:                                   0,
		})
}
