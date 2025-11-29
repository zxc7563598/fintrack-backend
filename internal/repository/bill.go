package repository

import (
	"fmt"
	"time"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/pkg/config"
)

// 查询账单列表
func GetBillList(userID uint, req *dto.GetBillListRequest) ([]dto.BillListItem, int64, error) {
	layout := "2006-01-02"
	var records []dto.BillListItem
	var total int64

	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	// 时间范围
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local); err == nil {
			db = db.Where("trade_time >= ?", t.Unix())
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local); err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			db = db.Where("trade_time <= ?", endOfDay.Unix())
		}
	}

	// 搜索
	if req.Search != nil && *req.Search != "" {
		like := fmt.Sprintf("%%%s%%", *req.Search)
		db = db.Where(
			config.DB.Where("product_name LIKE ?", like).
				Or("counterparty LIKE ?", like).
				Or("remark LIKE ?", like).
				Or("trade_no LIKE ?", like).
				Or("merchant_order_no LIKE ?", like),
		)
	}

	// 条件过滤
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

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 排序
	sortKey := "trade_time"
	if req.SortKey != nil && *req.SortKey != "" {
		sortKey = *req.SortKey
	}
	sortOrder := "desc"
	if req.SortOrder != nil && (*req.SortOrder == "asc" || *req.SortOrder == "desc") {
		sortOrder = *req.SortOrder
	}
	db = db.Order(fmt.Sprintf("%s %s", sortKey, sortOrder))

	// 分页
	page := 1
	if req.Page != nil && *req.Page > 0 {
		page = *req.Page
	}
	itemsPerPage := 20
	if req.ItemsPerPage != nil && *req.ItemsPerPage > 0 {
		itemsPerPage = *req.ItemsPerPage
	}
	db = db.Offset((page - 1) * itemsPerPage).Limit(itemsPerPage)

	if err := db.Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// 查询账单信息
func GetBillInfo(userID, billID uint) (dto.GetBillInfoResponse, error) {
	var tradeTypes []string
	if err := config.DB.Model(&model.BillRecord{}).
		Distinct("trade_type").
		Where("user_id = ?", userID).
		Pluck("trade_type", &tradeTypes).Error; err != nil {
		return dto.GetBillInfoResponse{}, err
	}

	var counterpartys []string
	if err := config.DB.Model(&model.BillRecord{}).
		Distinct("counterparty").
		Where("user_id = ?", userID).
		Pluck("counterparty", &counterpartys).Error; err != nil {
		return dto.GetBillInfoResponse{}, err
	}

	var paymentMethod []string
	if err := config.DB.Model(&model.BillRecord{}).
		Distinct("payment_method").
		Where("user_id = ?", userID).
		Pluck("payment_method", &paymentMethod).Error; err != nil {
		return dto.GetBillInfoResponse{}, err
	}

	var bill dto.BillInfoItem
	if billID > 0 {
		if err := config.DB.Model(&model.BillRecord{}).
			Where("id = ? AND user_id = ?", billID, userID).
			First(&bill).Error; err != nil {
			return dto.GetBillInfoResponse{}, err
		}
	}

	return dto.GetBillInfoResponse{
		TradeTypes:    tradeTypes,
		Counterpartys: counterpartys,
		PaymentMethod: paymentMethod,
		Data:          bill,
	}, nil
}

// 获取账单日历统计
func GetBillCalendar(userID uint, startUnix, endUnix int64) ([]dto.BillDailySummary, error) {
	var records []model.BillRecord
	if err := config.DB.Where("user_id = ? AND trade_time BETWEEN ? AND ?", userID, startUnix, endUnix).
		Find(&records).Error; err != nil {
		return nil, err
	}

	// 初始化 map[日期]BillDailySummary
	start := time.Unix(startUnix, 0)
	end := time.Unix(endUnix, 0)
	resultMap := make(map[string]*dto.BillDailySummary)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		resultMap[dayStr] = &dto.BillDailySummary{
			Date:    dayStr,
			Income:  0,
			Expense: 0,
		}
	}

	// 累加收入支出
	for _, r := range records {
		day := time.Unix(r.TradeTime, 0).Format("2006-01-02")
		if summary, ok := resultMap[day]; ok {
			switch r.IncomeType {
			case 1: // 收入
				summary.Income += r.Amount
			case 2: // 支出
				summary.Expense += r.Amount
			}
		}
	}

	// 转换为数组并按日期排序
	var result []dto.BillDailySummary
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		result = append(result, *resultMap[dayStr])
	}

	return result, nil
}

// 创建交易记录
func CreateBillRecord(bill *model.BillRecord) error {
	return config.DB.Create(bill).Error
}

// 更新交易记录
func UpdateBillRecord(billID, userID uint, bill *model.BillRecord) error {
	return config.DB.Model(&model.BillRecord{}).
		Where("id = ? AND user_id = ?", billID, userID).
		Updates(bill).Error
}

// 删除交易记录
func DeleteBillRecord(billID, userID uint) error {
	return config.DB.Where("id = ? AND user_id = ?", billID, userID).Delete(&model.BillRecord{}).Error
}

// 查询导出账单数据
func ExportBillRecords(userID uint, filters map[string]any) ([]model.BillRecord, error) {
	var records []model.BillRecord
	db := config.DB.Model(&model.BillRecord{}).Where("user_id = ?", userID)

	// 条件过滤
	if start, ok := filters["start_unix"]; ok {
		db = db.Where("trade_time >= ?", start)
	}
	if end, ok := filters["end_unix"]; ok {
		db = db.Where("trade_time <= ?", end)
	}
	if incomeType, ok := filters["income_type"]; ok {
		db = db.Where("income_type = ?", incomeType)
	}
	if paymentMethods, ok := filters["payment_method"]; ok {
		db = db.Where("payment_method IN ?", paymentMethods)
	}
	if counterpartys, ok := filters["counterparty"]; ok {
		db = db.Where("counterparty IN ?", counterpartys)
	}
	if tradeTypes, ok := filters["trade_type"]; ok {
		db = db.Where("trade_type IN ?", tradeTypes)
	}

	// 排序
	db = db.Order("trade_time desc")

	err := db.Find(&records).Error
	return records, err
}

// AI
func GetUserPaymentMethod(userID uint) ([]string, error) {
	var methods []string
	err := config.DB.Model(&model.BillRecord{}).
		Where("user_id = ?", userID).
		Where("payment_method <> ''").
		Distinct().
		Pluck("payment_method", &methods).Error

	if err != nil {
		return nil, err
	}
	return methods, nil
}
