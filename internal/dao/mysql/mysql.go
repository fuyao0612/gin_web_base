package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gin_web_base/internal/setting"
	"github.com/go-sql-driver/mysql"
	"time"
)

// OpenMysql OpenMySQL 创建共享的连接池并验证连接。成功后，调用方负责关闭连接池。
func OpenMysql(ctx context.Context, cfg setting.MySQLConfig) (*sql.DB, error) {
	// 把连接参数直接交给驱动
	driverCfg := mysql.NewConfig()
	driverCfg.Net = "tcp"
	driverCfg.Addr = cfg.Addr
	driverCfg.User = cfg.User
	driverCfg.Passwd = cfg.Password
	driverCfg.DBName = cfg.Database
	driverCfg.ParseTime = true // 可将 DATE 和 DATETIME 读入 time.Time。

	connector, err := mysql.NewConnector(driverCfg)
	if err != nil {
		return nil, fmt.Errorf("创建 MySQL 连接器: %w", err)
	}

	// *sql.DB 管理一组可复用的连接。这里设置单个应用实例的连接上限。
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	// OpenDB 创建池句柄。PingContext 才会实际建连并验证账号和数据库。
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(probeCtx); err != nil {
		// 探测失败时，连接池还没有交给入口，由这里负责关闭。
		return nil, fmt.Errorf("探测 MySQL 连接: %w", errors.Join(err, db.Close()))
	}

	return db, nil
}
