package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	Auth       AuthConfig
	ClickHouse ClickHouseConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type AuthConfig struct {
	ServiceURL string
	Timeout    time.Duration
}

type ClickHouseConfig struct {
	DSN          string
	Database     string
	Table        string
	QueryTimeout time.Duration
	User         string
	Password     string
}

func Load() (*Config, error) {
	godotenv.Load()

	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8080"),
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
		Auth: AuthConfig{
			ServiceURL: getEnv("AUTH_SERVICE_URL", "http://localhost:8085"),
			Timeout:    5 * time.Second,
		},
		ClickHouse: ClickHouseConfig{
			DSN:          getEnv("CLICKHOUSE_DSN", "tcp://localhost:9000"),
			Database:     getEnv("CLICKHOUSE_DATABASE", "analytics"),
			Table:        getEnv("CLICKHOUSE_TABLE", "customer_telemetry_mart"),
			User:         getEnv("CLICKHOUSE_USER", "user"),
			Password:     getEnv("CLICKHOUSE_PASSWORD", "password"),
			QueryTimeout: 30 * time.Second,
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
