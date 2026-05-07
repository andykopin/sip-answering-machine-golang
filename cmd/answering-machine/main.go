package main

import (
	"context"
	"log"

	app "github.com/andykopin/sip-answering-machine-golang/internal/answering-machine-app"
	"github.com/andykopin/sip-answering-machine-golang/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	application := app.New(cfg)

	if err := application.Run(context.Background()); err != nil {
		log.Fatalf("app: %v", err)
	}
}
