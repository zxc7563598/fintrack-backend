package repository

import (
	"time"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/pkg/config"
)

// 聚合查询总收入、总支出、总笔数
func GetAggregatedBill(userID uint) (*dto.AggregatedResult, error) {
	var agg dto.AggregatedResult
	err := config.DB.Model(&model.BillRecord{}).
		Where("user_id = ?", userID).
		Select(`SUM(CASE WHEN income_type = 1 THEN amount ELSE 0 END) as income,
                SUM(CASE WHEN income_type = 2 THEN amount ELSE 0 END) as expense,
                COUNT(*) as count`).
		Scan(&agg).Error
	if err != nil {
		return nil, err
	}
	return &agg, nil
}

// 获取最新一条账单时间
func GetLastBillTime(userID uint) (int64, error) {
	var times []int64
	err := config.DB.Model(&model.BillRecord{}).
		Where("user_id = ?", userID).
		Order("trade_time DESC").
		Limit(1).Pluck("trade_time", &times).Error
	if err != nil || len(times) == 0 {
		return 0, err
	}
	return times[0], nil
}

// 获取最近12个月及之后的所有账单
func GetBillRecordsFrom(userID uint, startTime time.Time) ([]model.BillRecord, error) {
	var records []model.BillRecord
	err := config.DB.Where("user_id = ? AND trade_time >= ?", userID, startTime.Unix()).
		Find(&records).Error
	return records, err
}
