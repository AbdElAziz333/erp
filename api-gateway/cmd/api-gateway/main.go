package main

import (
	"api-gateway/internal/bootstrap"
	"log"
)

func main() {
	app, err := bootstrap.New()
	if err != nil {
		log.Fatal(err)
	}

	app.Run()
}
