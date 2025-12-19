package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ginTest/controllers"

	"ginTest/dao/mysql"
	"ginTest/dao/redis"

	"ginTest/logger"

	"ginTest/routes"
	"ginTest/settings"

	"ginTest/pkg/snowflake"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// @title web_app
// @version 1.0
// @description 帖子系统服务

// @contact.name Li
// @contact.url http://www.swagger.io/support
// @contact.email 1584637407@qq.com

// @host localhost:8081
// @BasePath /api/v1

// Basic Auth
// @securityDefinitions.basic BasicAuth

// OAuth2
// @securitydefinitions.oauth2.application OAuth2Application
// @tokenUrl https://example.com/oauth/token
// @scope.read Grants read access
// @scope.write Grants write access

// API Key
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
// go web脚手架
func main() {
	configFile := flag.String("config", "config.yaml", "config file")
	flag.Parse()
	// 1.加载配置文件
	if err := settings.Init(*configFile); err != nil {
		fmt.Printf("init settings failed,err:%v\n", err)
		return
	}
	// 2.初始化日志
	if err := logger.Init(); err != nil {
		fmt.Printf("init logger failed,err:%v\n", err)
		return
	}

	// 3.初始化数据库连接
	if err := mysql.Init(); err != nil {
		zap.L().Error("init mysql failed,err:%v\n", zap.Error(err))
		return
	}
	defer mysql.Close()
	// 4.初始化redis连接
	if err := redis.Init(); err != nil {
		zap.L().Error("init redis failed,err:%v\n", zap.Error(err))
		return
	}
	defer redis.Close()

	// 初始化id生成器
	if err := snowflake.Init(viper.GetString("app.start_time"), viper.GetInt64("app.machine_id")); err != nil {
		zap.L().Error("init snowflake failed,err:%v\n", zap.Error(err))
		return
	}

	// 初始化gin框架中的内置的校验器使用的错误解释（中文or英文）
	if err := controllers.InitTrans("zh"); err != nil {
		zap.L().Error("init gin trans failed,err:%v\n", zap.Error(err))
		return
	}

	// 5.注册路由
	r := routes.Setup()
	// 6.启动服务（优雅关机）

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", viper.GetInt("app.port")),
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.L().Fatal("listen error", zap.Error(err))
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	zap.L().Info("Shutdown Server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Error("Server Shutdown error", zap.Error(err))
	}
	zap.L().Info("Server exiting")
}
