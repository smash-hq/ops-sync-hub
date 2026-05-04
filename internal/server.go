package internal

import (
	"fmt"
	"net/http"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/cache"
	"ops-sync-hub/internal/handler"
	"ops-sync-hub/internal/repository/ch"
	"ops-sync-hub/internal/service"
	"ops-sync-hub/internal/utils"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type server interface {
	ListenAndServe() error
}

func initServer(address string, engine *gin.Engine) server {
	return &http.Server{
		Addr:           address,
		Handler:        engine,
		ReadTimeout:    20 * time.Second,
		WriteTimeout:   20 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
}

func RunServer() {
	// 初始化任务服务
	service.InitTaskService()

	// 初始化redis
	cache.InitRedis()

	//初始化clickhouse
	ch.InitClickHouseORM()

	// 初始化路由服务
	engine := handler.Routers()

	address := fmt.Sprintf(":%d", config.DC.System.Addr)
	s := initServer(address, engine)
	utils.Logger.Info("server run success on ", zap.String("address", address))
	utils.Logger.Error(s.ListenAndServe().Error())
}
