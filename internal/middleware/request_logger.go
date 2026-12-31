package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"time"
)

// RequestLogger 接收入口创建的日志器，返回一个可以交给 Gin 的中间件。
func RequestLogger(log *zap.Logger) gin.HandlerFunc {
	// 外层函数在注册中间件时执行,这里返回的函数在每次请求时执行
	// 所以每个请求都会有自己的 start，但共用传进来的日志器。
	return func(c *gin.Context) {
		start := time.Now()

		// 执行后续中间件和路由处理函数。对 /health 来说，
		// 路由处理函数会在这期间写入状态码和 JSON 响应。
		c.Next()

		// 等后续处理结束，再读取响应状态码并计算耗时。
		// URL.Path 只取路径部分，例如 /health，不包含 ? 后的查询参数。
		log.Info("HTTP 请求完成",
			zap.String("request_id", c.GetString(requestIDKey)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Int64("latency_us", time.Since(start).Microseconds()),
		)
	}
}
