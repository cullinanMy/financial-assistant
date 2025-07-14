package telegram

import (
	"context"
	"fmt"
	"github.com/go-telegram/bot"
)

type TgBot struct {
	token string

	Bot *bot.Bot
}

func New(opts ...Option) (tgBot *TgBot, err error) {
	tgBot = &TgBot{}

	for _, opt := range opts {
		opt(tgBot)
	}

	tgBot.Bot, err = bot.New(tgBot.token)
	if err != nil {
		return nil, fmt.Errorf("telegram_bot - New %w", err)
	}

	go tgBot.Bot.Start(context.Background())

	return tgBot, nil
}

func (p *TgBot) Close() error {
	if p.Bot != nil {
		err, _ := p.Bot.Close(context.Background())
		if err {
			return fmt.Errorf("failed to close bot")
		}
	}
	return nil
}
