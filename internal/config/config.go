package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Define env properties
type Config struct {
	DatabaseURL string
	Port        string
}

// Load env files
func Load() (*Config, error) {
	var err error = godotenv.Load()

	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	var config *Config = &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port: os.Getenv("PORT"),
	}

	return config, nil
}