package discovery

import (
	"auth-service/internal/config"
	"fmt"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
)

type ConsulService struct {
	Client    *api.Client
	ServiceID string
}

func NewConsulClient(addr string) (*api.Client, error) {
	conf := api.DefaultConfig()
	conf.Address = addr
	return api.NewClient(conf)
}

func RegisterService(
	client *api.Client,
	serviceCfg config.ServiceConfig,
) (*ConsulService, error) {
	id := fmt.Sprintf("%s-%s", serviceCfg.Name, uuid.NewString())

	reg := &api.AgentServiceRegistration{
		ID:      id,
		Name:    serviceCfg.Name,
		Address: serviceCfg.Name,
		Port:    serviceCfg.Port,
		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://%s:%d/health", serviceCfg.Name, serviceCfg.Port),
			Interval: "10s",
			Timeout:  "5s",
			Status:   api.HealthPassing,
		},
	}

	if err := client.Agent().ServiceRegister(reg); err != nil {
		return nil, fmt.Errorf("failed to register service with consul: %w", err)
	}

	return &ConsulService{Client: client, ServiceID: id}, nil
}

func Deregister(r *ConsulService) error {
	if r == nil {
		return nil
	}

	return r.Client.Agent().ServiceDeregister(r.ServiceID)
}
