package main

import (
	"log"

	"finance-tracker/internal/config"
	"finance-tracker/internal/database"
	"finance-tracker/internal/server"
)

func main() {
	cfg := config.MustLoad()
	db, err := database.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	router := server.NewRouter(db, cfg)
	log.Printf("finance tracker listening on %s", cfg.ServerAddress())
	if err := router.Run(cfg.ServerAddress()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
