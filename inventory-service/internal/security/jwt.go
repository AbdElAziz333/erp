package security

import (
	"inventory-service/internal/secrets"

	"github.com/golang-jwt/jwt/v5"
)

type AccessTokenInput struct {
	UserID uint64
	Role   string
}

type JWTService struct {
	accessSecret  []byte
	refreshSecret []byte
}

func NewJWTService(creds *secrets.JwtCred) *JWTService {
	return &JWTService{
		accessSecret:  []byte(creds.AccessTokenSecret),
		refreshSecret: []byte(creds.RefreshTokenSecret),
	}
}

type Claims struct {
	UserID uint64 `json:"sub"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

func (s *JWTService) ValidateAccessToken(tokenString string) (*Claims, error) {
	return s.validateToken(tokenString, s.accessSecret, "access")
}

func (s *JWTService) validateToken(tokenString string, secret []byte, expectedType string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		if claims.Type != expectedType {
			return nil, jwt.ErrTokenInvalidClaims
		}
		return claims, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}
