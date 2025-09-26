// internal/controller/link_controller.go
package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/M1r0-dev/ShortLink/internal/controller/http/dto"
	"github.com/M1r0-dev/ShortLink/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type LinkController struct {
	linkService usecase.LinkShorter 
}

func NewLinkController(linkService usecase.LinkShorter) *LinkController {
	return &LinkController{
		linkService: linkService,
	}
}

func (c *LinkController) CreateShortLink(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateShortLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	link, err := c.linkService.CreateShortLink(r.Context(), req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var resp dto.CreateShortLinkResponse
	resp.ShortURL = link.Shortlink

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(resp)
}

func (c *LinkController) Redirect(w http.ResponseWriter, r *http.Request) {
	hash := chi.URLParam(r, "hash")

	originalURL, err := c.linkService.GetLinkForRedir(r.Context(), hash)
	if err != nil {
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}
