package cron

import (
	"bytes"

	"context"

	"fmt"

	"io"

	"math/rand"

	"net/http"

	"strconv"

	"time"

	"github.com/go-telegram/bot"

	"github.com/go-telegram/bot/models"

	"github.com/pocketbase/pocketbase"

	"gitlab.yurtal.tech/company/hisobai/internal/config"

	"regexp"
<<<<<<< HEAD
	"golang.org/x/net/html"
    "strings"
=======

	"golang.org/x/net/html"

	"strings"
>>>>>>> staging
)

func stripHTMLTags(htmlText string) string {
<<<<<<< HEAD
=======

	reParagraph := regexp.MustCompile(`(?i)</p>|<br\s*\/?>`)

	textWithBreaks := reParagraph.ReplaceAllString(htmlText, "\n")

	reDiv := regexp.MustCompile(`(?i)</div>`)

	textWithBreaks = reDiv.ReplaceAllString(textWithBreaks, "\n\n")

	reAllTags := regexp.MustCompile("<[^>]*>")

	textWithoutTags := reAllTags.ReplaceAllString(textWithBreaks, "")

	cleanText := html.UnescapeString(textWithoutTags)

	reNormalizeNewlines := regexp.MustCompile(`\n{3,}`)

	cleanText = reNormalizeNewlines.ReplaceAllString(cleanText, "\n\n")

	cleanText = strings.TrimSpace(cleanText)

	return cleanText

}
>>>>>>> staging

	reParagraph := regexp.MustCompile(`(?i)</p>|<br\s*\/?>`)

	textWithBreaks := reParagraph.ReplaceAllString(htmlText, "\n")

	reDiv := regexp.MustCompile(`(?i)</div>`)

	textWithBreaks = reDiv.ReplaceAllString(textWithBreaks, "\n\n")

	reAllTags := regexp.MustCompile("<[^>]*>")

	textWithoutTags := reAllTags.ReplaceAllString(textWithBreaks, "")

	cleanText := html.UnescapeString(textWithoutTags)

	reNormalizeNewlines := regexp.MustCompile(`\n{3,}`)

	cleanText = reNormalizeNewlines.ReplaceAllString(cleanText, "\n\n")

	cleanText = strings.TrimSpace(cleanText)

	return cleanText

}

func Daily(app *pocketbase.PocketBase, Bot *bot.Bot, cfg *config.Config) func() {

	return func() {

		fmt.Println("Running Daily cron")

		usersCollection, err := app.FindCollectionByNameOrId("users")

		if err != nil {

			app.Logger().Error("Users collection not found", "error", err)

			return

		}

		users, err := app.FindRecordsByFilter(usersCollection, "", "", 0, 0, nil)

		if err != nil {

			app.Logger().Error("Failed to get users", "error", err)

			return

		}

		textsCollection, err := app.FindCollectionByNameOrId("cronTexts")

		if err != nil {

			app.Logger().Error("cronTexts collection not found", "error", err)

			return

		}

		texts, err := app.FindRecordsByFilter(textsCollection, "", "", 0, 0, nil)

		if err != nil {

			app.Logger().Error("Failed to get cron texts", "error", err)

			return

		}

		if len(texts) == 0 {

			app.Logger().Error("No texts found in cronTexts")

			return

		}

		rand.Seed(time.Now().UnixNano())

		selectedText := texts[rand.Intn(len(texts))]

		textUz := selectedText.GetString("uz")

		textRu := selectedText.GetString("ru")

		pictureFileName := selectedText.GetString("picture")

		recordID := selectedText.Id

		var photoData []byte

		var photoErr error

		if pictureFileName != "" {

			fileURL := fmt.Sprintf(cfg.CronTexts.URL+"/%s/%s", recordID, pictureFileName)

			resp, err := http.Get(fileURL)

			if err != nil {

				app.Logger().Error("Failed to download image", "error", err)

			} else {

				defer resp.Body.Close()

				photoData, photoErr = io.ReadAll(resp.Body)

				if photoErr != nil {

					app.Logger().Error("Failed to read image", "error", photoErr)

				}

			}

		}

		for _, user := range users {

			chatIDStr := user.GetString("chatId")

			if chatIDStr == "" {

				continue

			}

			chatID, err := strconv.ParseInt(chatIDStr, 10, 64)

			if err != nil {

				app.Logger().Error("Invalid chat ID", "chatID", chatIDStr)

				continue

			}

			language := user.GetString("language")

			if language == "" {

				language = "uz"

			}

			var message string

			if language == "ru" {

				message = textRu

			} else {

				message = textUz

			}

			if message == "" {

				app.Logger().Error("Empty message for language", "lang", language)

				continue

			}

			if pictureFileName != "" && photoErr == nil && len(photoData) > 0 {
				_, err := Bot.SendPhoto(context.Background(), &bot.SendPhotoParams{
					ChatID: chatID,
					Photo: &models.InputFileUpload{
						Filename: pictureFileName,
						Data:     bytes.NewReader(photoData),
					},
					Caption: stripHTMLTags(message),
				})

				if err != nil {
					app.Logger().Error("Failed to send photo", "chat_id", chatID, "error", err)
					continue
				}

			} else {

				_, err := Bot.SendMessage(context.Background(), &bot.SendMessageParams{

					ChatID: chatID,

					Text: stripHTMLTags(message),
				})

				if err != nil {

					app.Logger().Error("Failed to send message", "chat_id", chatID, "error", err)

					continue

				}

			}

			app.Logger().Info("Message sent", "chat_id", chatID, "lang", language)

		}

	}

}
