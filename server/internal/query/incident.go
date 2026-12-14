package query

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/principal"
)

// ListIncidents 读取故障列表：JOIN 一次取回人员、班组、项目与字典名称，2 条 SQL 封顶。
func (q *Queries) ListIncidents(p principal.Principal, in dto.IncidentQuery) ([]dto.IncidentRow, int64) {
	var c conds
	if in.Status == "unclosed" {
		c.add("incidents.status <> ?", "closed")
	} else if in.Status != "" {
		c.add("incidents.status = ?", in.Status)
	}
	if in.Level != "" {
		c.add("incidents.level = ?", in.Level)
	}
	if in.NoProject {
		c.add("incidents.project_id IS NULL")
	} else if in.ProjectID > 0 {
		c.add("incidents.project_id = ?", in.ProjectID)
	}
	if in.NoCategory {
		c.add("COALESCE(incidents.category, '') = ''")
	} else if in.Category != "" {
		c.add("incidents.category = ?", in.Category)
	}
	if in.SourceTaskID > 0 {
		c.add("incidents.source_task_id = ?", in.SourceTaskID)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		c.add("(incidents.title LIKE ? OR incidents.incident_no LIKE ?)", like, like)
	}
	if in.Mine {
		cond, args := q.mineOwnerCond(p.UserID)
		c.add(cond, args...)
	}
	if in.DateFrom != "" {
		c.add("incidents.created_at >= ?", in.DateFrom+" 00:00:00")
	}
	if in.DateTo != "" {
		c.add("incidents.created_at <= ?", in.DateTo+" 23:59:59")
	}
	where := c.where()

	sqlText := "SELECT " + IncidentJoinSelect + ", COUNT(*) OVER() AS total_count FROM incidents " +
		strings.Join(IncidentJoinTables, " ") + where + " ORDER BY incidents.id DESC"
	args := append([]interface{}{}, c.values()...)
	if !in.All {
		if in.Page <= 0 {
			in.Page = 1
		}
		if in.Size <= 0 {
			in.Size = 20
		}
		sqlText += " LIMIT ? OFFSET ?"
		args = append(args, in.Size, (in.Page-1)*in.Size)
	} else if in.Size > 0 {
		sqlText += " LIMIT ?"
		args = append(args, in.Size)
	}
	var items []struct {
		IncidentJoined
		TotalCount int64 `db:"total_count"`
	}
	_ = q.selectx(&items, sqlText, args...)
	var total int64
	if len(items) > 0 {
		total = items[0].TotalCount
	} else if !in.All && in.Page > 1 {
		// 仅当请求越界页时才需要回查总数；第 1 页为空说明结果就是 0 条。
		_ = q.getx(&total, "SELECT COUNT(*) FROM incidents"+where, c.values()...)
	}
	joined := make([]IncidentJoined, 0, len(items))
	for _, it := range items {
		joined = append(joined, it.IncidentJoined)
	}
	rows := MapIncidentJoined(joined)
	q.attachOwners(rows)
	return rows, total
}

// IncidentStats 故障角标：所有登录用户均统计全部可见故障，受项目筛选影响。
func (q *Queries) IncidentStats(p principal.Principal, projectID uint64, noProject bool) dto.IncidentStats {
	var st dto.IncidentStats
	where := " WHERE 1=1"
	var args []interface{}
	if noProject {
		where += " AND project_id IS NULL"
	} else if projectID > 0 {
		where += " AND project_id = ?"
		args = append(args, projectID)
	}
	_ = q.getx(&st, `SELECT COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN status <> 'closed' THEN 1 ELSE 0 END), 0) AS unclosed,
		COALESCE(SUM(CASE WHEN status <> 'closed' AND level = 'P1' THEN 1 ELSE 0 END), 0) AS p1,
		COALESCE(SUM(CASE WHEN status = 'closed' THEN 1 ELSE 0 END), 0) AS closed
		FROM incidents`+where, args...)
	return st
}

