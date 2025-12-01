package model

import (
	"time"

	"gorm.io/gorm"
)

// BillRecord 账单记录表
type BillRecord struct {
	ID              uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID          uint           `gorm:"index:user_id_no_deleted_at;not null;comment:用户ID" json:"user_id"`
	TradeNo         string         `gorm:"size:255;comment:交易单号" json:"trade_no"`
	MerchantOrderNo string         `gorm:"size:255;comment:商户单号" json:"merchant_order_no"`
	Platform        uint8          `gorm:"comment:平台（支付宝、微信、银行卡、其他）" json:"platform"`
	IncomeType      uint8          `gorm:"comment:收支类型（1收入、2支出、3不记收支）" json:"income_type"`
	TradeType       string         `gorm:"size:255;comment:交易类型（分类）" json:"trade_type"`
	ProductName     string         `gorm:"size:255;comment:商品（交易名称）" json:"product_name"`
	Counterparty    string         `gorm:"size:255;comment:交易对方（商户名称）" json:"counterparty"`
	PaymentMethod   string         `gorm:"size:255;comment:交易方式（余额、银行卡）" json:"payment_method"`
	Amount          float64        `gorm:"type:decimal(10,2);comment:金额" json:"amount"`
	TradeStatus     string         `gorm:"size:255;comment:交易状态（成功、失败、关闭、退款等）" json:"trade_status"`
	TradeTime       int64          `gorm:"not null;comment:交易时间" json:"trade_time"`
	Remark          string         `gorm:"size:255;comment:备注" json:"remark"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// Platform 平台枚举
type Platform uint8

const (
	PlatformWechat Platform = 1 // 微信
	PlatformAlipay Platform = 2 // 支付宝
	PlatformBank   Platform = 3 // 银行卡
	PlatformOther  Platform = 4 // 其他
)

// 将字符串平台转换为 uint8 枚举
func PlatformFromString(s string) uint8 {
	switch s {
	case "微信":
		return uint8(PlatformWechat)
	case "支付宝":
		return uint8(PlatformAlipay)
	case "银行卡":
		return uint8(PlatformBank)
	default:
		return uint8(PlatformOther)
	}
}

// IncomeType 收支类型枚举
type IncomeType uint8

const (
	IncomeTypeIncome  IncomeType = 1 // 收入
	IncomeTypeExpense IncomeType = 2 // 支出
	IncomeTypeNone    IncomeType = 3 // 不记收支
	IncomeTypeUnknown IncomeType = 4 // 未知
)

// 将字符串收支类型转换为 uint8 枚举
func IncomeTypeFromString(s string) uint8 {
	switch s {
	case "收入":
		return uint8(IncomeTypeIncome)
	case "支出":
		return uint8(IncomeTypeExpense)
	case "不计收支":
		return uint8(IncomeTypeNone)
	default:
		return uint8(IncomeTypeUnknown)
	}
}
