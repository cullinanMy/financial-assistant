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
	chatID := update.Message.Chat.ID
	text := update.Message.Text
	userChatIDStr := strconv.FormatInt(chatID, 10)

	isUser, lang, phone, name := h.service.Authorization().UserExist(userChatIDStr)
	if !isUser {
		err := h.service.Authorization().CreateUser(userChatIDStr)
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
			Text:        stripHTMLTags(h.getText(ChooseLanguages, userChatIDStr)),
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})
		return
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
		return
	} else if !phone {
		phoneNumberRequest := stripHTMLTags(h.getText(BeforeMenuPhone, userChatIDStr))

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard: [][]models.KeyboardButton{
				{
					{Text: h.getBtn(phoneNumber, userChatIDStr), RequestContact: true},
				},
			},
			ResizeKeyboard:  true,
			OneTimeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        phoneNumberRequest,
			ReplyMarkup: keyboard,
		})
		return
	} else if !name {
		nameRequest := stripHTMLTags(h.getText(BeforeMenuName, userChatIDStr))
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        nameRequest,
			ReplyMarkup: &models.ReplyKeyboardRemove{},
		})
		return
	}

	language, _ := h.service.Authorization().UserLanguage(userChatIDStr)
	if language == "" {
		language = "uz"
	}

	doingText := stripHTMLTags(h.getText(ExcutingText, userChatIDStr))
	doingMessage, _ := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   doingText,
	})

	geminiPrompt := GetGeminiPromptForReport(text)
	geminiResponse, err := h.geminiClient.RespondGemini(geminiPrompt)
	financialText := stripHTMLTags(h.getText(FinancialText, userChatIDStr))
	if err != nil {
		h.logger.Error("Error querying Gemini API", "error", err, "chatID", chatID)
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   financialText,
		})
		return
	}

	var finalBotResponse string
	if len(geminiResponse.UserIncomes) > 0 || len(geminiResponse.UserExpenses) > 0 || len(geminiResponse.UserDebts) > 0 {
		if language == "uz" {
			finalBotResponse += "✅ Moliyaviy ma'lumotlar:\n"
		} else {
			finalBotResponse += "✅ Финансовые данные:\n"
		}
		finalBotResponse += "\n"

		if len(geminiResponse.UserIncomes) > 0 {
			if language == "uz" {
				finalBotResponse += "✅ Daromadlar:\n"
				for _, income := range geminiResponse.UserIncomes {
					finalBotResponse += fmt.Sprintf("- 💰Miqdor: %s\n-Pul birligi: %s\n- Nima uchun: %s\n- 📁 Kategoriya: %s\n",
						FormatNumber(income.Amount), income.Currency, income.ForWhat, income.Category)
				}
			} else {
				finalBotResponse += "✅ Доходы:\n"
				for _, income := range geminiResponse.UserIncomes {
					finalBotResponse += fmt.Sprintf("- 💰 Сумма %s\n- Валюта %s\n- Что за %s\n- 📁 Категория: %s\n",
						FormatNumber(income.Amount), income.Currency, income.ForWhat, income.Category)
				}
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserExpenses) > 0 {
			if language == "uz" {
				finalBotResponse += "❌ Xarajatlar:\n"
				for _, expense := range geminiResponse.UserExpenses {
					finalBotResponse += fmt.Sprintf("- 💵 Miqdor: %s\n- Pul birligi: %s\n- Nima uchun: %s\n- 📁 Kategoriya: %s\n",
						FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)
				}
			} else {
				finalBotResponse += "❌ Расходы:\n"
				for _, expense := range geminiResponse.UserExpenses {
					finalBotResponse += fmt.Sprintf("- 💵Сумма %s\n- Валюта%s\n- Что за %s\n- 📁 Категория: %s\n",
						FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)
				}
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserDebts) > 0 {
			if language == "uz" {
				finalBotResponse += "👥 Qarzlar:\n"
			} else {
				finalBotResponse += "👥 Долги:\n"
			}
			for _, debt := range geminiResponse.UserDebts {
				if language == "uz" {
					if debt.Type == "given" {
						debt.Type = "berilgan"
					} else {
						debt.Type = "qabul qilingan"
					}
					if debt.DueDate == "" {
						debt.DueDate = "Aniq emas"
					}
					finalBotResponse += fmt.Sprintf("- 👤 Kimdan/kimga: %s\n- 💵 Miqdor: %s %s\n- 🔄 Turi: %s\n- 📅 Muddat: %s\n",
						debt.Whom, FormatNumber(debt.Amount), debt.Currency, debt.Type, debt.DueDate)
				} else {

					if debt.Type == "given" {
						debt.Type = "предоставлен"
					} else {
						debt.Type = "принято"
					}
					if debt.DueDate == "" {
						debt.DueDate = "Без срока"
					}
					finalBotResponse += fmt.Sprintf("- 👤 Кому/Кого: %s\n- 💵 Сумма: %s %s\n- 🔄 Тип: %s\n- 📅 Срок: %s\n",
						debt.Whom, FormatNumber(debt.Amount), debt.Currency, debt.Type, debt.DueDate)
				}
			}
			finalBotResponse += "\n"
		}

		id := h.service.AI().SaveTemporary("", text, geminiResponse)
		if id != "" {

			buttons := [][]models.InlineKeyboardButton{
				{
					{Text: h.getBtn(ApprovedText, userChatIDStr), CallbackData: fmt.Sprintf("approve_%s", id)},
					{Text: h.getBtn(RejectedText, userChatIDStr), CallbackData: fmt.Sprintf("reject_%s", id)},
				},
			}

			keyboard := models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			}
			b.DeleteMessage(ctx, &bot.DeleteMessageParams{
				ChatID:    chatID,
				MessageID: doingMessage.ID,
			})

			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:      chatID,
				Text:        finalBotResponse,
				ReplyMarkup: keyboard,
			})
			return
		}
	}
	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    chatID,
		MessageID: doingMessage.ID,
	})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   stripHTMLTags(h.getText(FinancialText, userChatIDStr)),
	})
	if err != nil {
		h.logger.Error("Error sending default message", "error", err, "chatID", chatID)
	}
}

