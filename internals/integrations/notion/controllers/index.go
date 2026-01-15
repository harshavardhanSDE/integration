package controllers

import (
	"encoding/json"
	"net/http"
	"server/pkg/config"
)

type NotionController struct {
	Cfg *config.Config
}

func NewNotionController(cfg *config.Config) *NotionController {
	return &NotionController{
		Cfg: cfg,
	}
}

func (nc *NotionController) SyncHandler(w http.ResponseWriter, r *http.Request) {
	// accessToken := r.Header.Get("Authorization")

	response := map[string]string{
		"status":  "success",
		"message": "something",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
