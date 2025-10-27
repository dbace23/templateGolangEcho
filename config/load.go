package config

import (
	"os"
	"strconv"
)

type AppConfig struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string
	JWTTTL    int

	Port string
}

func Load() AppConfig {
	ttl := 24
	if v := os.Getenv("JWT_TTL_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			ttl = n
		}
	}

	return AppConfig{
		DBHost:     envOr("DB_HOST", "localhost"),
		DBPort:     envOr("DB_PORT", "5432"),
		DBUser:     envOr("DB_USER", "postgres"),
		DBPassword: envOr("DB_PASSWORD", "password"),
		DBName:     envOr("DB_NAME", "library"),
		DBSSLMode:  envOr("DB_SSLMODE", "disable"),

		JWTSecret: envOr("JWT_SECRET", "super-secret-key"),
		JWTTTL:    ttl,

		Port: envOr("PORT", "8080"),
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
