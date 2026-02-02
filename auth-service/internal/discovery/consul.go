package discovery

import (
	"fmt"
	"auth-service/internal/config"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
)

type ConsulClient struct {
	Client    *api.Client
	ServiceID string
}

func Register(
	service config.ServiceConfig,
	consulCfg config.ConsulConfig,
) (*ConsulClient, error) {

	conf := api.DefaultConfig()
	conf.Address = consulCfg.Addr

	client, err := api.NewClient(conf)
	if err != nil {
		return nil, err
	}

	id := fmt.Sprintf("%s-%s", service.Name, uuid.NewString())

	reg := &api.AgentServiceRegistration{
		ID:      id,
		Name:    service.Name,
		Address: service.Name,
		Port:    service.Port,
		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://%s:%d/health", service.Name, service.Port),
			Interval: "10s",
		},
	}

	if err := client.Agent().ServiceRegister(reg); err != nil {
		return nil, err
	}

	return &ConsulClient{Client: client, ServiceID: id}, nil
}

func Deregister(c *ConsulClient) {
	c.Client.Agent().ServiceDeregister(c.ServiceID)
}
