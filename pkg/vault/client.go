package vault

import (
	"erp/pkg/config"
	"fmt"
	"time"

	"github.com/hashicorp/vault/api"
)

type Client struct {
	api *api.Client
}

func NewClient(cfg config.VaultConfig) (*Client, error) {
	conf := api.DefaultConfig()
	conf.Address = cfg.Addr
	conf.Timeout = time.Second * 5

	vClient, err := api.NewClient(conf)
    if err != nil {
        return nil, err
    }

    // Health Check
    if _, err := vClient.Sys().Health(); err != nil {
        return nil, fmt.Errorf("vault unreachable: %w", err)
    }

    if cfg.Token == "" {
        return nil, fmt.Errorf("VAULT_TOKEN missing")
    }

    vClient.SetToken(cfg.Token)
    return &Client{api: vClient}, nil
}