package secrets

import (
	"fmt"
	"auth-service/internal/config"
	"time"

	vault "github.com/hashicorp/vault/api"
)

type VaultClient struct {
	Client *vault.Client
}

func NewVaultClient(
    vaultCfg config.VaultConfig,
) (*VaultClient, error) {
	conf := vault.DefaultConfig()
	conf.Address = vaultCfg.Addr
	conf.Timeout = 5 * time.Second



	client, err := vault.NewClient(conf)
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
	return &VaultClient{Client: client}, nil
}