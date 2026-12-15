package config

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
)

type TokenConfig struct {
	AccessSecret string
}

func LoadTokenConfig() (*TokenConfig, error) {
	if err := godotenv.Load(); err != nil {
		_ = godotenv.Load("../../.env")
	}

	accessSecret := strings.TrimSpace(getEnv("JWT_ACCESS_SECRET", ""))
	if accessSecret == "" {
		return nil, fmt.Errorf("JWT_ACCESS_SECRET wajib diatur di environment (.env)")
	}

	return &TokenConfig{
		AccessSecret: accessSecret,
	}, nil
}
