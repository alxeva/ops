// Package dbx 提供 database/sql + sqlx 的通用能力：
// 实体映射（不生成 SQL）、连接池配置、动态 SET 片段与方言辅助。
package dbx

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func init() {
	// 实体字段与数据库列统一走 snake_case 映射，避免给每个字段写 db tag。
	sqlx.NameMapper = SnakeCase
}

// SnakeCase 把 Go 字段名转换为 snake_case，正确处理 ID/URL 等连续大写缩写。
func SnakeCase(s string) string {
	if s == "" {
		return ""
	}
	rs := []rune(s)
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i, r := range rs {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := rs[i-1]
			prevLowerOrDigit := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
			nextLower := i+1 < len(rs) && rs[i+1] >= 'a' && rs[i+1] <= 'z'
			if prevLowerOrDigit || (prev >= 'A' && prev <= 'Z' && nextLower) {
				b.WriteByte('_')
			}
		}
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Configure 设置连接池参数。
func Configure(db *sql.DB) {
	ConfigureTuned(db, 10, 5, time.Hour, 10*time.Minute)
}

// ConfigureTuned 按配置设置连接池：内部系统并发低，10/5 足够；
// 连接定期回收，避免共享 MySQL 实例上的长连接老化。
func ConfigureTuned(db *sql.DB, maxOpen, maxIdle int, connLifetime, connIdleTime time.Duration) {
	if maxOpen <= 0 {
		maxOpen = 10
	}
	if maxIdle <= 0 {
		maxIdle = 5
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	if connLifetime <= 0 {
		connLifetime = time.Hour
	}
	if connIdleTime <= 0 {
		connIdleTime = 10 * time.Minute
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(connLifetime)
	db.SetConnMaxIdleTime(connIdleTime)
}

// Wrap 把标准库连接包装为 sqlx.DB。
func Wrap(db *sql.DB, driverName string) *sqlx.DB {
	Configure(db)
	return sqlx.NewDb(db, driverName)
}

// DriverName 把驱动名规范化为 sqlx 可识别的名称（用于占位符风格判断）。
func DriverName(driver string) string {
	switch strings.ToLower(driver) {
	case "postgres", "postgresql", "pgx":
		return "postgres"
	default:
		return "mysql"
	}
}

// BuildSet 由白名单字段生成 "a = ?, b = ?" 片段与参数。
// 列名必须由调用方固定提供，禁止直接使用外部输入。
func BuildSet(fields map[string]interface{}) (string, []interface{}) {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	args := make([]interface{}, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+" = ?")
		args = append(args, fields[k])
	}
	return strings.Join(parts, ", "), args
}

// IsDuplicate 判断是否为唯一键冲突。
func IsDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1062
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "unique failed")
}

// IsNoRows 判断是否“未查询到记录”。
func IsNoRows(err error) bool { return errors.Is(err, sql.ErrNoRows) }

// IDExecer 同时被 *sqlx.DB 与 *sqlx.Tx 满足，用于插入后取回自增主键。
type IDExecer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Get(dest interface{}, query string, args ...interface{}) error
	Rebind(query string) string
	DriverName() string
}

// InsertID 插入并返回自增主键：Postgres 用 RETURNING，MySQL 用 LastInsertId。
func InsertID(ex IDExecer, query string, args ...interface{}) (uint64, error) {
	if ex.DriverName() == "postgres" {
		var id uint64
		if err := ex.Get(&id, ex.Rebind(query+" RETURNING id"), args...); err != nil {
			return 0, err
		}
		return id, nil
	}
	res, err := ex.Exec(ex.Rebind(query), args...)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

// NewID 生成带前缀的随机标识，用于链路号、JWT jti 等。
func NewID(prefix string) string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return prefix + "_" + hex.EncodeToString(buf)
}
