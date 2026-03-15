package consul

import (
	"erp/pkg/config"
	"fmt"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
)

func (c *consulClient) Register(cfg config.ServiceConfig) error {
	c.serviceID = fmt.Sprintf("%s-%s", cfg.Name, uuid.NewString())

	reg := &api.AgentServiceRegistration{
		ID:      c.serviceID,
		Name:    cfg.Name,
		Address: cfg.Name,
		Port:    cfg.Port,
		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://%s:%d/health", cfg.Name, cfg.Port),
			Interval: "10s",
			Timeout:  "5s",
			Status:   api.HealthPassing,
		},
	}

	return c.client.Agent().ServiceRegister(reg)
}

func (c *consulClient) Deregister() error {
	if c.serviceID == "" {
		return nil
	}

	return c.client.Agent().ServiceDeregister(c.serviceID)
}
