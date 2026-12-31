package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

// requiredKeys mirrors the loader's required set so the test asserts every
// required key is rejected when absent.
var requiredKeys = []string{
	"APP_ENV", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD",
	"DB_NAME", "REDIS_ADDR", "JWT_SECRET",
}

// envMap returns a base environment with all required keys present plus
// sensible optional values, suitable for a valid load.
func envMap(overrides map[string]string) map[string]string {
	base := map[string]string{
		"APP_ENV":                        "testing",
		"APP_NAME":                       "barberflow-api",
		"APP_VERSION":                    "1.0.0-test",
		"HTTP_ADDR":                      ":18080",
		"HTTP_READ_TIMEOUT":              "10s",
		"HTTP_WRITE_TIMEOUT":             "10s",
		"HTTP_IDLE_TIMEOUT":              "30s",
		"LOG_LEVEL":                      "debug",
		"LOG_FORMAT":                     "json",
		"DB_HOST":                        "localhost",
		"DB_PORT":                        "5432",
		"DB_USER":                        "barberflow",
		"DB_PASSWORD":                    "super-secret-test-password",
		"DB_NAME":                        "barberflow_test",
		"DB_SSL_MODE":                    "disable",
		"DB_MAX_OPEN_CONNS":              "10",
		"DB_MAX_IDLE_CONNS":              "5",
		"DB_CONN_MAX_LIFETIME":           "1h",
		"REDIS_ADDR":                     "localhost:6379",
		"REDIS_PASSWORD":                 "redis-secret-test",
		"REDIS_DB":                       "0",
		"JWT_SECRET":                     "test-jwt-secret-do-not-use-in-production",
		"JWT_ACCESS_TTL":                 "15m",
		"JWT_REFRESH_TTL":                "72h",
		"BCRYPT_COST":                    "10",
		"RATE_LIMIT_ENABLED":             "true",
		"RATE_LIMIT_REQUESTS_PER_MINUTE": "60",
		"SMTP_HOST":                      "localhost",
		"SMTP_PORT":                      "1025",
		"SMTP_USER":                      "test-user",
		"SMTP_PASSWORD":                  "smtp-secret-test",
		"SMTP_FROM":                      "test@example.local",
		"ENABLE_SSE_STREAMS":             "true",
		"ENABLE_NOTIFICATIONS":           "true",
	}
	for k, v := range overrides {
		base[k] = v
	}
	return base
}

// setEnv applies the given environment for the duration of the test and
// restores the previous environment when the test ends.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	// Remember previous values so the test is hermetic.
	previous := make(map[string]struct {
		value   string
		present bool
	}, len(env))
	for k := range env {
		value, present := os.LookupEnv(k)
		previous[k] = struct {
			value   string
			present bool
		}{value, present}
	}
	t.Cleanup(func() {
		for k, p := range previous {
			if p.present {
				os.Setenv(k, p.value)
			} else {
				os.Unsetenv(k)
			}
		}
	})
	for k, v := range env {
		os.Setenv(k, v)
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	setEnv(t, envMap(nil))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error for valid config: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load() returned nil config with no error")
	}
	if cfg.AppEnv != "testing" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "testing")
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("DBHost = %q, want %q", cfg.DBHost, "localhost")
	}
	if cfg.DBPort != 5432 {
		t.Errorf("DBPort = %d, want %d", cfg.DBPort, 5432)
	}
	if cfg.DBPassword != "super-secret-test-password" {
		t.Errorf("DBPassword not set as expected")
	}
	if cfg.JWTSecret != "test-jwt-secret-do-not-use-in-production" {
		t.Errorf("JWTSecret not set as expected")
	}
	if cfg.JWTAccessTTL != 15*time.Minute {
		t.Errorf("JWTAccessTTL = %v, want 15m", cfg.JWTAccessTTL)
	}
	if cfg.RateLimitRequestsPerMinute != 60 {
		t.Errorf("RateLimitRequestsPerMinute = %d, want 60", cfg.RateLimitRequestsPerMinute)
	}
	if !cfg.RateLimitEnabled {
		t.Error("RateLimitEnabled = false, want true")
	}
}

