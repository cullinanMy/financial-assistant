package bot_events

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
	"golang.org/x/net/html"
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
	textWithoutTags := re.ReplaceAllString(htmlText, "")

	cleanText := html.UnescapeString(textWithoutTags)

	return cleanText
}

func (h *BotEvent) handleDefault(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.Message.Chat.ID
	text := update.Message.Text
	strChatId := fmt.Sprintf("%d", chatId)
	webAppURL := GetWebAppUrl(strChatId)
	count, _ := h.service.Authorization().UserMessageCount(strChatId)
	if count > 50 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   stripHTMLTags(h.getText(LimitText, strChatId)),
		})
		return
	}
	h.service.Authorization().UserUpdateMessageCount(strChatId)	

	h.checkForUserLangPhoneName(ctx, b, strChatId, webAppURL, true)

	language, _ := h.service.Authorization().UserLanguage(strChatId)
	if language == "" {
		language = "uz"
	}

	doingText := stripHTMLTags(h.getText(ExcutingText, strChatId))
	doingMessage, _ := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   doingText,
	})

	geminiPrompt := GetGeminiPromptForReport(text)
	geminiResponse, err := h.geminiClient.RespondGemini(geminiPrompt)
	financialText := stripHTMLTags(h.getText(FinancialText, strChatId))
	if err != nil {
		h.logger.Error("Error querying Gemini API", "error", err, "chatID", chatId)
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   financialText,
		})
		return
	}

	if len(geminiResponse.UserExpenses) > 0 || len(geminiResponse.UserDebts) > 0 {
		finalBotResponse := model.ReturnTextExpensesDebts(language, geminiResponse.UserExpenses, geminiResponse.UserDebts)

		id := h.service.AI().SaveTemporary("", text, geminiResponse)
		if id != "" {

			buttons := [][]models.InlineKeyboardButton{
				{
					{Text: h.getBtn(ApprovedText, strChatId), CallbackData: fmt.Sprintf("approve_%s", id)},
					{Text: h.getBtn(RejectedText, strChatId), CallbackData: fmt.Sprintf("reject_%s", id)},
				},
			}

			keyboard := models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			}
			b.DeleteMessage(ctx, &bot.DeleteMessageParams{
				ChatID:    chatId,
				MessageID: doingMessage.ID,
			})

			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:      chatId,
				Text:        finalBotResponse,
				ReplyMarkup: keyboard,
			})
			return
		}
	}
	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    chatId,
		MessageID: doingMessage.ID,
	})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   stripHTMLTags(h.getText(FinancialText, strChatId)),
	})
	if err != nil {
		h.logger.Error("Error sending default message", "error", err, "chatID", chatId)
	}
}

func (h *BotEvent) handleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := GetWebAppUrl(strchatId)
	count, _ := h.service.Authorization().UserMessageCount(strchatId)
	if count > 50 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   stripHTMLTags(h.getText(LimitText, strchatId)),
		})
		return
	}
	h.checkForUserLangPhoneName(ctx, b, strchatId, webAppURL, false)
}

func (h *BotEvent) checkForUserLangPhoneName(ctx context.Context, b *bot.Bot, chatId string, webAppURL string, isVoiceMsgOrDefault bool) {
	isUser, lang, phone, name := h.service.Authorization().UserExist(chatId)
	if !isUser {
		err := h.service.Authorization().CreateUser(chatId)
		if err != nil {
			fmt.Printf("handleStart: failed to create user: %v\n", err)
			return
		}
		h.languageSelectionKeyboard(ctx, b, chatId)
		return
	}
	if !lang {
		h.languageSelectionKeyboard(ctx, b, chatId)
		return
	}
	if !phone {
		h.phoneNumberKeyboard(ctx, chatId, b)
		return
	}
	if !name {
		h.nameKeyboard(ctx, b, chatId)
		return
	}

	if isVoiceMsgOrDefault {
		return
	}

	h.mainMenuKeyboard(ctx, b, chatId, webAppURL)
}

func (h *BotEvent) mainMenuKeyboard(ctx context.Context, b *bot.Bot, chatId string, webAppURL string) {
	text := stripHTMLTags(h.getText(MenuStart, chatId))
	buttons := [][]models.KeyboardButton{
		{
			{Text: h.getBtn(model.MenuWebUp, chatId), WebApp: &models.WebAppInfo{URL: webAppURL}},
			{Text: h.getBtn(model.MenuCommunicate, chatId)},
			{Text: h.getBtn(model.MenuAboutUs, chatId)},
		},
	}

	keyboard := models.ReplyKeyboardMarkup{
		Keyboard:       buttons,
		ResizeKeyboard: true,
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatId,
		Text:        text,
		ParseMode:   "Markdown",
		ReplyMarkup: keyboard,
	})
}

