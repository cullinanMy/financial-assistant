package handler

import (
	"gitlab.yurtal.tech/company/hisobai/internal/model"

	"github.com/pocketbase/pocketbase/core"

)

func (h *Handler) UpdateAllIsTourDone(e *core.RequestEvent) error {
	usersCollection, err := e.App.FindCollectionByNameOrId(model.UsersCollection)
	if err != nil {
		return err
	}
	users, err := e.App.FindAllRecords(usersCollection)
	if err != nil {
		return err
	}
	for _, user := range users {
		user.Set("isTourDone", true)
		err = e.App.Save(user)
		if err != nil {
			return err
		}
	}
	return nil
}
func (h *Handler) updateWhen(e *core.RequestEvent) error {
	usersCollection, err := e.App.FindCollectionByNameOrId( "userExpenses")
	if err != nil {
		return err
	}
	users, err := e.App.FindAllRecords(usersCollection)
	if err != nil {
		return err
	}
	for _, user := range users {
		user.Set("when",user.Get("created"))
		err = e.App.Save(user)
		if err != nil {
			return err
		}
	}
	return nil
}
