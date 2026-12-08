package bootstrap

import (
	"fmt"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	"ops-server/internal/config"
	"ops-server/internal/pkg/dbx"
)

// OpenDB 打开数据库连接。支持 mysql 与 postgres。
// 结构版本校验不在此处：迁移由 main 流程中的 Migrate 自动执行。
func OpenDB(cfg *config.Config) (*sqlx.DB, error) {
	var db *sqlx.DB
	switch cfg.DBDriver {
	case "mysql":
		dsn, err := withMySQLCredentials(cfg.DBDSN, cfg.DBUser, cfg.DBPassword)
		if err != nil {
			return nil, err
		}
		conn, err := mysqlDriver.MySQLDriver{}.OpenConnector(withMySQLDefaults(dsn,
			cfg.DBDialTimeout, cfg.DBReadTimeout, cfg.DBWriteTimeout))
		if err != nil {
			return nil, fmt.Errorf("parse mysql dsn: %w", err)
		}
		db = dbx.OpenConnector(conn, "mysql", cfg.DBLogSQL)
	case "postgres", "postgresql":
		connCfg, err := withPostgresCredentials(cfg.DBDSN, cfg.DBUser, cfg.DBPassword)
		if err != nil {
			return nil, err
		}
		db = dbx.OpenConnector(stdlib.GetConnector(*connCfg), "postgres", cfg.DBLogSQL)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.DBDriver)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	// 连接池按配置收敛：低并发内部系统不需要大池，超时参数防止慢查询占死连接
	dbx.ConfigureTuned(db.DB, cfg.DBMaxOpen, cfg.DBMaxIdle,
		time.Duration(cfg.DBConnLife)*time.Second, time.Duration(cfg.DBConnIdle)*time.Second)
	return db, nil
}

// withPostgresCredentials 解析 PostgreSQL 连接串并覆写用户名/密码。
func withPostgresCredentials(dsn, user, password string) (*pgx.ConnConfig, error) {
	connCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres dsn: %w", err)
	}
	if user != "" {
		connCfg.User = user
	}
	if password != "" {
		connCfg.Password = password
	}
	return connCfg, nil
}

// withMySQLCredentials 用独立配置的用户名/密码覆盖 DSN 中的凭据。
func withMySQLCredentials(dsn, user, password string) (string, error) {
	if user == "" && password == "" {
		return dsn, nil
	}
	connCfg, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		return "", fmt.Errorf("parse mysql dsn: %w", err)
	}
	if user != "" {
		connCfg.User = user
	}
	if password != "" {
		connCfg.Passwd = password
	}
	return connCfg.FormatDSN(), nil
}

// withMySQLDefaults 补齐常用参数，避免驱动默认值导致时间字段无法扫描。
// dial/read/write timeout 为网络层兜底（秒）：连接建立、读、写超时，
// 防止网络抖动把连接永久挂死；read 需覆盖报表类慢查询，DSN 显式值优先。
// multiStatements 支持整文件执行迁移脚本（含多条语句），漏配会导致迁移失败。
func withMySQLDefaults(dsn string, dialSec, readSec, writeSec int) string {
	defaults := []string{"charset=utf8mb4", "parseTime=True", "loc=Local", "multiStatements=true",
		fmt.Sprintf("timeout=%ds", dialSec),
		fmt.Sprintf("readTimeout=%ds", readSec),
		fmt.Sprintf("writeTimeout=%ds", writeSec)}
	base, query, _ := strings.Cut(dsn, "?")

	has := func(key string) bool {
		for _, kv := range strings.Split(query, "&") {
			if k, _, ok := strings.Cut(kv, "="); ok && k == key {
				return true
			}
		}
		return false
	}

	var missing []string
	for _, kv := range defaults {
		key, _, _ := strings.Cut(kv, "=")
		if !has(key) {
			missing = append(missing, kv)
		}
	}
	if len(missing) == 0 {
		return dsn
	}
	extra := strings.Join(missing, "&")
	if query == "" {
		return base + "?" + extra
	}
	return dsn + "&" + extra
}
