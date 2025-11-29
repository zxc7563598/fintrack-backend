package repository

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/pkg/config"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func SaveAlipayCSVFile(fileHeader *multipart.FileHeader, saveDir string) (string, error) {
	// 打开文件
	f, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 确保目录存在
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return "", err
	}

	// 生成随机文件名
	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".csv"
	}
	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)
	dst := filepath.Join(saveDir, newFileName)

	// 创建目标文件
	outFile, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	// GBK -> UTF-8 转换
	decoder := transform.NewReader(f, simplifiedchinese.GBK.NewDecoder())
	if _, err := io.Copy(outFile, decoder); err != nil {
		return "", err
	}

	return dst, nil
}

// SaveAlipayZIPFile 保存上传的 ZIP 文件
func SaveAlipayZIPFile(fileHeader *multipart.FileHeader, saveDir string) (string, error) {
	f, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 确保目录存在
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".zip"
	}
	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)
	dst := filepath.Join(saveDir, newFileName)

	outFile, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, f); err != nil {
		return "", err
	}

	return dst, nil
}

// SaveWeChatXLSXFile 保存上传的 XLSX 文件
func SaveWeChatXLSXFile(fileHeader *multipart.FileHeader, saveDir string) (string, error) {
	f, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".xlsx"
	}

	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)
	dst := filepath.Join(saveDir, newFileName)

	outFile, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, f); err != nil {
		return "", err
	}

	return dst, nil
}

// SaveWeChatZIPFile 保存上传的 ZIP 文件
func SaveWeChatZIPFile(fileHeader *multipart.FileHeader, saveDir string) (string, error) {
	f, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".zip"
	}

	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)
	dst := filepath.Join(saveDir, newFileName)

	outFile, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, f); err != nil {
		return "", err
	}

	return dst, nil
}

// SaveCustomCSVFile 保存上传的自定义 CSV 文件
func SaveCustomCSVFile(fileHeader *multipart.FileHeader, saveDir string) (string, error) {
	f, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".csv"
	}

	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)
	dst := filepath.Join(saveDir, newFileName)

	outFile, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, f); err != nil {
		return "", err
	}

	return dst, nil
}

// GetAlipayCSVRecords 读取 CSV 文件内容
func GetAlipayCSVRecords(path string) ([][]string, error) {
	return helpers.ReadCSV(path)
}

// GetWeChatXLSXRecords 读取 XLSX 文件内容
func GetWeChatXLSXRecords(path string) ([][]string, error) {
	return helpers.ReadXLSX(path)
}

// GetCustomCSVRecords 读取 CSV 文件内容
func GetCustomCSVRecords(path string) ([][]string, error) {
	return helpers.ReadCSV(path)
}

// SaveAlipayBillRecords 批量保存支付宝账单
func SaveAlipayBillRecords(records []model.BillRecord) error {
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, bill := range records {
		var exist model.BillRecord
		if err := tx.Where("trade_no = ?", bill.TradeNo).First(&exist).Error; err == nil {
			// 已存在跳过
			continue
		}
		if err := tx.Create(&bill).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// SaveWechatBillRecords 批量保存微信账单
func SaveWechatBillRecords(bills []model.BillRecord) error {
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, bill := range bills {
		var exist model.BillRecord
		if err := tx.Where("trade_no = ?", bill.TradeNo).First(&exist).Error; err == nil {
			continue
		}
		if err := tx.Create(&bill).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// SaveCustomBillRecords 批量保存自定义账单
func SaveCustomBillRecords(bills []model.BillRecord) error {
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, bill := range bills {
		var exist model.BillRecord
		if bill.TradeNo != "" {
			if err := tx.Where("trade_no = ?", bill.TradeNo).First(&exist).Error; err == nil {
				continue
			}
		}
		if err := tx.Create(&bill).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}
