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
	S3         S3Config
}

type S3Config struct {
	Endpoint     string // MinIO endpoint, e.g. minio:9000
	Bucket       string
	AccessKey    string
	SecretKey    string
	CDNBaseURL   string // e.g. http://nginx-minio-cdn (or http://localhost:8083 from host)
	ReportLinkSalt string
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
		S3: S3Config{
			Endpoint:       getEnv("S3_ENDPOINT", "minio:9000"),
			Bucket:         getEnv("S3_REPORTS_BUCKET", "reports"),
			AccessKey:      getEnv("S3_ACCESS_KEY", "admin"),
			SecretKey:      getEnv("S3_SECRET_KEY", "admin"),
			CDNBaseURL:     getEnv("REPORT_CDN_BASE_URL", "http://localhost:8083"),
			ReportLinkSalt: getEnv("REPORT_LINK_SALT", "change-me-in-production"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
