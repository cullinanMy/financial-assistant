package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
	"gitlab.yurtal.tech/company/hisobai/pkg/telegram"
)

type AIS struct {
	cfg  *config.Config
	repo repository.I
	bot  *telegram.TgBot
	app  *pocketbase.PocketBase
}

func (a *AIS) SaveTemporary(file string, comment string, info *model.GeminiResponse) string {
	collection, err := a.app.FindCollectionByNameOrId("beforeAddBase")
	if err != nil {
		return err.Error()
	}

	if len(info.UserIncomes) == 0 && len(info.UserExpenses) == 0 && len(info.UserDebts) == 0 {
		return ""
	}

	jsonData, err := json.Marshal(info)
	if err != nil {
		return fmt.Sprintf("Failed to convert info to JSON: %v", err)
	}
	record := core.NewRecord(collection)

	if file != "" {
		f, _ := filesystem.NewFileFromURL(context.Background(), file)
		record.Set("audio", []*filesystem.File{f})
	} else {
		record.Set("audio", nil)
	}

	record.Set("comment", comment)
	record.Set("info", jsonData)
	err = a.app.Save(record)
	if err != nil {
		return err.Error()
	}
	return record.Id
}

func (a *AIS) CreateBase(id string, userId string) error {
	collection, err := a.app.FindCollectionByNameOrId("beforeAddBase")
	if err != nil {
		return err
	}
	record, err := a.app.FindRecordById(collection, id)
	if err != nil {
		return err
	}

	var data model.GeminiResponse
	record.UnmarshalJSONField("info", &data)

	if data.UserIncomes == nil && data.UserExpenses == nil && data.UserDebts == nil {
		return fmt.Errorf("no info data found")
	}

	for _, income := range data.UserIncomes {
		categoryId := a.CategoryId(income.Category, userId)
		incomeCollection, err := a.app.FindCollectionByNameOrId("userIncomes")
		if err != nil {
			return err
		}
		incomeRecord := core.NewRecord(incomeCollection)
		incomeRecord.Set("user", userId)
		incomeRecord.Set("amount", income.Amount)
		incomeRecord.Set("currency", income.Currency)
		incomeRecord.Set("forWhat", income.ForWhat)
		incomeRecord.Set("essentials", id)
		incomeRecord.Set("category", categoryId)
		if err := a.app.Save(incomeRecord); err != nil {
			return err
		}
	}

	for _, expense := range data.UserExpenses {
		categoryId := a.CategoryId(expense.Category, userId)
		expenseCollection, err := a.app.FindCollectionByNameOrId("userExpenses")
		if err != nil {
			return err
		}
		expenseRecord := core.NewRecord(expenseCollection)
		expenseRecord.Set("user", userId)
		expenseRecord.Set("amount", expense.Amount)
		expenseRecord.Set("currency", expense.Currency)
		expenseRecord.Set("forWhat", expense.ForWhat)
		expenseRecord.Set("essentials", id)
		expenseRecord.Set("category", categoryId)
		if err := a.app.Save(expenseRecord); err != nil {
			return err
		}
	}

	for _, debt := range data.UserDebts {
		debtCollection, err := a.app.FindCollectionByNameOrId("userDebts")
		if err != nil {
			return err
		}
		debtRecord := core.NewRecord(debtCollection)
		debtRecord.Set("user", userId)
		debtRecord.Set("whom", debt.Whom)
		debtRecord.Set("amount", debt.Amount)
		debtRecord.Set("currency", debt.Currency)
		debtRecord.Set("type", debt.Type)
		debtRecord.Set("essentials", id)
		debtRecord.Set("when", debt.DueDate)
		if err := a.app.Save(debtRecord); err != nil {
			return err
		}
	}
	fmt.Println("keldiiii4")
	return nil
}

func (a *AIS) DeleteRecord(id string) error {
	collection, err := a.app.FindCollectionByNameOrId("beforeAddBase")
	if err != nil {
		return err
	}
	record, err := a.app.FindRecordById(collection, id)
	if err != nil {
		return err
	}
	err = a.app.Delete(record)
	if err != nil {
		return fmt.Errorf("failed to delete temporary record: %v", err)
	}
	return nil
}

func (a *AIS) CategoryId(name string,userId string) string {
	collection, err := a.app.FindCollectionByNameOrId("user_categories")
	if err != nil {
		return ""
	}

	record, err := a.app.FindFirstRecordByFilter(collection, "name={:name}", dbx.Params{
		"name": name,
	})
	if err != nil {
		newRecord := core.NewRecord(collection)
		newRecord.Set("name", name)
		newRecord.Set("user", userId)

		if err := a.app.Save(newRecord); err != nil {
			return ""
		}
		record = newRecord
	}

	return record.Id
}

func NewAIS(cfg *config.Config, repo repository.I, bot *telegram.TgBot, app *pocketbase.PocketBase) *AIS {
	return &AIS{
		cfg:  cfg,
		repo: repo,
		bot:  bot,
		app:  app,
	}
}
