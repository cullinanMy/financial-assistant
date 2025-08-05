package bot_events

import "fmt"

const (
	MaxVoiceDuration = 25
	WebAppUrl        = "https://hisoblaai.yurtal.tech"
)

func GetWebAppUrl(chatId string) string {
	return fmt.Sprintf("%s/?chat_id=%s", WebAppUrl, chatId)
}
