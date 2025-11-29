package service

import (
	"time"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/repository"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"
)

func GetAssetOverview(userID uint) (*dto.AssetOverviewResponse, error) {
	var summary dto.BillSummary
	now := time.Now()

	// 聚合数据
	agg, err := repository.GetAggregatedBill(userID)
	if err != nil {
		return nil, err
	}
	summary.TotalIncome = helpers.Money(agg.Income)
	summary.TotalExpense = helpers.Money(agg.Expense)
	summary.TotalCount = agg.Count

	// 最新一条记录
	lastTime, _ := repository.GetLastBillTime(userID)
	summary.LastRecord = lastTime

	// 最近12个月账单
	monthStart := helpers.StartOfMonth(now)
	twelveMonthsAgo := monthStart.AddDate(0, -11, 0)
	records, _ := repository.GetBillRecordsFrom(userID, twelveMonthsAgo)

	// 初始化 Last12Months
	summary.Last12Months = make([]dto.MonthlyStat, 12)
	for i := 0; i < 12; i++ {
		t := monthStart.AddDate(0, -11+i, 0)
		summary.Last12Months[i] = dto.MonthlyStat{
			Year:  t.Year(),
			Month: int(t.Month()),
		}
	}

	// 时间段
	yearStart := helpers.StartOfYear(now)
	todayStart := helpers.StartOfDay(now)
	weekStart := helpers.StartOfWeek(now)

	// 计算各类统计
	for _, r := range records {
		amt := r.Amount
		t := time.Unix(r.TradeTime, 0)

		if !t.Before(yearStart) {
			if r.IncomeType == 1 {
				summary.YearIncome += helpers.Money(amt)
			} else {
				summary.YearExpense += helpers.Money(amt)
			}
		}
		if !t.Before(monthStart) {
			if r.IncomeType == 1 {
				summary.MonthIncome += helpers.Money(amt)
			} else {
				summary.MonthExpense += helpers.Money(amt)
			}
		}
		if !t.Before(weekStart) {
			if r.IncomeType == 1 {
				summary.WeekIncome += helpers.Money(amt)
			} else {
				summary.WeekExpense += helpers.Money(amt)
			}
		}
		if !t.Before(todayStart) {
			if r.IncomeType == 1 {
				summary.TodayIncome += helpers.Money(amt)
			} else {
				summary.TodayExpense += helpers.Money(amt)
			}
		}

		// 最近12个月
		for i := range summary.Last12Months {
			m := summary.Last12Months[i]
			if t.Year() == m.Year && int(t.Month()) == m.Month {
				if r.IncomeType == 1 {
					summary.Last12Months[i].Income += helpers.Money(amt)
				} else {
					summary.Last12Months[i].Expense += helpers.Money(amt)
				}
				break
			}
		}
	}

	return &dto.AssetOverviewResponse{Summary: summary}, nil
}
