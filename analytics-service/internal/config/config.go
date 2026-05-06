package config

import "os"

type Config struct {
	Port         string
	JWTSecret    string
	MealURL      string
	KafkaBroker  string
	KafkaTopic   string
	KafkaGroupID string
}

func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8084"),
		JWTSecret:    getEnv("JWT_SECRET", "secret"),
		MealURL:      getEnv("MEAL_URL", "http://localhost:8083"),
		KafkaBroker:  getEnv("KAFKA_BROKER", "localhost:9092"),
		KafkaTopic:   getEnv("KAFKA_TOPIC", "meal-events"),
		KafkaGroupID: getEnv("KAFKA_GROUP_ID", "analytics-service"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
