package controllers

import (
	"errors"

	"ginTest/dao/mysql"

	"ginTest/logic"
	"ginTest/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func RegisterHandler(c *gin.Context) {
	// 1.获取参数和参数检验
	p := &models.ParamRegister{}
	if err := c.ShouldBind(p); err != nil {

		zap.L().Error("register with invalid param", zap.String("username", p.Username), zap.Error(err))
		var err2 validator.ValidationErrors
		if ok := errors.As(err, &err2); !ok {
			ResponseError(c, CodeInvalidParam)
		} else {
			ResponseErrorWithMsg(c, CodeInvalidParam, RemovePrefix(err2.Translate(trans)))
		}
		return
	}
	// 2.业务处理
	if err := logic.Register(p); err != nil {
		zap.L().Error("register failed", zap.String("username", p.Username), zap.Error(err))
		if errors.Is(err, mysql.ErrorUserExist) {
			ResponseError(c, CodeUserExist)
			return
		}
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, nil)
}

func LoginHandler(c *gin.Context) {
	p := &models.ParamLogin{}
	if err := c.ShouldBind(p); err != nil {

		zap.L().Error("login with invalid param", zap.String("username", p.Username), zap.Error(err))
		var err2 validator.ValidationErrors
		if ok := errors.As(err, &err2); !ok {
			ResponseError(c, CodeInvalidParam)
		} else {
			ResponseErrorWithMsg(c, CodeInvalidParam, RemovePrefix(err2.Translate(trans)))
		}
		return
	}

	var token string
	// 2.业务处理
	token, err := logic.Login(p)
	if err != nil {
		zap.L().Error("login failed", zap.String("username", p.Username), zap.Error(err))
		switch {
		case errors.Is(err, mysql.ErrorUserNotExist):
			ResponseError(c, CodeUserNotExist)
		case errors.Is(err, mysql.ErrorInvalidPassword):
			ResponseError(c, CodeInvalidPassword)
		default:
			ResponseError(c, CodeServerBusy)
		}
		return
	}
	// 3.返回响应
	ResponseSuccess(c, token)
}
