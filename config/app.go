package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// AppConfig contains environment-backed settings shared by the API and tools.
type AppConfig struct {
	Port     string
	Database DatabaseConfig
}

// DatabaseConfig contains the PostgreSQL connection settings used by the app
// and the GORM Gen tool.
type DatabaseConfig struct {
	URL      string
	Host     string
	Port     string
	Username string
	Password string
	Database string
	SSLMode  string
}

// LoadAppConfig loads .env when present and returns validated application config.
func LoadAppConfig() (AppConfig, error) {
	loadAppEnv()

	database := DatabaseConfig{
		URL:      strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Port:     strings.TrimSpace(os.Getenv("DB_PORT")),
		Username: os.Getenv("DB_USERNAME"),
		Password: os.Getenv("DB_PASSWORD"),
		Database: strings.TrimSpace(os.Getenv("DB_DATABASE")),
		SSLMode:  strings.TrimSpace(os.Getenv("DB_SSLMODE")),
	}
	if database.Port == "" {
		database.Port = "5432"
	}
	if database.SSLMode == "" || strings.EqualFold(database.SSLMode, "required") {
		database.SSLMode = "require"
	}

	if database.URL == "" {
		missing := make([]string, 0, 4)
		if database.Host == "" {
			missing = append(missing, "DB_HOST")
		}
		if database.Username == "" {
			missing = append(missing, "DB_USERNAME")
		}
		if database.Database == "" {
			missing = append(missing, "DB_DATABASE")
		}
		if len(missing) > 0 {
			return AppConfig{}, fmt.Errorf("konfigurasi database belum lengkap: %s", strings.Join(missing, ", "))
		}
	}

	return AppConfig{
		Port:     strings.TrimSpace(os.Getenv("PORT")),
		Database: database,
	}, nil
}

// DSN builds a PostgreSQL URL from the individual DB_* variables when
// DATABASE_URL is not configured.
func (c DatabaseConfig) DSN() (string, error) {
	if c.URL != "" {
		parsed, err := url.Parse(c.URL)
		if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Hostname() == "" {
			return "", errors.New("DATABASE_URL harus berupa URL PostgreSQL yang valid")
		}
		return c.URL, nil
	}

	connectionURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.Username, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/" + c.Database,
	}
	query := connectionURL.Query()
	query.Set("sslmode", c.SSLMode)
	connectionURL.RawQuery = query.Encode()
	return connectionURL.String(), nil
}

// IsLocal reports whether this config points to a loopback PostgreSQL host.
func (c DatabaseConfig) IsLocal() bool {
	host := c.Host
	if c.URL != "" {
		parsed, err := url.Parse(c.URL)
		if err != nil {
			return false
		}
		host = parsed.Hostname()
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loadAppEnv() {
	executablePath, err := os.Executable()
	if err == nil {
		currentDir := filepath.Dir(executablePath)
		for i := 0; i < 3; i++ {
			envPath := filepath.Join(currentDir, ".env")
			if _, statErr := os.Stat(envPath); statErr == nil {
				if loadErr := godotenv.Load(envPath); loadErr == nil {
					return
				}
			}

			parentDir := filepath.Dir(currentDir)
			if parentDir == currentDir {
				break
			}
			currentDir = parentDir
		}
	}

	_ = godotenv.Load()
}
