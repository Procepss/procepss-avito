package main

import (
	"log"

	"github.com/aeprotsenko/procepss-avito/internal/config"
	"github.com/aeprotsenko/procepss-avito/internal/database"
)

func main() {

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal("Failed to load config: %v", err)
	}

	db, err := database.NewPostgresDB(cfg.GetDatabaseURL())

	if err != nil {
		log.Fatal("Failed to connect db: %v", err)
	}

	defer db.Close()

	log.Println("Successfully connected to PostgreSQL!")
	log.Println("Server will run on port:", cfg.ServerPort)
}
