package service

import (
	"time"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/repository"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"
)

func AccountBalanceCategory(userID uint, req dto.GetStatisticsRequest) (dto.AmountSummary, error) {
	// 这里可以加额外业务逻辑，例如权限校验、缓存等
	return repository.GetAccountBalanceCategory(userID, req)
}

// 获取收入分类
func IncomeCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeIncome, error) {
	// 可以在这里加额外业务逻辑，例如缓存或权限校验
	return repository.GetIncomeCategory(userID, req)
}

// 获取支出分类
func ExpenseCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.TradeTypeExpense, error) {
	// 可以在这里加业务逻辑，如缓存或权限校验
	return repository.GetExpenseCategory(userID, req)
}

// 获取收入账户分类
func IncomeAccountCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.PaymentMethodIncome, error) {
	// 可以在这里加业务逻辑，如缓存或权限校验
	return repository.GetIncomeAccountCategory(userID, req)
}

// 获取支出账户分类
func ExpenseAccountCategory(userID uint, req dto.GetStatisticsRequest) ([]dto.PaymentMethodExpense, error) {
	// 可在此增加业务逻辑，如缓存、权限校验等
	return repository.GetExpenseAccountCategory(userID, req)
}

// 获取账户收支趋势
func AccountBalanceTrend(userID uint, req dto.GetStatisticsRequest) ([]string, []dto.LineData, error) {
	results, err := repository.GetAccountBalanceTrend(userID, req)
	if err != nil {
		return nil, nil, err
	}

	// 确定月份列表
	var startTimestamp, endTimestamp int64
	now := time.Now()
	layout := "2006-01-02"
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

	startMonth := time.Unix(startTimestamp, 0)
	startMonth = time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, startMonth.Location())
	endMonth := time.Unix(endTimestamp, 0)
	endMonth = time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, endMonth.Location())

	months := []string{}
	for t := startMonth; !t.After(endMonth); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Format("2006-01"))
	}

	// 收集所有分类
	incomeTypeMap := map[string]struct{}{}
	for _, r := range results {
		incomeTypeMap[r.IncomeType] = struct{}{}
	}
	incomeType := []string{}
	for k := range incomeTypeMap {
		incomeType = append(incomeType, k)
	}

	// 构建 map[tradeType][month]float64，并填充0
	dataMap := map[string]map[string]helpers.Money{}
	for _, account := range incomeType {
		dataMap[account] = map[string]helpers.Money{}
		for _, m := range months {
			dataMap[account][m] = 0
		}
	}
	for _, r := range results {
		dataMap[r.IncomeType][r.Month] = helpers.Money(r.Amount)
	}

	// 构建前端折线图格式
	lineData := []dto.LineData{}
	for _, account := range incomeType {
		row := dto.LineData{IncomeType: account, Data: []helpers.Money{}}
		for _, m := range months {
			row.Data = append(row.Data, dataMap[account][m])
		}
		lineData = append(lineData, row)
	}

	return months, lineData, nil
}

// 获取收入分类趋势
func IncomeCategoryTrend(userID uint, req dto.GetStatisticsRequest) ([]string, []dto.TradeLineData, error) {
	results, err := repository.GetIncomeCategoryTrend(userID, req)
	if err != nil {
		return nil, nil, err
	}

	// 构建月份列表
	var startTimestamp, endTimestamp int64
	now := time.Now()
	layout := "2006-01-02"
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		endTimestamp = endOfDay.Unix()
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		startTimestamp = t.Unix()
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	startMonth := time.Unix(startTimestamp, 0)
	startMonth = time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, startMonth.Location())
	endMonth := time.Unix(endTimestamp, 0)
	endMonth = time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, endMonth.Location())

	months := []string{}
	for t := startMonth; !t.After(endMonth); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Format("2006-01"))
	}

	// 收集所有 trade_type
	tradeTypeMap := map[string]struct{}{}
	for _, r := range results {
		tradeTypeMap[r.TradeType] = struct{}{}
	}
	tradeTypes := []string{}
	for k := range tradeTypeMap {
		tradeTypes = append(tradeTypes, k)
	}

	// 构建 map[tradeType][month]float64，并填充0
	dataMap := map[string]map[string]helpers.Money{}
	for _, trade := range tradeTypes {
		dataMap[trade] = map[string]helpers.Money{}
		for _, m := range months {
			dataMap[trade][m] = 0
		}
	}
	for _, r := range results {
		dataMap[r.TradeType][r.Month] = r.Income
	}

	// 构建前端折线图格式
	lineData := []dto.TradeLineData{}
	for _, trade := range tradeTypes {
		row := dto.TradeLineData{TradeType: trade, Data: []helpers.Money{}}
		for _, m := range months {
			row.Data = append(row.Data, dataMap[trade][m])
		}
		lineData = append(lineData, row)
	}

	return months, lineData, nil
}

