package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	MongoURI        string
	Database        string
	Collection      string
	RedisAddr       string
	RedisDB         int
	RedisTTLSeconds int
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8082"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://localhost:27017"),
		Database:        getEnv("MONGO_DB", "meal_tracker"),
		Collection:      getEnv("MONGO_COLLECTION", "products"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		RedisDB:         getEnvInt("REDIS_DB", 0),
		RedisTTLSeconds: getEnvInt("REDIS_TTL_SECONDS", 300),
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
	if err != nil {
		return fallback
	}

	return parsed
}
