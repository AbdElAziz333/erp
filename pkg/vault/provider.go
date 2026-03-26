package vault

import "context"

type SecretProvider interface {
    GetPostgresCreds(ctx context.Context, service string) (*PostgresCred, error)
    GetRedisCreds(ctx context.Context, service string) (*RedisCred, error)
    GetJWTCreds(ctx context.Context, service string) (*JWTCred, error)
    GetMailCreds(ctx context.Context, service string) (*MailCred, error)
}

type PostgresCred struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type JWTCred struct {
	AccessTokenSecret  string
	RefreshTokenSecret string
}

type RedisCred struct {
    Username string `json:"host"`
    Password string `json:"password"`
}

type MailCred struct {
	Password string
}