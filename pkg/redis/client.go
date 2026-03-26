package redis

import (
	"context"
	"erp/pkg/config"
	"erp/pkg/vault"

	"github.com/redis/go-redis/v9"
)

func NewClient(serviceName string, cfg config.RedisConfig, sp vault.SecretProvider) (*redis.Client, error) {
	creds, err := sp.GetRedisCreds(context.Background(), serviceName)
	if err != nil {
		return nil, err
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:	  cfg.Addr,
		Username: creds.Username,
		Password: creds.Password,
		// DB:	      cfg.DB,
		// Protocol: cfg.Protocol,
		PoolSize: 10, 
		MinIdleConns: 5,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return rdb, nil
}