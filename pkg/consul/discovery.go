package consul

import "erp/pkg/config"

type Registry interface {
	Register(cfg config.ServiceConfig) error
	Deregister() error
	Resolve(serviceName string)	(string, error)
	GetKV(key string) (string, error)
}