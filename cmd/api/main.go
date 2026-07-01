package main

import (
	"log"

	"feedex/internal/config"
	"feedex/internal/database"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.New(cfg.DatabaseDSN)
	if err != nil {
		log.Fatal(err)
	}

	_ = db

	log.Println("Application started successfully.")
}