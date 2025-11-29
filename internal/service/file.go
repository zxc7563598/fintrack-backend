package service

import (
	"errors"
	"fmt"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/internal/repository"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"
)

func UploadAlipayCSV(fileHeader *multipart.FileHeader) (string, error) {
	// 保存文件
	saveDir := helpers.GetDataPath("data", "uploads")
	dst, err := repository.SaveAlipayCSVFile(fileHeader, saveDir)
	if err != nil {
		return "", err
	}

	// 读取 CSV
	records, err := helpers.ReadCSV(dst)
	if err != nil {
		return "", err
	}

	csv, err := helpers.ParseAlipayCSV(records)
	if err != nil {
		return "", err
	}

	// 验证数据
	if csv.Name == "" ||
		csv.AlipayAccount == "" ||
		csv.StartTime == "" ||
		csv.EndTime == "" ||
		csv.TradeType == "" ||
		csv.ExportTime == "" ||
		csv.TotalCount == 0 {
		return "", errors.New("CSV内容不完整")
	}

	return dst, nil
}

func UploadAlipayZIP(fileHeader *multipart.FileHeader, zipSalt string) (string, error) {
	saveDir := helpers.GetDataPath("data", "uploads")
	zipPath, err := repository.SaveAlipayZIPFile(fileHeader, saveDir)
	if err != nil {
		return "", err
	}

	if zipSalt == "" {
		password, err := helpers.CrackZipPassword(zipPath)
		if err != nil {
			return "", errors.New("无法破解 ZIP 密码")
		}
		zipSalt = password
	}

	extractedFilePath, err := helpers.UnzipWithPassword(zipPath, zipSalt)
	if err != nil {
		return "", errors.New("ZIP 解压失败")
	}

	csvPath, err := helpers.ConvertCSVGBKToUTF8(extractedFilePath)
	if err != nil {
		return "", errors.New("CSV 转码失败")
	}

	return csvPath, nil
}

func UploadWeChatXLSX(fileHeader *multipart.FileHeader) (string, error) {
	saveDir := helpers.GetDataPath("data", "uploads")
	dst, err := repository.SaveWeChatXLSXFile(fileHeader, saveDir)
	if err != nil {
		return "", err
	}

	records, err := helpers.ReadXLSX(dst)
	if err != nil {
		return "", err
	}

	xlsx, err := helpers.ParseWeChatXLSX(records)
	if err != nil {
		return "", err
	}

	if xlsx.Nickname == "" ||
		xlsx.StartTime == "" ||
		xlsx.EndTime == "" ||
		xlsx.ExportType == "" ||
		xlsx.ExportTime == "" ||
		xlsx.TotalRecords == 0 {
		return "", errors.New("XLSX 内容不完整")
	}

	return dst, nil
}

func UploadWeChatZIP(fileHeader *multipart.FileHeader, zipSalt string) (string, error) {
	saveDir := helpers.GetDataPath("data", "uploads")
	zipPath, err := repository.SaveWeChatZIPFile(fileHeader, saveDir)
	if err != nil {
		return "", err
	}

	if zipSalt == "" {
		password, err := helpers.CrackZipPassword(zipPath)
		if err != nil {
			return "", errors.New("无法破解 ZIP 密码")
		}
		zipSalt = password
	}

	path, err := helpers.UnzipWithPassword(zipPath, zipSalt)
	if err != nil {
		return "", errors.New("ZIP 解压失败")
	}

	return path, nil
}

func UploadCustomCSV(fileHeader *multipart.FileHeader) (string, error) {
	saveDir := helpers.GetDataPath("data", "uploads")
	return repository.SaveCustomCSVFile(fileHeader, saveDir)
}

