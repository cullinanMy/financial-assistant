package bot_events

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"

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
	voiceFileID := update.Message.Voice.FileID

	h.logger.Info("Received voice message", "fileID", voiceFileID, "chatID", chatId)

	_, _ = b.SendChatAction(ctx, &bot.SendChatActionParams{
		ChatID: chatId,
		Action: "typing",
	})

	file, err := b.GetFile(ctx, &bot.GetFileParams{
		FileID: voiceFileID,
	})
	if err != nil {
		h.logger.Error("Error getting file info from Telegram", "error", err, "chatID", chatId)
		return
	}

	fileURL := b.FileDownloadLink(file)
	resp, err := h.httpClient.Get(fileURL)
	if err != nil {
		h.logger.Error("Error downloading voice file", "error", err, "chatID", chatId)
		return
	}
	defer resp.Body.Close()

	fileContent, err := io.ReadAll(resp.Body)
	if err != nil {
		h.logger.Error("Error reading voice file", "error", err, "chatID", chatId)
		return
	}

	tempFile, err := os.CreateTemp("", "voice-*.ogg")
	if err != nil {
		h.logger.Error("Error creating temporary file", "error", err, "chatID", chatId)
		return
	}

	if _, err := tempFile.Write(fileContent); err != nil {
		h.logger.Error("Error writing audio to temporary file", "error", err, "chatID", chatId)
		return
	}

	if err := tempFile.Sync(); err != nil {
		h.logger.Error("Error syncing temporary file", "error", err, "chatID", chatId)
		return
	}

	filePath := tempFile.Name()
	tempFile.Close()

	userChatIDStr := strconv.FormatInt(chatId, 10)
	language, _ := h.service.Authorization().UserLanguage(userChatIDStr)
	if language == "" {
		language = "uz"
	}

	transcribedText, err := h.voicetotextClient.TranscribeAudio(filePath, language, false)
	if err != nil {
		h.logger.Error("Error transcribing voice with Aisha", "error", err, "chatID", chatId)
		return
	}

	h.logger.Info("Aisha successfully transcribed voice", "transcribedText", transcribedText, "chatID", chatId)

	if transcribedText == "" {
		h.logger.Warn("Aisha returned empty transcribed text", "chatID", chatId)
		return
	}
    var doingMessage *models.Message
	var geminiPromptInstruction string
	if language == "uz" {

		doingMessage, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "bajarilmoqda...",
		})
		
		geminiPromptInstruction = `
            Siz foydalanuvchining moliyaviy operatsiyalarini (daromad, xarajat, qarz) tahlil qiluvchi va ularni JSON formatida qaytaruvchi sun'iy intellektsiz.
            Berilgan matndagi ma'lumotlarni tahlil qiling va quyidagi JSON schema asosida "userIncomes", "userExpenses" yoki "userDebts" massivlaridan birini to'ldiring.
            Agar matn aniq moliyaviy operatsiya haqida bo'lmasa, "text" maydonini matnli javob bilan to'ldiring.
            Pul birligi (currency) odatda "UZS" yoki "USD" bo'lishi mumkin.
            Qarz turida ("type") "borrowed" (qarz oldim) yoki "given" (qarz berdim) bo'ladi.
            "dueDate" formati "YYYY-MM-DD" bo'lishi kerak.
            "table" maydonini mos ravishda "userIncomes", "userExpenses" yoki "userDebts" deb belgilang.
            Kategoriyani (category) imkon qadar aniqroq aniqlang.
            Faqat JSON javob qaytaring.

            Misollar:
            {"userExpenses":[{"amount": 50000, "currency": "UZS", "forWhat": "benzin", "category": "Transport", "table": "userExpenses"}]}
            {"userIncomes":[{"amount": 1500, "currency": "USD", "forWhat": "oylik maosh", "category": "Maosh", "table": "userIncomes"}]}
            {"userDebts":[{"whom": "Ali", "amount": 10000, "currency": "UZS", "type": "given", "dueDate": "2025-07-30", "table": "userDebts"}]}
            {"userDebts":[{"whom": "Umid", "amount": 200, "currency": "USD", "type": "borrowed", "dueDate": "2025-08-01", "table": "userDebts"}]}
            

            Foydalanuvchi matni: %s
            `
	} else {
		doingMessage, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   "в процессе...",
		})
		geminiPromptInstruction = `
            Вы - искусственный интеллект, который анализирует финансовые операции пользователя (доход, расход, долг) и возвращает их в формате JSON.
            Проанализируйте информацию в предоставленном тексте и заполните один из массивов "userIncomes", "userExpenses" или "userDebts" в соответствии со следующей JSON схемой.
            Если текст не содержит конкретной финансовой операции, заполните поле "text" текстовым ответом.
            Валюта (currency) обычно "UZS" или "USD".
            Тип долга ("type") может быть "borrowed" (взял в долг) или "given" (дал в долг).
            "dueDate" должен быть в формате "YYYY-MM-DD".
            "table" должен быть "userIncomes", "userExpenses" или "userDebts".
            Категория должна быть определена как можно точнее.
            Возвращайте только JSON ответ.

            Примеры:
            {"userExpenses":[{"amount": 50000, "currency": "UZS", "forWhat": "бензин", "category": "Транспорт", "table": "userExpenses"}]}
            {"userIncomes":[{"amount": 1500, "currency": "USD", "forWhat": "зарплата", "category": "Зарплата", "table": "userIncomes"}]}
            {"userDebts":[{"whom": "Али", "amount": 10000, "currency": "UZS", "type": "given", "dueDate": "2025-07-30", "table": "userDebts"}]}
            {"userDebts":[{"whom": "Умид", "amount": 200, "currency": "USD", "type": "borrowed", "dueDate": "2025-08-01", "table": "userDebts"}]}
            Текст пользователя: %s
            `
	}
	fmt.Println("11111111111111")
	fmt.Println(transcribedText)
	fmt.Println("22222222222222")
	fullGeminiPrompt := fmt.Sprintf(geminiPromptInstruction, transcribedText)

	h.logger.Info("Sending full prompt to Gemini", "prompt", fullGeminiPrompt, "chatID", chatId)

	geminiResponse, err := h.geminiClient.RespondGemini(fullGeminiPrompt)
	if err != nil {
		h.logger.Error("Error querying Gemini API", "error", err, "chatID", chatId, "prompt", fullGeminiPrompt)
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
				finalBotResponse += fmt.Sprintf("- 💵 %.2f %s (%s, 📁 Kategoriya: %s)\n",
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
				finalBotResponse += fmt.Sprintf("- 👤 Kimdan/kimga: %s, 💵 Miqdor: %.2f %s, 🔄 Turi: %s, 📅 Muddat: %s\n",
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

	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID: chatId,
		MessageID: doingMessage.ID,
	})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatId,
		Text:      finalBotResponse,
		ParseMode: "HTML",
	})
	if err != nil {
		h.logger.Error("Error sending Gemini response to Telegram", "error", err, "chatID", chatId)
	}
}
