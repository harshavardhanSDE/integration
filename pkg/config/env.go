package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	NotionClientId     string
	NotionClientSecret string
	NotionRedirectURI  string
	GeminiApiKey       string
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file")
	}
	return &Config{
		NotionClientId:     getEnv("NOTION_CLIENT_ID", ""),
		NotionClientSecret: getEnv("NOTION_CLIENT_SECRET", ""),
		NotionRedirectURI:  getEnv("NOTION_REDIRECT_URI", "http://localhost:8000/notion/callback"),
		GeminiApiKey:       getEnv("GEMINI_API_KEY", ""),
	}
}
