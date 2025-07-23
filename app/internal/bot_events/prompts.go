package bot_events

import "fmt"

func GetGeminiPromptForReport(transcribedText string) string {
	prompt := `You are an AI financial analyst. Analyze the provided text (Uzbek or Russian) for financial transactions (income, expenses, debts) and return structured JSON.
Rules:
1. If a financial transaction is described, populate "userIncomes", "userExpenses", or "userDebts" array.
2. If no financial transaction, return JSON with a "text" field explaining.
3. Currency: "UZS" or "USD".
4. Debts: "type" must be "borrowed" (user received) or "given" (user lent); "dueDate" format "YYYY-MM-DD".
5. "table" field: "userIncomes", "userExpenses", or "userDebts".
6. Assign the most accurate category.
7. **Extract all available fields for each transaction type (amount, currency, forWhat, category, whom, type, dueDate).**
8. Respond only with a JSON object. JSON field names and values (where applicable, e.g., forWhat, category, whom) should be in the same language as the user text.

User text: %s`
	return fmt.Sprintf(prompt, transcribedText)
}
