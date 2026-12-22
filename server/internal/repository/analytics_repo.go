package repository

import (
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// AllProjects 读取未删除项目，供统计结算按项目维度展开。
func (r *Repository) AllProjects() []entity.Project {
	var out []entity.Project
	_ = r.Select(&out, "SELECT * FROM projects WHERE deleted_at IS NULL")
	if out == nil {
		out = []entity.Project{}
	}
	return out
}

// ---------- 日报统计 ----------

type ReportStatUpdate struct {
	ID          uint64
	Metrics     string
	Fingerprint string
	RecalcCount int
	Row         dto.ReportRow
}

// ReportStatsBetween 读取区间内已结算的日报统计。
func (r *Repository) ReportStatsBetween(from, to string) ([]entity.ReportDailyStat, error) {
	var out []entity.ReportDailyStat
	err := r.Select(&out, "SELECT * FROM report_daily_stats WHERE stat_date BETWEEN ? AND ?", from, to)
	return out, err
}

// BatchUpdateReportStats 按主键批量更新日报统计。
func (r *Repository) BatchUpdateReportStats(updates []ReportStatUpdate, now time.Time) error {
	if len(updates) == 0 {
		return nil
	}
	ids := make([]uint64, len(updates))
	for i, u := range updates {
		ids[i] = u.ID
	}
	cols := []batchColumn{
		{"metrics", func(i int) interface{} { return updates[i].Metrics }},
		{"task_rate", func(i int) interface{} { return updates[i].Row.TaskRate }},
		{"duty_rate", func(i int) interface{} { return updates[i].Row.DutyRate }},
		{"resp_rate", func(i int) interface{} { return updates[i].Row.RespRate }},
		{"imp_rate", func(i int) interface{} { return updates[i].Row.ImpRate }},
		{"inc_total", func(i int) interface{} { return updates[i].Row.IncTotal }},
		{"missed", func(i int) interface{} { return updates[i].Row.Missed }},
		{"fingerprint", func(i int) interface{} { return updates[i].Fingerprint }},
		{"recalc_count", func(i int) interface{} { return updates[i].RecalcCount }},
		{"computed_at", func(i int) interface{} { return now }},
	}
	return r.batchUpdateByID("report_daily_stats", ids, cols, 40)
}

// BatchInsertReportStats 分批写入日报统计，每批最多 200 行。
// 冲突时跳过（唯一键 stat_date+dim_type+dim_id）：并发结算/重跑不报错，
// 已存在行若指纹变化会在下一次结算走更新路径修正。
func (r *Repository) BatchInsertReportStats(rows []entity.ReportDailyStat) error {
	const cols = 15
	const chunkSize = 200
	stmt := "INSERT IGNORE INTO report_daily_stats (stat_date, dim_type, dim_id, metrics, task_rate, duty_rate, resp_rate, imp_rate, inc_total, missed, on_duty, fingerprint, caliber_version, recalc_count, computed_at) VALUES "
	if r.DB.DriverName() == "postgres" {
		stmt = "INSERT INTO report_daily_stats (stat_date, dim_type, dim_id, metrics, task_rate, duty_rate, resp_rate, imp_rate, inc_total, missed, on_duty, fingerprint, caliber_version, recalc_count, computed_at) VALUES "
	}
	for start := 0; start < len(rows); start += chunkSize {
		end := start + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		part := rows[start:end]
		values := make([]string, 0, len(part))
		args := make([]interface{}, 0, len(part)*cols)
		for _, row := range part {
			values = append(values, "(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)")
			args = append(args, row.StatDate, row.DimType, row.DimID, row.Metrics, row.TaskRate, row.DutyRate,
				row.RespRate, row.ImpRate, row.IncTotal, row.Missed, row.OnDuty, row.Fingerprint, row.CaliberVersion,
				row.RecalcCount, row.ComputedAt)
		}
		query := stmt + strings.Join(values, ", ")
		if r.DB.DriverName() == "postgres" {
			query += " ON CONFLICT DO NOTHING"
		}
		if _, err := r.Exec(query, args...); err != nil {
			return err
		}
	}
	return nil
}

// HasPendingDirty 是否存在待处理的脏区间。
func (r *Repository) HasPendingDirty() bool {
	var ids []uint64
	err := r.Select(&ids, "SELECT id FROM stat_dirty_ranges WHERE processed_at IS NULL LIMIT 1")
	return err == nil && len(ids) > 0
}

// PendingDirtyRanges 读取待处理的统计脏区间。
func (r *Repository) PendingDirtyRanges(limit int) ([]entity.StatDirtyRange, error) {
	var out []entity.StatDirtyRange
	err := r.Select(&out, "SELECT * FROM stat_dirty_ranges WHERE processed_at IS NULL LIMIT ?", limit)
	return out, err
}

// MarkDirtyProcessed 标记脏区间已处理。
func (r *Repository) MarkDirtyProcessed(ids []uint64, at time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	query, args, err := sqlx.In("UPDATE stat_dirty_ranges SET processed_at = ? WHERE id IN (?)", at, ids)
	if err != nil {
		return err
	}
	_, err = r.Exec(query, args...)
	return err
}

// ---------- KPI 统计 ----------

type KPIStatUpdate struct {
	ID             uint64
	RawJSON        string
	ScoreJSON      string
	WeightJSON     string
	TotalScore     float64
	Bonus          float64
	Fingerprint    string
	CaliberVersion string
	RecalcCount    int
}

// KPIStatsForPeriods 一次读取多个周期、多个项目的 KPI 结算记录。
func (r *Repository) KPIStatsForPeriods(periodType string, periods []string, projects []uint64) []entity.KPIPeriodStat {
	var out []entity.KPIPeriodStat
	if len(periods) == 0 || len(projects) == 0 {
		return out
	}
	query, args, err := sqlx.In("SELECT * FROM kp_iperiod_stats WHERE period_type = ? AND period IN (?) AND project_id IN (?)",
		periodType, periods, projects)
	if err != nil {
		return out
	}
	_ = r.Select(&out, query, args...)
	return out
}

// KPIStatCaliberWeights 返回各周期已结算记录使用的口径版本与权重，用于判断是否需要重算。
// 返回值把两者合并为一个指纹；同一周期不一致时置空，触发整周期重新结算。
func (r *Repository) KPIStatCaliberWeights(periodType string, periods []string, projectID uint64) map[string]string {
	out := map[string]string{}
	if len(periods) == 0 {
		return out
	}
	var rows []struct {
		Period         string `db:"period"`
		WeightJSON     string `db:"weight_json"`
		CaliberVersion string `db:"caliber_version"`
	}
	query, args, err := sqlx.In(`SELECT period, weight_json, caliber_version FROM kp_iperiod_stats
		WHERE period_type = ? AND project_id = ? AND period IN (?) GROUP BY period, weight_json, caliber_version`,
		periodType, projectID, periods)
	if err != nil {
		return out
	}
	_ = r.Select(&rows, query, args...)
	for _, row := range rows {
		fingerprint := row.CaliberVersion + "|" + row.WeightJSON
		// 同一周期出现不同口径或权重说明只重算了部分记录，视为未结算
		if prev, ok := out[row.Period]; ok && prev != fingerprint {
			out[row.Period] = ""
			continue
		}
		out[row.Period] = fingerprint
	}
	return out
}

// ImprovementBonusRecord 计入 KPI 奖励的改进项，按审核日期归属周期。
type ImprovementBonusRecord struct {
	UserID       uint64 `db:"user_id"`
	ProjectID    uint64 `db:"project_id"`
	ReviewedDate string `db:"reviewed_date"`
}

// ImprovementBonusRecords 一次读取区间内所有奖励记录，供按周期分桶统计。
func (r *Repository) ImprovementBonusRecords(uids []uint64, start, end string) []ImprovementBonusRecord {
	var out []ImprovementBonusRecord
	if len(uids) == 0 {
		return out
	}
	// reviewed_at 在 PostgreSQL 为 timestamptz，不支持 SUBSTR，改用 TO_CHAR 格式化为日期字符串
	reviewedDateExpr := "SUBSTR(reviewed_at, 1, 10)"
	if r.DB.DriverName() == "postgres" {
		reviewedDateExpr = "TO_CHAR(reviewed_at, 'YYYY-MM-DD')"
	}
	query, args, err := sqlx.In(`SELECT submitted_by AS user_id, COALESCE(project_id, 0) AS project_id,
		`+reviewedDateExpr+` AS reviewed_date FROM improvements
		WHERE deleted_at IS NULL AND submitted_by IN (?) AND status IN (?) AND reviewed_at >= ? AND reviewed_at <= ?`,
		uids, []string{"ongoing", "verified", "closed"}, start+" 00:00:00", end+" 23:59:59")
	if err != nil {
		return out
	}
	_ = r.Select(&out, query, args...)
	return out
}

// ContributionRecord 是知识、任务、故障的一条有效贡献事件。
type ContributionRecord struct {
	UserID    uint64    `db:"user_id"`
	ProjectID uint64    `db:"project_id"`
	CreatedAt time.Time `db:"created_at"`
}

// KnowledgeContributionRecords 读取首次发布的知识；按文章作者归属，避免主管代发布改变编写人贡献。
func (r *Repository) KnowledgeContributionRecords(uids []uint64, start, end string) []ContributionRecord {
	var out []ContributionRecord
	if len(uids) == 0 {
		return out
	}
	query, args, err := sqlx.In(`SELECT a.author_id AS user_id, COALESCE(a.project_id, 0) AS project_id, v.created_at
		FROM knowledge_versions v INNER JOIN knowledge_articles a ON a.id = v.article_id
		WHERE v.version_no = 1 AND a.deleted_at IS NULL AND a.author_id IN (?)
		AND v.created_at >= ? AND v.created_at <= ?`,
		uids, start+" 00:00:00", end+" 23:59:59")
	if err != nil {
		return out
	}
	_ = r.Select(&out, query, args...)
	return out
}

// TaskContributionRecords 读取人工新建且未取消的任务，系统按模板生成的任务不计登记贡献。
func (r *Repository) TaskContributionRecords(uids []uint64, start, end string) []ContributionRecord {
	var out []ContributionRecord
	if len(uids) == 0 {
		return out
	}
	query, args, err := sqlx.In(`SELECT created_by AS user_id, COALESCE(project_id, 0) AS project_id, created_at
		FROM tasks WHERE kind = 'plan' AND status <> 'cancelled' AND created_by IN (?)
		AND created_at >= ? AND created_at <= ?`,
		uids, start+" 00:00:00", end+" 23:59:59")
	if err != nil {
		return out
	}
	_ = r.Select(&out, query, args...)
	return out
}

// IncidentContributionRecords 读取人工登记及巡检异常转故障的记录，告警 Webhook 自动建单不计登记贡献。
func (r *Repository) IncidentContributionRecords(uids []uint64, start, end string) []ContributionRecord {
	var out []ContributionRecord
	if len(uids) == 0 {
		return out
	}
	query, args, err := sqlx.In(`SELECT reporter_id AS user_id, COALESCE(project_id, 0) AS project_id, created_at
		FROM incidents WHERE source IN ('manual', 'task') AND reporter_id IN (?)
		AND created_at >= ? AND created_at <= ?`,
		uids, start+" 00:00:00", end+" 23:59:59")
	if err != nil {
		return out
	}
	_ = r.Select(&out, query, args...)
	return out
}

// BatchUpdateKPIStats 按主键批量更新 KPI 结算记录。
func (r *Repository) BatchUpdateKPIStats(updates []KPIStatUpdate, now time.Time) error {
	if len(updates) == 0 {
		return nil
	}
	ids := make([]uint64, len(updates))
	for i, u := range updates {
		ids[i] = u.ID
	}
	cols := []batchColumn{
		{"raw_json", func(i int) interface{} { return updates[i].RawJSON }},
		{"score_json", func(i int) interface{} { return updates[i].ScoreJSON }},
		{"weight_json", func(i int) interface{} { return updates[i].WeightJSON }},
		{"total_score", func(i int) interface{} { return updates[i].TotalScore }},
		{"bonus", func(i int) interface{} { return updates[i].Bonus }},
		{"fingerprint", func(i int) interface{} { return updates[i].Fingerprint }},
		{"caliber_version", func(i int) interface{} { return updates[i].CaliberVersion }},
		{"recalc_count", func(i int) interface{} { return updates[i].RecalcCount }},
		{"computed_at", func(i int) interface{} { return now }},
	}
	return r.batchUpdateByID("kp_iperiod_stats", ids, cols, 40)
}

// BatchInsertKPIStats 分批写入 KPI 周期统计，每批最多 200 行。
func (r *Repository) BatchInsertKPIStats(rows []entity.KPIPeriodStat) error {
	const cols = 13
	const chunkSize = 200
	for start := 0; start < len(rows); start += chunkSize {
		end := start + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		part := rows[start:end]
		values := make([]string, 0, len(part))
		args := make([]interface{}, 0, len(part)*cols)
		for _, row := range part {
			values = append(values, "(?,?,?,?,?,?,?,?,?,?,?,?,?)")
			args = append(args, row.PeriodType, row.Period, row.ProjectID, row.UserID, row.RawJSON, row.ScoreJSON,
				row.WeightJSON, row.TotalScore, row.Bonus, row.Fingerprint, row.CaliberVersion, row.RecalcCount, row.ComputedAt)
		}
		query := "INSERT INTO kp_iperiod_stats (period_type, period, project_id, user_id, raw_json, score_json, weight_json, total_score, bonus, fingerprint, caliber_version, recalc_count, computed_at) VALUES " +
			strings.Join(values, ", ")
		if _, err := r.Exec(query, args...); err != nil {
			return err
		}
	}
	return nil
}

// ---------- 通用批量更新 ----------

// batchColumn 描述批量更新中的一列：由行下标取值，便于复用 CASE WHEN 拼接。
type batchColumn struct {
	name string
	val  func(i int) interface{}
}

// batchUpdateByID 按主键批量更新：SET col = CASE id WHEN ? THEN ? ... END WHERE id IN (...)。
// 表名与列名全部来自调用方固定常量，参数统一走占位符。
func (r *Repository) batchUpdateByID(table string, ids []uint64, cols []batchColumn, chunkSize int) error {
	// Postgres 无法为 CASE id WHEN ? THEN ? 中的参数推断目标列类型，会按 text 解析，
	// 写入 numeric 列时直接报 column ... is of type numeric but expression is of type text，
	// 导致多日补结算整体失败；逐行更新语句简单，类型可由目标列推断。
	if r.DB.DriverName() == "postgres" {
		for i := range ids {
			sets := make([]string, 0, len(cols))
			args := make([]interface{}, 0, len(cols)+1)
			for _, col := range cols {
				sets = append(sets, col.name+" = ?")
				args = append(args, col.val(i))
			}
			args = append(args, ids[i])
			if _, err := r.Exec("UPDATE "+table+" SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...); err != nil {
				return err
			}
		}
		return nil
	}
	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		var sb strings.Builder
		args := make([]interface{}, 0, (len(cols)*2+1)*(end-start))
		sb.WriteString("UPDATE " + table + " SET ")
		for ci, col := range cols {
			if ci > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(col.name + " = CASE id")
			for i := start; i < end; i++ {
				sb.WriteString(" WHEN ? THEN ?")
				args = append(args, ids[i], col.val(i))
			}
			sb.WriteString(" END")
		}
		sb.WriteString(" WHERE id IN (")
		for i := start; i < end; i++ {
			if i > start {
				sb.WriteString(",")
			}
			sb.WriteString("?")
			args = append(args, ids[i])
		}
		sb.WriteString(")")
		if _, err := r.Exec(sb.String(), args...); err != nil {
			return err
		}
	}
	return nil
}
