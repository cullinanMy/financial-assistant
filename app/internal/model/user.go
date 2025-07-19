package model

type Language string

const (
	LanguageRU Language = "ru"
	LanguageUZ Language = "uz"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Password     string    `json:"password"`
	ChatID       string    `json:"chatId"`
	Name         string    `json:"name"`
	PhoneNumber  string    `json:"phoneNumber"`
	Verified     bool      `json:"verified"`
	Language     Language  `json:"language"`
}
