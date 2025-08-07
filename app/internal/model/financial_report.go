package model

import "time"

type FinancialSummary struct {
	UZS struct {
		TotalIncome  float64 `json:"totalIncome"`
		TotalExpense float64 `json:"totalExpense"`
	} `json:"uzs"`
	USD struct {
		TotalIncome  float64 `json:"totalIncome"`
		TotalExpense float64 `json:"totalExpense"`
	} `json:"usd"`
}

type DateRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}




