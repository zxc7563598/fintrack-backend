package dto

import "github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"

type MonthlyStat struct {
	Year    int           `json:"year"`
	Month   int           `json:"month"`
	Income  helpers.Money `json:"income"`
	Expense helpers.Money `json:"expense"`
}

type BillSummary struct {
	TotalCount   int64         `json:"total_count"`
	LastRecord   int64         `json:"last_record"`
	TotalIncome  helpers.Money `json:"total_income"`
	TotalExpense helpers.Money `json:"total_expense"`
	TodayIncome  helpers.Money `json:"today_income"`
	TodayExpense helpers.Money `json:"today_expense"`
	WeekIncome   helpers.Money `json:"week_income"`
	WeekExpense  helpers.Money `json:"week_expense"`
	MonthIncome  helpers.Money `json:"month_income"`
	MonthExpense helpers.Money `json:"month_expense"`
	YearIncome   helpers.Money `json:"year_income"`
	YearExpense  helpers.Money `json:"year_expense"`
	Last12Months []MonthlyStat `json:"last12_months"`
}

type AssetOverviewResponse struct {
	Summary BillSummary `json:"summary"`
}

type AggregatedResult struct {
	Income  float64
	Expense float64
	Count   int64
}
