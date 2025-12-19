package models

const (
	OrderTime  = "time"
	OrderScore = "score"
)

// 定义请求的结构体

// ParamRegister 注册参数
type ParamRegister struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	RePassword string `json:"re_password" binding:"required"`
}

// ParamLogin 登录参数
type ParamLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ParamVoteData struct {
	PostID    int64 `json:"post_id,string" binding:"required"`
	Direction int8  `json:"direction" binding:"required"`
}

type ParamCommunityPostList struct {
	Page      int64  `form:"page" ` // 页码
	Size      int64  `form:"size"`
	Order     string `form:"order" example:"score"`
	Community int64  `form:"community"`
}
