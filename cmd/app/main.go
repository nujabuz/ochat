package main

import (
	"log"

	"github.com/nujabuz/ochat/config"
	"github.com/nujabuz/ochat/internal/app"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("cmd/app - main - config.Load: %v", err)
	}

	app.Run(cfg)
}
