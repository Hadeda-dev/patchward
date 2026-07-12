package config

import (
	"os"
	"strconv"
)

type Config struct {
	ProxyPort   int
	PGHost      string
	PGPort      int
	PGUser      string
	PGPassword  string
	PGDatabase  string
	PolicyFile  string
	LogLevel    string
}

func Load() (*Config, error) {
	return &Config{
		ProxyPort:  getEnvInt("PATCHWARD_PORT", 6432),
		PGHost:     getEnv("PG_HOST", "localhost"),
		PGPort:     getEnvInt("PG_PORT", 5432),
		PGUser:     getEnv("PG_USER", "postgres"),
		PGPassword: getEnv("PG_PASSWORD", "postgres"),
		PGDatabase: getEnv("PG_DATABASE", "postgres"),
		PolicyFile: getEnv("POLICY_FILE", "./policy.yaml"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
