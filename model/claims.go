package model

import "github.com/golang-jwt/jwt/v5"

type TokenClaims struct {
	Sub  string `json:"sub"`
	User string `json:"user"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}
