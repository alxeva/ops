package query

import (
	"strings"

	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/repository"
)

var qlog = logger.For("ops-server/query")

// Queries 汇总读侧查询：只负责按页面/用例读取数据并返回 dto，不包含业务规则。
type Queries struct {
	Repo *repository.Repository
}

func New(repo *repository.Repository) *Queries { return &Queries{Repo: repo} }

// getx / selectx 统一处理占位符：调用方写 ?，Postgres 由 Rebind 转为 $n。
func (q *Queries) getx(dest interface{}, query string, args ...interface{}) error {
	err := q.Repo.DB.Get(dest, q.Repo.DB.Rebind(query), args...)
	if err != nil && !dbx.IsNoRows(err) {
		qlog.Errorf("查询失败: %v | SQL: %s", err, dbx.CompactSQL(query))
	}
	return err
}

func (q *Queries) selectx(dest interface{}, query string, args ...interface{}) error {
	err := q.Repo.DB.Select(dest, q.Repo.DB.Rebind(query), args...)
	if err != nil {
		qlog.Errorf("查询失败: %v | SQL: %s", err, dbx.CompactSQL(query))
	}
	return err
}

// conds 收集显式 WHERE 片段，避免拼接逻辑散落在各处。
type conds struct {
	parts []string
	args  []interface{}
}

func (c *conds) add(cond string, args ...interface{}) {
	c.parts = append(c.parts, cond)
	c.args = append(c.args, args...)
}

func (c *conds) where() string {
	if len(c.parts) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(c.parts, " AND ")
}

func (c *conds) values() []interface{} { return c.args }
