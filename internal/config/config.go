package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	RedisAddr       string
	JWTSecret       string
	JWTExpiration   time.Duration
	RateLimitPerMin int
}

func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", ":8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://shrinkr:shrinkr@localhost:5432/shrinkr?sslmode=disable"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiration:   getDurationEnv("JWT_EXPIRATION", 15*time.Minute),
		RateLimitPerMin: getIntEnv("RATE_LIMIT_PER_MIN", 100),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
