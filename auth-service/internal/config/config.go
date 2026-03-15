package config

import "os"

type Config struct {
	Port      string
	DBUrl     string
	JWTSecret string
}

func Load() Config {

	return Config{
		Port:      getEnv("PORT", "8081"),
		DBUrl:     getEnv("DATABASE_URL", "postgres://postgres:123456@localhost:5432/auth_db?sslmode=disable"),
		JWTSecret: getEnv("JWT_SECRET", "secret"),
	}
}

func getEnv(key string, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
