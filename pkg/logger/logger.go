package logger

import (
	"errors"
	"fmt"
	"gin_web_base/internal/setting"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// New 返回日志器和文件关闭函数。调用方在服务退出时调用关闭函数。
func New(cfg setting.LogConfig) (*zap.Logger, func() error, error) {
	// 把 "info" 这样的配置文字转换成 Zap 认识的日志级别。
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, nil, fmt.Errorf("解析 log.level: %w", err)
	}
	if strings.TrimSpace(cfg.Filename) == "" {
		return nil, nil, fmt.Errorf("log.filename 不能为空")
	}
	if cfg.MaxSizeMB <= 0 || cfg.MaxBackups < 0 || cfg.MaxAgeDays < 0 {
		return nil, nil, fmt.Errorf("日志文件大小上限必须大于 0，备份数和保留天数不能为负")
	}

	// 创建 Lumberjack 日志器前先检查目标文件，权限和路径问题会在服务启动前暴露。
	if err := prepareLogFile(cfg.Filename); err != nil {
		// 带上配置路径和底层错误返回。此时还没有可供调用方使用的日志器。
		return nil, nil, fmt.Errorf("准备日志文件 %q: %w", cfg.Filename, err)
	}
	fileWriter := &lumberjack.Logger{
		Filename:   cfg.Filename,
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
	}

	// Core 决定日志怎么编码、写到哪里，以及最低记录什么级别。
	encoder := zap.NewProductionEncoderConfig()
	encoder.EncodeTime = zapcore.ISO8601TimeEncoder

	consoleCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoder),
		zapcore.Lock(os.Stdout),
		level,
	)
	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoder),
		zapcore.AddSync(fileWriter),
		level,
	)

	// 同一个日志器交给 main 和 Gin 中间件，两处输出就会收到同一条日志。
	appLog := zap.New(zapcore.NewTee(consoleCore, fileCore), zap.AddCaller())
	closeLog := func() error {
		// 先调用 Zap 的同步接口，再关闭 Lumberjack 写入器。两步都执行，Join 收集两步的错误。
		if err := errors.Join(appLog.Sync(), fileWriter.Close()); err != nil {
			// 如果清理有任何错误，包装成日志关闭错误供入口合并。
			return fmt.Errorf("关闭日志输出: %w", err)
		}
		// 两个清理动作都成功时返回 nil。
		return nil
	}
	// 把日志器与它对应的清理函数一起交给入口，第三个返回值为 nil 表示创建成功。
	return appLog, closeLog, nil
}

// prepareLogFile 提前验证路径可写，避免启动后才从日志器的内部错误看到失败。
func prepareLogFile(path string) error {
	// 递归创建日志父目录。目录已存在时可继续，遇到文件占位或权限不足时会失败。
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		// 把目录错误交给 New，在外层补上目标日志路径。
		return err
	}
	// 读取文件元信息，用于判断文件是否存在以及它是不是普通文件。
	info, err := os.Stat(path)
	// 不存在可以继续走创建流程。其他 Stat 错误会妨碍判断路径是否可以安全使用。
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// 把原始文件系统错误交回给调用方包装。
		return err
	}
	// 只有 Stat 成功才使用 info。已有目标是目录或设备等非普通文件时拒绝启动。
	if err == nil && !info.Mode().IsRegular() {
		// 给出明确的路径类型错误，避免把目录当成日志文件。
		return fmt.Errorf("日志路径必须指向普通文件")
	}

	// 以追加模式检查文件，保留历史内容，把轮转留给 Lumberjack。
	// 以仅写、追加模式打开，缺失时创建。0o600 指定新文件的默认访问权限。
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	// 打开失败通常说明目标不可写，此处立即终止准备流程。
	if err != nil {
		// 返回底层打开错误，保留操作系统的失败原因。
		return err
	}
	// 验证通过后立即关闭临时句柄，实际写日志时由 Lumberjack 自行打开。
	return file.Close()
}
