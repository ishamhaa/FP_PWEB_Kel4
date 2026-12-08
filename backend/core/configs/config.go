package configs

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Jwt      JWTSecret
	Midtrans MidtransConfig
}

type AppConfig struct {
	Name    string
	Env     string
	Host    string
	Port    int
	Debug   bool
	BaseURL string
}

type JWTSecret struct {
	AccessSecret  string
	RefreshSecret string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
	Timezone string
}

type MidtransConfig struct {
	MidtransServerKey string
	MidtransClientKey string
	IsProdMidtransEnv bool
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	appPort, err := getInt("APP_PORT", 3000)
	if err != nil {
		return nil, fmt.Errorf("APP_PORT: %w", err)
	}
	if appPort < 1 || appPort > 65535 {
		return nil, fmt.Errorf("APP_PORT must be between 1 and 65535")
	}

	dbPort, err := getInt("DB_PORT", 5432)
	if err != nil {
		return nil, fmt.Errorf("DB_PORT: %w", err)
	}
	if dbPort < 1 || dbPort > 65535 {
		return nil, fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	debug, err := getBool("APP_DEBUG", true)
	if err != nil {
		return nil, fmt.Errorf("APP_DEBUG: %w", err)
	}

	midtransSvrKey := getString("MIDTRANS_SERVER_KEY", "")
	midtransClKey := getString("MIDTRANS_CLIENT_KEY", "")
	midtransEnv := getString("MIDTRANS_ENV", "")
	if midtransClKey == "" || midtransSvrKey == "" || midtransEnv == "" {
		return nil, fmt.Errorf("missing midtrans server key or client key or env")
	}

	return &Config{
		App: AppConfig{
			Name:    getString("APP_NAME", "Hotelku"),
			Env:     getString("APP_ENV", "development"),
			Host:    getString("APP_HOST", "127.0.0.1"),
			Port:    appPort,
			Debug:   debug,
			BaseURL: getString("APP_BASE_URL", "http://127.0.0.1:3000"),
		},
		Database: DatabaseConfig{
			Host:     getString("DB_HOST", "127.0.0.1"),
			Port:     dbPort,
			User:     getString("DB_USER", "postgres"),
			Password: getString("DB_PASSWORD", "postgres"),
			Name:     getString("DB_NAME", "hotelku"),
			SSLMode:  getString("DB_SSLMODE", "disable"),
			Timezone: getString("DB_TIMEZONE", "Asia/Jakarta"),
		},
		Jwt: JWTSecret{
			AccessSecret:  getString("JWT_ACCESS_SECRET", "access_secret"),
			RefreshSecret: getString("JWT_REFRESH_SECRET", "refresh_secret"),
		},
		Midtrans: MidtransConfig{
			MidtransClientKey: midtransClKey,
			MidtransServerKey: midtransSvrKey,
			IsProdMidtransEnv: midtransEnv == "prod",
		},
	}, nil
}

// host + port
func (c AppConfig) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func getString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func getBool(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseBool(value)
}
