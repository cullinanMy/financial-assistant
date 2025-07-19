package bot_events

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	_ "time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)

func (h *BotEvent) getBtn(s string, chatid string) string {
	btn, err := h.service.Button().Get(s, chatid)
	if err != nil {
		btn = s
	}
	return btn
}
func (h *BotEvent) getText(s string, chatid string) string {
	btn, err := h.service.Button().GetText(s, chatid)
	if err != nil {
		btn = s
	}
	return btn
}
func stripHTMLTags(htmlText string) string {
	re := regexp.MustCompile("<[^>]*>")
	return re.ReplaceAllString(htmlText, "")
}
func (h *BotEvent) handleDefault(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	text := update.Message.Text

	fmt.Printf("Noma'lum xabar qabul qilindi: %s (chatID: %d)\n", text, chatID)

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   "Kechirasiz, bu buyruqni tushunmadim. Iltimos, menyudan foydalaning.",
	})
	if err != nil {
		fmt.Printf("Default handler: xabar yuborishda xato: %v\n", err)
	}
}

func (h *BotEvent) handleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := fmt.Sprintf("https://buyur.yurtal.tech/register/?chat_id=%s", strchatId)

	isUser, lang := h.service.Authorization().UserExist(strchatId)

	if !isUser {
		err := h.service.Authorization().CreateUser(strchatId)
		if err != nil {
			fmt.Printf("handleStart: failed to create user: %v\n", err)
			return
		}
		buttons := [][]models.KeyboardButton{
			{
				{Text: UzbLanguage},
				{Text: RusLanguage},
			},
		}

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard:       buttons,
			ResizeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        ChooseLanguages,
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})

	} else if !lang {
		buttons := [][]models.KeyboardButton{
			{
				{Text: UzbLanguage},
				{Text: RusLanguage},
			},
		}

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard:       buttons,
			ResizeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        ChooseLanguages,
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})

	} else {

		text := stripHTMLTags(h.getText(MenuStart, strchatId))
		buttons := [][]models.KeyboardButton{
			{
				{Text: h.getBtn(model.MenuWebUp, strchatId), WebApp: &models.WebAppInfo{URL: webAppURL}},
				{Text: h.getBtn(model.MenuCommunicate, strchatId)},
				{Text: h.getBtn(model.MenuAboutUs, strchatId)},
			},
		}

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard:       buttons,
			ResizeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        text,
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})
	}
}

func (h *BotEvent) handleLanguageSelection(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	messageText := update.Message.Text
	strchatId := strconv.FormatInt(chatID, 10)

	var selectedLang string
	switch messageText {
	case UzbLanguage:
		selectedLang = "uz"
	case RusLanguage:
		selectedLang = "ru"
	default:
		fmt.Printf("handleLanguageSelection: Unexpected message text: %s from chat ID: %d\n", messageText, chatID)
		return
	}

	err := h.service.Authorization().UserUpdate(strchatId, "language", selectedLang)
	if err != nil {
		fmt.Printf("handleLanguageSelection: failed to update user language: %v\n", err)
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "An error occurred while setting your language. Please try again.",
		})
		return
	}

	fmt.Printf("User %s selected language: %s\n", strchatId, selectedLang)

	webAppURL := fmt.Sprintf("https://buyur.yurtal.tech/register/?chat_id=%s", strchatId)
	text := stripHTMLTags(h.getText(MenuStart, strchatId))

	buttons := [][]models.KeyboardButton{
		{
			{Text: h.getBtn(model.MenuWebUp, strchatId), WebApp: &models.WebAppInfo{URL: webAppURL}},
			{Text: h.getBtn(model.MenuCommunicate, strchatId)},
			{Text: h.getBtn(model.MenuAboutUs, strchatId)},
		},
	}

	keyboard := models.ReplyKeyboardMarkup{
		Keyboard:       buttons,
		ResizeKeyboard: true,
	}

	var confirmationText string
	if selectedLang == "uz" {
		confirmationText = "Til muvaffaqiyatli tanlandi: O'zbekcha."
	} else {
		confirmationText = "Язык успешно выбран: Русский."
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   confirmationText,
	})

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatID,
		Text:        text,
		ParseMode:   "Markdown",
		ReplyMarkup: keyboard,
	})
}

func (h *BotEvent) handleHelp(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.Message.Chat.ID
	strChatId := strconv.FormatInt(chatId, 10)

	helpText, err := h.service.Button().Get(CompanyInfo, strChatId)
	if err != nil {
		helpText = HelpTextInfo
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatId,
		Text:      helpText,
		ParseMode: "Markdown",
	})
}

func (h *BotEvent) handleVoice(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.Message.Chat.ID
	voice := update.Message.Voice.FileID

	_, _ = b.SendChatAction(ctx, &bot.SendChatActionParams{
		ChatID: chatId,
		Action: "typing",
	})

	file, err := b.GetFile(ctx, &bot.GetFileParams{
		FileID: voice,
	})
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Error downloading voice message",
		})
		return
	}

	fileURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", b.Token(), file.FilePath)
	resp, err := http.Get(fileURL)
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Error downloading voice file",
		})
		return
	}
	defer resp.Body.Close()

	fileContent, err := io.ReadAll(resp.Body)
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Error reading voice file",
		})
		return
	}

	tempFile, err := os.CreateTemp("", "voice-*.ogg")
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Error creating temporary file",
		})
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := tempFile.Write(fileContent); err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Error writing audio to file",
		})
		return
	}
	language, _ := h.service.Authorization().UserLanguage(strconv.FormatInt(chatId, 10))
	if language == "" {
		language = "uz"
	}
	textForErr := stripHTMLTags(h.getText(VoiceText, strconv.FormatInt(chatId, 10)))
	text, err := h.TranscribeAudio(tempFile.Name(), language, false)
	if err != nil {
		h.logger.Error("Error transcribing voice", "error", err)
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   textForErr,
		})
		return
	}

	h.logger.Info("Successfully transcribed voice", "text", text)
	if text == "" {
		h.logger.Warn("Transcribed text is empty")
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   textForErr,
		})
		return
	}
	if language == "uz" {
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   fmt.Sprintf("Izoh:\n\n%s", text),
		})
		if err != nil {
			h.logger.Error("Error sending transcribed text", "error", err)
		}
	} else {
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   fmt.Sprintf("Комментарий:\n\n%s", text),
		})
		if err != nil {
			h.logger.Error("Error sending transcribed text", "error", err)
		}
	}

}
