package main

import (
	"log"

	"auth-service/internal/app"
	"auth-service/internal/config"
)

func main() {
	cfg := config.LoadConfig()

	app, err := app.New(cfg)

	if err != nil {
		log.Fatal(err)
	}

	app.Run()
}