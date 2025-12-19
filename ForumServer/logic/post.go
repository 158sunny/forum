package logic

import (
	"strconv"

	"ginTest/dao/mysql"
	"ginTest/dao/redis"
	"ginTest/models"
	"ginTest/pkg/snowflake"

	"go.uber.org/zap"
)

func CreatePost(p *models.Post) (err error) {
	p.ID = snowflake.GetID()

	err = mysql.CreatePost(p)
	if err != nil {
		zap.L().Error("mysql.CreatePost failed", zap.Error(err))
		return err
	}

	err = redis.CreatePost(p.ID, p.CommunityID)
	if err != nil {
		zap.L().Error("redis.CreatePost failed", zap.Error(err))
	}
	return err
}

func GetPostDetail(id int64) (p *models.APIPostDetail, err error) {
	// 获取帖子详细信息
	post, err := mysql.GetPostDetail(id)
	if err != nil {
		zap.L().Error("mysql.GetPostDetail(id) failed", zap.Int64("post_id", id))
		return nil, err
	}

	// 根据用户id获取用户名字
	username, err := mysql.GetUserNameByID(post.AuthorID)
	if err != nil {
		zap.L().Error("mysql.GetUserNameByID(id) failed",
			zap.Int64("author_id", post.AuthorID),
			zap.Error(err))
		return p, err
	}

	// 获取社区详细信息
	community, err := mysql.GetCommunityDetailByID(post.CommunityID)
	if err != nil {
		zap.L().Error("mysql.GetCommunityDetailByID(id) failed", zap.Int64("community_id", post.CommunityID))
		return p, err
	}

	p = &models.APIPostDetail{
		AuthorName:       username,
		Post:             post,
		CommunityDetails: community,
	}
	return p, nil
}

func GetPostDetailList(p *models.ParamCommunityPostList) (data []*models.APIPostDetail, err error) {
	var ids []string
	if p.Community == 0 {
		// 获取对应order的id数组
		ids, err = redis.GetPostIDsInOrder(p)
		if err != nil {
			zap.L().Error("redis.GetPostIDsInOrder failed", zap.Error(err))
			return nil, err
		}
	} else {
		ids, err = redis.GetCommunityPostIDsInOrder(p)
		if err != nil {
			zap.L().Error("redis.GetCommunityPostIDsInOrder failed", zap.Error(err))
			return nil, err
		}
	}

	if len(ids) == 0 {
		zap.L().Debug("redis.GetPostIDsInOrder() return empty posts")
		return data, err
	}

	// 获取帖子详情数组
	posts, err := mysql.GetPostDetailList(ids)
	if err != nil {
		zap.L().Error("mysql.GetPostDetailList failed", zap.Error(err))
		return nil, err
	}

	// 通过pipeline查询投票数量
	postsNum, err := redis.GetPostNum(ids)
	if err != nil {
		zap.L().Error("redis.GetPostNum failed", zap.Error(err))
		return nil, err
	}

	data = make([]*models.APIPostDetail, 0, len(posts))
	for index, post := range posts {
		// 根据用户id获取用户名字
		username, err := mysql.GetUserNameByID(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserNameByID(id) failed",
				zap.Int64("author_id", post.AuthorID),
				zap.Error(err))
			return data, err
		}

		// 获取社区详细信息
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID(id) failed", zap.Int64("community_id", post.CommunityID))
			return data, err
		}

		postDetail := &models.APIPostDetail{
			AuthorName:       username,
			VoteNum:          strconv.FormatInt(postsNum[index], 10),
			Post:             post,
			CommunityDetails: community,
		}

		data = append(data, postDetail)
	}
	return data, nil
}

func VotePost(userID int64, p *models.ParamVoteData) (err error) {
	vote := &models.Vote{
		UserID:    strconv.FormatInt(userID, 10),
		PostID:    strconv.FormatInt(p.PostID, 10),
		Direction: float64(p.Direction),
	}
	// 调用dao层处理
	return redis.VotePost(vote)
}
