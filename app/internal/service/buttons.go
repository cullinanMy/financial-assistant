package service

import (
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type ButtonS struct {
	repo repository.I
	bot  *telegram.TgBot
}

func (b *ButtonS) Get(name string, chatid string) (string, error) {
	return b.repo.Button().Get(name, chatid)
}

func (b *ButtonS) GetText(name string, chatid string) (string, error) {
	return b.repo.Button().GetText(name, chatid)
}

func NewButtonS(repo repository.I, bot *telegram.TgBot) *ButtonS {
	return &ButtonS{
		repo: repo,
		bot:  bot,
	}
}
