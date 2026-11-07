package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"reservation/internal/config"
	"reservation/internal/database"
	"reservation/internal/logger"
	"reservation/internal/route"
	"reservation/internal/validation"
)

func main() {
	validation.RegisterFieldNames()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	slog.SetDefault(logger.New())

	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	databaseURL := os.Getenv("DATABASE_URL")

	db, err := database.NewPostgres(databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	r := route.SetupRouter(db, cfg)

	for _, route := range r.Routes() {
		fmt.Println(route.Method, route.Path)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
