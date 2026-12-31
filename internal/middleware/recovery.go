package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"runtime/debug"
)

// Recovery 捕获处理 HTTP 请求时发生的 panic，并用应用已有的 Zap 日志器记录。
func Recovery(log *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {

		log.Error("HTTP 请求发生 panic",
			zap.String("request_id", c.GetString(requestIDKey)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Any("panic", recovered),
			zap.ByteString("stack", debug.Stack()),
		)

		// 如果响应头已经发给客户端，HTTP 状态码就无法再改成 500。
		// 此时只中止后续处理，避免往已经开始发送的响应里追加一段 JSON。
		if c.Writer.Written() {
			c.Abort()
			return
		}

		// 中止后续处理并返回通用错误。具体异常和堆栈留在服务端日志里。
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部错误",
		})
	})
}
