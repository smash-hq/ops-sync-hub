package handler

import (
	"net/http"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/utils"

	"github.com/gin-gonic/gin"
)

type RouterGroup struct {
	CallBackRouter
}

var RouterGroupApp = new(RouterGroup)

type CallBackRouter struct{}

func (c *CallBackRouter) InitCallBackRouter(Router *gin.RouterGroup) {
	ApiRouter := Router.Group("sdk")
	api := ApiGroups.CallbackApi
	{
		ApiRouter.POST("callback", api.Callback)
		ApiRouter.POST("attribution", api.Attribution)
	}
}

// 路由
func Routers() *gin.Engine {
	r := gin.New()
	gin.SetMode(config.DC.System.GinMode)
	r.Use(gin.Recovery())
	r.Use(utils.GinLogger(), utils.GinRecovery(true), crossMiddleware())

	sdkRouter := RouterGroupApp.CallBackRouter
	// 方便统一添加路由组前缀 多服务器上线使用
	PublicGroup := r.Group(config.DC.System.RouterPrefix)
	{
		// 健康监测
		PublicGroup.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, "ok")
		})
	}
	sdkRouter.InitCallBackRouter(PublicGroup)
	utils.Logger.Info("routers register success")
	return r
}

func crossMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*") // 允许所有来源，生产环境可改为具体域名
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		c.Next()
	}
}
