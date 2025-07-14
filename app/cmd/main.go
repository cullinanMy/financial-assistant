package main

import (
	"log"

	application "gitlab.yurtal.tech/company/hisobai/internal/app"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
)

func main() {
	log.Print("config initializing")
	cfg := config.GetConfig()

	app := application.NewApp(cfg)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
