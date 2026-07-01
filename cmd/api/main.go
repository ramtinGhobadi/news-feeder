package main

import (
	"log"

	"feedex/internal/config"
	"feedex/internal/database"
	"feedex/internal/model"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.New(cfg.DB.DSN())
	if err != nil {
		log.Fatal(err)
	}

	_ = db

	if err := db.AutoMigrate(
		&model.Role{},
		&model.Permission{},
		&model.User{},

		&model.Category{},
		&model.Tag{},

		&model.Media{},

		&model.News{},
		&model.Ad{},

		&model.Setting{},
		&model.SiteSetting{},
	); err != nil {
		log.Fatal(err)
	}

	log.Println("Application started successfully.")
}