// GetIncident 读取故障详情整页：主记录、时间线与同类历史记录。
func (q *Queries) GetIncident(id uint64) (*dto.IncidentDetail, error) {
	var rows []IncidentJoined
	if err := q.selectx(&rows, "SELECT "+IncidentJoinSelect+
		" FROM incidents "+strings.Join(IncidentJoinTables, " ")+" WHERE incidents.id = ?", id); err != nil || len(rows) == 0 {
		return nil, apperr.NotFound("故障单不存在")
	}
	var timeline []entity.IncidentTimeline
	_ = q.selectx(&timeline, "SELECT * FROM incident_timelines WHERE incident_id = ? ORDER BY id", id)
	tl := make([]dto.IncidentTimelineRow, 0, len(timeline))
	for _, t := range timeline {
		tl = append(tl, dto.IncidentTimelineRow{IncidentTimeline: t})
	}
	detail := &dto.IncidentDetail{Incident: MapIncidentJoined(rows)[0], Timeline: tl,
		SimilarIncidents: []dto.IncidentRow{}}

	// 同类口径与重复故障识别一致：同一项目 + 同一归类；未关联项目或归类时只匹配同样为空的记录。
	projectID := detail.Incident.ProjectID
	similarWhere := "incidents.id <> ?"
	similarArgs := []interface{}{id}
	if detail.Incident.Category != "" {
		similarWhere += " AND incidents.category = ?"
		similarArgs = append(similarArgs, detail.Incident.Category)
	} else {
		similarWhere += " AND COALESCE(incidents.category, '') = ''"
	}
	if projectID > 0 {
		similarWhere += " AND incidents.project_id = ?"
		similarArgs = append(similarArgs, projectID)
	} else {
		similarWhere += " AND incidents.project_id IS NULL"
	}
	var similarRows []struct {
		IncidentJoined
		TotalCount int64 `db:"total_count"`
	}
	_ = q.selectx(&similarRows, "SELECT "+IncidentJoinSelect+", COUNT(*) OVER() AS total_count FROM incidents "+
		strings.Join(IncidentJoinTables, " ")+" WHERE "+similarWhere+
		" ORDER BY incidents.created_at DESC, incidents.id DESC LIMIT 8", similarArgs...)
	joinedSimilar := make([]IncidentJoined, 0, len(similarRows))
	for _, r := range similarRows {
		joinedSimilar = append(joinedSimilar, r.IncidentJoined)
		detail.SimilarTotal = r.TotalCount
	}
	detail.SimilarIncidents = MapIncidentJoined(joinedSimilar)

	ownersRows := append([]dto.IncidentRow{detail.Incident}, detail.SimilarIncidents...)
	q.attachOwners(ownersRows)
	detail.Incident = ownersRows[0]
	detail.SimilarIncidents = ownersRows[1:]
	return detail, nil
}

