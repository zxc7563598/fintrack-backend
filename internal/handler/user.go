package handler

import (
	"encoding/json"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/service"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/response"

	"github.com/gin-gonic/gin"
)

// 用户注册接口
func LoginRegisterHandler(c *gin.Context) {
	// 获取请求体
	req := c.MustGet("payload").(dto.LoginRegisterRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}
	// 调用业务逻辑
	user, err := service.RegisterUser(req)
	if err != nil {
		if errors.Is(err, errors.New("email already exists")) {
			response.Fail(c, 100004)
			return
		}
		response.Fail(c, 100006)
		return
	}
	// 返回信息
	response.Ok(c, gin.H{
		"user_id": user.ID,
		"name":    user.Name,
		"email":   user.Email,
	})
}

// 用户登录接口
func LoginHandler(c *gin.Context) {
	// 获取请求体
	req := c.MustGet("payload").(dto.LoginRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}
	// 调用业务逻辑
	res, err := service.LoginUser(req)
	if err != nil {
		switch err.Error() {
		case "user not found":
			response.Fail(c, 100002)
		case "invalid password":
			response.Fail(c, 100003)
		case "token generation failed":
			response.Fail(c, 200002)
		default:
			response.Fail(c, 100001)
		}
		return
	}
	// 返回信息
	response.Ok(c, res)
}

// 刷新 Token 接口
func RefreshTokenHandler(c *gin.Context) {
	// 获取请求体
	req := c.MustGet("payload").(dto.RefreshTokenRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	// 调用业务逻辑
	res, err := service.RefreshToken(req)
	if err != nil {
		response.Fail(c, 100005)
		return
	}

	// 返回信息
	response.Ok(c, res)
}

// 获取用户绑定邮箱接口
func GetUserEmailsHandler(c *gin.Context) {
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
	res, err := service.GetUserEmails(userID)
	if err != nil {
		response.Fail(c, 100001)
		return
	}
	response.Ok(c, res)
}

// 存储用户绑定邮箱接口
func StoreUserEmailHandler(c *gin.Context) {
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
	// 获取请求体
	req := c.MustGet("payload").(dto.StoreUserEmailRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}
	// 调用业务逻辑
	if err := service.StoreUserEmail(userID, req); err != nil {
		response.Fail(c, 100013)
		return
	}

	// 返回成功
	response.Ok(c, gin.H{})
}

// 删除用户绑定邮箱接口
func DeleteUserEmailHandler(c *gin.Context) {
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

	// 获取请求体
	req := c.MustGet("payload").(dto.DeleteUserEmailRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	// 调用业务逻辑
	if err := service.DeleteUserEmail(userID, req.ID); err != nil {
		response.Fail(c, 100014)
		return
	}

	response.Ok(c, gin.H{})
}

// 获取用户 Deepseek API Key 接口
func GetDeepseekApiKeyHandler(c *gin.Context) {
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

	res, err := service.GetDeepseekApiKey(userID)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, res)
}

// 存储用户 Deepseek API Key 接口
func StoreDeepseekApiKeyHandler(c *gin.Context) {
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

	// 获取请求体
	req := c.MustGet("payload").(dto.StoreDeepseekApiKeyRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	// 调用业务逻辑
	if err := service.StoreDeepseekApiKey(userID, req); err != nil {
		response.Fail(c, 100013)
		return
	}

	response.Ok(c, gin.H{})
}

// 获取用户账户分类接口
func GetPaymentMethodHandler(c *gin.Context) {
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
	res, err := service.GetPaymentMethods(userID)
	if err != nil {
		response.Fail(c, 100001)
		return
	}
	response.Ok(c, res)
}

// 存储用户账户分类接口
func StorePaymentMethodHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.StorePaymentMethodRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StorePaymentMethod(userID, req); err != nil {
		response.Fail(c, 100021)
		return
	}

	response.Ok(c, gin.H{})
}

// 获取用户账号信息接口
func GetUserInfoHandler(c *gin.Context) {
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

	res, err := service.GetUserInfo(userID)
	if err != nil {
		response.Fail(c, 100001)
		return
	}

	response.Ok(c, res)
}

// 存储用户账号信息接口
func StoreUserInfoHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.StoreUserInfoRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StoreUserInfo(userID, req); err != nil {
		response.Fail(c, 100023)
		return
	}

	response.Ok(c, gin.H{})
}

func OrganizePaymentMethodHandler(c *gin.Context) {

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
	resultJSON, err := service.OrganizePaymentMethod(userID)
	if err != nil {
		response.Fail(c, 100019)
		return
	}
	var classifyResult map[string]string
	if err := json.Unmarshal([]byte(resultJSON), &classifyResult); err != nil {
		response.Fail(c, 100020)
		return
	}
	// 返回成功
	response.Ok(c, gin.H{
		"list": classifyResult,
	})
}
