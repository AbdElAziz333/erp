package database

import (
	"fmt"
	"inventory-service/internal/config"
	"inventory-service/internal/secrets"

	"github.com/hashicorp/vault/api"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(cfg config.PostgresConfig, vault *api.Client) (*gorm.DB, error) {
	creds, err := secrets.GetPostgresCred(vault)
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
