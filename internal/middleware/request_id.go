package middleware

import (
	"crypto/rand"

	"github.com/gin-gonic/gin"
)

// 两个日志中间件共用这个键，从同一个 Gin 请求上下文读取 ID。
const requestIDKey = "request_id"

// RequestID 为进入 Gin 中间件链的请求生成 ID，并通过响应头返回给客户端。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 这行在每次请求到来时执行，所以每个请求都会生成自己的 ID。
		// rand.Text() 来自 Go 标准库，可以直接在你的 Go 1.26 项目里使用。
		id := rand.Text()

		// Set 把值存到当前请求的 Gin 上下文，供请求日志和 Recovery 读取。
		c.Set(requestIDKey, id)

		// 在后续处理函数写响应之前设置响应头，Apifox 才能收到该 ID。
		c.Header("X-Request-ID", id)

		// 继续执行后面的中间件和路由处理函数。
		c.Next()
	}
}
