package database

import (
	"context"
	"erp/pkg/config"
	"erp/pkg/vault"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(serviceName string, cfg config.PostgresConfig, sp vault.SecretProvider) (*gorm.DB, error) {
	creds, err := sp.GetPostgresCreds(context.Background(), serviceName)
	if err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host,
		creds.Username,
		creds.Password,
		cfg.Db,
		cfg.Port,
		cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
