package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/service"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/response"
)

// 账户收支（分类图）
func AccountBalanceCategoryHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	summary, err := service.AccountBalanceCategory(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"income_total":  summary.IncomeTotal,
		"expense_total": summary.ExpenseTotal,
	})
}

// 收入分类（分类图）
func IncomeCategoryHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	results, err := service.IncomeCategory(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"list": results,
	})
}

// 支出分类（分类图）
func ExpenseCategoryHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	results, err := service.ExpenseCategory(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"list": results,
	})
}

// 收入账户（分类图）
func IncomeAccountCategoryHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	results, err := service.IncomeAccountCategory(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"list": results,
	})
}

// 支出账户（分类图）
func ExpenseAccountCategoryHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	results, err := service.ExpenseAccountCategory(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"list": results,
	})
}

// 账户收支（趋势图）
func AccountBalanceTrendHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	months, lineData, err := service.AccountBalanceTrend(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"months": months,
		"list":   lineData,
	})
}

// 收入分类（趋势图）
func IncomeCategoryTrendHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	months, lineData, err := service.IncomeCategoryTrend(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"months": months,
		"list":   lineData,
	})
}

// 支出分类（趋势图）
func ExpenseCategoryTrendHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	months, lineData, err := service.ExpenseCategoryTrend(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"months": months,
		"list":   lineData,
	})
}

// 收入账户（趋势图）
func IncomeAccountTrendHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	months, lineData, err := service.IncomeAccountTrend(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"months": months,
		"list":   lineData,
	})
}

func ExpenseAccountTrendHandler(c *gin.Context) {
	// 获取用户ID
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
	// 获取请求参数
	req := c.MustGet("payload").(dto.GetStatisticsRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	months, list, err := service.ExpenseAccountTrend(userID, req)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, gin.H{
		"months": months,
		"list":   list,
	})
}
