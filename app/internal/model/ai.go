
package model


type UserIncome struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	ForWhat  string  `json:"forWhat"`
	Category string  `json:"category"`
	Table    string  `json:"table"`
}

type UserExpense struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	ForWhat  string  `json:"forWhat"`
	Category string  `json:"category"`
	Table    string  `json:"table"`
}

type UserDebt struct {
	Whom     string  `json:"whom"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Type     string  `json:"type"` 
	DueDate  string  `json:"dueDate"`
	Table    string  `json:"table"`
}


type GeminiResponse struct {
	UserIncomes  []UserIncome  `json:"userIncomes,omitempty"`
	UserExpenses []UserExpense `json:"userExpenses,omitempty"`
	UserDebts    []UserDebt    `json:"userDebts,omitempty"`
	Text         string        `json:"text,omitempty"` 
}
