package dbx

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/pkg/logger"
)

// SQL 追踪：替换 GORM 自带的日志能力，log_sql 打开时逐条记录 SQL，
// 关闭时只记录慢查询与错误，便于按日志统计查询条数、定位问题 SQL。
var dbLog = logger.For("ops-server/pkg/dbx")

const slowQuery = 200 * time.Millisecond

// OpenConnector 用已有连接器打开连接池，适用于可覆写凭据或复用驱动解析结果的场景。
func OpenConnector(base driver.Connector, driverName string, logSQL bool) *sqlx.DB {
	sqlDB := sql.OpenDB(&traceConnector{base: base, logSQL: logSQL})
	Configure(sqlDB)
	return sqlx.NewDb(sqlDB, DriverName(driverName))
}

type traceConnector struct {
	base   driver.Connector
	logSQL bool
}

func (c *traceConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.base.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &traceConn{Conn: conn, logSQL: c.logSQL}, nil
}

func (c *traceConnector) Driver() driver.Driver { return c.base.Driver() }

// traceConn 保留原连接的可选接口（ExecContext/QueryContext 等），不可用时返回 ErrSkip 由标准库回退。
type traceConn struct {
	driver.Conn
	logSQL bool
}

func (c *traceConn) Prepare(query string) (driver.Stmt, error) {
	stmt, err := c.Conn.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &traceStmt{Stmt: stmt, query: query, logSQL: c.logSQL}, nil
}

func (c *traceConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if pc, ok := c.Conn.(driver.ConnPrepareContext); ok {
		stmt, err := pc.PrepareContext(ctx, query)
		if err != nil {
			return nil, err
		}
		return &traceStmt{Stmt: stmt, query: query, logSQL: c.logSQL}, nil
	}
	return c.Prepare(query)
}

func (c *traceConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	ex, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	start := time.Now()
	res, err := ex.ExecContext(ctx, query, args)
	rows := -1
	if res != nil {
		if n, e := res.RowsAffected(); e == nil {
			rows = int(n)
		}
	}
	emitSQL(query, args, time.Since(start), rows, err, c.logSQL)
	return res, err
}

func (c *traceConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	start := time.Now()
	rows, err := q.QueryContext(ctx, query, args)
	if err != nil {
		emitSQL(query, args, time.Since(start), 0, err, c.logSQL)
		return nil, err
	}
	return newTraceRows(rows, start, query, args, c.logSQL), nil
}

func (c *traceConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.Conn.(driver.ConnBeginTx); ok {
		return bt.BeginTx(ctx, opts)
	}
	return nil, driver.ErrSkip
}

// traceStmt 覆盖走 Prepare 路径的驱动；现代驱动一般直接命中 ExecContext/QueryContext。
type traceStmt struct {
	driver.Stmt
	query  string
	logSQL bool
}

func (s *traceStmt) Exec(args []driver.Value) (driver.Result, error) {
	start := time.Now()
	res, err := s.Stmt.Exec(args)
	rows := -1
	if res != nil {
		if n, e := res.RowsAffected(); e == nil {
			rows = int(n)
		}
	}
	emitSQL(s.query, named(args), time.Since(start), rows, err, s.logSQL)
	return res, err
}

func (s *traceStmt) Query(args []driver.Value) (driver.Rows, error) {
	start := time.Now()
	rows, err := s.Stmt.Query(args)
	if err != nil {
		emitSQL(s.query, named(args), time.Since(start), 0, err, s.logSQL)
		return nil, err
	}
	return newTraceRows(rows, start, s.query, named(args), s.logSQL), nil
}

