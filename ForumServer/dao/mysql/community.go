package mysql

import (
	"database/sql"
	"errors"

	"ginTest/models"

	"go.uber.org/zap"
)

func GetCommunityList() (communityList *[]models.Community, err error) {
	sqlStr := "select community_id,community_name from community"
	communityList = &[]models.Community{}
	err = db.Select(communityList, sqlStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			zap.L().Warn("there is no community in db")
			err = nil
		}
	}
	return communityList, err
}

func GetCommunityDetailByID(id int64) (communityDetails *models.CommunityDetails, err error) {
	sqlStr := "select community_id,community_name,introduction,create_time from community where id =?"
	communityDetails = &models.CommunityDetails{}
	err = db.Get(communityDetails, sqlStr, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrorInvalidID
		}
	}
	return communityDetails, err
}
