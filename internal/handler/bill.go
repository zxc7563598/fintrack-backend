package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/service"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/response"
)

// 获取交易列表接口
func GetBillListHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.GetBillListRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	res, err := service.GetBillList(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, res)
}

// 查询账单信息
func GetBillInfoHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.GetBillInfoRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	res, err := service.GetBillInfo(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, res)
}

// 获取账单日历统计
func GetBillCalendarHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.GetBillCalendarRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	res, err := service.GetBillCalendar(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response.Ok(c, res)
}

func StoreBillRecordHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.StoreBillRecordRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StoreBillRecord(userID, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response.Ok(c, gin.H{})
}

func DeleteBillRecordHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.DeleteBillRecordRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.DeleteBillRecord(userID, req); err != nil {
		response.Fail(c, 100014)
		return
	}

	response.Ok(c, gin.H{})
}

func ExportBillHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 300001)
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		response.Fail(c, 300002)
		return
	}

	req := c.MustGet("payload").(dto.ExportBillRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	data, err := service.ExportBillCSV(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	c.Data(http.StatusOK, "text/csv", data)
}

// API
func AnalysisBillHandler(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(c.Writer, "data: %s\n\n", "认证头信息缺失")
		c.Writer.Flush()
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(c.Writer, "data: %s\n\n", "无效的 token")
		c.Writer.Flush()
		return
	}
	req := c.MustGet("payload").(dto.ExportBillRequest)
	if err := validator.New().Struct(req); err != nil {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(c.Writer, "data: %s\n\n", "参数校验失败")
		c.Writer.Flush()
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Flush()

	err := service.AnalysisBill(c, userID, req, func(chunk string) {
		fmt.Fprintf(c.Writer, "%s", chunk)
		c.Writer.Flush()
	})
	if err != nil {
		fmt.Fprintf(c.Writer, "data: [ERROR] %s\n\n", err.Error())
		c.Writer.Flush()
	}
}
