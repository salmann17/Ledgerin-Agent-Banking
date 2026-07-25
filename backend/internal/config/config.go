package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	UploadDir       string
	Timezone        string
}

func Load() Config {
	return Config{
		Port:            env("PORT", "8080"),
		DatabaseURL:     env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ledgerin?sslmode=disable"),
		JWTSecret:       env("JWT_SECRET", "ledgerin-dev-secret-change-me"),
		AccessTokenTTL:  envDuration("ACCESS_TOKEN_TTL_MINUTES", 60) * time.Minute,
		RefreshTokenTTL: envDuration("REFRESH_TOKEN_TTL_HOURS", 720) * time.Hour,
		UploadDir:       env("UPLOAD_DIR", "uploads"),
		Timezone:        env("APP_TIMEZONE", "Asia/Jakarta"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback int) time.Duration {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return time.Duration(n)
		}
	}
	return time.Duration(fallback)
}
