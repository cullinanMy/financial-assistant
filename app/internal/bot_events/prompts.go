package bot_events

import (
	"fmt"
	"time"
)

func GetGeminiPromptForReport(transcribedText string) string {
	currentDate := time.Now().Format("2006-01-02")
	prompt := `You are an AI financial analyst. The current date is %s. Analyze the provided text(Uzbek or Russian)for financial transactions(expenses,debts)and return structured JSON.Rules:If a financial transaction is described, populate "userExpenses" or "userDebts" array.If no financial transaction return JSON with a "text" field explaining.Currency:"UZS" or "USD".userExpenses: "type" must be one of "expense" or "income".Debts:"type" must be "borrowed"(user received)or "given"(user lent);"dueDate" format "YYYY-MM-DD"."table" field:"userExpenses" or "userDebts".Assign the most accurate category.Extract all available fields for each transaction type(amount,currency,forWhat,category,whom,type,dueDate).Respond only with a JSON object.JSON field names and values(where applicable, e.g.,forWhat,category,whom) should be in the same language as the user text.User text: %s`
	return fmt.Sprintf(prompt, currentDate, transcribedText)
}
func GetGeminiPromptForAudioReport() string {
	currentDate := time.Now().Format("2006-01-02")
	prompt := `You are an AI financial analyst. The current date is %s. Analyze the provided audio (Uzbek or Russian) for financial transactions (expenses, debts) and return structured JSON. Rules: If a financial transaction is described, populate "userExpenses" or "userDebts" array. If no financial transaction return JSON with a "text" field explaining. Currency: "UZS" or "USD". userExpenses: "type" must be one of "expense" or "income". Debts: "type" must be "borrowed" (user received) or "given" (user lent); "dueDate" format "YYYY-MM-DD". "table" field: "userExpenses" or "userDebts". Assign the most accurate category. Extract all available fields for each transaction type (amount, currency, forWhat, category, whom, type, dueDate). Respond only with a JSON object. JSON field names and values (where applicable, e.g., forWhat, category, whom) should be in the same language as the user text.`
	return fmt.Sprintf("%s\n\nUser text: %s", fmt.Sprintf(prompt, currentDate), "[Transcribed audio content will be provided here]")
}

