package service

import (
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type AuthI interface {
	OtpRequest(e *core.RecordCreateOTPRequestEvent) error
	AuthWithOTP(e *core.RecordAuthWithOTPRequestEvent) error
	UserExist(chatID string) (bool, bool)
	UserUpdate(chatID string, field string, value interface{}) error
	CreateUser(chatID string) error
	UserLanguage(chatID string) (string, error)
}
type ButtonI interface {
	Get(string, string) (string, error)
	GetText(string, string) (string, error)
}
type I interface {
	Authorization() AuthI
	Button() ButtonI
}

type service struct {
	auth AuthI
	button ButtonI
}

func (s *service) Button() ButtonI {
	return s.button
}

func (s *service) Authorization() AuthI {
	return s.auth
}

func NewService(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) I {
	return &service{
		auth: NewAuthS(cfg, repo, bot),
		button: NewButtonS(repo, bot),
	}
}
