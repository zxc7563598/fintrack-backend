package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/cohesion-org/deepseek-go"
	"github.com/google/uuid"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/internal/repository"
)

// 获取账单列表业务逻辑
func GetBillList(userID uint, req dto.GetBillListRequest) (*dto.GetBillListResponse, error) {
	records, total, err := repository.GetBillList(userID, &req)
	if err != nil {
		return nil, err
	}

	return &dto.GetBillListResponse{
		Total: total,
		Data:  records,
	}, nil
}

// 查询账单信息
func GetBillInfo(userID uint, req dto.GetBillInfoRequest) (dto.GetBillInfoResponse, error) {
	return repository.GetBillInfo(userID, req.ID)
}

// 获取账单日历统计
func GetBillCalendar(userID uint, req dto.GetBillCalendarRequest) (dto.GetBillCalendarResponse, error) {
	layout := "2006-01-02"
	start, err := time.Parse(layout, req.StartAt)
	if err != nil {
		return dto.GetBillCalendarResponse{}, err
	}
	end, err := time.Parse(layout, req.EndAt)
	if err != nil {
		return dto.GetBillCalendarResponse{}, err
	}
	startUnix := start.Unix()
	endUnix := end.AddDate(0, 0, 1).Add(-time.Second).Unix()

	records, err := repository.GetBillCalendar(userID, startUnix, endUnix)
	if err != nil {
		return dto.GetBillCalendarResponse{}, err
	}

	return dto.GetBillCalendarResponse{
		Data: records,
	}, nil
}

func StoreBillRecord(userID uint, req dto.StoreBillRecordRequest) error {
	layout := "2006-01-02 15:04:05"
	t, err := time.ParseInLocation(layout, req.TradeTime, time.Local)
	if err != nil {
		return errors.New("invalid trade_time format")
	}

	bill := model.BillRecord{
		UserID:        userID,
		Platform:      req.Platform,
		IncomeType:    req.IncomeType,
		TradeType:     req.TradeType,
		ProductName:   req.ProductName,
		Counterparty:  req.Counterparty,
		PaymentMethod: req.PaymentMethod,
		Amount:        req.Amount,
		TradeTime:     t.Unix(),
		Remark:        req.Remark,
	}

	if req.ID > 0 {
		// 修改
		if err := repository.UpdateBillRecord(req.ID, userID, &bill); err != nil {
			return err
		}
	} else {
		// 新增
		bill.TradeNo = uuid.NewString()
		bill.MerchantOrderNo = uuid.NewString()
		bill.TradeStatus = "交易成功"
		if err := repository.CreateBillRecord(&bill); err != nil {
			return err
		}
	}

	return nil
}

// 删除交易记录
func DeleteBillRecord(userID uint, req dto.DeleteBillRecordRequest) error {
	return repository.DeleteBillRecord(req.ID, userID)
}

func ExportBillCSV(userID uint, req dto.ExportBillRequest) ([]byte, error) {
	layout := "2006-01-02"
	filters := make(map[string]any)

	// 日期过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local); err == nil {
			filters["start_unix"] = t.Unix()
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local); err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			filters["end_unix"] = endOfDay.Unix()
		}
	}

	if req.IncomeType != nil {
		filters["income_type"] = *req.IncomeType
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		filters["payment_method"] = *req.PaymentMethod
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		filters["counterparty"] = *req.Counterpartys
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		filters["trade_type"] = *req.TradeTypes
	}

	records, err := repository.ExportBillRecords(userID, filters)
	if err != nil {
		return nil, err
	}

	// 构建 CSV
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM
	writer := csv.NewWriter(&buf)
	writer.Write([]string{"交易号", "商户订单号", "平台", "收支类型", "交易类型", "商品名称", "对方", "支付方式", "金额", "交易状态", "交易时间", "备注"})
	for _, r := range records {
		writer.Write([]string{
			r.TradeNo,
			r.MerchantOrderNo,
			map[uint8]string{1: "微信", 2: "支付宝"}[r.Platform],
			map[uint8]string{1: "收入", 2: "支出", 3: "不计收支", 4: "未知"}[r.IncomeType],
			r.TradeType,
			r.ProductName,
			r.Counterparty,
			r.PaymentMethod,
			strconv.FormatFloat(r.Amount, 'f', 2, 64),
			r.TradeStatus,
			time.Unix(r.TradeTime, 0).Format("2006-01-02 15:04:05"),
			r.Remark,
		})
	}
	writer.Flush()

	return buf.Bytes(), nil
}

