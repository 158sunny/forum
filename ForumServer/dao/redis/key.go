package redis

import (
	"github.com/spf13/viper"
)

const (
	KeyPostTime        = "post:time"   // zset;记录发帖时间
	KeyPostScore       = "post:score"  // zset:记录帖子得分
	KeyPostVotedPrefix = "post:voted:" // zset:记录用户以及投票类型，参数是postID
	KeyCommunityPrefix = "community:"  // set:记录社区底下的帖子,参数是communityID
)

func getRedisKey(key string) string {
	KeyPrefix := viper.GetString("app.name")
	return KeyPrefix + ":" + key
}
