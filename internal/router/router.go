package router

import (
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
		noAuthGroup.POST("/register", middleware.DecryptMiddleware[handler.LoginRegisterRequest](), handler.LoginRegisterHandler)
		noAuthGroup.POST("/login", middleware.DecryptMiddleware[handler.LoginRequest](), handler.LoginHandler)
		noAuthGroup.POST("/refresh-token", middleware.DecryptMiddleware[handler.RefreshTokenRequest](), handler.RefreshTokenHandler)
	}
	// 需要认证的路由
	authGroup := r.Group("/api", middleware.AuthMiddleware())
	{
		authGroup.POST("/asset-overview", handler.AssetOverviewHandler)

		authGroup.POST("/user/email", handler.GetUserEmailsHandler)
		authGroup.POST("/user/email/save", middleware.DecryptMiddleware[handler.StoreUserEmailRequest](), handler.StoreUserEmailHandler)
		authGroup.POST("/user/email/delete", middleware.DecryptMiddleware[handler.DeleteUserEmailRequest](), handler.DeleteUserEmailHandler)
		authGroup.POST("/user/deepseek/api-key", handler.GetDeepseekApiKeyHandler)
		authGroup.POST("/user/deepseek/api-key/store", middleware.DecryptMiddleware[handler.StoreDeepseekApiKeyRequest](), handler.StoreDeepseekApiKeyHandler)
		authGroup.POST("/user/payment-method", handler.GetPaymentMethodHandler)
		authGroup.POST("/user/payment-method/organize", handler.OrganizePaymentMethodHandler)
		authGroup.POST("/user/payment-method/store", middleware.DecryptMiddleware[handler.StorePaymentMethodRequest](), handler.StorePaymentMethodHandler)
		authGroup.POST("/user/info", handler.GetUserInfoHandler)
		authGroup.POST("/user/info/store", middleware.DecryptMiddleware[handler.StoreUserInfoRequest](), handler.StoreUserInfoHandler)

		authGroup.POST("/bills", middleware.DecryptMiddleware[handler.GetBillListRequest](), handler.GetBillListHandler)
		authGroup.POST("/bills/calendar", middleware.DecryptMiddleware[handler.GetBillCalendarRequest](), handler.GetBillCalendarHandler)
		authGroup.POST("/bills/info", middleware.DecryptMiddleware[handler.GetBillInfoRequest](), handler.GetBillInfoHandler)
		authGroup.POST("/bills/save", middleware.DecryptMiddleware[handler.StoreBillRecordRequest](), handler.StoreBillRecordHandler)
		authGroup.POST("/bills/delete", middleware.DecryptMiddleware[handler.DeleteBillRecordRequest](), handler.DeleteBillRecordHandler)
		authGroup.POST("/bills/export", middleware.DecryptMiddleware[handler.ExportBillRequest](), handler.ExportBillHandler)
		authGroup.POST("/bills/analysis", middleware.DecryptMiddleware[handler.AnalysisBillRequest](), handler.AnalysisBillHandler)

		authGroup.POST("/file/alipay/upload/csv", handler.UploadAlipayCSVHandler)
		authGroup.POST("/file/alipay/upload/zip", handler.UploadAlipayZIPHandler)
		authGroup.POST("/file/wechat/upload/xlsx", handler.UploadWeChatXLSXHandler)
		authGroup.POST("/file/wechat/upload/zip", handler.UploadWeChatZIPHandler)
		authGroup.POST("/file/custom/upload/csv", handler.UploadCustomCSVHandler)

		authGroup.POST("/file/alipay/overview", middleware.DecryptMiddleware[handler.GetAlipayCSVOverviewRequest](), handler.GetAlipayCSVOverviewHandler)
		authGroup.POST("/file/wechat/overview", middleware.DecryptMiddleware[handler.GetWeChatXLSXOverviewRequest](), handler.GetWeChatXLSXOverviewHandler)
		authGroup.POST("/file/custom/overview", middleware.DecryptMiddleware[handler.GetCustomCSVOverviewRequest](), handler.GetCustomCSVOverviewHandler)
		authGroup.POST("/file/alipay/store", middleware.DecryptMiddleware[handler.StoreAlipayCSVInfoRequest](), handler.StoreAlipayCSVInfoHandler)
		authGroup.POST("/file/wechat/store", middleware.DecryptMiddleware[handler.StoreWechatXLSXInfoRequest](), handler.StoreWechatXLSXInfoHandler)
		authGroup.POST("/file/custom/store", middleware.DecryptMiddleware[handler.StoreCustomCSVInfoRequest](), handler.StoreCustomCSVInfoHandler)

		authGroup.POST("/file/alipay/email", middleware.DecryptMiddleware[handler.GetAlipayBillMailRequest](), handler.GetAlipayBillMailHandler)

		authGroup.POST("/statistics/account/category", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.AccountBalanceCategoryHandler)
		authGroup.POST("/statistics/income/category", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.IncomeCategoryHandler)
		authGroup.POST("/statistics/expense/category", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.ExpenseCategoryHandler)
		authGroup.POST("/statistics/income/account/category", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.IncomeAccountCategoryHandler)
		authGroup.POST("/statistics/expense/account/category", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.ExpenseAccountCategoryHandler)
		authGroup.POST("/statistics/account-balance/trend", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.AccountBalanceTrendHandler)
		authGroup.POST("/statistics/income/trend", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.IncomeCategoryTrendHandler)
		authGroup.POST("/statistics/expense/trend", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.ExpenseCategoryTrendHandler)
		authGroup.POST("/statistics/income/account/trend", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.IncomeAccountTrendHandler)
		authGroup.POST("/statistics/expense/account/trend", middleware.DecryptMiddleware[handler.GetStatisticsRequest](), handler.ExpenseAccountTrendHandler)
	}
	return r
}
