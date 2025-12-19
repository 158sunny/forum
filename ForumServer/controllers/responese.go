package controllers

import "github.com/gin-gonic/gin"

//{
//"code":10000,//错误码
//"msg":"success",//提示信息
//"data":{},//数据
//}

type ResponseData struct {
	Code ResCode     `json:"code"` // 业务相应状态码
	Msg  interface{} `json:"msg"`  // 提示信息
	Data interface{} `json:"data"` // 数据
}

func ResponseError(c *gin.Context, code ResCode) {
	c.JSON(200, &ResponseData{
		Code: code,
		Msg:  code.Msg(),
		Data: nil,
	})
}

func ResponseErrorWithMsg(c *gin.Context, code ResCode, msg interface{}) {
	c.JSON(200, &ResponseData{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func ResponseSuccess(c *gin.Context, data interface{}) {
	c.JSON(200, &ResponseData{
		Code: CodeSuccess,
		Msg:  CodeSuccess.Msg(),
		Data: data,
	})
}
