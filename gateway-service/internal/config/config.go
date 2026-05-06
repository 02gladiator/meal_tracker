package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	AuthURL      string
	CatalogURL   string
	MealURL      string
	AnalyticsURL string
	RateLimitRPM int
}

func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		AuthURL:      getEnv("AUTH_URL", "http://localhost:8081"),
		CatalogURL:   getEnv("CATALOG_URL", "http://localhost:8082"),
		MealURL:      getEnv("MEAL_URL", "http://localhost:8083"),
		AnalyticsURL: getEnv("ANALYTICS_URL", "http://localhost:8084"),
		RateLimitRPM: getEnvInt("RATE_LIMIT_RPM", 100),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
