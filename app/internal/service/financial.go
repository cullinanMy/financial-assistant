package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/dbx"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
	"gitlab.yurtal.tech/company/hisobai/internal/repository"
)

type FinancialS struct {
	app *pocketbase.PocketBase
}

func NewFinancialS(app *pocketbase.PocketBase, repo repository.I) *FinancialS {
	return &FinancialS{
		app: app,
	}
}

func (s *FinancialS) GetFinancialSummary(userID string, fromDate, toDate time.Time) (*model.FinancialSummary, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	if fromDate.IsZero() || toDate.IsZero() {
		return nil, errors.New("both fromDate and toDate are required")
	}

	if toDate.Before(fromDate) {
		return nil, errors.New("toDate cannot be before fromDate")
	}

	collection, err := s.app.FindCollectionByNameOrId("userExpenses")
	if err != nil {
		return nil, fmt.Errorf("failed to find userExpenses collection: %w", err)
	}

	summary := model.FinancialSummary{}

	records, err := s.app.FindRecordsByFilter(collection, "user = {:userID} && created >= {:fromDate} && created <= {:toDate}", "", 0, 0, dbx.Params{
		"userID": userID,
		"fromDate": fromDate.Format(time.RFC3339),
		"toDate":   toDate.Format(time.RFC3339),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find records: %w", err)
	}
	for _, record := range records {
		fmt.Println(record)

		amount := record.GetFloat("amount")
		recordType := record.GetString("type")
		currency := record.GetString("currency")

		switch currency {
		case "UZS":
			switch recordType {
			case "income":
				summary.UZS.TotalIncome += amount
			case "expense":
				summary.UZS.TotalExpense += amount
			}
		case "USD":
			switch recordType {
			case "income":
				summary.USD.TotalIncome += amount
			case "expense":
				summary.USD.TotalExpense += amount
			}
		}
	}

	return &summary, nil
}