// 获取支出分类趋势
func ExpenseCategoryTrend(userID uint, req dto.GetStatisticsRequest) ([]string, []dto.TradeLineData, error) {
	results, err := repository.GetExpenseCategoryTrend(userID, req)
	if err != nil {
		return nil, nil, err
	}

	// 构建月份列表
	var startTimestamp, endTimestamp int64
	now := time.Now()
	layout := "2006-01-02"

	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		endTimestamp = endOfDay.Unix()
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		startTimestamp = t.Unix()
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	startMonth := time.Unix(startTimestamp, 0)
	startMonth = time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, startMonth.Location())
	endMonth := time.Unix(endTimestamp, 0)
	endMonth = time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, endMonth.Location())

	months := []string{}
	for t := startMonth; !t.After(endMonth); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Format("2006-01"))
	}

	// 收集所有 trade_type
	tradeTypeMap := map[string]struct{}{}
	for _, r := range results {
		tradeTypeMap[r.TradeType] = struct{}{}
	}
	tradeTypes := []string{}
	for k := range tradeTypeMap {
		tradeTypes = append(tradeTypes, k)
	}

	// 构建 map[tradeType][month]float64，并填充0
	dataMap := map[string]map[string]helpers.Money{}
	for _, trade := range tradeTypes {
		dataMap[trade] = map[string]helpers.Money{}
		for _, m := range months {
			dataMap[trade][m] = 0
		}
	}
	for _, r := range results {
		dataMap[r.TradeType][r.Month] = r.Expense
	}

	// 构建前端折线图格式
	lineData := []dto.TradeLineData{}
	for _, trade := range tradeTypes {
		row := dto.TradeLineData{TradeType: trade, Data: []helpers.Money{}}
		for _, m := range months {
			row.Data = append(row.Data, dataMap[trade][m])
		}
		lineData = append(lineData, row)
	}

	return months, lineData, nil
}

// 获取收入账户趋势
func IncomeAccountTrend(userID uint, req dto.GetStatisticsRequest) ([]string, []dto.PaymentMethodLineData, error) {
	results, err := repository.GetIncomeAccountTrend(userID, req)
	if err != nil {
		return nil, nil, err
	}

	// 构建月份列表
	var startTimestamp, endTimestamp int64
	now := time.Now()
	layout := "2006-01-02"

	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local)
		endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		endTimestamp = endOfDay.Unix()
	} else {
		currentYear, currentMonth, _ := now.Date()
		location := now.Location()
		firstOfNextMonth := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, location)
		endTimestamp = firstOfNextMonth.Add(-time.Second).Unix()
	}

	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		t, _ := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local)
		startTimestamp = t.Unix()
	} else {
		startYear, startMonth, _ := now.AddDate(0, -11, 0).Date()
		location := now.Location()
		startTimestamp = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, location).Unix()
	}

	startMonth := time.Unix(startTimestamp, 0)
	startMonth = time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, startMonth.Location())
	endMonth := time.Unix(endTimestamp, 0)
	endMonth = time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, endMonth.Location())

	months := []string{}
	for t := startMonth; !t.After(endMonth); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Format("2006-01"))
	}

	// 收集所有 payment_method
	methodMap := map[string]struct{}{}
	for _, r := range results {
		methodMap[r.PaymentMethod] = struct{}{}
	}
	methods := []string{}
	for k := range methodMap {
		methods = append(methods, k)
	}

	// 构建 map[paymentMethod][month]float64，并填充0
	dataMap := map[string]map[string]helpers.Money{}
	for _, method := range methods {
		dataMap[method] = map[string]helpers.Money{}
		for _, m := range months {
			dataMap[method][m] = 0
		}
	}
	for _, r := range results {
		dataMap[r.PaymentMethod][r.Month] = r.Income
	}

	// 构建前端折线图格式
	lineData := []dto.PaymentMethodLineData{}
	for _, method := range methods {
		row := dto.PaymentMethodLineData{PaymentMethod: method, Data: []helpers.Money{}}
		for _, m := range months {
			row.Data = append(row.Data, dataMap[method][m])
		}
		lineData = append(lineData, row)
	}

	return months, lineData, nil
}

func ExpenseAccountTrend(userID uint, req dto.GetStatisticsRequest) (months []string, lineData []dto.ExpenseAccountLine, err error) {
	results, startTimestamp, endTimestamp, err := repository.GetExpenseAccountTrend(userID, req)
	if err != nil {
		return nil, nil, err
	}

	// 确定月份列表
	layoutMonth := "2006-01"
	startMonth := time.Unix(startTimestamp, 0)
	startMonth = time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, startMonth.Location())
	endMonth := time.Unix(endTimestamp, 0)
	endMonth = time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, endMonth.Location())

	for t := startMonth; !t.After(endMonth); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Format(layoutMonth))
	}

	// 收集所有 payment_method
	paymentMethodMap := map[string]struct{}{}
	for _, r := range results {
		paymentMethodMap[r.PaymentMethod] = struct{}{}
	}
	paymentMethods := []string{}
	for k := range paymentMethodMap {
		paymentMethods = append(paymentMethods, k)
	}

	// 构建 map[paymentMethod][month]float64，并填充0
	dataMap := map[string]map[string]helpers.Money{}
	for _, method := range paymentMethods {
		dataMap[method] = map[string]helpers.Money{}
		for _, m := range months {
			dataMap[method][m] = 0
		}
	}
	for _, r := range results {
		dataMap[r.PaymentMethod][r.Month] = r.Expense
	}

	// 构建前端折线图格式
	lineDataRes := []dto.ExpenseAccountLine{}
	for _, method := range paymentMethods {
		row := dto.ExpenseAccountLine{PaymentMethod: method, Data: []helpers.Money{}}
		for _, m := range months {
			row.Data = append(row.Data, dataMap[method][m])
		}
		lineDataRes = append(lineDataRes, row)
	}

	return months, lineDataRes, nil
}
