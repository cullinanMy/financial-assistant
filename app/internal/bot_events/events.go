package bot_events

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/service"
)

type BotEvent struct {
	logger     *slog.Logger
	service    service.I
	bot        *bot.Bot
	cfg        *config.Config
	httpClient *http.Client
}

func New(logger *slog.Logger, bot *bot.Bot, service service.I, cfg *config.Config) *BotEvent {
	return &BotEvent{
		logger:     logger,
		service:    service,
		bot:        bot,
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func matchVoiceOnly(update *models.Update) bool {
	return update.Message != nil && update.Message.Voice != nil
}

func (h *BotEvent) Register(ctx context.Context) {
	h.bot.RegisterHandlerMatchFunc(matchVoiceOnly, h.handleVoice)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.handleStart)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, UzbLanguage, bot.MatchTypeExact, h.handleLanguageSelection)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, RusLanguage, bot.MatchTypeExact, h.handleLanguageSelection)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "/help", bot.MatchTypeExact, h.handleHelp)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, h.handleDefault)

}
