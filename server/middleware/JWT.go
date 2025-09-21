package middleware

import (
	"github.com/Hollow468/Blog/model"
	"github.com/Hollow468/Blog/server/secret"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)
import "github.com/labstack/echo-jwt/v4"

func ApiConfig() echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		Skipper:                nil,
		BeforeFunc:             nil,
		SuccessHandler:         nil,
		ErrorHandler:           nil,
		ContinueOnIgnoredError: false,
		ContextKey:             "",
		SigningKey:             []byte(secret.ApiJwt),
		SigningKeys:            nil,
		SigningMethod:          "",
		KeyFunc:                nil,
		TokenLookup:            "header:Authorization:Bearer ",
		TokenLookupFuncs:       nil,
		ParseTokenFunc:         nil,
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return &model.TokenClaims{}
		},
	})
}
