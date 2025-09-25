package bot_events

import (
	"fmt"
	"time"
)

func GetGeminiPromptForReport(transcribedText string) string {
	currentDate := time.Now().Format("2006-01-02")
	prompt := `Analyze text for financial transactions. Current date: %s. Respond ONLY with JSON.If no transactions, return {"text": "explanation"}.Otherwise, return {"userExpenses": [...], "userDebts": [...]}.when: Transaction date (YYYY-MM-DD). Default to current date (%s) if unspecified.dueDate (for debts): Return date (YYYY-MM-DD). Must be null if unspecified.currency: "UZS" or "USD" (default "UZS").type (for expenses): "expense" or "income".type (for debts): "borrowed" or "given".category: Assign the most relevant category.forWhat, category, whom: Use the same language as the user's text.User text: %s`
	return fmt.Sprintf(prompt, currentDate, currentDate, transcribedText)
}
func GetGeminiPromptForAudioReport() string {
	currentDate := time.Now().Format("2006-01-02")
	prompt := `Analyze audio for financial transactions. Current date: %s. Respond ONLY with JSON.If no transactions, return {"text": "explanation"}.Otherwise, return {"userExpenses": [...], "userDebts": [...]}.when: Transaction date (YYYY-MM-DD). Default to current date (%s) if unspecified.dueDate (for debts): Return date (YYYY-MM-DD). Must be null if unspecified.currency: "UZS" or "USD" (default "UZS").type (for expenses): "expense" or "income".type (for debts): "borrowed" or "given".category: Assign the most relevant category.forWhat, category, whom: Use the same language as the user's text.`
	return fmt.Sprintf("%s\n\nUser text: %s", fmt.Sprintf(prompt, currentDate, currentDate), "[Transcribed audio content will be provided here]")
}

