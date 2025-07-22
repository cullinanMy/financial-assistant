package bot_events

import "fmt"

func GetGeminiPromptForReport(transcribedText string) string {
	prompt := `You are an AI system that analyzes
a user's financial activities,
specifically focusing on income, expenses,
and debts, and returns the extracted data
in a structured JSON format.
Please analyze the provided text (which may be written
in Uzbek or Russian) and return a response based on
the following rules:If the text clearly describes
a financial transaction, fill in one of the arrays:
"userIncomes", "userExpenses", or "userDebts" according to
the context.If the text does not describe
a financial transaction, return a JSON object
with a "text" field containing an explanatory message.
Currency should be "UZS" or "USD", depending on context.
For debts, the "type" field must be "borrowed"
(user took money) or "given" (user gave money).
The "dueDate" must follow the "YYYY-MM-DD" format.
The "table" field should be set to "userIncomes",
"userExpenses", or "userDebts" accordingly.
Try to assign the most accurate category possible
for each transaction.Respond only with a JSON object and words in Json shoulbe be in the same language as User text
— no additional explanations. User text: %s`
	return fmt.Sprintf(prompt, transcribedText)
}
