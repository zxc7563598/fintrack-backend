package dto

import "github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"

type GetStatisticsRequest struct {
	StartFormattedDate *string   `json:"start_formatted_date"` // 开始日期
	EndFormattedDate   *string   `json:"end_formatted_date"`   // 结束日期
	IncomeType         *int      `json:"income_type"`          // 收支类型
	PaymentMethod      *[]string `json:"payment_method"`       // 账户
	Counterpartys      *[]string `json:"counterpartys"`        // 交易平台
	TradeTypes         *[]string `json:"trade_types"`          // 交易分类
}

type AmountSummary struct {
	IncomeTotal  helpers.Money `json:"income_total"`
	ExpenseTotal helpers.Money `json:"expense_total"`
}

type TradeTypeIncome struct {
	TradeType   string        `json:"trade_type"`
	IncomeTotal helpers.Money `json:"income_total"`
}

type TradeTypeExpense struct {
	TradeType    string        `json:"trade_type"`
	ExpenseTotal helpers.Money `json:"expense_total"`
}

type PaymentMethodIncome struct {
	PaymentMethod string        `json:"payment_method"`
	Amount        helpers.Money `json:"amount"`
}

type PaymentMethodExpense struct {
	PaymentMethod string        `json:"payment_method"`
	Amount        helpers.Money `json:"amount"`
}

type IncomeTypeMonth struct {
	IncomeType string        `json:"income_type"`
	Month      string        `json:"month"`
	Amount     helpers.Money `json:"amount"`
}

type LineData struct {
	IncomeType string          `json:"income_type"`
	Data       []helpers.Money `json:"data"`
}

type TradeTypeMonthIncome struct {
	TradeType string        `json:"trade_type"`
	Month     string        `json:"month"`
	Income    helpers.Money `json:"income"`
}

type TradeLineData struct {
	TradeType string          `json:"trade_type"`
	Data      []helpers.Money `json:"data"`
}

type TradeTypeMonthExpense struct {
	TradeType string        `json:"trade_type"`
	Month     string        `json:"month"`
	Expense   helpers.Money `json:"expense"`
}

type PaymentMethodMonthIncome struct {
	PaymentMethod string        `json:"payment_method"`
	Month         string        `json:"month"`
	Income        helpers.Money `json:"income"`
}

type PaymentMethodLineData struct {
	PaymentMethod string          `json:"payment_method"`
	Data          []helpers.Money `json:"data"`
}

type ExpenseAccountTrendResponse struct {
	Months []string             `json:"months"`
	List   []ExpenseAccountLine `json:"list"`
}

type ExpenseAccountLine struct {
	PaymentMethod string          `json:"payment_method"`
	Data          []helpers.Money `json:"data"`
}

type ExpenseAccountMonth struct {
	PaymentMethod string        `json:"payment_method"`
	Month         string        `json:"month"`
	Expense       helpers.Money `json:"expense"`
}