func TestLoadMissingRequiredSettings(t *testing.T) {
	for _, key := range requiredKeys {
		t.Run("missing "+key, func(t *testing.T) {
			env := envMap(nil)
			delete(env, key)
			setEnv(t, env)

			cfg, err := Load()
			if err == nil {
				t.Fatalf("Load() did not return error when %s is missing", key)
			}
			if cfg != nil {
				t.Errorf("Load() returned non-nil config on missing %s", key)
			}
			msg := err.Error()
			if !strings.Contains(msg, key) {
				t.Errorf("error %q does not mention missing key %q", msg, key)
			}
			// The error must never print the missing setting's value.
			// The base env provides a value for every required key except
			// the one under test; assert none of those values appear.
			for _, other := range requiredKeys {
				if other == key {
					continue
				}
				if val := env[other]; val != "" && strings.Contains(msg, val) {
					t.Errorf("error %q leaks value of %q", msg, other)
				}
			}
		})
	}
}

func TestLoadAllRequiredMissing(t *testing.T) {
	env := envMap(nil)
	for _, key := range requiredKeys {
		delete(env, key)
	}
	setEnv(t, env)

	cfg, err := Load()
	if err == nil {
		t.Fatal("Load() did not return error when all required keys are missing")
	}
	if cfg != nil {
		t.Error("Load() returned non-nil config when all required keys are missing")
	}
	msg := err.Error()
	for _, key := range requiredKeys {
		if !strings.Contains(msg, key) {
			t.Errorf("error %q does not mention missing key %q", msg, key)
		}
	}
}

func TestLoadMalformedValues(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
		want  string
	}{
		{"DB_PORT not numeric", "DB_PORT", "not-a-port", "invalid DB_PORT"},
		{"DB_MAX_OPEN_CONNS not numeric", "DB_MAX_OPEN_CONNS", "abc", "invalid DB_MAX_OPEN_CONNS"},
		{"JWT_ACCESS_TTL not a duration", "JWT_ACCESS_TTL", "not-a-duration", "invalid JWT_ACCESS_TTL"},
		{"HTTP_READ_TIMEOUT not a duration", "HTTP_READ_TIMEOUT", "forty-two", "invalid HTTP_READ_TIMEOUT"},
		{"SMTP_PORT not numeric", "SMTP_PORT", "not-a-port", "invalid SMTP_PORT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := envMap(nil)
			env[tc.key] = tc.value
			setEnv(t, env)

			_, err := Load()
			if err == nil {
				t.Fatalf("Load() did not return error for malformed %s=%q", tc.key, tc.value)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestLoadOptionalDefaults(t *testing.T) {
	env := envMap(nil)
	// Unset optional settings to exercise defaults.
	for _, k := range []string{
		"APP_NAME", "APP_VERSION", "HTTP_ADDR", "HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT", "LOG_LEVEL", "LOG_FORMAT",
		"DB_SSL_MODE", "DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME", "REDIS_PASSWORD", "REDIS_DB",
		"JWT_ACCESS_TTL", "JWT_REFRESH_TTL", "BCRYPT_COST",
		"RATE_LIMIT_ENABLED", "RATE_LIMIT_REQUESTS_PER_MINUTE",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASSWORD",
		"SMTP_FROM", "ENABLE_SSE_STREAMS", "ENABLE_NOTIFICATIONS",
	} {
		delete(env, k)
	}
	setEnv(t, env)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error with only required settings: %v", err)
	}
	if cfg.AppName != "barberflow-api" {
		t.Errorf("AppName default = %q, want %q", cfg.AppName, "barberflow-api")
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr default = %q, want %q", cfg.HTTPAddr, ":8080")
	}
	if !cfg.RateLimitEnabled {
		t.Error("RateLimitEnabled default = false, want true")
	}
	if cfg.RateLimitRequestsPerMinute != 60 {
		t.Errorf("RateLimitRequestsPerMinute default = %d, want 60", cfg.RateLimitRequestsPerMinute)
	}
}

func TestMaskedHidesSecrets(t *testing.T) {
	setEnv(t, envMap(nil))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	m := cfg.Masked()
	for _, field := range []string{m.DBPassword, m.JWTSecret, m.RedisPassword, m.SMTPPassword} {
		if field != "***" {
			t.Errorf("Masked() field = %q, want %q", field, "***")
		}
	}
	// Real values must still be present on the original config.
	if cfg.DBPassword == "***" || cfg.JWTSecret == "***" {
		t.Error("original config secrets were replaced by Masked() placeholder")
	}
}
