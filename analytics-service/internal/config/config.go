package config

import "os"

type Config struct {
	Port      string
	JWTSecret string
	MealURL   string
}

func Load() Config {
	return Config{
		Port:      getEnv("PORT", "8084"),
		JWTSecret: getEnv("JWT_SECRET", "secret"),
		MealURL:   getEnv("MEAL_URL", "http://localhost:8083"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
