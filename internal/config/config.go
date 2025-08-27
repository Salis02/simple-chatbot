// internal/config/config.go
package config

import (
    "os"
)

type Config struct {
    DatabaseURL string
    ServerPort  string
    Environment string
}

func Load() *Config {
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        // Default untuk Windows development
        databaseURL = "root:@tcp(localhost:3306)/chatbot_db?charset=utf8mb4&parseTime=True&loc=Local"
    }

    return &Config{
        DatabaseURL: databaseURL,
        ServerPort:  getEnv("SERVER_PORT", "8080"),
        Environment: getEnv("ENVIRONMENT", "development"),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}