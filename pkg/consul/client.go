package consul

import (
	"fmt"

	"github.com/hashicorp/consul/api"
)

type consulClient struct {
	client    *api.Client
	serviceID string
}

func New(addr string) (Registry, error) {
	conf := api.DefaultConfig()
	conf.Address = addr

	c, err := api.NewClient(conf)
	if err != nil {
		return nil, err
	}

	return &consulClient{client: c}, nil
}

func (c *consulClient) GetKV(key string) (string, error) {
    kv, _, err := c.client.KV().Get(key, nil)
    if err != nil || kv == nil {
        return "", fmt.Errorf("kv key %s not found: %w", key, err)
    }
	
    return string(kv.Value), nil
}