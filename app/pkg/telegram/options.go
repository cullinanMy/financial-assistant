package telegram

type Option func(search *TgBot)

func Token(token string) Option {
	return func(c *TgBot) {
		c.token = token
	}
}
