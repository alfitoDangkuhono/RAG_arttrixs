package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	APP_LANGUAGE string
	HOST_SERVER  string
	USERNAME     string
	PASSWORD     string
	DATABASE     string
	PORT         string
	SSLMODE      string
	MODEL_EMBED  string
	MODEL_AI     string
	URL_EMBEDS   string
	APP_STREAM   bool
	URL_AI       string
	URL_AI_TAGS  string
}

func LoadConfig() *Config {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("warning: .env file not found, using default value")
	}

	return &Config{
		APP_LANGUAGE: getEnv("LANGUAGE", "en"),
		HOST_SERVER:  getEnv("IP_ADDRESS_SERVER", "http://localhost:11434"),
		USERNAME:     getEnv("DB_USERNAME", "postgres"),
		PASSWORD:     getEnv("DB_PASSWORD", "alfito21"),
		DATABASE:     getEnv("DB_DATABASE", "rag_db"),
		PORT:         getEnv("DB_PORT", "5432"),
		SSLMODE:      getEnv("SSL_MODE", "disable"),
		MODEL_EMBED:  getEnv("MODEL_EMBEDDING", "nomic-embed-text"),
		MODEL_AI:     getEnv("MODEL_AI", "qwen2.5-coder:3b"),
		URL_EMBEDS:   getEnv("URL_EMBED", "http://localhost:11434/api/embeddings"),
		APP_STREAM:   getEnvAsBool("APP_STREAM", false),
		URL_AI:       getEnv("URL_AI", "http://localhost:11434/api/generate"),
		URL_AI_TAGS:  getEnv("URL_AI_TAGS", "http://localhost:11434/api/tags"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			return defaultValue
		}
		return boolValue
	}
	return defaultValue
}
