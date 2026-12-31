package setting

import (
	"fmt"
	"github.com/spf13/viper"
	"strings"
)

// Config 对应 YAML 的顶层结构。每个字段对应一个配置块。
type Config struct {
	HTTP  HTTPConfig  `mapstructure:"http"`
	MySQL MySQLConfig `mapstructure:"mysql"`
	Redis RedisConfig `mapstructure:"redis"`
	Log   LogConfig   `mapstructure:"log"`
}

type HTTPConfig struct {
	Addr string `mapstructure:"addr"`
}

// MySQLConfig 保存后续创建连接池所需的参数。
type MySQLConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	Addr         string `mapstructure:"addr"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

// RedisConfig 保留现有 YAML 中的 Redis 配置，供后续接入时使用。
type RedisConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Addr           string `mapstructure:"addr"`
	Password       string `mapstructure:"password"`
	DB             int    `mapstructure:"db"`
	MaxActiveConns int    `mapstructure:"max_active_conns"`
}

// LogConfig 对应 YAML 顶层的 log 配置块。
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSizeMB  int    `mapstructure:"max_size_mb"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAgeDays int    `mapstructure:"max_age_days"`
}

// Load 从指定的 YAML 文件加载配置。相对路径从程序的工作目录开始解析。
func Load(path string) (Config, error) {
	// 为这次加载创建独立的 Viper 实例，并指定要读取的文件。
	v := viper.New()
	v.SetConfigFile(path)

	// 读取并解析 YAML。文件找不到或 YAML 语法有误时，在这里返回错误。
	if err := v.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("读取配置 %q: %w", path, err)
	}

	// 把 &cfg 传进去，Viper 才能给外面的 cfg 填值。
	// UnmarshalExact 还会检查未对应到结构体的键，例如把 addr 写成 adrr。
	var cfg Config
	if err := v.UnmarshalExact(&cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置 %q: %w", path, err)
	}

	// HTTP 服务每次都会启动，所以 http.addr 始终必填。
	if strings.TrimSpace(cfg.HTTP.Addr) == "" {
		return Config{}, fmt.Errorf("http.addr 不能为空")
	}

	// 只有启用 MySQL 时，才要求填写建连所需的基础参数。
	// 这里只检查有没有填写。账号能否登录、数据库是否存在，由后续的连接探测验证。
	if cfg.MySQL.Enabled {
		if strings.TrimSpace(cfg.MySQL.Addr) == "" ||
			strings.TrimSpace(cfg.MySQL.User) == "" ||
			strings.TrimSpace(cfg.MySQL.Database) == "" {
			return Config{}, fmt.Errorf("启用 MySQL 时必须填写 mysql.addr、mysql.user 和 mysql.database")
		}
	}
	if cfg.Redis.Enabled && (strings.TrimSpace(cfg.Redis.Addr) == "" || cfg.Redis.DB < 0) {
		return Config{}, fmt.Errorf("启用 Redis 时必须填写 redis.addr，且 redis.db 不能小于 0")
	}

	return cfg, nil
}