func (h *BotEvent) handleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := fmt.Sprintf("https://hisoblaai.yurtal.tech/?chat_id=%s", strchatId)

	isUser, lang, phone, name := h.service.Authorization().UserExist(strchatId)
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
			Text:        stripHTMLTags(h.getText(ChooseLanguages, strchatId)),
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
			Text:        stripHTMLTags(h.getText(ChooseLanguages, strchatId)),
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})

	} else if !phone {
		phoneNumberRequest := stripHTMLTags(h.getText(BeforeMenuPhone, strchatId))

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard: [][]models.KeyboardButton{
				{
					{Text: h.getBtn(phoneNumber, strchatId), RequestContact: true},
				},
			},
			ResizeKeyboard:  true,
			OneTimeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        phoneNumberRequest,
			ReplyMarkup: keyboard,
		})
	} else if !name {
		nameRequest := stripHTMLTags(h.getText(BeforeMenuName, strchatId))
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        nameRequest,
			ReplyMarkup: nil,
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
		return
	}

	fmt.Printf("User %s selected language: %s\n", strchatId, selectedLang)

	phoneNumberRequestText := stripHTMLTags(h.getText(BeforeMenuPhone, strchatId))

	keyboard := models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{
				{Text: h.getBtn(phoneNumber, strchatId), RequestContact: true},
			},
		},
		ResizeKeyboard:  true,
		OneTimeKeyboard: true,
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatID,
		Text:        phoneNumberRequestText,
		ReplyMarkup: keyboard,
	})
}

