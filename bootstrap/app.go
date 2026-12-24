package bootstrap

import (
	"errors"
	"fmt"
	"strings"

	"app-netverse/config"
	"gorm.io/gorm"
)

type App struct {
	Config config.AppConfig
	DB     *gorm.DB
}

// Initialize loads application settings and validates required startup dependencies.
func InitializeApp() (*App, error) {
	appConfig, err := config.LoadAppConfig()
	if err != nil {
		return nil, fmt.Errorf("konfigurasi aplikasi tidak valid: %w", err)
	}
	if strings.TrimSpace(appConfig.Port) == "" {
		return nil, errors.New("konfigurasi aplikasi tidak valid: PORT belum diatur")
	}

	db, err := config.ConnectDatabase(appConfig.Database)
	if err != nil {
		return nil, err
	}

	if _, err := config.JWTSecret(); err != nil {
		return nil, fmt.Errorf("konfigurasi JWT tidak valid: %w", err)
	}

	return &App{Config: appConfig, DB: db}, nil
}
