package service

import (
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)
type AI interface {
      SaveTemporary(file string, comment string,info *model.GeminiResponse)string
	  CreateBase(id string,userId string)error
	  DeleteRecord(id string)error
}
type AuthI interface {
	OtpRequest(e *core.RecordCreateOTPRequestEvent) error
	AuthWithOTP(e *core.RecordAuthWithOTPRequestEvent) error
	UserExist(chatID string) (bool, bool, bool, bool)
	UserUpdate(chatID string, field string, value interface{}) error
	CreateUser(chatID string) error
	UserLanguage(chatID string) (string, error)
	UserName(chatID string) string
	UserId(chatID string) (string, error)
}
type ButtonI interface {
	Get(string, string) (string, error)
	GetText(string, string) (string, error)
}
type I interface {
	Authorization() AuthI
	Button() ButtonI
	AI() AI
}

type service struct {
	auth AuthI
	button ButtonI
	ai AI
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
func NewService(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) I {
	return &service{
		auth: NewAuthS(cfg, repo, bot, app),
		button: NewButtonS(repo, bot),
		ai: NewAIS(cfg, repo, bot, app),
	}
}