func GetAlipayCSVOverview(path string) (*dto.GetAlipayCSVOverviewResponse, error) {
	records, err := repository.GetAlipayCSVRecords(path)
	if err != nil {
		return nil, err
	}

	csv, err := helpers.ParseAlipayCSV(records)
	if err != nil {
		return nil, err
	}

	resp := &dto.GetAlipayCSVOverviewResponse{
		Name:          csv.Name,
		AlipayAccount: csv.AlipayAccount,
		StartTime:     csv.StartTime,
		EndTime:       csv.EndTime,
		TradeType:     csv.TradeType,
		ExportTime:    csv.ExportTime,
		TotalCount:    csv.TotalCount,
		IncomeCount:   csv.IncomeCount,
		IncomeAmount:  csv.IncomeAmount,
		ExpenseCount:  csv.ExpenseCount,
		ExpenseAmount: csv.ExpenseAmount,
		NoneCount:     csv.NoneCount,
		NoneAmount:    csv.NoneAmount,
	}

	return resp, nil
}

func GetWeChatXLSXOverview(path string) (*dto.GetWeChatXLSXOverviewResponse, error) {
	records, err := repository.GetWeChatXLSXRecords(path)
	if err != nil {
		return nil, err
	}

	xlsx, err := helpers.ParseWeChatXLSX(records)
	if err != nil {
		return nil, err
	}

	resp := &dto.GetWeChatXLSXOverviewResponse{
		Nickname:      xlsx.Nickname,
		StartTime:     xlsx.StartTime,
		EndTime:       xlsx.EndTime,
		ExportType:    xlsx.ExportType,
		ExportTime:    xlsx.ExportTime,
		TotalRecords:  xlsx.TotalRecords,
		IncomeCount:   xlsx.IncomeCount,
		IncomeAmount:  xlsx.IncomeAmount,
		ExpenseCount:  xlsx.ExpenseCount,
		ExpenseAmount: xlsx.ExpenseAmount,
		NeutralCount:  xlsx.NeutralCount,
		NeutralAmount: xlsx.NeutralAmount,
	}

	return resp, nil
}

func GetCustomCSVOverview(path string) (*dto.GetCustomCSVOverviewResponse, error) {
	records, err := repository.GetCustomCSVRecords(path)
	if err != nil {
		return nil, err
	}

	csv, err := helpers.ParseCustomCSV(records)
	if err != nil {
		return nil, err
	}

	resp := &dto.GetCustomCSVOverviewResponse{
		StartTime:     csv.StartTime,
		EndTime:       csv.EndTime,
		TotalCount:    csv.TotalCount,
		IncomeCount:   csv.IncomeCount,
		IncomeAmount:  fmt.Sprintf("%.2f", csv.IncomeAmount),
		ExpenseCount:  csv.ExpenseCount,
		ExpenseAmount: fmt.Sprintf("%.2f", csv.ExpenseAmount),
		NoneCount:     csv.NoneCount,
		NoneAmount:    fmt.Sprintf("%.2f", csv.NoneAmount),
	}

	return resp, nil
}

func StoreAlipayCSV(path string, userID uint) error {
	layout := "2006-1-2 15:04:05"
	records, err := helpers.ReadCSV(path)
	if err != nil {
		return err
	}
	if len(records) <= 23 {
		return nil // 或者返回自定义错误：数据不足
	}

	var bills []model.BillRecord
	for i := 23; i < len(records); i++ {
		row := records[i]
		if len(row) < 12 {
			continue
		}

		for i := range row {
			row[i] = strings.TrimSpace(row[i])
		}

		t, err := time.ParseInLocation(layout, row[0], time.Local)
		if err != nil {
			continue
		}

		amount, err := strconv.ParseFloat(row[6], 64)
		if err != nil {
			continue
		}

		paymentMethod := row[7]
		if paymentMethod == "" {
			paymentMethod = "未知"
		}

		bill := model.BillRecord{
			UserID:          userID,
			TradeNo:         row[9],
			MerchantOrderNo: row[10],
			Platform:        uint8(model.PlatformAlipay),
			IncomeType:      model.IncomeTypeFromString(row[5]),
			TradeType:       row[1],
			ProductName:     row[4],
			Counterparty:    row[2],
			PaymentMethod:   paymentMethod,
			Amount:          amount,
			TradeStatus:     row[8],
			TradeTime:       t.Unix(),
			Remark:          row[11],
		}
		bills = append(bills, bill)
	}

	return repository.SaveAlipayBillRecords(bills)
}

