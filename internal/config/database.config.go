package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	DBDsn   string
}

func LoadDatabaseConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		_ = godotenv.Load("../../.env")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("USER_DB_HOST", "localhost"),
		getEnv("USER_DB_PORT", "9600"),
		getEnv("USER_POSTGRES_USER", "postgres"),
		getEnv("USER_POSTGRES_PASSWORD", ""),
		getEnv("USER_POSTGRES_DB", "db_user_terramesh"),
		getEnv("USER_DB_SSLMODE", "disable"),
	)

	return &Config{
		AppPort: getEnv("APP_PORT", "8430"),
		DBDsn:   dsn,
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