// DecorateIncidents 为已有故障实体补齐展示字段（供分析聚合复用）。
func (q *Queries) DecorateIncidents(items []entity.Incident) []dto.IncidentRow {
	if len(items) == 0 {
		return []dto.IncidentRow{}
	}
	ids := make([]uint64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	var joined []IncidentJoined
	sqlText, args, err := sqlx.In("SELECT "+IncidentJoinSelect+" FROM incidents "+
		strings.Join(IncidentJoinTables, " ")+" WHERE incidents.id IN (?)", ids)
	if err == nil {
		_ = q.selectx(&joined, sqlText, args...)
	}
	byID := make(map[uint64]IncidentJoined, len(joined))
	for _, j := range joined {
		byID[j.Incident.ID] = j
	}
	ordered := make([]IncidentJoined, 0, len(items))
	for _, it := range items {
		if j, ok := byID[it.ID]; ok {
			ordered = append(ordered, j)
		} else {
			ordered = append(ordered, IncidentJoined{Incident: it})
		}
	}
	rows := MapIncidentJoined(ordered)
	q.attachOwners(rows)
	return rows
}

// IncidentJoined 列表查询一次 JOIN 取回人员、班组、项目与字典名称，避免装饰阶段多次查库。
type IncidentJoined struct {
	entity.Incident
	ReporterName     string
	ReporterEmpNo    string
	ReporterRole     string
	ReporterTeamID   *uint64
	ReporterTeam     string
	OwnerName        string
	OwnerEmpNo       string
	OwnerRole        string
	OwnerTeamID      *uint64
	OwnerTeam        string
	ProjectName      string
	CategoryName     string
	AttributionName  string
	AttributionExtra string
}

// IncidentJoinSelect 是故障列表/详情共用的 JOIN 字段。
// 显式列出 incidents 列并对可空文本统一 COALESCE：告警接入建单不写 tags/created_by 等列，
// 直接 SELECT incidents.* 会把这些 NULL 扫进 string/uint64 字段导致整条查询失败（Postgres 下尤其明显）。
const IncidentJoinSelect = `incidents.id, incidents.incident_no, incidents.title, incidents.level,
	COALESCE(incidents.category, '') AS category, COALESCE(incidents.scope, '') AS scope,
	COALESCE(incidents.tags, '') AS tags, COALESCE(incidents.description, '') AS description,
	incidents.project_id, COALESCE(incidents.env_code, '') AS env_code, COALESCE(incidents.status, '') AS status,
	COALESCE(incidents.reporter_id, 0) AS reporter_id, COALESCE(incidents.owner_id, 0) AS owner_id,
	COALESCE(incidents.owner_ids, '') AS owner_ids, incidents.owner_manual, COALESCE(incidents.source, '') AS source,
	incidents.source_task_id, incidents.source_item_id,
	COALESCE(incidents.resolution_reason, '') AS resolution_reason,
	COALESCE(incidents.resolution_actions, '') AS resolution_actions,
	COALESCE(incidents.resolution_root_cause, '') AS resolution_root_cause,
	COALESCE(incidents.attribution, '') AS attribution,
	incidents.closed_at, incidents.first_response_at, incidents.response_minutes, incidents.close_minutes,
	incidents.sla_response_minutes, incidents.response_ok, COALESCE(incidents.reopen_count, 0) AS reopen_count,
	incidents.dedupe_key, COALESCE(incidents.alert_name, '') AS alert_name,
	COALESCE(incidents.alert_instance, '') AS alert_instance, COALESCE(incidents.alert_severity, '') AS alert_severity,
	incidents.alert_starts_at, incidents.created_at, incidents.updated_at,
	COALESCE(incidents.created_by, 0) AS created_by, COALESCE(incidents.updated_by, 0) AS updated_by,
	COALESCE(incidents.version, 0) AS version,
	COALESCE(r.name, '') AS reporter_name, COALESCE(r.emp_no, '') AS reporter_emp_no, COALESCE(r.role, '') AS reporter_role,
	r.team_id AS reporter_team_id, COALESCE(rt.name, '') AS reporter_team,
	COALESCE(o.name, '') AS owner_name, COALESCE(o.emp_no, '') AS owner_emp_no, COALESCE(o.role, '') AS owner_role,
	o.team_id AS owner_team_id, COALESCE(ot.name, '') AS owner_team,
	COALESCE(p.name, '') AS project_name, COALESCE(c.name, '') AS category_name,
	COALESCE(a.name, '') AS attribution_name, COALESCE(a.extra, '') AS attribution_extra`

// IncidentJoinTables 是故障列表/详情共用的 JOIN 表。
var IncidentJoinTables = []string{
	"LEFT JOIN sys_user r ON r.id = incidents.reporter_id AND r.deleted_at IS NULL",
	"LEFT JOIN teams rt ON rt.id = r.team_id AND rt.deleted_at IS NULL",
	"LEFT JOIN sys_user o ON o.id = incidents.owner_id AND o.deleted_at IS NULL",
	"LEFT JOIN teams ot ON ot.id = o.team_id AND ot.deleted_at IS NULL",
	"LEFT JOIN projects p ON p.id = incidents.project_id AND p.deleted_at IS NULL",
	"LEFT JOIN dict_items c ON c.dict_type = 'incident_category' AND c.code = incidents.category",
	"LEFT JOIN dict_items a ON a.dict_type = 'attribution' AND a.code = incidents.attribution",
}

func MapIncidentJoined(items []IncidentJoined) []dto.IncidentRow {
	out := make([]dto.IncidentRow, 0, len(items))
	for _, it := range items {
		attrName := it.AttributionName
		if attrName == "" {
			attrName = it.Attribution
		}
		ops := false
		if it.AttributionExtra != "" {
			var extra struct {
				OpsResponsible bool `json:"ops_responsible"`
			}
			if json.Unmarshal([]byte(it.AttributionExtra), &extra) == nil {
				ops = extra.OpsResponsible
			}
		}
		row := dto.IncidentRow{ID: it.ID, IncidentNo: it.IncidentNo, Title: it.Title, Level: it.Level,
			Category: it.Category, CategoryName: it.CategoryName, Scope: it.Scope, Description: it.Description,
			EnvCode: it.EnvCode, Status: it.Status,
			Reporter: dto.UserBrief{ID: it.ReporterID, EmpNo: it.ReporterEmpNo, Name: it.ReporterName,
				Role: it.ReporterRole, TeamID: derefID(it.ReporterTeamID), Team: it.ReporterTeam},
			Owner: dto.UserBrief{ID: it.OwnerID, EmpNo: it.OwnerEmpNo, Name: it.OwnerName,
				Role: it.OwnerRole, TeamID: derefID(it.OwnerTeamID), Team: it.OwnerTeam},
			Source: it.Source, Attribution: it.Attribution, AttributionName: attrName, OpsResponsible: ops,
			CreatedAt: it.CreatedAt, ClosedAt: it.ClosedAt, FirstResponseAt: it.FirstResponseAt,
			ResponseMinutes: it.ResponseMinutes, CloseMinutes: it.CloseMinutes,
			SLAResponseMinutes: it.SLAResponseMinutes, ResponseOK: it.ResponseOK, ReopenCount: it.ReopenCount,
			AlertName: it.AlertName, SourceTaskID: it.SourceTaskID, Version: it.Version}
		if it.ProjectID != nil {
			row.ProjectID = *it.ProjectID
			row.ProjectName = it.ProjectName
		}
		row.Tags = parseTags(it.Tags)
		row.OwnerIDs = parseIDList(it.OwnerIDs)
		out = append(out, row)
	}
	return out
}

func derefID(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

// parseIDList 解析 JSON 数组形式的用户 ID 列表，兼容历史数字数组与新的字符串数组。
func parseIDList(raw string) []uint64 {
	if raw == "" {
		return nil
	}
	var items []interface{}
	if json.Unmarshal([]byte(raw), &items) != nil {
		return nil
	}
	out := make([]uint64, 0, len(items))
	for _, it := range items {
		switch v := it.(type) {
		case float64:
			out = append(out, uint64(v))
		case string:
			if n, err := strconv.ParseUint(v, 10, 64); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}

// mineOwnerCond 返回「本人相关故障」的过滤条件：登记人、主责任人或责任人 JSON 数组包含本人。
// owner_ids 为 JSON 类型（不分主次、数量不限），MySQL 走多值索引可命中的 MEMBER OF，
// PostgreSQL 走表达式 GIN 索引可命中的 jsonb @>；历史数字数组单元素行由 owner_id 条件兜底。
func (q *Queries) mineOwnerCond(userID uint64) (string, []interface{}) {
	id := strconv.FormatUint(userID, 10)
	var jsonCond string
	var jsonArg interface{}
	switch q.Repo.DB.DriverName() {
	case "postgres":
		jsonCond = "incidents.owner_ids::jsonb @> ?::jsonb"
		jsonArg = "\"" + id + "\""
	default:
		// MEMBER OF：SQL 字符串按 JSON 字符串成员匹配，可命中 CAST(... AS CHAR ARRAY) 多值索引
		jsonCond = "? MEMBER OF (incidents.owner_ids->'$')"
		jsonArg = id
	}
	return "(incidents.owner_id = ? OR incidents.reporter_id = ? OR " + jsonCond + ")",
		[]interface{}{userID, userID, jsonArg}
}

// attachOwners 为故障行补齐全部责任人的简报（主责任人在前，与 owner_ids 顺序一致）。
func (q *Queries) attachOwners(rows []dto.IncidentRow) {
	idSet := map[uint64]bool{}
	for _, r := range rows {
		for _, id := range r.OwnerIDs {
			idSet[id] = true
		}
		if r.Owner.ID > 0 {
			idSet[r.Owner.ID] = true
		}
	}
	if len(idSet) == 0 {
		return
	}
	ids := make([]uint64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	briefs := q.Repo.UserBriefs(ids...)
	for i := range rows {
		owners := make([]dto.UserBrief, 0, len(rows[i].OwnerIDs))
		for _, id := range rows[i].OwnerIDs {
			if b, ok := briefs[id]; ok {
				owners = append(owners, b)
			}
		}
		// 存量数据没有 owner_ids 时回退到主责任人
		if len(owners) == 0 && rows[i].Owner.ID > 0 {
			owners = append(owners, rows[i].Owner)
		}
		rows[i].Owners = owners
	}
}
