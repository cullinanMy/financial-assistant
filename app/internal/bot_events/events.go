package bot_events

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/service"
	ai "gitlab.yurtal.tech/company/hisobai/pkg/ai"
	"gitlab.yurtal.tech/company/hisobai/pkg/voice2text"
)

type BotEvent struct {
	logger            *slog.Logger
	service           service.I
	bot               *bot.Bot
	cfg               *config.Config
	httpClient        *http.Client
	voicetotextClient *voice2text.Client
	geminiClient      *ai.Client
}

func New(logger *slog.Logger, bot *bot.Bot, service service.I, cfg *config.Config, geminiClient *ai.Client) *BotEvent {
	return &BotEvent{
		logger:            logger,
		service:           service,
		bot:               bot,
		cfg:               cfg,
		httpClient:        &http.Client{Timeout: 60 * time.Second},
		voicetotextClient: voice2text.NewClient(cfg.Aisha.ApiKey, logger, cfg),
		geminiClient:      geminiClient,
	}
}

func matchVoiceOnly(update *models.Update) bool {
	return update.Message != nil && update.Message.Voice != nil
}
func matchContactOnly(update *models.Update) bool {
	return update.Message != nil && update.Message.Contact != nil
}

func matchPhoneNumberText(update *models.Update) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}

	re := regexp.MustCompile(`\D`)
	normalized := re.ReplaceAllString(update.Message.Text, "")

	switch {
	case len(normalized) == 9 && strings.HasPrefix(normalized, "9"):
		return true
	case strings.HasPrefix(normalized, "998") && len(normalized) == 12:
		return true
	case (strings.HasPrefix(normalized, "00") || strings.HasPrefix(normalized, "+")) && len(normalized) >= 10:
		return true
	default:
		return false
	}
}

func (h *BotEvent) Register(ctx context.Context) {
	h.bot.RegisterHandlerMatchFunc(matchVoiceOnly, h.handleVoice)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.handleStart)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, UzbLanguage, bot.MatchTypeExact, h.handleLanguageSelection)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, RusLanguage, bot.MatchTypeExact, h.handleLanguageSelection)
	h.bot.RegisterHandlerMatchFunc(matchContactOnly, h.handlePhoneNumber)
	h.bot.RegisterHandlerMatchFunc(matchPhoneNumberText, h.handlePhoneNumber)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "Связь", bot.MatchTypeExact, h.handleHelp)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "Bog'lanish", bot.MatchTypeExact, h.handleHelp)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "Biz haqimizda", bot.MatchTypeExact, h.handleAbout)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "О нас", bot.MatchTypeExact, h.handleAbout)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, h.handleName)
	h.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "", bot.MatchTypePrefix, h.handleCallbackQuery)
	h.bot.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, h.handleDefault)
}
