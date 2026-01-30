package config

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Config holds high-level service configuration.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Keycloak KeycloakConfig `yaml:"keycloak"`
	Session  SessionConfig  `yaml:"session"`
	Auth     AuthConfig     `yaml:"auth"`
}

// AuthConfig holds auth-service public URLs (reachable by the browser).
type AuthConfig struct {
	// RedirectURI is the full callback URL Keycloak redirects to after login (e.g. http://localhost:3000/api/auth/callback).
	RedirectURI string `yaml:"redirect_uri"`
}

type ServerConfig struct {
	Port         string        `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

// KeycloakConfig holds Keycloak-related configuration.
type KeycloakConfig struct {
	URL          string `yaml:"url"`
	Realm        string `yaml:"realm"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

// SessionConfig controls in-memory session storage and encryption.
type SessionConfig struct {
	MaxAge        int           `yaml:"max_age"`
	EncryptionKey string        `yaml:"encryption_key"`
	CookieName    string        `yaml:"cookie_name"`
	CookieDomain  string        `yaml:"cookie_domain"`
	Secure        bool          `yaml:"secure"`
	HTTPOnly      bool          `yaml:"http_only"`
	SameSite      http.SameSite `yaml:"same_site"`
	IdleTimeout   time.Duration `yaml:"idle_timeout"`
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8081"),
			ReadTimeout:  getEnvAsDuration("READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getEnvAsDuration("WRITE_TIMEOUT", 10*time.Second),
		},
		Keycloak: KeycloakConfig{
			URL:          getEnv("KEYCLOAK_URL", "http://localhost:8080"),
			Realm:        getEnv("KEYCLOAK_REALM", "myrealm"),
			ClientID:     getEnv("KEYCLOAK_CLIENT_ID", "myclient"),
			ClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", ""), // передаем через ENV
		},
		Session: SessionConfig{
			MaxAge:        getEnvAsInt("SESSION_MAX_AGE", 7200), // 2 часа
			EncryptionKey: getEnv("ENCRYPTION_KEY", ""),         // передаем через ENV
			CookieName:    getEnv("SESSION_COOKIE_NAME", "session_id"),
			CookieDomain:  getEnv("SESSION_COOKIE_DOMAIN", ""),
			Secure:        getEnvAsBool("SESSION_SECURE", false),
			HTTPOnly:      getEnvAsBool("SESSION_HTTP_ONLY", true),
			SameSite:      getEnvAsSameSite("SESSION_SAME_SITE", http.SameSiteLaxMode),
			IdleTimeout:   getEnvAsDuration("SESSION_IDLE_TIMEOUT", 10*60*time.Second), // 10 минут бездействия
		},
		Auth: AuthConfig{
			RedirectURI: getEnv("AUTH_REDIRECT_URI", "http://localhost:3000/api/auth/callback"),
		},
	}

	if cfg.Session.EncryptionKey == "" {
		return nil, fmt.Errorf("ENCRYPTION_KEY is required")
	}

	return cfg, nil
}

func overrideFromEnv(cfg *Config) {
	if v := os.Getenv("KEYCLOAK_CLIENT_SECRET"); v != "" {
		cfg.Keycloak.ClientSecret = v
	}
	if v := os.Getenv("SESSION_ENC_KEY"); v != "" {
		cfg.Session.EncryptionKey = v
	}
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if dur, err := time.ParseDuration(value); err == nil {
			return dur
		}
	}
	return defaultValue
}

func getEnvAsSameSite(key string, defaultValue http.SameSite) http.SameSite {
	if value := os.Getenv(key); value != "" {
		switch value {
		case "lax", "Lax":
			return http.SameSiteLaxMode
		case "strict", "Strict":
			return http.SameSiteStrictMode
		case "none", "None":
			return http.SameSiteNoneMode
		case "default", "Default":
			return http.SameSiteDefaultMode
		}
	}
	return defaultValue
}