func (h *BotEvent) languageSelectionKeyboard(ctx context.Context, b *bot.Bot, chatId string) {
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
		ChatID:      chatId,
		Text:        stripHTMLTags(h.getText(ChooseLanguages, chatId)),
		ParseMode:   "Markdown",
		ReplyMarkup: keyboard,
	})
}

func (h *BotEvent) handleLanguageSelection(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	messageText := update.Message.Text
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := GetWebAppUrl(strchatId)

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
		return
	}

	h.checkForUserLangPhoneName(ctx, b, strchatId, webAppURL, false)
}

func (h *BotEvent) phoneNumberKeyboard(ctx context.Context, chatId string, b *bot.Bot) {
	phoneNumberRequestText := stripHTMLTags(h.getText(BeforeMenuPhone, chatId))

	keyboard := models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{
				{Text: h.getBtn(phoneNumber, chatId), RequestContact: true},
			},
		},
		ResizeKeyboard:  true,
		OneTimeKeyboard: true,
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatId,
		Text:        phoneNumberRequestText,
		ReplyMarkup: keyboard,
	})
}

func (h *BotEvent) handlePhoneNumber(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppUrl := GetWebAppUrl(strchatId)
	_, _, hasPhone, _ := h.service.Authorization().UserExist(strchatId)

	if hasPhone {
		h.checkForUserLangPhoneName(ctx, b, strchatId, webAppUrl, false)
		return
	}

	ErrorText := stripHTMLTags(h.getText(BeforeMenuPhone, strchatId))

	if update.Message.Contact == nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        ErrorText,
			ParseMode:   "Markdown",
			ReplyMarkup: &models.ReplyKeyboardRemove{},
		})
		return
	}

	phoneNumber := update.Message.Contact.PhoneNumber
	err := h.service.Authorization().UserUpdate(strchatId, "phone", phoneNumber)
	if err != nil {
		fmt.Printf("handlePhoneNumber: failed to update user phone number: %v\n", err)
		return
	}

	h.checkForUserLangPhoneName(ctx, b, strchatId, webAppUrl, false)
}

func (h *BotEvent) nameKeyboard(ctx context.Context, b *bot.Bot, chatId string) {
	nameRequest := stripHTMLTags(h.getText(BeforeMenuName, chatId))

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   nameRequest,
		ReplyMarkup: &models.ReplyKeyboardRemove{
			RemoveKeyboard: true,
		},
	})
}

func (h *BotEvent) handleName(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := GetWebAppUrl(strchatId)

	if h.service.Authorization().UserName(strchatId) != "" {
		h.handleDefault(ctx, b, update)
		return
	}
	name := strings.TrimSpace(update.Message.Text)

	if len(name) < 2 || len(name) > 50 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   h.getText("InvalidName", strchatId) + " " + h.getText("EnterValidName", strchatId),
		})
		return
	}

	err := h.service.Authorization().UserUpdate(strchatId, "name", name)
	if err != nil {
		h.logger.Error("Failed to update user name", "error", err, "chatID", chatID)
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      stripHTMLTags(h.getText(NameUpdated, strchatId)) + " " + name,
		ParseMode: "Markdown",
	})

	h.checkForUserLangPhoneName(ctx, b, strchatId, webAppURL, false)
}

func (h *BotEvent) handleHelp(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.Message.Chat.ID
	strChatId := strconv.FormatInt(chatId, 10)

	helpText := stripHTMLTags(h.getText(CompanyInfo, strChatId))
	if helpText == "" {
		helpText = HelpTextInfo
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatId,
		Text:      helpText,
		ParseMode: "Markdown",
	})
}

