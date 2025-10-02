package models

import "time"

type Link struct {
	ID          string    `json:"id" db:"id"`
	Slug        string    `json:"slug" db:"slug"`
	OriginalURL string    `json:"original_url" db:"original_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Click struct {
	ID             int       `json:"id" db:"id"`
	LinkID         string    `json:"link_id" db:"link_id"`
	ClickedAt      time.Time `json:"clicked_at" db:"clicked_at"`
	ReferrerDomain string    `json:"referrer_domain" db:"referrer_domain"`
	DeviceType     string    `json:"device_type" db:"device_type"`
	CountryCode    string    `json:"country_code" db:"country_code"`
}

type ShortenRequest struct {
	URL         string `json:"url"`
	Slug        string `json:"slug,omitempty"`
	UTMSource   string `json:"utm_source,omitempty"`
	UTMMedium   string `json:"utm_medium,omitempty"`
	UTMCampaign string `json:"utm_campaign,omitempty"`
	UTMTerm     string `json:"utm_term,omitempty"`
	UTMContent  string `json:"utm_content,omitempty"`
}

type ShortenResponse struct {
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}