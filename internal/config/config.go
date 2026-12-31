// Package config loads and validates the BarberFlow application
// configuration from environment variables.
//
// Required settings are checked at load time. When a required setting is
// absent, Load returns an error that lists the missing keys without ever
// printing the setting values themselves (in particular, secrets such as
// database passwords and JWT secrets are never exposed in errors or logs).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the application configuration. All fields are populated from
// environment variables. Zero values are used for optional settings when the
// corresponding variable is unset.
type Config struct {
	AppEnv                     string
	AppName                    string
	AppVersion                 string
	HTTPAddr                   string
	HTTPReadTimeout            time.Duration
	HTTPWriteTimeout           time.Duration
	HTTPIdleTimeout            time.Duration
	LogLevel                   string
	LogFormat                  string
	DBHost                     string
	DBPort                     int
	DBUser                     string
	DBPassword                 string
	DBName                     string
	DBSSLMode                  string
	DBMaxOpenConns             int
	DBMaxIdleConns             int
	DBConnMaxLifetime          time.Duration
	RedisAddr                  string
	RedisPassword              string
	RedisDB                    int
	JWTSecret                  string
	JWTAccessTTL               time.Duration
	JWTRefreshTTL              time.Duration
	BCryptCost                 int
	RateLimitEnabled           bool
	RateLimitRequestsPerMinute int
	SMTPHost                   string
	SMTPPort                   int
	SMTPUser                   string
	SMTPPassword               string
	SMTPFrom                   string
	SSEStreamsEnabled          bool
	NotificationsEnabled       bool
}

// required lists the environment variable names that must be present for the
// application to start. Their values are never included in error messages.
var required = []string{
	"APP_ENV",
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"REDIS_ADDR",
	"JWT_SECRET",
}

// Load reads configuration from environment variables and validates that all
// required settings are present. It returns an error listing any missing
// required keys; the error message never contains setting values.
func Load() (*Config, error) {
	var missing []string
	for _, key := range required {
		if _, ok := os.LookupEnv(key); !ok || strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}

	cfg := &Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		AppName:      getEnv("APP_NAME", "barberflow-api"),
		AppVersion:   getEnv("APP_VERSION", "dev"),
		HTTPAddr:     getEnv("HTTP_ADDR", ":8080"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		LogFormat:    getEnv("LOG_FORMAT", "json"),
		DBHost:       getEnv("DB_HOST", ""),
		DBUser:       getEnv("DB_USER", ""),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBName:       getEnv("DB_NAME", ""),
		DBSSLMode:    getEnv("DB_SSL_MODE", "disable"),
		RedisAddr:    getEnv("REDIS_ADDR", ""),
		JWTSecret:    getEnv("JWT_SECRET", ""),
		SMTPHost:     getEnv("SMTP_HOST", "localhost"),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", "noreply@example.local"),
	}

	var err error
	if cfg.DBPort, err = getEnvInt("DB_PORT", 5432); err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}
	if cfg.DBMaxOpenConns, err = getEnvInt("DB_MAX_OPEN_CONNS", 10); err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_OPEN_CONNS: %w", err)
	}
	if cfg.DBMaxIdleConns, err = getEnvInt("DB_MAX_IDLE_CONNS", 5); err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_IDLE_CONNS: %w", err)
	}
	if cfg.DBConnMaxLifetime, err = getEnvDuration("DB_CONN_MAX_LIFETIME", "1h"); err != nil {
		return nil, fmt.Errorf("invalid DB_CONN_MAX_LIFETIME: %w", err)
	}
	if cfg.RedisDB, err = getEnvInt("REDIS_DB", 0); err != nil {
		return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
	}
	if cfg.JWTAccessTTL, err = getEnvDuration("JWT_ACCESS_TTL", "15m"); err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TTL: %w", err)
	}
	if cfg.JWTRefreshTTL, err = getEnvDuration("JWT_REFRESH_TTL", "72h"); err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TTL: %w", err)
	}
	if cfg.BCryptCost, err = getEnvInt("BCRYPT_COST", 10); err != nil {
		return nil, fmt.Errorf("invalid BCRYPT_COST: %w", err)
	}
	if cfg.HTTPReadTimeout, err = getEnvDuration("HTTP_READ_TIMEOUT", "10s"); err != nil {
		return nil, fmt.Errorf("invalid HTTP_READ_TIMEOUT: %w", err)
	}
	if cfg.HTTPWriteTimeout, err = getEnvDuration("HTTP_WRITE_TIMEOUT", "10s"); err != nil {
		return nil, fmt.Errorf("invalid HTTP_WRITE_TIMEOUT: %w", err)
	}
	if cfg.HTTPIdleTimeout, err = getEnvDuration("HTTP_IDLE_TIMEOUT", "30s"); err != nil {
		return nil, fmt.Errorf("invalid HTTP_IDLE_TIMEOUT: %w", err)
	}
	if cfg.RateLimitRequestsPerMinute, err = getEnvInt("RATE_LIMIT_REQUESTS_PER_MINUTE", 60); err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_REQUESTS_PER_MINUTE: %w", err)
	}
	if cfg.SMTPPort, err = getEnvInt("SMTP_PORT", 1025); err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	cfg.RateLimitEnabled = getEnvBool("RATE_LIMIT_ENABLED", true)
	cfg.SSEStreamsEnabled = getEnvBool("ENABLE_SSE_STREAMS", true)
	cfg.NotificationsEnabled = getEnvBool("ENABLE_NOTIFICATIONS", true)

	return cfg, nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) (int, error) {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	return def, nil
}

func getEnvDuration(key, def string) (time.Duration, error) {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil {
			return 0, err
		}
		return d, nil
	}
	return time.ParseDuration(def)
}

func getEnvBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}

// Masked returns a copy of the configuration with sensitive fields replaced
// by a placeholder, safe for inclusion in debug output. It is intentionally
// not used by Load; it exists for callers that need to log configuration
// shape without leaking secrets.
func (c *Config) Masked() *Config {
	masked := *c
	masked.DBPassword = "***"
	masked.JWTSecret = "***"
	masked.RedisPassword = "***"
	masked.SMTPPassword = "***"
	return &masked
}

// IsProduction reports whether the application is running in production.
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}
