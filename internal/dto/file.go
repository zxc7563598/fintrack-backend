package dto

import "mime/multipart"

type UploadAlipayCSVRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}

type UploadAlipayCSVResponse struct {
	Path string `json:"path"`
}

type UploadAlipayZIPRequest struct {
	File    *multipart.FileHeader `form:"file" binding:"required"`
	ZipSalt string                `form:"zip_salt"`
}

type UploadAlipayZIPResponse struct {
	Path string `json:"path"`
}

type UploadWeChatXLSXRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}

type UploadWeChatXLSXResponse struct {
	Path string `json:"path"`
}

type UploadWeChatZIPRequest struct {
	File    *multipart.FileHeader `form:"file" binding:"required"`
	ZipSalt string                `form:"zip_salt"`
}

type UploadWeChatZIPResponse struct {
	Path string `json:"path"`
}

type UploadCustomCSVRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}

type UploadCustomCSVResponse struct {
	Path string `json:"path"`
}

type GetAlipayCSVOverviewRequest struct {
	Path string `json:"path" binding:"required"` // CSV 文件路径
}

type GetAlipayCSVOverviewResponse struct {
	Name          string  `json:"name"`
	AlipayAccount string  `json:"alipay_account"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
	TradeType     string  `json:"trade_type"`
	ExportTime    string  `json:"export_time"`
	TotalCount    int     `json:"total_count"`
	IncomeCount   int     `json:"income_count"`
	IncomeAmount  float64 `json:"income_amount"`
	ExpenseCount  int     `json:"expense_count"`
	ExpenseAmount float64 `json:"expense_amount"`
	NoneCount     int     `json:"none_count"`
	NoneAmount    float64 `json:"none_amount"`
}

type GetWeChatXLSXOverviewRequest struct {
	Path string `json:"path" binding:"required"` // XLSX 文件路径
}

type GetWeChatXLSXOverviewResponse struct {
	Nickname      string `json:"nickname"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	ExportType    string `json:"export_type"`
	ExportTime    string `json:"export_time"`
	TotalRecords  int    `json:"total_records"`
	IncomeCount   int    `json:"income_count"`
	IncomeAmount  string `json:"income_amount"`
	ExpenseCount  int    `json:"expense_count"`
	ExpenseAmount string `json:"expense_amount"`
	NeutralCount  int    `json:"neutral_count"`
	NeutralAmount string `json:"neutral_amount"`
}

type GetCustomCSVOverviewRequest struct {
	Path string `json:"path" binding:"required"` // CSV 文件路径
}

type GetCustomCSVOverviewResponse struct {
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	TotalCount    int    `json:"total_count"`
	IncomeCount   int    `json:"income_count"`
	IncomeAmount  string `json:"income_amount"`
	ExpenseCount  int    `json:"expense_count"`
	ExpenseAmount string `json:"expense_amount"`
	NoneCount     int    `json:"none_count"`
	NoneAmount    string `json:"none_amount"`
}

type StoreAlipayCSVInfoRequest struct {
	Path string `json:"path" binding:"required"` // CSV 文件路径
}

type StoreWechatXLSXInfoRequest struct {
	Path string `json:"path" binding:"required"` // XLSX 文件路径
}

type StoreCustomCSVInfoRequest struct {
	Path string `json:"path" binding:"required"` // CSV 文件路径
}
