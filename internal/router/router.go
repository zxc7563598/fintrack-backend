package router

import (
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/handler"
	"github.com/zxc7563598/fintrack-backend/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LanguageMiddleware("zh"))
	// 初始化 RSA 私钥
	err := middleware.InitRSAKey("./private.pem")
	if err != nil {
		panic(err)
	}
	// 不需要认证的路由
	noAuthGroup := r.Group("/api")
	{
		noAuthGroup.POST("/register", middleware.DecryptMiddleware[dto.LoginRegisterRequest](), handler.LoginRegisterHandler)
		noAuthGroup.POST("/login", middleware.DecryptMiddleware[dto.LoginRequest](), handler.LoginHandler)
		noAuthGroup.POST("/refresh-token", middleware.DecryptMiddleware[dto.RefreshTokenRequest](), handler.RefreshTokenHandler)
	}
	// 需要认证的路由
	authGroup := r.Group("/api", middleware.AuthMiddleware())
	{
		authGroup.POST("/asset-overview", handler.AssetOverviewHandler)

		authGroup.POST("/user/email", handler.GetUserEmailsHandler)
		authGroup.POST("/user/email/save", middleware.DecryptMiddleware[dto.StoreUserEmailRequest](), handler.StoreUserEmailHandler)
		authGroup.POST("/user/email/delete", middleware.DecryptMiddleware[dto.DeleteUserEmailRequest](), handler.DeleteUserEmailHandler)
		authGroup.POST("/user/deepseek/api-key", handler.GetDeepseekApiKeyHandler)
		authGroup.POST("/user/deepseek/api-key/store", middleware.DecryptMiddleware[dto.StoreDeepseekApiKeyRequest](), handler.StoreDeepseekApiKeyHandler)
		authGroup.POST("/user/payment-method", handler.GetPaymentMethodHandler)
		authGroup.POST("/user/payment-method/organize", handler.OrganizePaymentMethodHandler)
		authGroup.POST("/user/payment-method/store", middleware.DecryptMiddleware[dto.StorePaymentMethodRequest](), handler.StorePaymentMethodHandler)
		authGroup.POST("/user/info", handler.GetUserInfoHandler)
		authGroup.POST("/user/info/store", middleware.DecryptMiddleware[dto.StoreUserInfoRequest](), handler.StoreUserInfoHandler)

		authGroup.POST("/bills", middleware.DecryptMiddleware[dto.GetBillListRequest](), handler.GetBillListHandler)
		authGroup.POST("/bills/calendar", middleware.DecryptMiddleware[dto.GetBillCalendarRequest](), handler.GetBillCalendarHandler)
		authGroup.POST("/bills/info", middleware.DecryptMiddleware[dto.GetBillInfoRequest](), handler.GetBillInfoHandler)
		authGroup.POST("/bills/save", middleware.DecryptMiddleware[dto.StoreBillRecordRequest](), handler.StoreBillRecordHandler)
		authGroup.POST("/bills/delete", middleware.DecryptMiddleware[dto.DeleteBillRecordRequest](), handler.DeleteBillRecordHandler)
		authGroup.POST("/bills/export", middleware.DecryptMiddleware[dto.ExportBillRequest](), handler.ExportBillHandler)
		authGroup.POST("/bills/analysis", middleware.DecryptMiddleware[dto.ExportBillRequest](), handler.AnalysisBillHandler)

		authGroup.POST("/file/alipay/upload/csv", handler.UploadAlipayCSVHandler)
		authGroup.POST("/file/alipay/upload/zip", handler.UploadAlipayZIPHandler)
		authGroup.POST("/file/wechat/upload/xlsx", handler.UploadWeChatXLSXHandler)
		authGroup.POST("/file/wechat/upload/zip", handler.UploadWeChatZIPHandler)
		authGroup.POST("/file/custom/upload/csv", handler.UploadCustomCSVHandler)
		authGroup.POST("/file/alipay/overview", middleware.DecryptMiddleware[dto.GetAlipayCSVOverviewRequest](), handler.GetAlipayCSVOverviewHandler)
		authGroup.POST("/file/wechat/overview", middleware.DecryptMiddleware[dto.GetWeChatXLSXOverviewRequest](), handler.GetWeChatXLSXOverviewHandler)
		authGroup.POST("/file/custom/overview", middleware.DecryptMiddleware[dto.GetCustomCSVOverviewRequest](), handler.GetCustomCSVOverviewHandler)
		authGroup.POST("/file/alipay/store", middleware.DecryptMiddleware[dto.StoreAlipayCSVInfoRequest](), handler.StoreAlipayCSVInfoHandler)
		authGroup.POST("/file/wechat/store", middleware.DecryptMiddleware[dto.StoreWechatXLSXInfoRequest](), handler.StoreWechatXLSXInfoHandler)
		authGroup.POST("/file/custom/store", middleware.DecryptMiddleware[dto.StoreCustomCSVInfoRequest](), handler.StoreCustomCSVInfoHandler)

		authGroup.POST("/statistics/account/category", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.AccountBalanceCategoryHandler)
		authGroup.POST("/statistics/income/category", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.IncomeCategoryHandler)
		authGroup.POST("/statistics/expense/category", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.ExpenseCategoryHandler)
		authGroup.POST("/statistics/income/account/category", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.IncomeAccountCategoryHandler)
		authGroup.POST("/statistics/expense/account/category", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.ExpenseAccountCategoryHandler)
		authGroup.POST("/statistics/account-balance/trend", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.AccountBalanceTrendHandler)
		authGroup.POST("/statistics/income/trend", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.IncomeCategoryTrendHandler)
		authGroup.POST("/statistics/expense/trend", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.ExpenseCategoryTrendHandler)
		authGroup.POST("/statistics/income/account/trend", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.IncomeAccountTrendHandler)
		authGroup.POST("/statistics/expense/account/trend", middleware.DecryptMiddleware[dto.GetStatisticsRequest](), handler.ExpenseAccountTrendHandler)
	}
	return r
}
