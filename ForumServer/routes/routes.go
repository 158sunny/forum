package routes

import (
	"net/http"

	_ "ginTest/docs"

	"ginTest/middlewares"

	"ginTest/controllers"

	"ginTest/logger"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func Setup() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	mode := viper.GetString("app.mode")
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(logger.GinLogger(), logger.GinRecovery(true))
	r.LoadHTMLFiles("./templates/index.html")
	r.Static("/static", "./static")
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	v1 := r.Group("/api/v1")
	v1.POST("/signup", controllers.RegisterHandler)
	v1.POST("/login", controllers.LoginHandler)
	v1.GET("/posts", controllers.GetPostDetailListHandler)
	v1.GET("/community", controllers.CommunityHandler)
	v1.GET("/community/:id", controllers.CommunityDetailHandler)
	v1.GET("/post/:id", controllers.GetPostDetailHandler)
	v1.Use(middlewares.JWTAuthMiddleware())

	{

		v1.POST("/post", controllers.CreatePostHandler)

		v1.POST("/vote", controllers.PostVoteHandler)
	}

	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	pprof.Register(r)
	return r
}
