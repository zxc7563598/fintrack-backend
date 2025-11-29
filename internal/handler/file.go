package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/zxc7563598/fintrack-backend/internal/dto"
	"github.com/zxc7563598/fintrack-backend/internal/service"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/response"
)

func UploadAlipayCSVHandler(c *gin.Context) {
	var req dto.UploadAlipayCSVRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Fail(c, 100008)
		return
	}

	path, err := service.UploadAlipayCSV(req.File)
	if err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, dto.UploadAlipayCSVResponse{Path: path})
}

func UploadAlipayZIPHandler(c *gin.Context) {
	var req dto.UploadAlipayZIPRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Fail(c, 100008)
		return
	}

	path, err := service.UploadAlipayZIP(req.File, req.ZipSalt)
	if err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, dto.UploadAlipayZIPResponse{Path: path})
}

func UploadWeChatXLSXHandler(c *gin.Context) {
	var req dto.UploadWeChatXLSXRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Fail(c, 100008)
		return
	}

	path, err := service.UploadWeChatXLSX(req.File)
	if err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, dto.UploadWeChatXLSXResponse{Path: path})
}

func UploadWeChatZIPHandler(c *gin.Context) {
	var req dto.UploadWeChatZIPRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Fail(c, 100008)
		return
	}

	path, err := service.UploadWeChatZIP(req.File, req.ZipSalt)
	if err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, dto.UploadWeChatZIPResponse{Path: path})
}

func UploadCustomCSVHandler(c *gin.Context) {
	var req dto.UploadCustomCSVRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Fail(c, 100008)
		return
	}

	path, err := service.UploadCustomCSV(req.File)
	if err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, dto.UploadCustomCSVResponse{Path: path})
}

func GetAlipayCSVOverviewHandler(c *gin.Context) {
	req := c.MustGet("payload").(dto.GetAlipayCSVOverviewRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	resp, err := service.GetAlipayCSVOverview(req.Path)
	if err != nil {
		response.Fail(c, 100008)
		return
	}

	response.Ok(c, resp)
}

func GetWeChatXLSXOverviewHandler(c *gin.Context) {
	req := c.MustGet("payload").(dto.GetWeChatXLSXOverviewRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	resp, err := service.GetWeChatXLSXOverview(req.Path)
	if err != nil {
		response.Fail(c, 100008)
		return
	}

	response.Ok(c, resp)
}

func GetCustomCSVOverviewHandler(c *gin.Context) {
	req := c.MustGet("payload").(dto.GetCustomCSVOverviewRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	resp, err := service.GetCustomCSVOverview(req.Path)
	if err != nil {
		response.Fail(c, 100008)
		return
	}

	response.Ok(c, resp)
}

func StoreAlipayCSVInfoHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.StoreAlipayCSVInfoRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StoreAlipayCSV(req.Path, userID); err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, gin.H{})
}

func StoreWechatXLSXInfoHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.StoreWechatXLSXInfoRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StoreWechatXLSX(req.Path, userID); err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, gin.H{})
}

func StoreCustomCSVInfoHandler(c *gin.Context) {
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

	req := c.MustGet("payload").(dto.StoreCustomCSVInfoRequest)
	if err := validator.New().Struct(req); err != nil {
		response.Fail(c, 300013)
		return
	}

	if err := service.StoreCustomCSV(req.Path, userID); err != nil {
		response.Fail(c, 100007)
		return
	}

	response.Ok(c, gin.H{})
}
