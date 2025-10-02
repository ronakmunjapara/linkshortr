package database

import (
	"crypto/rand"
	"encoding/base64"
	"linkshortr/internal/models"
	"strings"
	"time"
)

func (db *DB) CreateLink(originalURL, slug string) (*models.Link, error) {
	id := generateID()
	
	if slug == "" {
		slug = generateSlug()
	}

	link := &models.Link{
		ID:          id,
		Slug:        slug,
		OriginalURL: originalURL,
		CreatedAt:   time.Now().UTC(),
	}

	query := `INSERT INTO links (id, slug, original_url, created_at) VALUES (?, ?, ?, ?)`
	_, err := db.Exec(query, link.ID, link.Slug, link.OriginalURL, link.CreatedAt)
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (db *DB) GetLinkBySlug(slug string) (*models.Link, error) {
	link := &models.Link{}
	query := `SELECT id, slug, original_url, created_at FROM links WHERE slug = ?`
	
	err := db.QueryRow(query, slug).Scan(
		&link.ID, &link.Slug, &link.OriginalURL, &link.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (db *DB) SlugExists(slug string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM links WHERE slug = ?`
	err := db.QueryRow(query, slug).Scan(&count)
	return count > 0, err
}

func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:22]
}

func generateSlug() string {
	bytes := make([]byte, 6)
	rand.Read(bytes)
	return strings.ToLower(base64.URLEncoding.EncodeToString(bytes)[:8])
}