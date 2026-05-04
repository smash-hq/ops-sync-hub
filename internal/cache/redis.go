package cache

import (
	"context"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/utils"

	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

var Redis redis.UniversalClient

func InitRedis() {
	redisCfg := config.DC.Redis
	var client redis.UniversalClient
	// 使用集群模式
	if redisCfg.UseCluster {
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    redisCfg.ClusterAddrs,
			Password: redisCfg.Password,
		})
	} else {
		// 使用单例模式
		client = redis.NewClient(&redis.Options{
			Addr:     redisCfg.Addr,
			Password: redisCfg.Password,
			DB:       redisCfg.DB,
		})
	}
	pong, err := client.Ping(context.Background()).Result()
	if err != nil {
		utils.Logger.Error("redis connect ping failed, err:", zap.Error(err))
		panic(err)
	} else {
		utils.Logger.Info("redis connect ping response:", zap.String("pong", pong))
		Redis = client
	}
}
