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
}

type I interface {
	Authorization() AuthI
}

type service struct {
	auth AuthI
}

func (s *service) Authorization() AuthI {
	return s.auth
}

func NewService(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) I {
	return &service{
		auth: NewAuthS(cfg, repo, bot),
	}
}
