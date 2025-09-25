package model

import (
	"fmt"
	"strings"
)

type UserExpense struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	ForWhat  string  `json:"forWhat"`
	Category string  `json:"category"`
	Type     string  `json:"type"`
	When     string  `json:"when"`
}

type UserDebt struct {
	Whom     string  `json:"whom"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Type     string  `json:"type"`
	DueDate  string  `json:"dueDate"`
	When     string  `json:"when"`
}

type GeminiResponse struct {
	UserExpenses []UserExpense `json:"userExpenses,omitempty"`
	UserDebts    []UserDebt    `json:"userDebts,omitempty"`
	Text         string        `json:"text,omitempty"`
}

const (
	textIntro              = "intro"
	textIncomesIntro       = "incomesIntro"
	textExpensesIntro      = "expensesIntro"
	textDebtsIntro         = "debtsIntro"
	textIncome             = "income"
	textExpense            = "expense"
	textDebt               = "debt"
	textDebtTypeGiven      = "debtTypeGiven"
	textDebtTypeReceived   = "debtTypeReceived"
	textDebtDueDateUnknown = "debtDueDateUnknown"
	textDebtWhom           = "debtWhom"
	textDebtToWhom         = "debtToWhom"
)

var texts = map[string]map[string]string{
	textIntro: {
		"uz": "📝 Moliyaviy ma'lumotlar:\n",
		"ru": "📝 Финансовые данные:\n",
	},
	textIncomesIntro: {
		"uz": "✅ Daromadlar:\n",
		"ru": "✅ Доходы:\n",
	},
	textExpensesIntro: {
		"uz": "❌ Xarajatlar:\n",
		"ru": "❌ Расходы:\n",
	},
	textDebtsIntro: {
		"uz": "👥 Qarzlar:\n",
		"ru": "👥 Долги:\n",
	},
	textDebtTypeGiven: {
		"uz": "Berilgan",
		"ru": "Предоставлен",
	},
	textDebtTypeReceived: {
		"uz": "Qabul qilingan",
		"ru": "Принято",
	},
	textDebtDueDateUnknown: {
		"uz": "Aniq emas",
		"ru": "Без срока",
	},
	textDebtWhom: {
		"uz": "Kimdan",
		"ru": "Кого",
	},
	textDebtToWhom: {
		"uz": "Kimga",
		"ru": "Кому",
	},
}

func returnExpenseText(lang string, expense UserExpense) string {
	if lang == "uz" {
		return fmt.Sprintf("- 💰Miqdor: %s\n- 💸 Pul birligi: %s\n- 🛒Nima uchun: %s\n- 📁 Kategoriya: %s\n",
			FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)
	}
	return fmt.Sprintf("- 💰 Сумма %s\n- 💸 Валюта %s\n- 🛒Что за %s\n- 📁 Категория: %s\n",
		FormatNumber(expense.Amount), expense.Currency, expense.ForWhat, expense.Category)

}

func returnDebtText(lang string, debt UserDebt) string {
	typeStr := texts[textDebtTypeReceived][lang]
	dueDateStr := debt.DueDate
	whomStr := texts[textDebtWhom][lang]
	if debt.Type == "given" {
		typeStr = texts[textDebtTypeGiven][lang]
		whomStr = texts[textDebtToWhom][lang]
	}
	if debt.DueDate == "" {
		dueDateStr = texts[textDebtDueDateUnknown][lang]
	}

	if lang == "uz" {
		return fmt.Sprintf("- 👤 %s: %s\n- 💵 Miqdor: %s %s\n- 🔄 Turi: %s\n- 📅 Muddat: %s\n",
			whomStr, debt.Whom, FormatNumber(debt.Amount), debt.Currency, typeStr, dueDateStr)
	}
	return fmt.Sprintf("- 👤 %s: %s\n- 💵 Сумма: %s %s\n- 🔄 Тип: %s\n- 📅 Срок: %s\n",
		whomStr, debt.Whom, FormatNumber(debt.Amount), debt.Currency, typeStr, dueDateStr)

}

func returnExpensesInString(lang string, expenses []UserExpense) string {
	if len(expenses) == 0 {
		return ""
	}
	resIncomes := ""
	resExpenses := ""

	hasIncome := false
	hasExpense := false

	for _, ex := range expenses {
		if ex.Type == "income" {
			if !hasIncome {
				resIncomes += texts[textIncomesIntro][lang]
			}
			hasIncome = true
			resIncomes += returnExpenseText(lang, ex)
			continue
		}
		if !hasExpense {
			resExpenses += texts[textExpensesIntro][lang]
		}
		hasExpense = true
		resExpenses += returnExpenseText(lang, ex)
	}

	return resIncomes + resExpenses
}

func returnDebtsInString(lang string, debts []UserDebt) string {
	if len(debts) == 0 {
		return ""
	}
	resDebts := texts[textDebtsIntro][lang]
	for _, debt := range debts {
		resDebts += returnDebtText(lang, debt)
	}
	return resDebts
}

func ReturnTextExpensesDebts(lang string, expenses []UserExpense, debts []UserDebt) string {
	if len(expenses) == 0 && len(debts) == 0 {
		return ""
	}
	res := texts[textIntro][lang]
	res += returnExpensesInString(lang, expenses)
	res += returnDebtsInString(lang, debts)
	return res
}

func FormatNumber(num float64) string {
	if num == float64(int64(num)) {
		s := fmt.Sprintf("%d", int64(num))
		var result string
		for i, r := range reverse(s) {
			if i > 0 && i%3 == 0 {
				result = " " + result
			}
			result = string(r) + result
		}
		return result
	} else {
		s := strings.ReplaceAll(fmt.Sprintf("%.2f", num), ".", "|")
		parts := strings.Split(s, "|")
		intPart := parts[0]
		decPart := parts[1]

		var result string
		for i, r := range reverse(intPart) {
			if i > 0 && i%3 == 0 {
				result = " " + result
			}
			result = string(r) + result
		}

		return result + "." + decPart
	}
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
