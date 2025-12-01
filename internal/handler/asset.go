package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zxc7563598/fintrack-backend/internal/service"
	"github.com/zxc7563598/fintrack-backend/pkg/utils/response"
)

func AssetOverviewHandler(c *gin.Context) {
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

	res, err := service.GetAssetOverview(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response.Ok(c, res)
}
