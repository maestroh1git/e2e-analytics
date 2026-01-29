package config

import (
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	Port        string
	Environment string
	MongoURI    string
	Database    string
	AdminAPIKey string // Master key for admin operations
}

// Load returns configuration from environment variables
func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8091"),
		Environment: getEnv("ENV", "development"),
		MongoURI:    getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		Database:    getEnv("MONGODB_DATABASE", "analytics"),
		AdminAPIKey: getEnv("ADMIN_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}
