package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	// DB 是 sqlx 连接：只做实体映射，SQL 全部显式书写。
	DB *sqlx.DB
}

func New(db *sqlx.DB) *Repository { return &Repository{DB: db} }

// TxX 基于 database/sql 的事务，回调返回错误则整体回滚。
func (r *Repository) TxX(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	// 业务闭包 panic 时也必须回滚，否则连接被事务绑定悬挂到 GC 才归还
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

type PageQuery struct {
	Page     int
	PageSize int
}

func (q PageQuery) Offset() int {
	if q.Page <= 0 {
		return 0
	}
	return (q.Page - 1) * q.PageSize
}

func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
