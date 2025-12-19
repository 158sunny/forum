package redis

import (
	"context"
	"math"
	"strconv"
	"time"

	"ginTest/models"

	"github.com/redis/go-redis/v9"
)

const (
	voteExpiredTime = 24 * 7 * 3600 // 一周后无法投票
)

/*
投票情况

	错误处理，已经投了相应的票，现在重复投票

	正常处理
		direction=1
			1.原来反对,现在赞同
			2.原来中立，现在赞同
		direction=0
			1.原来反对，现在中立
			2.原来赞同，现在中立
		direction=-1
			1.原来赞同，现在反对
			2.原来中立，现在反对

*/

func VotePost(p *models.Vote) (err error) {
	ctx := context.Background()
	// 1.判断是否在投票时间内

	postTime := rdb.ZScore(ctx, getRedisKey(KeyPostTime), p.PostID).Val()
	if float64(time.Now().Unix())-postTime > voteExpiredTime {
		return ErrVoteTimeExpired
	}

	// 2.判断是否已投过重复的票
	direction := rdb.ZScore(ctx, getRedisKey(KeyPostVotedPrefix+p.PostID), p.PostID).Val()
	if p.Direction == direction {
		return ErrVoteDuplicate
	}

	absValue := math.Abs(direction - p.Direction)

	var dir float64
	if p.Direction > direction {
		dir = 1
	} else {
		dir = -1
	}

	// 3.设置事务
	pipeline := rdb.TxPipeline()
	// 3.1 增加帖子对应的分数
	pipeline.ZIncrBy(ctx,
		getRedisKey(KeyPostScore),
		432*absValue*dir,
		p.PostID)
	// 3.2 记录用户投票以及投票类型
	if p.Direction == 0 {
		pipeline.ZRem(ctx, getRedisKey(KeyPostVotedPrefix+p.PostID), p.PostID)
	} else {
		pipeline.ZAdd(ctx, getRedisKey(KeyPostVotedPrefix+p.PostID), redis.Z{
			Score:  p.Direction,
			Member: p.PostID,
		})
	}
	_, err = pipeline.Exec(ctx)
	return err
}

func CreatePost(postID, communityID int64) (err error) {
	ctx := context.Background()
	pipeline := rdb.TxPipeline()

	// 创建帖子创建时间redis
	pipeline.ZAdd(ctx, getRedisKey(KeyPostTime), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: postID,
	})

	// 增加帖子分数
	pipeline.ZAdd(ctx, getRedisKey(KeyPostScore), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: postID,
	})

	pipeline.SAdd(ctx, getRedisKey(KeyCommunityPrefix+strconv.FormatInt(communityID, 10)), postID)

	_, err = pipeline.Exec(ctx)

	return err
}

func GetPostIDsInOrder(p *models.ParamCommunityPostList) ([]string, error) {
	key := getRedisKey(KeyPostTime)
	if p.Order == models.OrderTime {
		key = getRedisKey(KeyPostScore)
	}

	start := (p.Page - 1) * p.Size
	end := p.Page*p.Size - 1

	return rdb.ZRevRange(context.Background(), key, start, end).Result()
}

func GetCommunityPostIDsInOrder(p *models.ParamCommunityPostList) ([]string, error) {
	oKey := getRedisKey(KeyPostTime)
	if p.Order == models.OrderTime {
		oKey = getRedisKey(KeyPostScore)
	}

	key := getRedisKey(oKey + ":" + strconv.FormatInt(p.Community, 10))
	if rdb.Exists(context.Background(), key).Val() < 1 {
		pipeline := rdb.TxPipeline()
		pipeline.ZInterStore(context.Background(), key, &redis.ZStore{
			Keys: []string{getRedisKey(KeyCommunityPrefix + strconv.FormatInt(p.Community, 10)), oKey},
		})
	}
	start := (p.Page - 1) * p.Size
	end := p.Page*p.Size - 1

	return rdb.ZRevRange(context.Background(), key, start, end).Result()
}

func GetPostNum(ids []string) ([]int64, error) {
	ctx := context.Background()
	pipeline := rdb.Pipeline()
	for _, id := range ids {
		pipeline.ZCount(ctx, getRedisKey(KeyPostVotedPrefix+id), "1", "1")
	}
	cmder, err := pipeline.Exec(ctx)
	if err != nil {
		return nil, err
	}
	data := make([]int64, 0, len(cmder))
	for _, cmder := range cmder {
		v := cmder.(*redis.IntCmd).Val()
		data = append(data, v)
	}
	return data, nil
}
