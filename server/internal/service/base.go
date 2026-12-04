package service

import (
	"context"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/repository"
)

var svcLog = logger.For("ops-server/service")

func uintToString(v uint64) string { return strconv.FormatUint(v, 10) }

// base 是所有业务服务共享的基础设施，只提供事务、审计与业务编号。
// 它不承载字典、人员、项目等领域查询，也不包含任何业务规则；
// 领域数据一律由各服务通过 repo 或自身业务方法获取。
type base struct {
	repo *repository.Repository
}

// tx 在事务中执行一组仓储操作。
func (b base) tx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	return b.repo.TxX(ctx, fn)
}

// audit 写入审计，失败不阻断业务。
func (b base) audit(p principal.Principal, action, objectType, objectID string, detail interface{}) {
	_ = b.repo.Audit(p, action, objectType, objectID, detail)
}

// auditTx 在事务内写入审计，审计失败随事务回滚。
func (b base) auditTx(tx *sqlx.Tx, p principal.Principal, action, objectType, objectID string, detail interface{}) error {
	return b.repo.AuditTx(tx, p, action, objectType, objectID, detail)
}

// markStatDirty 登记统计脏区间；未来日期尚无结算数据，统一截断到今天。
// 登记失败只记录日志，不阻断业务操作。
func (b base) markStatDirty(start, end, reason, sourceType string, sourceID uint64) {
	if start == "" {
		return
	}
	today := dateutil.Today()
	if end == "" || end > today {
		end = today
	}
	if start > end {
		return
	}
	var sid *uint64
	if sourceID > 0 {
		sid = &sourceID
	}
	if err := b.repo.InsertDirtyRange(start, end, reason, sourceType, sid, time.Now()); err != nil {
		svcLog.Warnf("登记统计脏区间失败 %s %s~%s: %v", reason, start, end, err)
	}
}

// nextNoX 生成业务编号：PREFIX-期间-序号（事务内）。
func nextNo(tx *sqlx.Tx, bizType, period, prefix string, width int) (string, error) {
	return repository.NextNoTx(tx, bizType, period, prefix, width)
}
