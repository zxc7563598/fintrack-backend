package repository

import (
	"time"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/pkg/config"
	"gorm.io/gorm"
)

func GetAccountBalanceCategory(userID uint, req dto.GetStatisticsRequest) (dto.AmountSummary, error) {
	var summary dto.AmountSummary
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)
	layout := "2006-01-02"

	// 时间条件
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp := t.Unix()
			db = db.Where("trade_time >= ?", startTimestamp)
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp := endOfDay.Unix()
			db = db.Where("trade_time <= ?", endTimestamp)
		}
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	// 查询汇总
	err := db.Select(`
		COALESCE(SUM(CASE WHEN income_type = 1 THEN amount END),0) AS income_total,
		COALESCE(SUM(CASE WHEN income_type = 2 THEN amount END),0) AS expense_total
	`).Scan(&summary).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return summary, err
	}

	return summary, nil
}

// 获取收入分类汇总
func GetIncomeCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeIncome, error) {
	var results []dto.TradeTypeIncome
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)
	layout := "2006-01-02"

	// 时间过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp := t.Unix()
			db = db.Where("trade_time >= ?", startTimestamp)
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp := endOfDay.Unix()
			db = db.Where("trade_time <= ?", endTimestamp)
		}
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	// 查询收入分类汇总
	err := db.
		Select("trade_type, COALESCE(SUM(amount),0) AS income_total").
		Where("income_type = ?", 1).
		Group("trade_type").
		Having("SUM(amount) > 0").
		Scan(&results).Error

	return results, err
}

// 获取支出分类汇总
func GetExpenseCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeExpense, error) {
	var results []dto.TradeTypeExpense
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)
	layout := "2006-01-02"

	// 时间过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp := t.Unix()
			db = db.Where("trade_time >= ?", startTimestamp)
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp := endOfDay.Unix()
			db = db.Where("trade_time <= ?", endTimestamp)
		}
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	// 查询支出分类汇总
	err := db.
		Select("trade_type, COALESCE(SUM(amount),0) AS expense_total").
		Where("income_type = ?", 2).
		Group("trade_type").
		Having("SUM(amount) > 0").
		Scan(&results).Error

	return results, err
}

// 获取收入账户分类汇总
func GetIncomeAccountCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.PaymentMethodIncome, error) {
	var results []dto.PaymentMethodIncome
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)
	layout := "2006-01-02"

	// 时间过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp := t.Unix()
			db = db.Where("trade_time >= ?", startTimestamp)
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp := endOfDay.Unix()
			db = db.Where("trade_time <= ?", endTimestamp)
		}
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	// 查询收入账户汇总
	err := db.
		Select("payment_method, COALESCE(SUM(amount),0) AS amount").
		Where("income_type = ?", 1).
		Group("payment_method").
		Having("SUM(amount) > 0").
		Scan(&results).Error

	return results, err
}

// 获取支出账户分类汇总
func GetExpenseAccountCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.PaymentMethodExpense, error) {
	var results []dto.PaymentMethodExpense
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)
	layout := "2006-01-02"

	// 时间过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp := t.Unix()
			db = db.Where("trade_time >= ?", startTimestamp)
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp := endOfDay.Unix()
			db = db.Where("trade_time <= ?", endTimestamp)
		}
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	// 查询支出账户汇总
	err := db.
		Select("payment_method, COALESCE(SUM(amount),0) AS amount").
		Where("income_type = ?", 2).
		Group("payment_method").
		Having("SUM(amount) > 0").
		Scan(&results).Error

	return results, err
}

// 查询账户收支趋势数据
func GetAccountBalanceTrend(userID uint, req dto.GetStatisticsRequest) ([]dto.IncomeTypeMonth, error) {
	layout := "2006-01-02"
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	var startTimestamp, endTimestamp int64
	now := time.Now()

	// 结束时间
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp = endOfDay.Unix()
		}
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	// 开始时间
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp = t.Unix()
		}
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	// 其他过滤条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	var results []dto.IncomeTypeMonth
	err := db.
		Select(`
			income_type, 
			strftime('%Y-%m', datetime(trade_time, 'unixepoch')) AS month, 
			COALESCE(SUM(amount),0) AS amount
		`).
		Where("trade_time >= ? AND trade_time <= ?", startTimestamp, endTimestamp).
		Group("income_type, month").
		Order("income_type, month").
		Scan(&results).Error

	return results, err
}

