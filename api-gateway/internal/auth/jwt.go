package auth

import (
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID uint64 `json:"sub"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func ValidateAccessToken(tokenStr string, secret string) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims.Issuer != "auth-service" {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func ValidateRefreshToken(tokenStr string, secret string) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims.Issuer != "auth-service" {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}