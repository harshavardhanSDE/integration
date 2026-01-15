package main

import (
	"fmt"
	"log"
	"net/http"
	geminiRoutes "server/internals/integrations/gemini/routes"
	notionRoutes "server/internals/integrations/notion/routes"
	"server/pkg/config"
)

func main() {
	cfg := config.Load()

	if cfg.NotionClientId == "" || cfg.GeminiApiKey == "" {
		log.Printf("No API keys found %s %s", cfg.NotionClientId, cfg.GeminiApiKey)
	}

	mux := http.NewServeMux()
	notionRoutes.RegisterRoutes(mux, cfg)
	geminiRoutes.RegisterRoutes(mux, cfg)

	fmt.Printf("Server running on http://localhost:8000")
	if err := http.ListenAndServe(":8000", mux); err != nil {
		log.Fatal(err)
	}

}
