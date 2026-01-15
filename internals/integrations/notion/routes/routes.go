package routes

import (
	"net/http"
	"server/internals/integrations/notion/controllers"
	"server/internals/integrations/notion/controllers/auth"
	"server/pkg/config"
)

func RegisterRoutes(mux *http.ServeMux, cfg *config.Config) {
	authCtrl := auth.NewAuthController(cfg)
	mainCtrl := controllers.NewNotionController(cfg)

	mux.HandleFunc("/notion/login", authCtrl.LoginHandler)
	mux.HandleFunc("/notion/callback", authCtrl.CallbackHandler)
	mux.HandleFunc("/notion/sync", mainCtrl.SyncHandler)
}
