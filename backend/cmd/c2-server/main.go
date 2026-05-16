package main

import (
	"log"

	"github.com/antondeulia/c2-platform/backend/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
