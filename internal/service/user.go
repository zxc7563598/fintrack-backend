package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/cohesion-org/deepseek-go"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/internal/repository"
	"github.com/zxc7563598/fintrack-backend/pkg/jwt"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/helpers"
)

// 用户注册业务逻辑
func RegisterUser(req dto.LoginRegisterRequest) (*model.User, error) {
	// 检查邮箱是否已存在
	existingUser, err := repository.GetUserByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// 生成盐和密码哈希
	salt, err := helpers.GenerateSalt(16)
	if err != nil {
		return nil, err
	}
	hash := helpers.HashPassword(req.Password, salt)

	// 创建用户对象
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hash,
		Salt:     base64.RawStdEncoding.EncodeToString(salt),
	}

	// 保存到数据库
	err = repository.CreateUser(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// 用户登录业务逻辑
func LoginUser(req dto.LoginRequest) (*dto.LoginResponse, error) {
	// 获取用户信息
	user, err := repository.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// 校验密码
	if !user.VerifyPassword(req.Password) {
		return nil, errors.New("invalid password")
	}

	// 生成 Token
	accessToken, refreshToken, err := jwt.GenerateTokens(user.ID, jwt.RoleUser)
	if err != nil {
		return nil, errors.New("token generation failed")
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// 刷新 Token 业务逻辑
func RefreshToken(req dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	newAccessToken, newRefreshToken, err := jwt.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token failed")
	}
	return &dto.RefreshTokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// 获取用户邮箱业务逻辑
func GetUserEmails(userID uint) (*dto.GetUserEmailsResponse, error) {
	list, err := repository.GetUserEmails(userID)
	if err != nil {
		return nil, err
	}

	// 转换成 dto
	items := make([]dto.UserEmailItem, len(list))
	for i, v := range list {
		items[i] = dto.UserEmailItem{
			ID:       v.ID,
			Email:    v.Email,
			AuthCode: v.AuthCode,
			IMAP:     v.IMAP,
			Remark:   v.Remark,
		}
	}

	return &dto.GetUserEmailsResponse{
		List: items,
	}, nil
}

// 存储用户绑定邮箱（新增或修改）
func StoreUserEmail(userID uint, req dto.StoreUserEmailRequest) error {
	userMailbox := &model.UserMailbox{
		ID:       req.ID,
		UserID:   userID,
		Email:    req.Email,
		AuthCode: req.AuthCode,
		IMAP:     req.IMAP,
		Remark:   req.Remark,
	}

	if req.ID > 0 {
		// 修改
		if err := repository.UpdateUserEmail(userMailbox); err != nil {
			return errors.New("update failed")
		}
	} else {
		// 新增
		if err := repository.CreateUserEmail(userMailbox); err != nil {
			return errors.New("create failed")
		}
	}
	return nil
}

// 删除用户绑定邮箱业务逻辑
func DeleteUserEmail(userID, id uint) error {
	if err := repository.DeleteUserEmail(userID, id); err != nil {
		return errors.New("delete failed")
	}
	return nil
}

// 获取用户 Deepseek API Key 业务逻辑
func GetDeepseekApiKey(userID uint) (*dto.GetDeepseekApiKeyResponse, error) {
	key, err := repository.GetDeepseekApiKey(userID)
	if err != nil {
		return nil, err
	}

	return &dto.GetDeepseekApiKeyResponse{
		Key: key,
	}, nil
}

// 存储用户 Deepseek API Key 业务逻辑
func StoreDeepseekApiKey(userID uint, req dto.StoreDeepseekApiKeyRequest) error {
	if err := repository.StoreDeepseekApiKey(userID, req.Key); err != nil {
		return errors.New("update failed")
	}
	return nil
}

// 获取用户支付方式业务逻辑
func GetPaymentMethods(userID uint) (*dto.GetPaymentMethodResponse, error) {
	methods, err := repository.GetPaymentMethods(userID)
	if err != nil {
		return nil, err
	}
	return &dto.GetPaymentMethodResponse{
		PaymentMethod: methods,
	}, nil
}

// 存储用户支付方式业务逻辑（批量更新）
func StorePaymentMethod(userID uint, req dto.StorePaymentMethodRequest) error {
	for _, pm := range req.PaymentMethod {
		if pm.Key == "" || pm.Value == "" {
			continue
		}
		if err := repository.UpdatePaymentMethod(userID, pm.Key, pm.Value); err != nil {
			return errors.New("update payment method failed")
		}
	}
	return nil
}

// 获取用户账号信息业务逻辑
func GetUserInfo(userID uint) (*dto.GetUserInfoResponse, error) {
	user, err := repository.GetUserInfo(userID)
	if err != nil {
		return nil, err
	}

	return &dto.GetUserInfoResponse{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

// 存储用户账号信息业务逻辑
func StoreUserInfo(userID uint, req dto.StoreUserInfoRequest) error {
	user, err := repository.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// 更新字段
	user.Name = req.Name
	user.Email = req.Email

	if req.Password != nil && *req.Password != "" {
		salt, err := helpers.GenerateSalt(16)
		if err != nil {
			return errors.New("generate salt failed")
		}
		hash := helpers.HashPassword(*req.Password, salt)
		user.Salt = base64.RawStdEncoding.EncodeToString(salt)
		user.Password = hash
	}

	if err := repository.SaveUser(user); err != nil {
		return errors.New("save user failed")
	}

	return nil
}

func OrganizePaymentMethod(userID uint) (string, error) {
	methods, err := repository.GetPaymentMethods(userID)
	if err != nil {
		return "", err
	}
	if len(methods) <= 0 {
		return "", errors.New("payment_method not found")
	}
	paymentMethodStr := strings.Join(methods, ",")
	// 获取用户DeepseekAPIKey
	apiKey, err := repository.GetDeepseekApiKey(userID)
	if err != nil {
		return "", err
	}
	// 初始化 client
	client := deepseek.NewClient(apiKey)
	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekChat,
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleUser, Content: fmt.Sprintf(AccountClassifierPrompt, paymentMethodStr)},
		},
	}
	ctx := context.Background()
	response, err := client.CreateChatCompletion(ctx, request)
	if err != nil {
		return "", err
	}
	return response.Choices[0].Message.Content, nil

}
