package secrets

import (
	"context"
	"fmt"

	"github.com/hashicorp/vault/api"
)

type PostgresCred struct {
	Username string
	Password string
}

func GetPostgresCred(client *api.Client) (*PostgresCred, error) {
	ctx := context.Background()

	secret, err := client.KVv2("erp-system").Get(ctx, "auth-service/postgres")
	if err != nil {
		return nil, fmt.Errorf("failed to read postgres credentials from vault: %w", err)
	}

	if secret == nil || secret.Data == nil {
		return nil, fmt.Errorf("cannot get postgres credentials, vault is empty")
	}

	username, ok := secret.Data["username"].(string)
	if !ok {
		return nil, fmt.Errorf("username missing in vault response")
	}

	password, ok := secret.Data["password"].(string)
	if !ok {
		return nil, fmt.Errorf("password missing in vault response")
	}

	return &PostgresCred{
		Username: username,
		Password: password,
	}, nil
}
