package database

import (
	"AI/config"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB *gorm.DB
)

func Connect(cfg *config.Config) error {

	postgresConfiguration := fmt.Sprintf("host=%s user=%s password=%s port=%s sslmode=%s", cfg.HOST_SERVER, cfg.USERNAME, cfg.PASSWORD, cfg.PORT, cfg.SSLMODE)

	db, err := gorm.Open(postgres.Open(postgresConfiguration), &gorm.Config{})

	if err != nil {
		return fmt.Errorf("connection not compatible! postgres: %w", err)
	}
	DB = db
	return nil
}
