package vault

import (
    "context"
    "fmt"
)

func (c *Client) GetPostgresCreds(ctx context.Context, service string) (*PostgresCred, error) {
    path := fmt.Sprintf("%s/postgres", service)
    data, err := c.readKV(ctx, "erp-system", path)
    if err != nil {
        return nil, err
    }

    return &PostgresCred{
        Username: data["username"].(string),
        Password: data["password"].(string),
    }, nil
}

func (c *Client) GetRedisCreds(ctx context.Context, service string) (*RedisCred, error) {
    path := fmt.Sprintf("%s/redis", service)
    data, err := c.readKV(ctx, "erp-system", path)
    if err != nil {
        return nil, err
    }

    return &RedisCred{
        Username: data["username"].(string),
        Password: data["password"].(string),
    }, nil
}

func (c *Client) GetJWTCreds(ctx context.Context, service string) (*JWTCred, error) {
    path := fmt.Sprintf("%s/jwt", service)
    data, err := c.readKV(ctx, "erp-system", path)
    if err != nil {
        return nil, err
    }

    return &JWTCred{
        AccessTokenSecret: data["access_token_secret"].(string),
        RefreshTokenSecret: data["refresh_token_secret"].(string),
    }, nil
}

func (c *Client) GetMailCreds(ctx context.Context, service string) (*MailCred, error) {
    path := fmt.Sprintf("%s/mail", service)
    data, err := c.readKV(ctx, "erp-system", path)
    if err != nil {
        return nil, err
    }

	return &MailCred{
		Password: data["mail_password"].(string),
	}, nil
}

// Internal helper to reduce boilerplate
func (c *Client) readKV(ctx context.Context, mount, path string) (map[string]interface{}, error) {
    secret, err := c.api.KVv2(mount).Get(ctx, path)
    if err != nil {
        return nil, err
    }
    if secret == nil || secret.Data == nil {
        return nil, fmt.Errorf("secret empty at: %s/%s", mount, path)
    }
    return secret.Data, nil
}