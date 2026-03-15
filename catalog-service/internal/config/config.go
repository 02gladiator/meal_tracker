package config

import "os"

type Config struct {
	Port       string
	MongoURI   string
	Database   string
	Collection string
}

func Load() Config {
	return Config{
		Port:       getEnv("PORT", "8082"),
		MongoURI:   getEnv("MONGO_URI", "mongodb://localhost:27017"),
		Database:   getEnv("MONGO_DB", "meal_tracker"),
		Collection: getEnv("MONGO_COLLECTION", "products"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
