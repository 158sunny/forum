package controllers

import (
	"strconv"

	"ginTest/logic"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CommunityHandler(c *gin.Context) {
	// 查询所有社区（community_id,community_name）列表返回
	data, err := logic.GetCommunityList()
	if err != nil {
		zap.L().Error("logic.GetCommunityList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy) // 不轻易将服务端错误暴露到外面
		return
	}
	ResponseSuccess(c, data)
}

// CommunityDetailHandler  查询社区详细信息
func CommunityDetailHandler(c *gin.Context) {
	// 获取请求参数中的id
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		zap.L().Error("convert string to int failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
	}
	data, err := logic.GetCommunityDetail(id)
	if err != nil {
		zap.L().Error("logic.GetCommunityDetail failed", zap.Error(err))
		ResponseError(c, CodeServerBusy) // 不轻易将服务端错误暴露到外面
		return
	}
	ResponseSuccess(c, data)
}
