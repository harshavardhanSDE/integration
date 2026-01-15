package auth

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"server/internals/integrations/notion/models"
	"server/pkg/config"
)

type AuthController struct {
	Cfg *config.Config
}

func NewAuthController(cfg *config.Config) *AuthController {
	return &AuthController{
		Cfg: cfg,
	}
}

func (c *AuthController) exchangeCode(code string) (*models.OAuthTokenResponse, error) {
	data := map[string]string{
		"grant_type":   "authorization_code",
		"code":         code,
		"redirect_uri": c.Cfg.NotionRedirectURI,
	}

	jsonData, _ := json.Marshal(data)

	req, _ := http.NewRequest("POST", "https://api.notion.com/v1/oauth/token", bytes.NewBuffer(jsonData))
	auth := c.Cfg.NotionClientId + ":" + c.Cfg.NotionClientSecret
	basicAuth := base64.StdEncoding.EncodeToString([]byte(auth))
	req.Header.Set("Authorization", "Basic "+basicAuth)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var tokenResp models.OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil

}

func (c *AuthController) CallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	if code == "" {
		http.Error(w, "No code provided", http.StatusBadRequest)
		return
	}

	tokenResp, err := c.exchangeCode(code)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tokenResp)
}
