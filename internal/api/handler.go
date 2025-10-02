package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"linkshortr/internal/config"
	"linkshortr/internal/database"
)

type Handler struct {
	db  *database.DB
	cfg *config.Config
}

func NewHandler(db *database.DB, cfg *config.Config) http.Handler {
	h := &Handler{db: db, cfg: cfg}
	
	mux := http.NewServeMux()
	mux.HandleFunc("/api/shorten", h.handleShorten)
	mux.HandleFunc("/", h.handleRedirect)
	
	return mux
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}

func extractPath(r *http.Request) string {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		return ""
	}
	return strings.Split(path, "/")[0]
}