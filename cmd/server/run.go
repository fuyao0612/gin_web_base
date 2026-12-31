package main

import (
	"context"
	"errors"
	"fmt"
	"gin_web_base/internal/dao/mysql"
	"gin_web_base/internal/dao/redis"
	"gin_web_base/internal/router"
	"gin_web_base/internal/setting"
	"gin_web_base/pkg/logger"
	"go.uber.org/zap"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func run(configPath string) error {
	cfg, err := setting.Load(configPath)
	if err != nil {
		return fmt.Errorf("加载配置: %w", err)
	}

	// 启动日志和 Gin 请求日志共用同一个 Zap 日志器。
	appLog, closeLog, err := logger.New(cfg.Log)
	if err != nil {
		return fmt.Errorf("初始化日志: %w", err)
	}

	// 让日志文件一直可用到 run 返回，关机过程也能继续写日志。
	defer func() {
		if err := closeLog(); err != nil {
			log.Printf("关闭日志文件失败: %v", err)
		}
	}()

	// 只记录配置路径，配置结构体里可能含有数据库密码。
	appLog.Info("配置加载完成", zap.String("path", configPath))

	server := &http.Server{
		Addr:    cfg.HTTP.Addr,
		Handler: router.New(appLog),
	}

	// 在 Windows 终端按 Ctrl+C 时，会收到 os.Interrupt。
	// NotifyContext 收到信号后会取消 stopCtx，关闭它的 Done 通道。
	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	//初始化MySQL
	if cfg.MySQL.Enabled {
		// OpenMysql 会创建连接池,并用PingContext验证连接
		// 传入 stopCtx，启动探测期间按 Ctrl+C 也能取消等待。
		db, err := mysql.OpenMysql(stopCtx, cfg.MySQL)
		if err != nil {
			return fmt.Errorf("初始化 MySQL: %w", err)
		}

		defer func() {
			if err := db.Close(); err != nil {
				appLog.Error("关闭 MySQL 连接池失败", zap.Error(err))
			}
		}()

		appLog.Info("MySQL 连接成功", zap.String("addr", cfg.MySQL.Addr))
	}

	//初始化redis
	if cfg.Redis.Enabled {
		// 并用带超时的 PING 验证连接。启动期间按 Ctrl+C 可以取消探测。
		client, err := redis.OpenRedis(stopCtx, cfg.Redis)
		if err != nil {
			// %w 保留原始错误。返回后，程序会在绑定 HTTP 端口前退出。
			return fmt.Errorf("初始化 Redis: %w", err)
		}

		// defer 在 run 返回时执行。正常退出时，HTTP 会先等待在途请求结束，
		// 然后才关闭 Redis。日志文件的关闭更早登记，所以这里还能写日志。
		defer func() {
			if err := client.Close(); err != nil {
				appLog.Error("关闭 Redis 客户端失败", zap.Error(err))
			}
		}()

		// 记录连接地址和逻辑库编号，避免把密码写入日志。
		appLog.Info("Redis 连接成功",
			zap.String("addr", cfg.Redis.Addr),
			zap.Int("db", cfg.Redis.DB),
		)
	}

	// 先绑定端口。端口被占用时会在这里返回错误。
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		appLog.Error("HTTP 端口绑定失败", zap.String("addr", server.Addr), zap.Error(err))
		return fmt.Errorf("监听 HTTP 地址: %w", err)
	}
	appLog.Info("HTTP 服务已监听", zap.String("addr", listener.Addr().String()))

	// 后台处理 HTTP 请求。主流程仍然在下面等待退出信号或服务错误。
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		// 如果还没收到退出信号，服务就返回了错误，例如端口被占用，
		// 直接把错误交给入口处理，避免程序继续等待 Ctrl+C。
		return fmt.Errorf("运行 HTTP 服务: %w", err)
	case <-stopCtx.Done():
		appLog.Info("收到退出信号，开始关闭 HTTP 服务")
	}

	// stopCtx 此时已经取消。用独立的上下文给 Shutdown 提供完整的 5 秒。
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown 先关闭监听，再等待正在处理的请求结束。
	// 如果等待超时或关闭失败，用 Close 关闭剩余的 HTTP 连接。
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("关闭 HTTP 服务: %w", errors.Join(err, server.Close()))
	}

	// Shutdown 会让 ListenAndServe 返回 http.ErrServerClosed。
	// 这是正常关机的返回值。其他错误仍然交给入口处理。
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP 服务退出: %w", err)
	}

	appLog.Info("HTTP 服务已关闭")
	return nil
}
