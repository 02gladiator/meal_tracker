package config

import "os"

type Config struct {
	Port        string
	DBUrl       string
	JWTSecret   string
	CatalogURL  string
	KafkaBroker string
	KafkaTopic  string
}

func Load() Config {
	return Config{
		Port: getEnv("PORT", "8083"),

		DBUrl: getEnv(
			"DATABASE_URL",
			"postgres://postgres:123456@localhost:5432/meal_db?sslmode=disable",
		),

		JWTSecret: getEnv("JWT_SECRET", "secret"),

		CatalogURL: getEnv(
			"CATALOG_URL",
			"http://localhost:8082",
		),
		KafkaBroker: getEnv("KAFKA_BROKER", "localhost:9092"),
		KafkaTopic:  getEnv("KAFKA_TOPIC", "meal-events"),
	}
}

func getEnv(key string, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
