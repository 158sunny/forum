package mysql

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"

	"ginTest/models"
)

var secret = "li_Xiao"

func CheckUserExist(username string) error {
	sqlStr := `select count(1) from user where username=?`
	var count int
	if err := db.Get(&count, sqlStr, username); err != nil {
		return err
	}
	if count > 0 {
		return ErrorUserExist
	}

	return nil
}

func InsertUser(user *models.User) (err error) {
	sqlStr := `insert into user(user_id,username,password) values(?,?,?)`

	// 密码加密
	user.Password, err = encryptPassword(user.Password)
	if err != nil {
		return err
	}

	_, err = db.Exec(sqlStr, user.UserID, user.Username, user.Password)
	return err
}

func Login(user *models.User) error {
	oPassword := user.Password
	sqlStr := `select user_id,username,password from user where username=?`
	err := db.Get(user, sqlStr, user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrorUserNotExist
	}
	if err != nil {
		return err
	}
	encryptPassword, err := encryptPassword(oPassword)
	if err != nil {
		return err
	}
	if encryptPassword != user.Password {
		return ErrorInvalidPassword
	}
	return nil
}

// GetUserNameByID 根据用户id获取用户名
func GetUserNameByID(id int64) (username string, err error) {
	sqlStr := "select username from user where user_id=?"
	err = db.Get(&username, sqlStr, id)
	return username, err
}

func encryptPassword(password string) (string, error) {
	h := md5.New()
	if _, err := h.Write([]byte(secret)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum([]byte(password))), nil
}
