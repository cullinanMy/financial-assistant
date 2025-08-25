package service

import (
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type AI interface {
	SaveTemporary(file string, comment string, info *model.GeminiResponse) string
	CreateBase(id string, userId string) error
	DeleteRecord(id string) error
}
type FinancialI interface {
	GetFinancialSummary(userID string, fromDate, toDate time.Time) (*model.FinancialSummary, error)
}
type AuthI interface {
	OtpRequest(e *core.RecordCreateOTPRequestEvent) error
	AuthWithOTP(e *core.RecordAuthWithOTPRequestEvent) error
	UserExist(chatID string) (bool, bool, bool, bool)
	GetUserByChatId(chatID string) (*core.Record, error)
	UserUpdate(chatID string, field string, value interface{}) error
	CreateUser(chatID string) error
	UserLanguage(chatID string) (string, error)
	UserName(chatID string) string
	UserId(chatID string) (string, error)
	UserUpdateMessageCount(chatID string) error
	UserMessageCount(chatID string) (int, error)
	UpdateUserTour(user *core.Record) error
}
type ButtonI interface {
	Get(string, string) (string, error)
	GetText(string, string) (string, error)
}
type I interface {
	Authorization() AuthI
	Button() ButtonI
	AI() AI
	Financial() FinancialI
}

type service struct {
	auth      AuthI
	button    ButtonI
	ai        AI
	financial FinancialI
}

func (s *service) Button() ButtonI {
	return s.button
}

func (s *service) Authorization() AuthI {
	return s.auth
}

func (s *service) AI() AI {
	return s.ai
}

func (s *service) Financial() FinancialI {
	return s.financial
}
func NewService(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) I {
	return &service{
		auth:      NewAuthS(cfg, repo, bot, app),
		button:    NewButtonS(repo, bot),
		ai:        NewAIS(cfg, repo, bot, app),
		financial: NewFinancialS(app, repo),
	}
}
