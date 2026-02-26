package main

import (
	"log"
	"net/http"

	"github.com/aeprotsenko/procepss-avito/internal/config"
	"github.com/aeprotsenko/procepss-avito/internal/database"
	"github.com/aeprotsenko/procepss-avito/internal/handler"
	"github.com/aeprotsenko/procepss-avito/internal/repository"
	"github.com/aeprotsenko/procepss-avito/internal/service"
)

func main() {

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewPostgresDB(cfg.GetDatabaseURL())

	if err != nil {
		log.Fatalf("Failed to connect db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	h := handler.New(userService)

	defer db.Close()

	log.Println("Successfully connected to PostgreSQL!")
	log.Println("Server will run on port:", cfg.ServerPort)

	serverErr := http.ListenAndServe(":3000", h.Router())

	if serverErr != nil {
		log.Fatal("Сервер упал")
	}
}
