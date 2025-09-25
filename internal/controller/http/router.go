package controller

import (
	"github.com/M1r0-dev/ShortLink/internal/controller/http/handlers"
	"github.com/go-chi/chi/v5"
)

// Setupping router for server
func SetupRouter(r *chi.Mux, lc *handlers.LinkController) {
	// r.Use(middleware.CorsMiddleware)
	linkrouter := chi.NewRouter()

	linkrouter.Post("/shortlink", lc.CreateShortLink)
	linkrouter.Get("/{hash}", lc.Redirect)
	r.Mount(lc.BaseURL, linkrouter)
}
