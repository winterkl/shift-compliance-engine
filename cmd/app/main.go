package main

import (
	"log"

	"github.com/winterkl/shift-compliance-engine/config"
	"github.com/winterkl/shift-compliance-engine/internal/app"
)

func main() {

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("config.NewConfig: %v", err)
	}

	app.NewApp(cfg).Run()
}
