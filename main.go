package main

import (
	"ops-sync-hub/config"
	"ops-sync-hub/internal"
	"ops-sync-hub/internal/service"
	"ops-sync-hub/internal/utils"

	"go.uber.org/zap"
)

func main() {
	utils.InitLogger()
	config.Viper()

	err := service.BuildMatcherFromConfig(config.DC)
	if err != nil {
		utils.Logger.Error("BuildMatcherFromConfig error: ", zap.Error(err))
	}
	// 启动server
	internal.RunServer()
}