// 查询收入分类趋势数据
func GetIncomeCategoryTrend(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeMonthIncome, error) {
	layout := "2006-01-02"
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	var startTimestamp, endTimestamp int64
	now := time.Now()

	// 结束时间
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp = endOfDay.Unix()
		}
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	// 开始时间
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp = t.Unix()
		}
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	// 其他过滤条件
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	var results []dto.TradeTypeMonthIncome
	err := db.
		Select(`
			trade_type, 
			strftime('%Y-%m', datetime(trade_time, 'unixepoch')) AS month, 
			COALESCE(SUM(amount),0) AS income
		`).
		Where("income_type = ?", 1).
		Where("trade_time >= ? AND trade_time <= ?", startTimestamp, endTimestamp).
		Group("trade_type, month").
		Order("trade_type, month").
		Scan(&results).Error

	return results, err
}

// 查询支出分类趋势
func GetExpenseCategoryTrend(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeMonthExpense, error) {
	layout := "2006-01-02"
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	var startTimestamp, endTimestamp int64
	now := time.Now()

	// 结束时间
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp = endOfDay.Unix()
		}
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	// 开始时间
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp = t.Unix()
		}
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	// 其他过滤条件
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	var results []dto.TradeTypeMonthExpense
	err := db.
		Select(`
			trade_type, 
			strftime('%Y-%m', datetime(trade_time, 'unixepoch')) AS month, 
			COALESCE(SUM(amount),0) AS expense
		`).
		Where("income_type = ?", 2).
		Where("trade_time >= ? AND trade_time <= ?", startTimestamp, endTimestamp).
		Group("trade_type, month").
		Order("trade_type, month").
		Scan(&results).Error

	return results, err
}

// 查询收入账户趋势
func GetIncomeAccountTrend(userID uint, req dto.GetStatisticsRequest) ([]dto.PaymentMethodMonthIncome, error) {
	layout := "2006-01-02"
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	var startTimestamp, endTimestamp int64
	now := time.Now()

	// 结束时间
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp = endOfDay.Unix()
		}
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	// 开始时间
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp = t.Unix()
		}
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	// 其他过滤条件
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}

	var results []dto.PaymentMethodMonthIncome
	err := db.
		Select(`
			payment_method,
			strftime('%Y-%m', datetime(trade_time, 'unixepoch')) AS month,
			COALESCE(SUM(amount),0) AS income
		`).
		Where("income_type = ?", 1).
		Where("trade_time >= ? AND trade_time <= ?", startTimestamp, endTimestamp).
		Group("payment_method, month").
		Order("payment_method, month").
		Scan(&results).Error

	return results, err
}

func GetExpenseAccountTrend(userID uint, req dto.GetStatisticsRequest) ([]dto.ExpenseAccountMonth, int64, int64, error) {
	layout := "2006-01-02"
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	// 时间范围
	var startTimestamp, endTimestamp int64
	now := time.Now()

	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		if err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endTimestamp = endOfDay.Unix()
		}
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		if err == nil {
			startTimestamp = t.Unix()
		}
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}
	// 筛选条件
	if req.IncomeType != nil {
		db = db.Where("income_type = ?", *req.IncomeType)
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		db = db.Where("counterparty IN ?", *req.Counterpartys)
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		db = db.Where("payment_method IN ?", *req.PaymentMethod)
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		db = db.Where("trade_type IN ?", *req.TradeTypes)
	}
	var results []dto.ExpenseAccountMonth
	err := db.
		Select(`
			payment_method, 
			strftime('%Y-%m', datetime(trade_time, 'unixepoch')) AS month, 
			COALESCE(SUM(amount),0) AS expense
		`).
		Where("income_type = ?", 2). // 支出
		Where("trade_time >= ? AND trade_time <= ?", startTimestamp, endTimestamp).
		Group("payment_method, month").
		Order("payment_method, month").
		Scan(&results).Error
	if err != nil {
		return nil, 0, 0, err
	}

	return results, startTimestamp, endTimestamp, nil
}
