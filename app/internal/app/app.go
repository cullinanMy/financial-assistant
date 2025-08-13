package app

import (
	"context"
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
	_ "gitlab.yurtal.tech/company/hisobai/artifacts/migrations"
	"gitlab.yurtal.tech/company/hisobai/internal/bot_events"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/handler"
	"gitlab.yurtal.tech/company/hisobai/internal/hook"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/internal/service"
	"gitlab.yurtal.tech/company/hisobai/pkg/ai"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
	"gitlab.yurtal.tech/company/hisobai/internal/cron"
)

func NewApp(cfg *config.Config) *pocketbase.PocketBase {
	app := pocketbase.New()
	ctx := context.Background()

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		db := app.DB()

		tgBot, err := telegram.New(telegram.Token(cfg.Bot.Token))
		if err != nil {
			log.Fatal(err)
		}

		geminiClient, err := ai.NewClient(cfg.Gemini.ApiKey)
		if err != nil {
			log.Fatal("failed to initialize Gemini client, error: ", err)
			return nil
		}

		logger := app.Logger()
		repos := repository.NewRepository(db)
		services := service.NewService(cfg, repos, tgBot, app)

		handlers := handler.NewHandler(logger, services, cfg)
		hooks := hook.New(logger, services)
		botEvents := bot_events.New(logger, tgBot.Bot, services, cfg, geminiClient)

		handlers.Register(e.Router)
		hooks.Register(app)
		botEvents.Register(ctx)

		// app.Cron().MustAdd("hisobai_daily", "0 13 * * *", cron.Daily(app, tgBot.Bot,cfg))
		 app.Cron().MustAdd("messagecount", "0 0 * * *", cron.MessageCount(app, tgBot.Bot,cfg))

		return e.Next()
	})

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: true,
	})

	return app
}
