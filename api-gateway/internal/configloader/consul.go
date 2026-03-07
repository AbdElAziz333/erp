package configloader

import (
	"api-gateway/internal/config"
	"fmt"
	"os"

	"github.com/hashicorp/consul/api"
)

func LoadFromConsul(client *api.Client) (*config.Config, error) {
	vaultConfig, err := fetchVaultConfig(client)
	if err != nil {
		return nil, err
	}

	return &config.Config{
		Vault: *vaultConfig,
	}, nil
}

func getKV(client *api.Client, key string) (string, error) {
	kv, _, err := client.KV().Get(key, nil)
	if err != nil {
		return "", fmt.Errorf("discovery get %s: %w", key, err)
	}

	if kv == nil {
		return "", fmt.Errorf("discovery key %s not found", key)
	}

	return string(kv.Value), nil
}

func fetchVaultConfig(client *api.Client) (*config.VaultConfig, error) {
	addr, err := getKV(client, "infra/vault/addr")
	if err != nil {
		return nil, err
	}

	token := os.Getenv("VAULT_TOKEN")

	return &config.VaultConfig{
		Addr:  addr,
		Token: token,
	}, nil
}