// API
func AnalysisBill(ctx context.Context, userID uint, req dto.ExportBillRequest, writer func(chunk string)) error {
	layout := "2006-01-02"
	filters := make(map[string]any)

	// 日期过滤
	if req.StartFormattedDate != nil && *req.StartFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.StartFormattedDate, time.Local); err == nil {
			filters["start_unix"] = t.Unix()
		}
	}
	if req.EndFormattedDate != nil && *req.EndFormattedDate != "" {
		if t, err := time.ParseInLocation(layout, *req.EndFormattedDate, time.Local); err == nil {
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			filters["end_unix"] = endOfDay.Unix()
		}
	}

	if req.IncomeType != nil {
		filters["income_type"] = *req.IncomeType
	}
	if req.PaymentMethod != nil && len(*req.PaymentMethod) > 0 {
		filters["payment_method"] = *req.PaymentMethod
	}
	if req.Counterpartys != nil && len(*req.Counterpartys) > 0 {
		filters["counterparty"] = *req.Counterpartys
	}
	if req.TradeTypes != nil && len(*req.TradeTypes) > 0 {
		filters["trade_type"] = *req.TradeTypes
	}

	records, err := repository.ExportBillRecords(userID, filters)
	if err != nil {
		return err
	}
	const chunkSize = 1000
	lineCount := 0
	part := 1
	var chunkBuilder strings.Builder
	var partialReports []string

	// 获取用户DeepseekAPIKey
	apiKey, err := repository.GetDeepseekApiKey(userID)
	if err != nil {
		return err
	}
	// 初始化 client
	client := deepseek.NewClient(apiKey)
	// 遍历记录，直接构建每行 CSV 样式字符串
	for _, r := range records {
		line := fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%.2f,%s,%s,%s\n",
			r.TradeNo,
			r.MerchantOrderNo,
			map[uint8]string{1: "微信", 2: "支付宝"}[r.Platform],
			map[uint8]string{1: "收入", 2: "支出", 3: "不计收支", 4: "未知"}[r.IncomeType],
			r.TradeType,
			r.ProductName,
			r.Counterparty,
			r.PaymentMethod,
			r.Amount,
			r.TradeStatus,
			time.Unix(r.TradeTime, 0).Format("2006-01-02 15:04:05"),
			r.Remark,
		)
		chunkBuilder.WriteString(line)
		lineCount++
		// 达到 chunkSize 就调用 AI
		if lineCount >= chunkSize {
			request := &deepseek.ChatCompletionRequest{
				Model: deepseek.DeepSeekChat,
				Messages: []deepseek.ChatCompletionMessage{
					{Role: deepseek.ChatMessageRoleUser, Content: fmt.Sprintf(CSVPromptTemplate, part, chunkBuilder.String())},
				},
			}
			ctx := context.Background()
			response, err := client.CreateChatCompletion(ctx, request)
			if err != nil {
				log.Fatalf("error: %v", err)
			}
			partialReports = append(partialReports, response.Choices[0].Message.Content)
			chunkBuilder.Reset()
			lineCount = 0
			part++
		}
	}
	// 处理剩余的行
	if lineCount > 0 {
		request := &deepseek.ChatCompletionRequest{
			Model: deepseek.DeepSeekChat,
			Messages: []deepseek.ChatCompletionMessage{
				{Role: deepseek.ChatMessageRoleUser, Content: fmt.Sprintf(CSVPromptTemplate, part, chunkBuilder.String())},
			},
		}
		ctx := context.Background()
		response, err := client.CreateChatCompletion(ctx, request)
		if err != nil {
			log.Fatalf("error: %v", err)
		}
		partialReports = append(partialReports, response.Choices[0].Message.Content)
	}

	// 拼接所有部分
	request := &deepseek.StreamChatCompletionRequest{
		Model: deepseek.DeepSeekChat,
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleUser, Content: fmt.Sprintf(CSVFinalPromptTemplate, strings.Join(partialReports, "\n\n"))},
		},
		Stream: true,
	}
	stream, err := client.CreateChatCompletionStream(ctx, request)
	if err != nil {
		log.Fatalf("ChatCompletionStream error: %v", err)
	}
	defer stream.Close()
	for {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, choice := range response.Choices {
			chunk := choice.Delta.Content
			if chunk != "" {
				writer(chunk)
			}
		}
	}
}