func StoreWechatXLSX(path string, userID uint) error {
	layout := "2006-1-2 15:04:05"
	records, err := helpers.ReadXLSX(path)
	if err != nil {
		return err
	}
	if len(records) <= 17 {
		return nil // 或返回自定义错误：数据不足
	}

	var bills []model.BillRecord
	for i := 17; i < len(records); i++ {
		row := records[i]
		if len(row) < 11 {
			continue
		}

		for i := range row {
			row[i] = strings.TrimSpace(row[i])
		}

		t, err := time.ParseInLocation(layout, row[0], time.Local)
		if err != nil {
			continue
		}

		amount, err := helpers.ParseAmount(row[5])
		if err != nil {
			continue
		}

		paymentMethod := row[6]
		if paymentMethod == "" {
			paymentMethod = "未知"
		}

		bill := model.BillRecord{
			UserID:          userID,
			TradeNo:         row[8],
			MerchantOrderNo: row[9],
			Platform:        uint8(model.PlatformWechat),
			IncomeType:      model.IncomeTypeFromString(row[4]),
			TradeType:       row[1],
			ProductName:     row[3],
			Counterparty:    row[2],
			PaymentMethod:   paymentMethod,
			Amount:          amount,
			TradeStatus:     row[7],
			TradeTime:       t.Unix(),
			Remark:          row[10],
		}
		bills = append(bills, bill)
	}

	return repository.SaveWechatBillRecords(bills)
}

func StoreCustomCSV(path string, userID uint) error {
	records, err := helpers.ReadCSV(path)
	if err != nil {
		return err
	}
	if len(records) <= 1 {
		return nil // 或自定义错误：数据不足
	}

	validPlatforms := map[string]bool{"微信": true, "支付宝": true, "银行卡": true, "其他": true}
	validTypes := map[string]bool{"收入": true, "支出": true, "不计收支": true, "未知": true}

	var customLayouts = []string{
		"2006/1/2 15:04",
		"2006/1/2 15:04:05",
		"2006/01/02 15:04",
		"2006/01/02 15:04:05",
	}
	var bills []model.BillRecord
	for i := 1; i < len(records); i++ {
		row := records[i]
		for j := range row {
			row[j] = strings.TrimSpace(row[j])
		}

		platform, typ := row[0], row[1]
		amountStr, timeStr := row[6], row[7]
		amount, _ := strconv.ParseFloat(strings.ReplaceAll(amountStr, ",", ""), 64)

		var t time.Time
		timeValid := false
		for _, layout := range customLayouts {
			if tt, err := time.ParseInLocation(layout, timeStr, time.Local); err == nil {
				t = tt
				timeValid = true
				break
			}
		}

		if !validPlatforms[platform] || !validTypes[typ] || amount <= 0 || !timeValid {
			continue
		}

		if row[9] == "" {
			row[9] = uuid.NewString()
		}
		if row[10] == "" {
			row[10] = uuid.NewString()
		}

		bill := model.BillRecord{
			UserID:          userID,
			TradeNo:         row[9],
			MerchantOrderNo: row[10],
			Platform:        model.PlatformFromString(platform),
			IncomeType:      model.IncomeTypeFromString(typ),
			TradeType:       row[2],
			ProductName:     row[3],
			Counterparty:    row[4],
			PaymentMethod:   row[5],
			Amount:          amount,
			TradeStatus:     "交易成功",
			TradeTime:       t.Unix(),
			Remark:          row[8],
		}

		bills = append(bills, bill)
	}

	return repository.SaveCustomBillRecords(bills)
}
