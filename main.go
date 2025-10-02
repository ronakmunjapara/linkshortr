package main

import (
	
	"fmt"
	"log"
	"net/http"
	
	"time"

	"linkshortr/internal/api"
	"linkshortr/internal/config"
	"linkshortr/internal/database"
)

func main() {
	cfg := config.Load()
	
	db, err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	handler := api.NewHandler(db, cfg)
	
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("LinkShortr starting on port %d", cfg.Port)
	log.Fatal(server.ListenAndServe())
}