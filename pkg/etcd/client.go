package etcd

import (
	"context"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type Client struct {
	client    *clientv3.Client
	serviceID string
	leaseID   clientv3.LeaseID
	ctx       context.Context
	cancel    context.CancelFunc
}

func New(endpoints []string) (*Client, error) {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Client{
		client: client,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (c *Client) GetPrefix(prefix string) (map[string]string, error) {
	resp, err := c.client.Get(c.ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, kv := range resp.Kvs {
		result[string(kv.Key)] = string(kv.Value)
	}

	return result, nil
}