func (h *BotEvent) handlePhoneNumber(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	isUser, lang, phone, name := h.service.Authorization().UserExist(strchatId)
	webAppURL := fmt.Sprintf("https://hisoblaai.yurtal.tech/%s", strchatId)
fmt.Println("isUser", isUser, "lang", lang, "phone", phone, "name", name)
	if !isUser || !lang {
		if !isUser {
			if err := h.service.Authorization().CreateUser(strchatId); err != nil {
				h.logger.Error("Failed to create user", "error", err, "chatID", chatID)
				return
			}
		}

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard: [][]models.KeyboardButton{
				{{Text: UzbLanguage}, {Text: RusLanguage}},
			},
			ResizeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        stripHTMLTags(h.getText(ChooseLanguages, strchatId)),
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})
		return
	} else if !name {
		fmt.Println("00000000000000000000user")

		nameRequest := stripHTMLTags(h.getText(BeforeMenuName, strchatId))
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        nameRequest,
			ReplyMarkup: &models.ReplyKeyboardRemove{},
		})
		return
	} else if phone {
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
		return
	}

	ErrorText := stripHTMLTags(h.getText(BeforeMenuPhone, strchatId))

	if update.Message.Contact == nil {
		if phone {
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
			return
		}
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        ErrorText,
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
	nameRequest := stripHTMLTags(h.getText(BeforeMenuName, strchatId))
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatID,
		Text:        nameRequest,
		ReplyMarkup: &models.ReplyKeyboardRemove{},
	})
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
	isUser, lang, phone, name := h.service.Authorization().UserExist(strChatId)

	if !isUser {
		err := h.service.Authorization().CreateUser(strChatId)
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
			ChatID:      chatId,
			Text:        stripHTMLTags(h.getText(ChooseLanguages, strChatId)),
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})
		return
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
			ChatID:      chatId,
			Text:        stripHTMLTags(h.getText(ChooseLanguages, strChatId)),
			ParseMode:   "Markdown",
			ReplyMarkup: keyboard,
		})
		return
	} else if !phone {
		phoneNumberRequest := stripHTMLTags(h.getText(BeforeMenuPhone, strChatId))

		keyboard := models.ReplyKeyboardMarkup{
			Keyboard: [][]models.KeyboardButton{
				{
					{Text: h.getBtn(phoneNumber, strChatId), RequestContact: true},
				},
			},
			ResizeKeyboard:  true,
			OneTimeKeyboard: true,
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatId,
			Text:        phoneNumberRequest,
			ReplyMarkup: keyboard,
		})
		return
	} else if !name {
		nameRequest := stripHTMLTags(h.getText(BeforeMenuName, strChatId))
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatId,
			Text:        nameRequest,
			ReplyMarkup: nil,
		})
		return
	}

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

	var finalBotResponse string
	if len(geminiResponse.UserIncomes) > 0 || len(geminiResponse.UserExpenses) > 0 || len(geminiResponse.UserDebts) > 0 {
		if language == "uz" {
			finalBotResponse += "✅ Moliyaviy ma'lumotlar:\n"
		} else {
			finalBotResponse += "✅ Финансовые данные:\n"
		}
		finalBotResponse += "\n"

		if len(geminiResponse.UserIncomes) > 0 {
			if language == "uz" {
				finalBotResponse += "✅ Daromadlar:\n"
				for _, income := range geminiResponse.UserIncomes {
					finalBotResponse += fmt.Sprintf("- 💰Miqdor: %s\n-Pul birligi: %s\n- Nima uchun: %s\n- 📁 Kategoriya: %s\n",
						FormatNumber(income.Amount), income.Currency, income.ForWhat, income.Category)
				}
			} else {
				finalBotResponse += "✅ Доходы:\n"
				for _, income := range geminiResponse.UserIncomes {
					finalBotResponse += fmt.Sprintf("- 💰 Сумма %s\n- Валюта %s\n- Что за %s\n- 📁 Категория: %s\n",
						FormatNumber(income.Amount), income.Currency, income.ForWhat, income.Category)
				}
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserExpenses) > 0 {
			if language == "uz" {
				finalBotResponse += "❌ Xarajatlar:\n"
				for _, expense := range geminiResponse.UserExpenses {
					finalBotResponse += fmt.Sprintf("- 💵 Miqdor: %s\n- Pul birligi: %s\n- Nima uchun: %s\n- 📁 Kategoriya: %s\n",
						FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)
				}
			} else {
				finalBotResponse += "❌ Расходы:\n"
				for _, expense := range geminiResponse.UserExpenses {
					finalBotResponse += fmt.Sprintf("- 💵Сумма %s\n- Валюта%s\n- Что за %s\n- 📁 Категория: %s\n",
						FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)
				}
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserDebts) > 0 {
			if language == "uz" {
				finalBotResponse += "👥 Qarzlar:\n"
			} else {
				finalBotResponse += "👥 Долги:\n"
			}
			for _, debt := range geminiResponse.UserDebts {
				if language == "uz" {
					if debt.Type == "given" {
						debt.Type = "berilgan"
					} else {
						debt.Type = "qabul qilingan"
					}
					if debt.DueDate == "" {
						debt.DueDate = "Aniq emas"
					}
					finalBotResponse += fmt.Sprintf("- 👤 Kimdan/kimga: %s\n- 💵 Miqdor: %s %s\n- 🔄 Turi: %s\n- 📅 Muddat: %s\n",
						debt.Whom, FormatNumber(debt.Amount), debt.Currency, debt.Type, debt.DueDate)
				} else {

					if debt.Type == "given" {
						debt.Type = "предоставлен"
					} else {
						debt.Type = "принято"
					}
					if debt.DueDate == "" {
						debt.DueDate = "Без срока"
					}
					finalBotResponse += fmt.Sprintf("- 👤 Кому/Кого: %s\n- 💵 Сумма: %s %s\n- 🔄 Тип: %s\n- 📅 Срок: %s\n",
						debt.Whom, FormatNumber(debt.Amount), debt.Currency, debt.Type, debt.DueDate)
				}
			}
			finalBotResponse += "\n"
		}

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

func (h *BotEvent) handleName(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	strchatId := strconv.FormatInt(chatID, 10)
	webAppURL := fmt.Sprintf("https://hisoblaai.yurtal.tech/%s", strchatId)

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
		Text:        stripHTMLTags(h.getText(NameUpdated, strchatId)) + " " + name + "!\n\n" + text,
		ParseMode:   "Markdown",
		ReplyMarkup: keyboard,
	})

}
