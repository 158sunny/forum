package controllers

type ResCode int

const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeServerBusy
	CodeInvalidAuth
	CodeNeedAuth
)

var codeMsg = map[ResCode]string{
	CodeSuccess:         "success",
	CodeInvalidParam:    "请求参数有误",
	CodeUserExist:       "用户已存在",
	CodeUserNotExist:    "用户不存在",
	CodeInvalidPassword: "用户名或密码错误",
	CodeServerBusy:      "服务繁忙",
	CodeInvalidAuth:     "token无效",
	CodeNeedAuth:        "需要登录",
}

func (c ResCode) Msg() string {
	msg, ok := codeMsg[c]
	if !ok {
		msg = codeMsg[CodeServerBusy]
	}
	return msg
}
