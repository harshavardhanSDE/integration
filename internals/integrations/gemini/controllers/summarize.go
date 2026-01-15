package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"server/internals/integrations/gemini/models"
	"server/pkg/config"

	"google.golang.org/genai"
)

type GeminiController struct {
	Cfg *config.Config
}

func NewGeminiController(cfg *config.Config) *GeminiController {
	return &GeminiController{
		Cfg: cfg,
	}
}

func (gc *GeminiController) SummarizeHandler(w http.ResponseWriter, r *http.Request) {
	var reqBody models.SummerizeRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  gc.Cfg.GeminiApiKey,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		fmt.Printf("Error: %v", err)
		http.Error(w, "Gemini Client Error", http.StatusInternalServerError)
		return
	}

	resp, err := client.Models.GenerateContent(ctx, "gemini-1.5-flash", genai.Text("Summarize: "+reqBody.Text), nil)

	if err != nil {
		http.Error(w, "Error Generation from Gemini", http.StatusInternalServerError)
		return
	}

	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		part := resp.Candidates[0].Content.Parts[0]
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(part)

		json.NewEncoder(w).Encode(resp.Candidates[0].Content.Parts[0])
	} else {
		http.Error(w, "No summary generater", http.StatusNoContent)
	}

}
