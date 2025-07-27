package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"log"

	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	_"gitlab.yurtal.tech/company/hisobai/internal/model"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	otp "gitlab.yurtal.tech/company/hisobai/pkg/otp"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type AuthS struct {
	cfg  *config.Config
	repo repository.I
	bot  *telegram.TgBot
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
	fmt.Println("User found for chatID:", chatID)
	fmt.Println("hasLanguage:", hasLanguage)
	fmt.Println("hasPhone:", hasPhone)
	fmt.Println("hasName:", hasName)
	fmt.Println("22222222222222222")
    return true, hasLanguage, hasPhone, hasName
}

func (b *AuthS) UserUpdate(chatID string, field string, value interface{}) error {
	err := b.repo.Authorization().UpdateUserField(chatID, field, value)
	if err != nil {
		return fmt.Errorf("failed to update user field %s for chatID %s: %w", field, chatID, err)
	}
	return nil
}

func (b *AuthS) CreateUser(chatID string) error {
	return b.repo.Authorization().CreateUser(chatID)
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
func NewAuthS(cfg *config.Config, repo repository.I, bot *telegram.TgBot) *AuthS {
	return &AuthS{
		cfg:  cfg,
		repo: repo,
		bot:  bot,
	}
}
