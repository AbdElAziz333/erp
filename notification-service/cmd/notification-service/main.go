package main

import (
	"log"
	"notification-service/internal/bootstrap"
)

func main() {
	app, err := bootstrap.New()
	if err != nil {
		log.Fatal(err)
	}

	app.Run()
}
