package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/TobiasMolinero/personal_finances/internal/config"
	"github.com/TobiasMolinero/personal_finances/internal/database"
	"github.com/TobiasMolinero/personal_finances/internal/handlers"
	"github.com/TobiasMolinero/personal_finances/internal/repositories"
	"github.com/TobiasMolinero/personal_finances/internal/routers"
	"github.com/TobiasMolinero/personal_finances/internal/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env")
	}

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Database connected succesfully")

	accountRepository := repositories.NewAccountRepository(db)
	accountService := services.NewAccountService(accountRepository)
	accountHandler := handlers.NewAccountHandler(accountService)

	router := routers.New(accountHandler)

	log.Println("Server running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}