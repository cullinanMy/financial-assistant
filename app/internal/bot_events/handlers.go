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
	userChatIDStr := strconv.FormatInt(chatID, 10)
	language, _ := h.service.Authorization().UserLanguage(userChatIDStr)
	if language == "" {
		language = "uz"
	}

	doingText := "Bajarilmoqda..."
	if language == "ru" {
		doingText = "В процессе..."
	}

	doingMessage, _ := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   doingText,
	})

	financialKeywords := []string{
		"$", "usd", "uzs", "USD", "UZS", 
		"qarz", "долг", 
		"sotib oldim", "sotib olingan", "sotib olish", 
		"купил", "куплено", "покупка",
		"daromad", "daromadlar", "доход", "доходы", 
		"xarajat", "xarajatlar", "расход", "расходы", 
		"pul", "mablag'", "summa", 
		"деньги", "сумма", "средства",
	}

	containsFinancialKeywords := false
	textLower := strings.ToLower(text)
	for _, keyword := range financialKeywords {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			containsFinancialKeywords = true
			break
		}
	}

	if !containsFinancialKeywords {
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Kechirasiz, bu buyruqni tushunmadim. Iltimos, menyudan foydalaning.",
		})
		if err != nil {
			h.logger.Error("Error sending default message", "error", err, "chatID", chatID)
		}
		return
	}

	geminiPrompt := GetGeminiPromptForReport(text)
	geminiResponse, err := h.geminiClient.RespondGemini(geminiPrompt)
	if err != nil {
		h.logger.Error("Error querying Gemini API", "error", err, "chatID", chatID)
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Iltimos moliyaviy ma'lumotga ega xabar yuboring ",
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
			} else {
				finalBotResponse += "✅ Доходы:\n"
			}
			for _, income := range geminiResponse.UserIncomes {
				finalBotResponse += fmt.Sprintf("- 💰 %.2f\n- %s\n- %s\n- 📁 Kategoriya: %s\n",
					income.Amount, income.Currency, income.ForWhat, income.Category)
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserExpenses) > 0 {
			if language == "uz" {
				finalBotResponse += "❌ Xarajatlar:\n"
			} else {
				finalBotResponse += "❌ Расходы:\n"
			}
			for _, expense := range geminiResponse.UserExpenses {
				finalBotResponse += fmt.Sprintf("- 💵 %.2f\n- %s\n- %s\n- 📁 Kategoriya: %s\n",
					expense.Amount, expense.Currency, expense.ForWhat, expense.Category)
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
				finalBotResponse += fmt.Sprintf("- 👤 Kimdan/kimga: %s\n- 💵 Miqdor: %.2f %s\n- 🔄 Turi: %s\n- 📅 Muddat: %s\n",
					debt.Whom, debt.Amount, debt.Currency, debt.Type, debt.DueDate)
			}
			finalBotResponse += "\n"
		}

		id := h.service.AI().SaveTemporary("", text, geminiResponse)
		if id != "" {
			var approvedText, rejectedText string
			if language == "uz" {
				approvedText = "✅ Tasdiqlash"
				rejectedText = "❌ Rad etish"
			} else {
				approvedText = "✅ Подтвердить"
				rejectedText = "❌ Отклонить"
			}

			buttons := [][]models.InlineKeyboardButton{
				{
					{Text: approvedText, CallbackData: fmt.Sprintf("approve_%s", id)},
					{Text: rejectedText, CallbackData: fmt.Sprintf("reject_%s", id)},
				},
			}

			keyboard := models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			}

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
		Text:   "Iltimos moliyaviy ma'lumotga ega xabar yuboring.",
	})
	if err != nil {
		h.logger.Error("Error sending default message", "error", err, "chatID", chatID)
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
	voice := update.Message.Voice

	if voice.Duration > MaxVoiceDuration {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "Yuborilgan xabar uzun, maxsimum 25s joiz", // TODO: text fix
		})
		return
	}

	voiceFileID := voice.FileID
	userChatIDStr := strconv.FormatInt(chatId, 10)
	language, _ := h.service.Authorization().UserLanguage(userChatIDStr)
	if language == "" {
		language = "uz"
	}

	doingText := "Bajarilmoqda..."
	if language == "ru" {
		doingText = "В процессе..."
	}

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
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatId,
		Text:   "Aniqlangan matn:\n" + transcribedText,
	})

	if transcribedText == "" {
		h.logger.Warn("Aisha returned empty transcribed text", "chatID", chatId)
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
			} else {
				finalBotResponse += "✅ Доходы:\n"
			}
			for _, income := range geminiResponse.UserIncomes {
				finalBotResponse += fmt.Sprintf("- 💰 %.2f %s (%s, 📁 Kategoriya: %s)\n",
					income.Amount, income.Currency, income.ForWhat, income.Category)
			}
			finalBotResponse += "\n"
		}

		if len(geminiResponse.UserExpenses) > 0 {
			if language == "uz" {
				finalBotResponse += "❌ Xarajatlar:\n"
			} else {
				finalBotResponse += "❌ Расходы:\n"
			}
			for _, expense := range geminiResponse.UserExpenses {
				finalBotResponse += fmt.Sprintf("- 💵 %.2f\n- %s\n- %s\n- 📁 Kategoriya: %s\n",
					expense.Amount, expense.Currency, expense.ForWhat, expense.Category)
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
				finalBotResponse += fmt.Sprintf("- 👤 Kimdan/kimga: %s\n- 💵 Miqdor: %.2f %s\n- 🔄 Turi: %s\n- 📅 Muddat: %s\n",
					debt.Whom, debt.Amount, debt.Currency, debt.Type, debt.DueDate)
			}
			finalBotResponse += "\n"
		}
	}

	if finalBotResponse == "" {
		if language == "uz" {
			finalBotResponse = "Gemini API'dan hech qanday ma'lumot olib bo'lmadi. Iltimos, boshqacha so'zlar bilan urinib ko'ring."
		} else {
			finalBotResponse = "Gemini API не вернул никаких данных. Пожалуйста, попробуйте сформулировать запрос иначе."
		}
		h.logger.Warn("Gemini API returned no structured data or text", "chatID", chatId)
	}
	id := h.service.AI().SaveTemporary(fileURL, transcribedText, geminiResponse)
	var approvedText, rejectedText string
	if language == "uz" {
		approvedText = "✅ Tasdiqlash"
		rejectedText = "❌ Rad etish"
	} else {
		approvedText = "✅ Подтвердить"
		rejectedText = "❌ Отклонить"
	}

	buttons := [][]models.InlineKeyboardButton{
		{
			{Text: approvedText, CallbackData: fmt.Sprintf("approve_%s", id)},
			{Text: rejectedText, CallbackData: fmt.Sprintf("reject_%s", id)},
		},
	}

	keyboard := models.InlineKeyboardMarkup{
		InlineKeyboard: buttons,
	}

	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    chatId,
		MessageID: doingMessage.ID,
	})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatId,
		Text:        finalBotResponse,
		ParseMode:   "HTML",
		ReplyMarkup: keyboard,
	})
	if err != nil {
		h.logger.Error("Error sending Gemini response to Telegram", "error", err, "chatID", chatId)
	}
}

func (h *BotEvent) handleCallbackQuery(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatId := update.CallbackQuery.Message.Message.Chat.ID
	messageId := update.CallbackQuery.Message.Message.ID
	callbackData := update.CallbackQuery.Data
	userId, _ := h.service.Authorization().UserId(strconv.FormatInt(chatId, 10))
	language, _ := h.service.Authorization().UserLanguage(strconv.FormatInt(chatId, 10))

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
		msg := "✅ Ma'lumotlar muvaffaqiyatli qo'shildi!"
		if language == "ru" {
			msg = "✅ Данные успешно добавлены!"
		}
		_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      chatId,
			MessageID:   messageId,
			Text:        msg,
			ReplyMarkup: nil,
		})
		if err != nil {
			h.logger.Error("Error editing message", "error", err, "chatID", chatId)
		}

	} else if strings.HasPrefix(callbackData, "reject_") {
		id := strings.TrimPrefix(callbackData, "reject_")
		if id == "" {
			return
		}
		h.service.AI().DeleteRecord(id)

		msg := "❌ Ma'lumotlar qo'shilmadi."
		if language == "ru" {
			msg = "❌ Данные не были добавлены."
		}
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