func (s *traceStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	ex, ok := s.Stmt.(driver.StmtExecContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	start := time.Now()
	res, err := ex.ExecContext(ctx, args)
	rows := -1
	if res != nil {
		if n, e := res.RowsAffected(); e == nil {
			rows = int(n)
		}
	}
	emitSQL(s.query, args, time.Since(start), rows, err, s.logSQL)
	return res, err
}

func (s *traceStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := s.Stmt.(driver.StmtQueryContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	start := time.Now()
	rows, err := q.QueryContext(ctx, args)
	if err != nil {
		emitSQL(s.query, args, time.Since(start), 0, err, s.logSQL)
		return nil, err
	}
	return newTraceRows(rows, start, s.query, args, s.logSQL), nil
}

// traceRows 在结果集读完或关闭时记录耗时与行数。
// 同时把文本列的 NULL 归一为空串：实体中的文本字段均为 string，
// 而历史数据（GORM 时代或外部写入）可能存在 NULL，database/sql 无法把 NULL 扫描进 string。
type traceRows struct {
	driver.Rows
	start    time.Time
	query    string
	args     []driver.NamedValue
	logSQL   bool
	textCols []bool
	count    int
	once     sync.Once
}

func newTraceRows(rows driver.Rows, start time.Time, query string, args []driver.NamedValue, logSQL bool) *traceRows {
	r := &traceRows{Rows: rows, start: start, query: query, args: args, logSQL: logSQL}
	if ct, ok := rows.(driver.RowsColumnTypeDatabaseTypeName); ok {
		cols := rows.Columns()
		r.textCols = make([]bool, len(cols))
		for i := range cols {
			t := strings.ToUpper(ct.ColumnTypeDatabaseTypeName(i))
			r.textCols[i] = strings.Contains(t, "CHAR") || strings.Contains(t, "TEXT") || strings.Contains(t, "CLOB")
		}
	}
	return r
}

func (r *traceRows) Next(dest []driver.Value) error {
	err := r.Rows.Next(dest)
	if err != nil {
		r.flush()
		return err
	}
	if r.textCols != nil {
		for i, isText := range r.textCols {
			if isText && dest[i] == nil {
				dest[i] = ""
			}
		}
	}
	r.count++
	return nil
}

func (r *traceRows) Close() error {
	err := r.Rows.Close()
	r.flush()
	return err
}

func (r *traceRows) flush() {
	r.once.Do(func() {
		emitSQL(r.query, r.args, time.Since(r.start), r.count, nil, r.logSQL)
	})
}

func named(args []driver.Value) []driver.NamedValue {
	out := make([]driver.NamedValue, len(args))
	for i, v := range args {
		out[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return out
}

// emitSQL 输出单条 SQL 日志：log_sql 打开时全部记录，否则只记录慢查询与错误。
func emitSQL(query string, args []driver.NamedValue, cost time.Duration, rows int, err error, verbose bool) {
	if err != nil {
		// ErrSkip 是驱动让标准库回退到 prepare 路径的正常信号，不代表执行失败
		if errors.Is(err, driver.ErrSkip) {
			return
		}
		dbLog.Errorf("[%s] [rows:%d] %s%s 错误: %v", cost.Truncate(time.Microsecond), rows, CompactSQL(query), argText(args), err)
		return
	}
	if verbose {
		dbLog.Infof("[%s] [rows:%d] %s%s", cost.Truncate(time.Microsecond), rows, CompactSQL(query), argText(args))
		return
	}
	if cost >= slowQuery {
		dbLog.Warnf("[慢查询 %s] [rows:%d] %s%s", cost.Truncate(time.Microsecond), rows, CompactSQL(query), argText(args))
	}
}

// CompactSQL 把多行 SQL 压成一行，便于日志检索与统计。
func CompactSQL(query string) string {
	return strings.Join(strings.Fields(query), " ")
}

func argText(args []driver.NamedValue) string {
	if len(args) == 0 {
		return ""
	}
	values := make([]interface{}, len(args))
	for i, a := range args {
		values[i] = a.Value
	}
	s := fmt.Sprintf(" args=%v", values)
	if len(s) > 500 {
		s = s[:500] + "..."
	}
	return s
}
