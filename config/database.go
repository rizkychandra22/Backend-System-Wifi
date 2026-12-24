package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDatabase opens PostgreSQL using the same environment config shared by
// the API and the GORM Gen command.
func ConnectDatabase(config DatabaseConfig) (*gorm.DB, error) {
	dsn, err := config.DSN()
	if err != nil {
		return nil, err
	}

	database, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("gagal terkoneksi ke database PostgreSQL: %w", err)
	}

	var connectedDatabase string
	if err := database.Raw("SELECT current_database()").Scan(&connectedDatabase).Error; err != nil {
		return nil, fmt.Errorf("gagal membaca database PostgreSQL yang terhubung: %w", err)
	}
	if config.URL == "" && connectedDatabase != config.Database {
		return nil, fmt.Errorf("database yang terhubung tidak sesuai konfigurasi: diharapkan %s, terhubung ke %s", config.Database, connectedDatabase)
	}

	log.Printf("Berhasil terkoneksi ke database PostgreSQL: %s", connectedDatabase)
	DB = database
	return database, nil
}
