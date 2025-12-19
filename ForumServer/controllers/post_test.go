package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreatePostHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	router.POST("/post", CreatePostHandler)
	body := `{
		"community_id": "123",
		"title": "test",
		"content": "test"
	}`
	req, _ := http.NewRequest("POST", "/post", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
	// assert.Contains(t, w.Body.String(), "需要登录")

	res := new(ResponseData)
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Error(err)
	}
	assert.Equal(t, res.Code, CodeNeedAuth)
}
