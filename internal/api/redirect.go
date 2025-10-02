package api

import (
	"database/sql"
	"net/http"
	"net/url"
	"strings"
)

func (h *Handler) handleRedirect(w http.ResponseWriter, r *http.Request) {
	slug := extractPath(r)
	if slug == "" {
		h.writeError(w, http.StatusNotFound, "Not found")
		return
	}

	// Get link from database
	link, err := h.db.GetLinkBySlug(slug)
	if err != nil {
		if err == sql.ErrNoRows {
			h.writeError(w, http.StatusNotFound, "Link not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// Record click analytics asynchronously
	go h.recordClick(r, link.ID)

	// Redirect to original URL
	http.Redirect(w, r, link.OriginalURL, http.StatusMovedPermanently)
}

func (h *Handler) recordClick(r *http.Request, linkID string) {
	referrerDomain := extractReferrerDomain(r.Header.Get("Referer"))
	deviceType := detectDeviceType(r.Header.Get("User-Agent"))
	countryCode := h.getCountryFromIP(r.RemoteAddr)

	h.db.RecordClick(linkID, referrerDomain, deviceType, countryCode)
}

func extractReferrerDomain(referer string) string {
	if referer == "" {
		return "direct"
	}

	parsedURL, err := url.Parse(referer)
	if err != nil {
		return "unknown"
	}

	domain := parsedURL.Hostname()
	if domain == "" {
		return "unknown"
	}

	// Remove www prefix
	if strings.HasPrefix(domain, "www.") {
		domain = domain[4:]
	}

	return domain
}

func detectDeviceType(userAgent string) string {
	ua := strings.ToLower(userAgent)
	
	if strings.Contains(ua, "mobile") || strings.Contains(ua, "android") || strings.Contains(ua, "iphone") {
		return "mobile"
	}
	if strings.Contains(ua, "tablet") || strings.Contains(ua, "ipad") {
		return "tablet"
	}
	
	return "desktop"
}

func (h *Handler) getCountryFromIP(remoteAddr string) string {
	// Extract IP from remoteAddr (format: "ip:port")
	ip := strings.Split(remoteAddr, ":")[0]
	
	// For now, return unknown - GeoIP integration will be added later
	_ = ip
	return "unknown"
}