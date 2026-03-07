package discovery

import (
	"fmt"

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

func ResolveService(consul *api.Client, serviceName string) (string, error) {
	services, _, err := consul.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return "", err
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances for %s", serviceName)
	}

	service := services[0]
	address := service.Service.Address
	port := service.Service.Port

	return fmt.Sprintf("http://%s:%d", address, port), nil
}
