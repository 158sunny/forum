package mysql

import (
	"strings"

	"ginTest/models"

	"github.com/jmoiron/sqlx"
)

func CreatePost(p *models.Post) (err error) {
	sqlStr := `insert into post(post_id,title,content,author_id,community_id)values(?,?,?,?,?)`
	_, err = db.Exec(sqlStr, p.ID, p.Title, p.Content, p.AuthorID, p.CommunityID)
	return err
}

func GetPostDetail(id int64) (p *models.Post, err error) {
	sqlStr := `select post_id,title,content,author_id,community_id,create_time 
             from post 
             where post_id = ?`
	p = &models.Post{}
	err = db.Get(p, sqlStr, id)
	return p, err
}

// GetPostDetailList 获取帖子数组
func GetPostDetailList(ids []string) (posts []*models.Post, err error) {
	sqlStr := `select post_id,title,content,author_id,community_id,create_time 
	from post 
	where post_id in (?)
	order by find_in_set(post_id,?)`

	query, args, err := sqlx.In(sqlStr, ids, strings.Join(ids, ","))
	if err != nil {
		return nil, err
	}

	query = db.Rebind(query)
	err = db.Select(&posts, query, args...)
	return posts, err
}
