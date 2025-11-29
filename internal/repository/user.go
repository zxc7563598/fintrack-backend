package repository

import (
	"errors"

	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/model"
	"github.com/zxc7563598/fintrack-backend/pkg/config"

	"gorm.io/gorm"
)

// 根据邮箱查找用户
func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	result := config.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// 创建新用户
func CreateUser(user *model.User) error {
	result := config.DB.Create(user)
	return result.Error
}

// 查询用户绑定邮箱列表，仅返回必要字段
func GetUserEmails(userID uint) ([]model.UserMailbox, error) {
	var list []model.UserMailbox
	db := config.DB.Select("id", "email", "remark", "auth_code", "imap").Where("user_id = ?", userID)
	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// 新增用户邮箱
func CreateUserEmail(mailbox *model.UserMailbox) error {
	return config.DB.Create(mailbox).Error
}

// 更新用户邮箱
func UpdateUserEmail(mailbox *model.UserMailbox) error {
	return config.DB.Model(&model.UserMailbox{}).
		Where("id = ? AND user_id = ?", mailbox.ID, mailbox.UserID).
		Updates(mailbox).Error
}

// 删除用户绑定邮箱
func DeleteUserEmail(userID, id uint) error {
	return config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.UserMailbox{}).Error
}

// 查询用户 Deepseek API Key
func GetDeepseekApiKey(userID uint) (string, error) {
	var key string
	err := config.DB.Model(&model.User{}).
		Distinct("deepseek_api_key").
		Where("id = ?", userID).
		Pluck("deepseek_api_key", &key).Error
	return key, err
}

// 更新用户 Deepseek API Key
func StoreDeepseekApiKey(userID uint, key string) error {
	return config.DB.Model(&model.User{}).
		Where("id = ?", userID).
		Update("deepseek_api_key", key).Error
}

// 查询用户支付方式列表
func GetPaymentMethods(userID uint) ([]string, error) {
	var paymentMethods []string
	err := config.DB.Model(&model.BillRecord{}).
		Distinct("payment_method").
		Where("user_id = ?", userID).
		Pluck("payment_method", &paymentMethods).Error
	return paymentMethods, err
}

// 批量更新用户支付方式
func UpdatePaymentMethod(userID uint, oldValue, newValue string) error {
	return config.DB.Model(&model.BillRecord{}).
		Where("user_id = ? AND payment_method = ?", userID, oldValue).
		Update("payment_method", newValue).Error
}

// 查询用户账号信息
func GetUserInfo(userID uint) (*dto.UserAccountItem, error) {
	var user dto.UserAccountItem
	err := config.DB.Model(&model.User{}).
		Select("name", "email").
		Where("id = ?", userID).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// 查询用户信息
func GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 保存用户信息
func SaveUser(user *model.User) error {
	return config.DB.Save(user).Error
}
