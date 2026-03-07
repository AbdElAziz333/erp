package main

import (
	"inventory-service/internal/bootstrap"
	"log"
)

func main() {
	app, err := bootstrap.New()
	if err != nil {
		log.Fatal(err)
	}

	app.Run()
}
