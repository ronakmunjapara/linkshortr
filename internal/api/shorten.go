package api

import (
	
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"linkshortr/internal/models"
)

func (h *Handler) handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate URL
	if req.URL == "" {
		h.writeError(w, http.StatusBadRequest, "URL is required")
		return
	}

	parsedURL, err := url.Parse(req.URL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		h.writeError(w, http.StatusBadRequest, "Invalid URL")
		return
	}

	// Add UTM parameters
	finalURL := h.addUTMParameters(req.URL, req)

	// Validate custom slug
	if req.Slug != "" {
		if err := h.validateSlug(req.Slug); err != nil {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		exists, err := h.db.SlugExists(req.Slug)
		if err != nil {
			h.writeError(w, http.StatusInternalServerError, "Database error")
			return
		}
		if exists {
			h.writeError(w, http.StatusConflict, "Slug already exists")
			return
		}
	}

	// Create link
	link, err := h.db.CreateLink(finalURL, req.Slug)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "Failed to create link")
		return
	}

	response := models.ShortenResponse{
		ShortURL:    h.cfg.BaseURL + "/" + link.Slug,
		OriginalURL: link.OriginalURL,
		CreatedAt:   link.CreatedAt,
	}

	h.writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) addUTMParameters(originalURL string, req models.ShortenRequest) string {
	parsedURL, _ := url.Parse(originalURL)
	query := parsedURL.Query()

	if req.UTMSource != "" {
		query.Set("utm_source", req.UTMSource)
	}
	if req.UTMMedium != "" {
		query.Set("utm_medium", req.UTMMedium)
	}
	if req.UTMCampaign != "" {
		query.Set("utm_campaign", req.UTMCampaign)
	}
	if req.UTMTerm != "" {
		query.Set("utm_term", req.UTMTerm)
	}
	if req.UTMContent != "" {
		query.Set("utm_content", req.UTMContent)
	}

	parsedURL.RawQuery = query.Encode()
	return parsedURL.String()
}

func (h *Handler) validateSlug(slug string) error {
	if len(slug) < 3 || len(slug) > 50 {
		return &ValidationError{"Slug must be between 3 and 50 characters"}
	}

	// Check for reserved keywords
	reserved := []string{"api", "admin", "www", "app", "dashboard"}
	for _, word := range reserved {
		if strings.EqualFold(slug, word) {
			return &ValidationError{"Slug is reserved"}
		}
	}

	return nil
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}