func (h *BotEvent) handleAbout(ctx context.Context, b *bot.Bot, update *models.Update) {

	chatId := update.Message.Chat.ID
	strChatId := strconv.FormatInt(chatId, 10)

	helpText := stripHTMLTags(h.getText(CompanyAbout, strChatId))
	if helpText == "" {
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
	voice := update.Message.Voice
	strChatId := strconv.FormatInt(chatId, 10)
	webAppUrl := GetWebAppUrl(strChatId)
	count, _ := h.service.Authorization().UserMessageCount(strChatId)
	if count > 50 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   stripHTMLTags(h.getText(LimitText, strChatId)),
		})
		return
	}
	h.service.Authorization().UserUpdateMessageCount(strChatId)

	h.checkForUserLangPhoneName(ctx, b, strChatId, webAppUrl, true)

	if voice.Duration > MaxVoiceDuration {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   stripHTMLTags(h.getText(VoiceLimit, strChatId)),
		})
		return
	}

	voiceFileID := voice.FileID
	language, _ := h.service.Authorization().UserLanguage(strChatId)
	if language == "" {
		language = "uz"
	}

	doingText := stripHTMLTags(h.getText(ExcutingText, strChatId))

	doingMessage, _ := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   doingText,
	})

	file, err := b.GetFile(ctx, &bot.GetFileParams{
		FileID: voiceFileID,
	})
	if err != nil {
		h.logger.Error("Error getting file info from Telegram", "error", err, "chatID", chatId)
		return
	}

	fileURL := b.FileDownloadLink(file)
	transcribedText, err := h.voicetotextClient.TranscribeAudio(fileURL, language, false)
	if err != nil {
		h.logger.Error("Error transcribing voice with Aisha", "error", err, "chatID", chatId)
		_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
			ChatID:    chatId,
			MessageID: doingMessage.ID,
		})
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   stripHTMLTags(h.getText(FinancialText, strChatId)),
		})
		return
	}

	if transcribedText == "" || strings.TrimSpace(transcribedText) == "" {
		h.logger.Warn("No speech detected in audio message", "chatID", chatId)
		_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
			ChatID:    chatId,
			MessageID: doingMessage.ID,
		})

		var noSpeechMessage string
		if language == "uz" {
			noSpeechMessage = "❌ Ovozli xabarda hech qanday nutq topilmadi. Iltimos, aniqroq gapiring yoki matn yuboring."
		} else {
			noSpeechMessage = "❌ В голосовом сообщении не обнаружено речи. Пожалуйста, говорите четче или отправьте текст."
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   noSpeechMessage,
		})
		return
	}

	extracText := stripHTMLTags(h.getText(ExtractedText, strChatId))
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   extracText + ":\n" + transcribedText,
	})

	if transcribedText == "" {
		h.logger.Warn("Aisha returned empty transcribed text", "chatID", chatId)
		_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
			ChatID:    chatId,
			MessageID: doingMessage.ID,
		})
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   stripHTMLTags(h.getText(FinancialText, strChatId)),
		})
		return
	}

	geminiPrompt := GetGeminiPromptForReport(transcribedText)

	geminiResponse, err := h.geminiClient.RespondGemini(geminiPrompt)
	if err != nil {
		h.logger.Error("Error querying Gemini API", "error", err, "chatID", chatId)
		return
	}

	if len(geminiResponse.UserExpenses) > 0 || len(geminiResponse.UserDebts) > 0 {
		finalBotResponse := model.ReturnTextExpensesDebts(language, geminiResponse.UserExpenses, geminiResponse.UserDebts)
		id := h.service.AI().SaveTemporary(fileURL, transcribedText, geminiResponse)
		if id != "" {
			buttons := [][]models.InlineKeyboardButton{
				{
					{Text: h.getBtn(ApprovedText, strChatId), CallbackData: fmt.Sprintf("approve_%s", id)},
					{Text: h.getBtn(RejectedText, strChatId), CallbackData: fmt.Sprintf("reject_%s", id)},
				},
			}

			keyboard := models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			}
			b.DeleteMessage(ctx, &bot.DeleteMessageParams{
				ChatID:    chatId,
				MessageID: doingMessage.ID,
			})

			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:      chatId,
				Text:        finalBotResponse,
				ReplyMarkup: keyboard,
			})
			return
		}
	}
	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    chatId,
		MessageID: doingMessage.ID,
	})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   stripHTMLTags(h.getText(FinancialText, strChatId)),
	})
	if err != nil {
		h.logger.Error("Error sending default message", "error", err, "chatID", chatId)
	}
}

func (h *BotEvent) handleCallbackQuery(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.CallbackQuery.Message.Message.Chat.ID
	messageId := update.CallbackQuery.Message.Message.ID
	callbackData := update.CallbackQuery.Data
	userId, _ := h.service.Authorization().UserId(strconv.FormatInt(chatId, 10))

	if strings.HasPrefix(callbackData, "approve_") {
		id := strings.TrimPrefix(callbackData, "approve_")

		if id == "" {
			return
		}
		err := h.service.AI().CreateBase(id, userId)
		if err != nil {
			h.logger.Error("Failed to create base", "error", err, "userId", userId, "recordId", id)
			return
		}

		_, err = b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
			ChatID:      chatId,
			MessageID:   messageId,
			ReplyMarkup: nil,
		})
		if err != nil {
			h.logger.Error("Error removing keyboard", "error", err, "chatID", chatId)
		}

		msg := stripHTMLTags(h.getText(SuccessText, strconv.FormatInt(chatId, 10)))
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   msg,
		})
		if err != nil {
			h.logger.Error("Error sending confirmation message", "error", err, "chatID", chatId)
		}
	} else if strings.HasPrefix(callbackData, "reject_") {
		id := strings.TrimPrefix(callbackData, "reject_")
		if id == "" {
			return
		}
		h.service.AI().DeleteRecord(id)

		msg := stripHTMLTags(h.getText(ErrorText, strconv.FormatInt(chatId, 10)))
		_, err := b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      chatId,
			MessageID:   messageId,
			Text:        msg,
			ReplyMarkup: nil,
		})
		if err != nil {
			h.logger.Error("Error editing message", "error", err, "chatID", chatId)
		}
	}

}
