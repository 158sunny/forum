package logic

import (
	"ginTest/dao/mysql"
	"ginTest/models"
)

func GetCommunityList() (*[]models.Community, error) {
	return mysql.GetCommunityList()
}

func GetCommunityDetail(id int64) (*models.CommunityDetails, error) {
	return mysql.GetCommunityDetailByID(id)
}
