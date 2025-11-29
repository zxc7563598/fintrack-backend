package dto

// 获取交易列表请求体
type GetBillListRequest struct {
	StartFormattedDate *string   `json:"start_formatted_date"` // 开始日期
	EndFormattedDate   *string   `json:"end_formatted_date"`   // 结束日期
	Search             *string   `json:"search"`               // 搜索内容
	IncomeType         *int      `json:"income_type"`          // 收支类型
	Page               *int      `json:"page"`                 // 页码
	ItemsPerPage       *int      `json:"items_per_page"`       // 每页条数
	SortKey            *string   `json:"sort_key"`             // 排序字段
	SortOrder          *string   `json:"sort_order"`           // 排序顺序
	PaymentMethod      *[]string `json:"payment_method"`       // 账户
	Counterpartys      *[]string `json:"counterpartys"`        // 交易平台
	TradeTypes         *[]string `json:"trade_types"`          // 交易分类
}

// 单条账单记录
type BillListItem struct {
	ID            uint    `json:"id"`
	TradeTime     int64   `json:"trade_time"`
	TradeType     string  `json:"trade_type"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	ProductName   string  `json:"product_name"`
	IncomeType    uint8   `json:"income_type"`
	Remark        string  `json:"remark"`
}

// 获取交易列表响应体
type GetBillListResponse struct {
	Total int64          `json:"total"`
	Data  []BillListItem `json:"data"`
}

// 获取账单信息请求体
type GetBillInfoRequest struct {
	ID uint `json:"id" binding:"required"` // 账单ID
}

// 返回的账单信息结构
type BillInfoItem struct {
	ID              uint    `json:"id"`
	UserID          uint    `json:"user_id"`
	TradeNo         string  `json:"trade_no"`
	MerchantOrderNo string  `json:"merchant_order_no"`
	Platform        uint8   `json:"platform"`
	IncomeType      uint8   `json:"income_type"`
	TradeType       string  `json:"trade_type"`
	ProductName     string  `json:"product_name"`
	Counterparty    string  `json:"counterparty"`
	PaymentMethod   string  `json:"payment_method"`
	Amount          float64 `json:"amount"`
	TradeStatus     string  `json:"trade_status"`
	TradeTime       int64   `json:"trade_time"`
	Remark          string  `json:"remark"`
}

// 获取账单信息响应体
type GetBillInfoResponse struct {
	TradeTypes    []string     `json:"trade_types"`
	Counterpartys []string     `json:"counterpartys"`
	PaymentMethod []string     `json:"payment_method"`
	Data          BillInfoItem `json:"data"`
}

// 获取账单日历请求体
type GetBillCalendarRequest struct {
	StartAt string `json:"start_at" binding:"required"`
	EndAt   string `json:"end_at" binding:"required"`
}

// 每日汇总结构
type BillDailySummary struct {
	Date    string  `json:"date"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

// 响应体
type GetBillCalendarResponse struct {
	Data []BillDailySummary `json:"data"`
}

// 存储交易信息请求体
type StoreBillRecordRequest struct {
	ID            uint    `json:"id"`                                // ID，修改透传，添加为0
	Platform      uint8   `json:"platform" binding:"required"`       // 交易平台
	IncomeType    uint8   `json:"income_type" binding:"required"`    // 收支类型
	TradeType     string  `json:"trade_type" binding:"required"`     // 交易类型
	ProductName   string  `json:"product_name" binding:"required"`   // 交易名称
	Counterparty  string  `json:"counterparty" binding:"required"`   // 商户名称
	PaymentMethod string  `json:"payment_method" binding:"required"` // 支付方式
	Amount        float64 `json:"amount" binding:"required"`         // 金额
	TradeTime     string  `json:"trade_time" binding:"required"`     // 交易时间
	Remark        string  `json:"remark"`                            // 备注
}

// 响应体（这里为空，保持统一结构）
type StoreBillRecordResponse struct{}

// 删除交易信息请求体
type DeleteBillRecordRequest struct {
	ID uint `json:"id" binding:"required"`
}

// 响应体（空，保持统一）
type DeleteBillRecordResponse struct{}

// 账单导出请求体
type ExportBillRequest struct {
	StartFormattedDate *string   `json:"start_formatted_date"`
	EndFormattedDate   *string   `json:"end_formatted_date"`
	IncomeType         *int      `json:"income_type"`
	PaymentMethod      *[]string `json:"payment_method"`
	Counterpartys      *[]string `json:"counterpartys"`
	TradeTypes         *[]string `json:"trade_types"`
}

// 导出账单响应（直接返回 CSV 字节流，这里可留空）
type ExportBillResponse struct {
	Data []byte
}

// AI
