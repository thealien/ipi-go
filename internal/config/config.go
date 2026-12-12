// Package config resolves values required for application (env, port, ...)
package config

import (
	"os"

	"github.com/joho/godotenv"
)

const (
	httpHost = "localhost"
	httpPort = "3000"
)

type Config struct {
	Env  string
	Host string
	Port string
}

func (c Config) IsProduction() bool {
	return c.Env == "production"
}

func Load() (Config, error) {
	godotenv.Load()

	cfg := Config{
		Env:  getEnv("APP_ENV", "development"),
		Host: getEnv("HOST", httpHost),
		Port: getEnv("PORT", httpPort),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
