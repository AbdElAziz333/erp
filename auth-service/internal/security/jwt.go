package security

import (
	"auth-service/internal/secrets"
	"time"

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

func (s *JWTService) GenerateAccessToken(in AccessTokenInput) (string, error) {
	claims := Claims{
		UserID: in.UserID,
		Role:   in.Role,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.accessSecret)
}

func (s *JWTService) GenerateRefreshToken(userId uint64) (string, error) {
	claims := Claims{
		UserID: userId,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.refreshSecret)
}

func (s *JWTService) ValidateAccessToken(tokenString string) (*Claims, error) {
	return s.validateToken(tokenString, s.accessSecret, "access")
}

func (s *JWTService) ValidateRefreshToken(tokenString string) (*Claims, error) {
	return s.validateToken(tokenString, s.refreshSecret, "refresh")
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
