package etcd

import (
	"context"
	"erp/pkg/config"
	"fmt"

	"github.com/google/uuid"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func (c *Client) Register(cfg config.ServiceConfig) error {
	c.serviceID = fmt.Sprintf("services/%s/%s", cfg.Name, uuid.NewString())

	leaseResp, err := c.client.Grant(c.ctx, 10)
	if err != nil {
		return err
	}
	c.leaseID = leaseResp.ID

	// put the service id as the value
	val := fmt.Sprintf("%s:%d", cfg.Name, cfg.Port)
	_, err = c.client.Put(c.ctx, c.serviceID, val, clientv3.WithLease(c.leaseID))
    if err != nil {
        return err
    }

	// 3. Start the Keep-Alive heartbeat in the background
    keepAliveCh, err := c.client.KeepAlive(c.ctx, c.leaseID)
    if err != nil {
        return err
    }

    // Optional: Monitor the keepAliveCh in a goroutine to log if heartbeat fails
    go func() {
        for range keepAliveCh {
            // Heartbeat received from etcd
        }
    }()

	return nil
}

func (c *Client) Deregister() error {
    c.cancel() // Stop the heartbeat goroutine
    _, err := c.client.Delete(context.Background(), c.serviceID)
    return err
}