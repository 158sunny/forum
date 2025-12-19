package settings

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Init 读取配置文件
func Init(fileName string) (err error) {
	// viper.SetConfigName("config")
	// viper.SetConfigType("yaml")
	// viper.AddConfigPath(".")
	// viper.AddConfigPath("/settings/")

	viper.SetConfigFile(fileName)

	if err := viper.ReadInConfig(); err != nil {
		// 配置文件加载错误
		fmt.Printf("viper.ReadInConfig() failed,err:%v\n", err)
		return err
	}

	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("Config file changed:", e.Name)
	})

	return err
}
