package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gin_web_base/internal/setting"

	"github.com/redis/go-redis/v9"
)

// OpenRedis 创建共享客户端并验证连接。客户端内部管理连接池。
func OpenRedis(ctx context.Context, cfg setting.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:                  cfg.Addr,
		Password:              cfg.Password,
		DB:                    cfg.DB,
		ContextTimeoutEnabled: true,
	})

	// 创建客户端后执行 PING，验证实际建连、认证与逻辑库选择。
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(probeCtx).Err(); err != nil {
		return nil, fmt.Errorf("探测 Redis 连接: %w", errors.Join(err, client.Close()))
	}

	return client, nil
}
