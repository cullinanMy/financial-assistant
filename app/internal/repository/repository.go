package repository

import (
	"github.com/pocketbase/dbx"
	"gitlab.yurtal.tech/company/hisobai/internal/repository/sqlite"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)

type AuthorizationI interface {
	UserExist(chatID string) (*model.User, error)
	UpdateUserField(chatID string, field string, value interface{}) error
	CreateUser(chatID string) error
}
type ButtonI interface {
	Get(name string, chatid string) (string, error)
	GetText(name string, chatid string) (string, error)
}
type I interface {
	Authorization() AuthorizationI
	Button() ButtonI
}

type repository struct {
	AuthorizationI
	ButtonI
}

func (r *repository) Authorization() AuthorizationI {
	return r.AuthorizationI

}
func (r *repository) Button() ButtonI {
	return r.ButtonI
}

func NewRepository(db dbx.Builder) I {
	return &repository{
		AuthorizationI: sqlite.NewAuthorization(db),
		ButtonI: sqlite.NewButton(db),
	}
}
