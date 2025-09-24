package service

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	otp "gitlab.yurtal.tech/company/hisobai/pkg/otp"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type AuthS struct {
	cfg  *config.Config
	repo repository.I
	bot  *telegram.TgBot
	app  *pocketbase.PocketBase
}

func (b *AuthS) GenerateCode4() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%04d", rand.Intn(10000))
}

func (b *AuthS) OtpRequest(e *core.RecordCreateOTPRequestEvent) error {
	_ = e.App.DeleteExpiredOTPs()

	if e.Record == nil {
		return errors.New("user not found with this identity")
	}

	code := b.GenerateCode4()

	phone := e.Record.GetString("phoneNumber")
	if phone == "" {
		return errors.New("phone number is empty")
	}
	message := fmt.Sprintf("SmartArena mobil ilovasida ro'yxatdan o'tishni tasdiqlash kodi-%s", code)
	p := otp.SendOTPPayload{
		Username:  b.cfg.Otp.Username,
		SecretKey: b.cfg.Otp.Secret,
		Phone:     phone,
		Text:      message,
		ApiUrl:    b.cfg.Otp.ApiUrl,
	}
	err := otp.SendSMS(p)
	if err != nil {
		return fmt.Errorf("sms yuborishda xatolik: %w", err)
	}

	e.Password = code

	return nil
}

func (b *AuthS) AuthWithOTP(e *core.RecordAuthWithOTPRequestEvent) error {
	if !e.Record.GetBool("verified") {
		e.Record.Set("verified", true)
		e.App.Save(e.Record)
	}

	return nil
}
func (b *AuthS) UserExist(chatID string) (bool, bool, bool, bool) {
	user, err := b.repo.Authorization().UserExist(chatID)

	if err != nil {
		return false, false, false, false
	}
	if user == nil {
		log.Printf("No user found for chatID: %s", chatID)
		return false, false, false, false
	}

	hasLanguage := user.Language != ""
	hasPhone := user.Phone != ""
	hasName := user.Name != ""
	return true, hasLanguage, hasPhone, hasName
}

func (b *AuthS) GetUserByChatId(chatID string) (*core.Record, error) {
	user, err := b.app.App.FindFirstRecordByData(model.UsersCollection, "chatId", chatID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if user == nil {
		return nil, nil
	}
	return user, nil
}

func (b *AuthS) UserUpdate(chatID string, field string, value interface{}) error {
	err := b.repo.Authorization().UpdateUserField(chatID, field, value)
	if err != nil {
		return fmt.Errorf("failed to update user field %s for chatID %s: %w", field, chatID, err)
	}
	return nil
}

func (b *AuthS) CreateUser(chatID string) error {
	usersCollection, err := b.app.FindCollectionByNameOrId(model.UsersCollection)
	if err != nil {
		return err
	}

	newUserRecord := core.NewRecord(usersCollection)
	newUserRecord.Set("chatId", chatID)
	newUserRecord.Set("name", "")
	newUserRecord.Set("phone", "")
	newUserRecord.Set("language", "")
	newUserRecord.Set("email", chatID+"@gmail.com")
	newUserRecord.Set("password", chatID)
	newUserRecord.Set("passwordConfirm", chatID)
	newUserRecord.Set("verified", true)

	err = b.app.Save(newUserRecord)
	if err != nil {
		return err
	}

	return nil
}
func (b *AuthS) UserLanguage(chatID string) (string, error) {
	user, err := b.repo.Authorization().UserExist(chatID)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", nil
	}
	return string(user.Language), nil
}
func (b *AuthS) UserName(chatID string) string {
	user, err := b.repo.Authorization().UserExist(chatID)
	if err != nil {
		return ""
	}
	if user == nil {
		return ""
	}
	return user.Name
}

func (b *AuthS) UserId(chatID string) (string, error) {
	user, err := b.repo.Authorization().UserExist(chatID)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", nil
	}
	return user.ID, nil

}

func (b *AuthS) UserMessageCount(chatID string) (int, error) {
	user, err := b.repo.Authorization().UserExist(chatID)
	if err != nil {
		return 0, err
	}
	if user == nil {
		return 0, nil
	}
	fmt.Println("user.Messages", user.Messages)
	return user.Messages, nil
}

func (b *AuthS) UserUpdateMessageCount(chatID string) error {
	user, err := b.repo.Authorization().UserExist(chatID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}
	newMessageCount := user.Messages + 1
	b.repo.Authorization().UpdateUserField(chatID, "messages", newMessageCount)
	return nil
}

func (b *AuthS) UpdateUserTour(user *core.Record) error {
	completedTourCount := user.GetInt("completedTourCount")
	completedTourCount++
	if completedTourCount >= model.MaxTourCount {
		user.Set("isTourDone", true)
	}
	user.Set("completedTourCount", completedTourCount)
	return b.app.Save(user)
}

func NewAuthS(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) *AuthS {
	return &AuthS{
		cfg:  cfg,
		repo: repo,
		bot:  bot,
		app:  app,
	}
}
