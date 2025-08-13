package cron

import (
	"log"

	"github.com/go-telegram/bot"
	"github.com/pocketbase/pocketbase"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
)

func MessageCount(app *pocketbase.PocketBase, bot *bot.Bot, cfg *config.Config) func() {
	return func() {
		users, err := app.FindRecordsByFilter("users", "", "", 0, 0, nil)
		if err != nil {
			log.Printf("Error fetching users: %v", err)
			return
		}

		for _, user := range users {
			user.Set("messages", 0)

			if err := app.Save(user); err != nil {
				log.Printf("Error updating user %s: %v", user.Id, err)
				continue
			}
		}

		log.Printf("Successfully reset messageCount for all users at midnight")
	}
}
 