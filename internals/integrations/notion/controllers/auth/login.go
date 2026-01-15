package auth

import (
	"fmt"
	"net/http"
)

func (c *AuthController) LoginHandler(w http.ResponseWriter, r *http.Request) {
	authURL := fmt.Sprintf(
		"https://api.notion.com/v1/oauth/authorize?client_id=%s&response_type=code&owner=user&redirect_uri=%s",
		c.Cfg.NotionClientId,
		c.Cfg.NotionRedirectURI,
	)

	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}
