package bot_events

import (
	"fmt"
	"time"
)

func GetGeminiPromptForReport(transcribedText string) string {
	currentDate := time.Now().Format("2006-01-02")
	prompt := `You are an AI financial analyst. The current date is %s. Analyze the provided text(Uzbek or Russian)for financial transactions(income,expenses,debts)and return structured JSON.Rules:If a financial transaction is described, populate "userIncomes","userExpenses",or "userDebts" array.If no financial transaction return JSON with a "text" field explaining.Currency:"UZS" or "USD".Debts:"type" must be "borrowed"(user received)or "given"(user lent);"dueDate" format "YYYY-MM-DD"."table" field:"userIncomes","userExpenses",or "userDebts".Assign the most accurate category.Extract all available fields for each transaction type(amount,currency,forWhat,category,whom,type,dueDate).When the user doesn't specify a date for a transaction, use the current date (%s) as the default. Respond only with a JSON object. JSON field names and values(where applicable, e.g.,forWhat,category,whom) should be in the same language as the user text.User text: %s`
	return fmt.Sprintf(prompt, currentDate, currentDate, transcribedText)
}
