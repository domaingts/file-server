package config

import (
	"net"
	"os"
	"strings"
)

type Config struct {
	AppHost       string
	AppPort       string
	LoginPassword string

	ClashPath    string
	AnywherePath string
}

func LoadFromEnv() (*Config, error) {
	cfg := &Config{
		AppHost:       strings.TrimSpace(os.Getenv("APP_HOST")),
		AppPort:       getString("APP_PORT", "8080"),
		LoginPassword: strings.TrimSpace(os.Getenv("LOGIN_PASSWORD")),
		ClashPath:     strings.TrimSpace(os.Getenv("CLASH_CONFIG_PATH")),
		AnywherePath: strings.TrimSpace(os.Getenv("ANYWHERE_CONFIG_PATH")),
	}
	return cfg, nil
}

func (cfg Config) ListenAddress() string {
	return net.JoinHostPort(cfg.AppHost, cfg.AppPort)
}

func getString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		value = fallback
	}
	return value
}
