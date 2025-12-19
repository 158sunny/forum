package logic

import (
	"ginTest/dao/mysql"
	"ginTest/models"
	"ginTest/pkg/jwt"
	"ginTest/pkg/snowflake"
)

func Register(p *models.ParamRegister) (err error) {
	// 1.判断用户名是否存在
	err = mysql.CheckUserExist(p.Username)
	if err != nil {
		return err
	}

	// 生成id
	userID := snowflake.GetID()

	user := &models.User{
		UserID:   userID,
		Password: p.Password,
		Username: p.Username,
	}

	// 存入数据库
	err = mysql.InsertUser(user)
	return err
}

func Login(p *models.ParamLogin) (string, error) {
	user := &models.User{
		Username: p.Username,
		Password: p.Password,
	}

	if err := mysql.Login(user); err != nil {
		return "", err
	}

	// 生成jwt
	return jwt.GenToken(user.UserID, user.Username)
}
