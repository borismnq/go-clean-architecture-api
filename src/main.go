package main

import (
	"github.com/example/clean-architecture-demo/src/endpoints"
	"log"
)

func main() {
	app := endpoints.App{}
	err := app.Run()
	if err != nil {
		log.Fatal("Application failed:", err)
	}
}
