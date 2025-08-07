package bot_events

import "fmt"

const (
	MaxVoiceDuration = 25
	WebAppUrl        = "https://hisoblaai.yurtal.tech"
	CommandReport    = "report"
)

func GetWebAppUrl(chatId string) string {
	return fmt.Sprintf("%s/?chat_id=%s", WebAppUrl, chatId)
}
