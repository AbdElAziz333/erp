package security

import (
	"erp/pkg/vault"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AccessTokenInput struct {
	UserID uuid.UUID
	Role   string
}

type JWTService struct {
	accessSecret  []byte
}

func NewJWTService(creds *vault.JWTCred) *JWTService {
	return &JWTService{
		accessSecret:  []byte(creds.AccessTokenSecret),
	}
}

type Claims struct {
	UserID uuid.UUID `json:"sub"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (s *JWTService) GenerateAccessToken(in AccessTokenInput) (string, error) {
	claims := Claims{
		UserID: in.UserID,
		Role:   in.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.accessSecret)
}
