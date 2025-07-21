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
	ai "gitlab.yurtal.tech/company/hisobai/pkg/ai"
	voicetotext "gitlab.yurtal.tech/company/hisobai/pkg/voiceTOtext"
)

type BotEvent struct {
	logger            *slog.Logger
	service           service.I
	bot               *bot.Bot
	cfg               *config.Config
	httpClient        *http.Client
	voicetotextClient *voicetotext.Client
	geminiClient      *ai.Client
}

func New(logger *slog.Logger, bot *bot.Bot, service service.I, cfg *config.Config) *BotEvent {
	geminiClient, err := ai.NewClient(cfg.Gemini.ApiKey)
	if err != nil {
		logger.Error("failed to initialize Gemini client", "error", err)
		return nil
	}
	return &BotEvent{
		logger:            logger,
		service:           service,
		bot:               bot,
		cfg:               cfg,
		httpClient:        &http.Client{Timeout: 60 * time.Second},
		voicetotextClient: voicetotext.NewClient(cfg.Aisha.ApiKey, logger, cfg),
		geminiClient:      geminiClient,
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
