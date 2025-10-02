package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        int
	DatabaseURL string
	BaseURL     string
	GeoDBPath   string
}

func Load() *Config {
	cfg := &Config{
		Port:        8080,
		DatabaseURL: "linkshortr.db",
		BaseURL:     "http://localhost:8080",
		GeoDBPath:   "GeoLite2-Country.mmdb",
	}

	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		cfg.DatabaseURL = dbURL
	}

	if baseURL := os.Getenv("BASE_URL"); baseURL != "" {
		cfg.BaseURL = baseURL
	}

	if geoPath := os.Getenv("GEO_DB_PATH"); geoPath != "" {
		cfg.GeoDBPath = geoPath
	}

	return cfg
}