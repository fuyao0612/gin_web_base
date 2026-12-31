package router

import (
	"gin_web_base/internal/middleware"
	"gin_web_base/internal/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// New 接收日志器,返回gin引擎
func New(log *zap.Logger) *gin.Engine {
	engine := gin.New()

	// Use 把请求日志注册为全局中间件。先注册它，再注册路由，
	// 这样下面的 /health 就会经过这个中间件。
	engine.Use(
		middleware.RequestID(),
		middleware.RequestLogger(log),
		middleware.Recovery(log),
	)

	engine.GET("/health", func(c *gin.Context) {
		response.ResponseSuccess(c, "ok")
	})

	// 仅用于本地验证。故意在写任何响应之前触发 panic。
	engine.GET("/debug/panic", func(c *gin.Context) {
		panic("测试 Recovery 中间件")
	})

	return engine
}
