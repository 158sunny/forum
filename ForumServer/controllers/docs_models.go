package controllers

import "ginTest/models"

// bluebell/controller/docs_models.go

// _ResponsePostList 帖子列表接口响应数据
//
//nolint:unused
type _ResponsePostList struct {
	Code    ResCode                 `json:"code"`    // 业务响应状态码
	Message string                  `json:"message"` // 提示信息
	Data    []*models.APIPostDetail `json:"data"`    // 数据
}
