package controller

import (
	"github.com/M1r0-dev/ShortLink/internal/controller/http/handlers"
	"github.com/M1r0-dev/ShortLink/internal/controller/http/middleware"
	"github.com/go-chi/chi/v5"
)

// Setupping router for server
func SetupRouter(r *chi.Mux, lc *handlers.LinkController) {
	r.Use(middleware.CorsMiddleware)

	r.Post("/shortlink", lc.CreateShortLink)
	r.Get("/{hash}", lc.Redirect)
}
