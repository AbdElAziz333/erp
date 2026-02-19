package secrets

import (
	"auth-service/internal/config"
	"fmt"
	"time"

	"github.com/hashicorp/vault/api"
)

func NewVaultClient(
	vaultCfg config.VaultConfig,
) (*api.Client, error) {
	conf := api.DefaultConfig()
	conf.Address = vaultCfg.Addr
	conf.Timeout = 5 * time.Second

	client, err := api.NewClient(conf)
	if err != nil {
		return nil, err
	}

	_, err = client.Sys().Health()
	if err != nil {
		return nil, fmt.Errorf("vault not reachable: %w", err)
	}

	if vaultCfg.Token == "" {
		return nil, fmt.Errorf("VAULT_TOKEN missing")
	}

	client.SetToken(vaultCfg.Token)
	return client, nil
}
