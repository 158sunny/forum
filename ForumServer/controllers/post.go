package controllers

import (
	"errors"
	"strconv"

	"ginTest/logic"
	"ginTest/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func CreatePostHandler(c *gin.Context) {
	// 获取请求参数并检验
	p := &models.Post{}
	if err := c.ShouldBind(p); err != nil {
		zap.L().Error("Invalid post data", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}

	zap.L().Info("Post data", zap.Any("post", p))

	userID, err := getCurrentUserID(c)
	if err != nil {
		zap.L().Error("need Login", zap.Error(err))
		ResponseError(c, CodeNeedAuth)
		return
	}
	p.AuthorID = userID
	err = logic.CreatePost(p)
	if err != nil {
		zap.L().Error("create post failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}

	// 返回响应

	ResponseSuccess(c, nil)
}

func GetPostDetailHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		zap.L().Error("parse int failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}

	// 获取帖子详细信息
	data, err := logic.GetPostDetail(id)
	if err != nil {
		zap.L().Error("logic.GetPostDetail(id) failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// GetPostDetailListHandler 升级版帖子列表接口
// GetPostListHandler2 升级版帖子列表接口
// @Summary 升级版帖子列表接口
// @Description 可按社区按时间或分数排序查询帖子列表接口
// @Tags 帖子相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string false "Bearer 用户令牌"
// @Param object query models.ParamCommunityPostList false "查询参数"
// @Security ApiKeyAuth
// @Success 200 {object} _ResponsePostList
// @Router /posts [get]
func GetPostDetailListHandler(c *gin.Context) {
	p := &models.ParamCommunityPostList{
		Page:  1,
		Size:  10,
		Order: models.OrderTime,
	}
	if err := c.ShouldBindQuery(p); err != nil {
		zap.L().Error("get post detail list param error", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}

	// 获取帖子信息
	data, err := logic.GetPostDetailList(p)
	if err != nil {
		zap.L().Error("logic.GetPostDetailList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// PostVoteHandler 帖子投票功能
func PostVoteHandler(c *gin.Context) {
	// 获取帖子id，投票方向以及参数校验
	p := &models.ParamVoteData{}
	if err := c.ShouldBind(p); err != nil {
		zap.L().Error("PostVoteHandler resolve param failed", zap.Error(err))
		var err2 validator.ValidationErrors
		if errors.As(err, &err2) {
			ResponseErrorWithMsg(c, CodeInvalidParam, RemovePrefix(err2.Translate(trans)))
		} else {
			ResponseError(c, CodeInvalidParam)
		}
		return
	}

	// 获取投票用户id
	userID, err := getCurrentUserID(c)
	if err != nil {
		zap.L().Error("getCurrentUserID failed", zap.Error(err))
		ResponseError(c, CodeNeedAuth)
		return
	}

	// 调用logic层投票处理
	err = logic.VotePost(userID, p)
	if err != nil {
		zap.L().Error("logic.VotePost failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, nil)
}
