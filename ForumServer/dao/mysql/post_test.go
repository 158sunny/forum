package mysql

import (
	"testing"

	"ginTest/settings"

	"ginTest/models"
)

func TestCreatePost(t *testing.T) {
	if err := settings.Init("../../config.yaml"); err != nil {
		t.Error(err)
	}
	if err := Init(); err != nil {
		t.Error(err)
	}
	post := models.Post{
		ID:          10,
		AuthorID:    123,
		CommunityID: 456,
		Title:       "test post",
		Content:     "test post",
	}

	err := CreatePost(&post)
	if err != nil {
		t.Error(err)
	}
	t.Log("CreatePost() success")
}
