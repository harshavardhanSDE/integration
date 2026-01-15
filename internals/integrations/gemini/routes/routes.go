package routes

import (
	"net/http"
	"server/internals/integrations/gemini/controllers"
	"server/pkg/config"
)

func RegisterRoutes(mux *http.ServeMux, cfg *config.Config) {
	gc := controllers.NewGeminiController(cfg)
	mux.HandleFunc("POST /gemini/summarize", gc.SummarizeHandler)
}
