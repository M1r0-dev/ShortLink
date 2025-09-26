package dto

type CreateShortLinkRequest struct {
	URL string `json:"url" validate:"required,url"`
}

type CreateShortLinkResponse struct {
	ShortURL    string `json:"short_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
