package controllers

import (
	"errors"

	"github.com/gin-gonic/gin"
)

// CtxUserIDKey 添加请求上下文key (代码中不要出现莫名其妙的字符串)
const CtxUserIDKey = "user_id"

var ErrorUserNotLogin = errors.New("用户未登录")

func getCurrentUserID(c *gin.Context) (userID int64, err error) {
	uid, ok := c.Get(CtxUserIDKey)
	if !ok {
		err = ErrorUserNotLogin
	}
	userID, ok = uid.(int64)
	if !ok {
		err = ErrorUserNotLogin
	}
	return userID, err
}
