package dto

// 用户注册请求体
type LoginRegisterRequest struct {
	Name     string `json:"name" binding:"required"`     // 用户昵称
	Email    string `json:"email" binding:"required"`    // 用户邮箱
	Password string `json:"password" binding:"required"` // 用户密码
}

// 用户注册响应体（如果未来需要返回更多信息，可以扩展）
type LoginRegisterResponse struct {
	UserID uint   `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

// 用户登录请求体
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`    // 用户邮箱
	Password string `json:"password" binding:"required"` // 用户密码
}

// 用户登录响应体
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// 刷新 Token 请求体
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// 刷新 Token 响应体
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// 用户邮箱列表项
type UserEmailItem struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	AuthCode string `json:"auth_code"`
	IMAP     string `json:"imap"`
	Remark   string `json:"remark"`
}

// 获取用户邮箱响应体
type GetUserEmailsResponse struct {
	List []UserEmailItem `json:"list"`
}

// 存储用户绑定邮箱请求体
type StoreUserEmailRequest struct {
	ID       uint   `json:"id"`                           // ID，修改透传，添加为0
	Email    string `json:"email" binding:"required"`     // 邮箱
	AuthCode string `json:"auth_code" binding:"required"` // 授权码
	IMAP     string `json:"imap" binding:"required"`      // IMAP地址
	Remark   string `json:"remark"`                       // 备注
}

// 删除用户绑定邮箱请求体
type DeleteUserEmailRequest struct {
	ID uint `json:"id" binding:"required"`
}

// 获取用户 Deepseek API Key 响应体
type GetDeepseekApiKeyResponse struct {
	Key string `json:"key"`
}

// 存储用户 Deepseek API Key 请求体
type StoreDeepseekApiKeyRequest struct {
	Key string `json:"key" binding:"required"`
}

// 获取用户支付方式响应体
type GetPaymentMethodResponse struct {
	PaymentMethod []string `json:"payment_method"`
}

// 支付方式映射结构
type PaymentMethodUpdate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// 存储用户支付方式请求体
type StorePaymentMethodRequest struct {
	PaymentMethod []PaymentMethodUpdate `json:"payment_method"`
}

// 用户账号信息项
type UserAccountItem struct {
	Name  string
	Email string
}

// 用户账号信息响应体
type GetUserInfoResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// 存储用户账号信息请求体
type StoreUserInfoRequest struct {
	Name     string  `json:"name" binding:"required"`  // 用户昵称
	Email    string  `json:"email" binding:"required"` // 用户邮箱
	Password *string `json:"password"`                 // 用户密码，可选
}

type OrganizePaymentMethodResponse struct {
	List map[string]string `json:"list"`
}
