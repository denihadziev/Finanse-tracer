package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv        string
	AppName       string
	HTTPPort      string
	DatabaseURL   string
	JWTSecret     string
	TokenTTLHours int
}

func MustLoad() Config {
	_ = godotenv.Load()

	cfg := Config{
		AppEnv:        getEnv("APP_ENV", "development"),
		AppName:       getEnv("APP_NAME", "finance-tracker"),
		HTTPPort:      getEnv("HTTP_PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=finance_tracker port=5432 sslmode=disable"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-super-secret"),
		TokenTTLHours: 24,
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}

	return cfg
}

func (c Config) ServerAddress() string {
	return ":" + c.HTTPPort
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
