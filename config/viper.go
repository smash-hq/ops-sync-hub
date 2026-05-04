package config

import (
	"encoding/json"
	"fmt"
	"ops-sync-hub/internal/utils"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Viper //
// 优先级: 命令行 > 环境变量 > 默认值
// Author [SliverHorn](https://github.com/SliverHorn)
func Viper() *viper.Viper {
	var config string = "application.yml"
	v := viper.New()
	v.SetConfigFile(config)
	v.SetConfigType("yml")
	err := v.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	v.WatchConfig()

	v.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("config file changed:", e.Name)
		if err = v.Unmarshal(&DC); err != nil {
			fmt.Println(err)
		}
	})
	if err = v.Unmarshal(&DC); err != nil {
		panic(err)
	}
	// 打印设备匹配权重
	rules := DC.Rules
	marshal, err := json.MarshalIndent(rules, "", "    ") // 使用 MarshalIndent 添加格式化
	if err != nil {
		panic(err)
	}
	utils.Logger.Info("device fingerprint weights:\n" + string(marshal))
	utils.Logger.Info("threshold:", zap.Float64("threshold", DC.Threshold))
	return v
}
