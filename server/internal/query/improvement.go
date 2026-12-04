package query

import (
	"strings"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
)

// ListImprovements 读取改进项列表；all=true 时不加 LIMIT，越界页才回查总数。
func (q *Queries) ListImprovements(p principal.Principal, in dto.ImprovementQuery) ([]dto.ImprovementRow, int64) {
	c := improvementConds(in, p)
	where := c.where()
	sqlText := "SELECT " + improvementJoinSelect + ", COUNT(*) OVER() AS total_count FROM improvements " +
		strings.Join(improvementAllJoins, " ") + where + " ORDER BY improvements.id DESC"
	args := append([]interface{}{}, c.values()...)
	if in.All {
		if in.Size > 0 {
			sqlText += " LIMIT ?"
			args = append(args, in.Size)
		}
	} else {
		if in.Page <= 0 {
			in.Page = 1
		}
		if in.Size <= 0 {
			in.Size = 20
		}
		sqlText += " LIMIT ? OFFSET ?"
		args = append(args, in.Size, (in.Page-1)*in.Size)
	}
	var items []struct {
		improvementJoined
		TotalCount int64 `db:"total_count"`
	}
	_ = q.selectx(&items, sqlText, args...)
	var total int64
	if len(items) > 0 {
		total = items[0].TotalCount
	} else if !in.SkipCount && !in.All && in.Page > 1 {
		// 仅越界页需要回查总数；第 1 页为空说明结果就是 0 条。
		_ = q.getx(&total, "SELECT COUNT(*) FROM improvements"+where, c.values()...)
	}
	rows := make([]improvementJoined, 0, len(items))
	for _, it := range items {
		rows = append(rows, it.improvementJoined)
	}
	return mapImprovementJoined(rows), total
}

// ListPendingImprovements 待批改进 topN，COUNT(*) OVER() 同时带回待批总数。
func (q *Queries) ListPendingImprovements(size int) ([]dto.ImprovementRow, int64) {
	var items []struct {
		improvementJoined
		Total int64 `db:"total"`
	}
	sqlText := "SELECT " + improvementJoinSelect + ", COUNT(*) OVER() AS total FROM improvements " +
		strings.Join(improvementAllJoins, " ") +
		" WHERE improvements.deleted_at IS NULL AND improvements.status = ? ORDER BY improvements.id DESC LIMIT ?"
	_ = q.selectx(&items, sqlText, "pending", size)
	if len(items) == 0 {
		return []dto.ImprovementRow{}, 0
	}
	rows := make([]improvementJoined, 0, len(items))
	for _, it := range items {
		rows = append(rows, it.improvementJoined)
	}
	return mapImprovementJoined(rows), items[0].Total
}

// ImprovementStats 改进角标：只受项目与 mine 筛选影响，与列表的状态/关键字筛选无关。
func (q *Queries) ImprovementStats(p principal.Principal, in dto.ImprovementQuery) dto.ImprovementStats {
	var c conds
	c.add("improvements.deleted_at IS NULL")
	if in.ProjectID > 0 {
		c.add("improvements.project_id = ?", in.ProjectID)
	}
	if in.Mine {
		c.add("(improvements.submitted_by = ? OR improvements.owner_id = ?)", p.UserID, p.UserID)
	}
	var st dto.ImprovementStats
	args := append([]interface{}{dateutil.Today()}, c.values()...)
	_ = q.getx(&st, `SELECT
		COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) AS pending,
		COALESCE(SUM(CASE WHEN status = 'ongoing' THEN 1 ELSE 0 END), 0) AS ongoing,
		COALESCE(SUM(CASE WHEN status IN ('verified', 'closed') THEN 1 ELSE 0 END), 0) AS done,
		COALESCE(SUM(CASE WHEN due_date <> '' AND due_date < ? AND status NOT IN ('closed', 'verified', 'rejected') THEN 1 ELSE 0 END), 0) AS overdue
		FROM improvements`+c.where(), args...)
	return st
}

// GetImprovement 读取改进详情整页：一条 JOIN 取回主记录，再取推进日志（共 2 条 SQL）。
func (q *Queries) GetImprovement(id uint64) (*dto.ImprovementDetail, error) {
	var joined []improvementJoined
	if err := q.selectx(&joined, "SELECT "+improvementJoinSelect+" FROM improvements "+
		strings.Join(improvementAllJoins, " ")+
		" WHERE improvements.id = ? AND improvements.deleted_at IS NULL", id); err != nil || len(joined) == 0 {
		return nil, apperr.NotFound("改进项不存在")
	}
	var logs []entity.ImprovementLog
	_ = q.selectx(&logs, "SELECT * FROM improvement_logs WHERE improvement_id = ? ORDER BY id", id)
	lrows := make([]dto.ImprovementLogRow, 0, len(logs))
	for _, l := range logs {
		lrows = append(lrows, dto.ImprovementLogRow{ID: l.ID, LogType: l.LogType, Content: l.Content,
			FromStatus: l.FromStatus, ToStatus: l.ToStatus, ActorName: l.ActorName, CreatedAt: l.CreatedAt})
	}
	return &dto.ImprovementDetail{Improvement: mapImprovementJoined(joined)[0], Logs: lrows}, nil
}

func improvementConds(in dto.ImprovementQuery, p principal.Principal) conds {
	var c conds
	c.add("improvements.deleted_at IS NULL")
	if in.Status != "" {
		c.add("improvements.status = ?", in.Status)
	}
	if in.ProjectID > 0 {
		c.add("improvements.project_id = ?", in.ProjectID)
	}
	if in.Mine {
		c.add("(improvements.submitted_by = ? OR improvements.owner_id = ?)", p.UserID, p.UserID)
	}
	if in.SourceIncidentID > 0 {
		c.add("improvements.source_incident_id = ?", in.SourceIncidentID)
	}
	if in.SourceTaskID > 0 {
		c.add("improvements.source_task_id = ?", in.SourceTaskID)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		c.add("(improvements.title LIKE ? OR improvements.improvement_no LIKE ?)", like, like)
	}
	return c
}

type improvementJoined struct {
	entity.Improvement
	SubmitterName   string
	SubmitterEmpNo  string
	SubmitterRole   string
	SubmitterTeamID *uint64
	SubmitterTeam   string
	OwnerName       string
	OwnerEmpNo      string
	OwnerRole       string
	OwnerTeam       string
	ReviewerName    string
	ReviewerEmpNo   string
	ReviewerRole    string
	ReviewerTeam    string
	ProjectName     string
	SourceTaskNo    string
	SourceTaskTitle string
}

const improvementJoinSelect = `improvements.*,
	COALESCE(su.name, '') AS submitter_name, COALESCE(su.emp_no, '') AS submitter_emp_no, COALESCE(su.role, '') AS submitter_role,
	su.team_id AS submitter_team_id, COALESCE(sut.name, '') AS submitter_team,
	COALESCE(ow.name, '') AS owner_name, COALESCE(ow.emp_no, '') AS owner_emp_no, COALESCE(ow.role, '') AS owner_role, COALESCE(owt.name, '') AS owner_team,
	COALESCE(rv.name, '') AS reviewer_name, COALESCE(rv.emp_no, '') AS reviewer_emp_no, COALESCE(rv.role, '') AS reviewer_role, COALESCE(rvt.name, '') AS reviewer_team,
	COALESCE(p.name, '') AS project_name, COALESCE(st.task_no, '') AS source_task_no, COALESCE(st.title, '') AS source_task_title`

var improvementJoinTables = []string{
	"LEFT JOIN sys_user su ON su.id = improvements.submitted_by AND su.deleted_at IS NULL",
	"LEFT JOIN teams sut ON sut.id = su.team_id AND sut.deleted_at IS NULL",
	"LEFT JOIN sys_user ow ON ow.id = improvements.owner_id AND ow.deleted_at IS NULL",
	"LEFT JOIN teams owt ON owt.id = ow.team_id AND owt.deleted_at IS NULL",
	"LEFT JOIN sys_user rv ON rv.id = improvements.reviewed_by AND rv.deleted_at IS NULL",
	"LEFT JOIN projects p ON p.id = improvements.project_id AND p.deleted_at IS NULL",
}
var improvementReviewerTeamJoin = "LEFT JOIN teams rvt ON rvt.id = rv.team_id AND rvt.deleted_at IS NULL"
var improvementTaskJoin = "LEFT JOIN tasks st ON st.id = improvements.source_task_id"

// improvementAllJoins 列表与详情共用同一组 JOIN：人员、班组、项目、来源任务一次取回。
var improvementAllJoins = []string{
	improvementJoinTables[0], improvementJoinTables[1], improvementJoinTables[2],
	improvementJoinTables[3], improvementJoinTables[4], improvementReviewerTeamJoin,
	improvementJoinTables[5], improvementTaskJoin,
}

func mapImprovementJoined(items []improvementJoined) []dto.ImprovementRow {
	today := dateutil.Today()
	out := make([]dto.ImprovementRow, 0, len(items))
	for _, it := range items {
		row := dto.ImprovementRow{ID: it.ID, ImprovementNo: it.ImprovementNo, Title: it.Title, Description: it.Description,
			RootCause: it.RootCause, Measure: it.Measure, ProjectID: it.ProjectID, ProjectName: it.ProjectName,
			Priority: it.Priority, DueDate: it.DueDate, Status: it.Status,
			Submitter: dto.UserBrief{ID: it.SubmittedBy, EmpNo: it.SubmitterEmpNo, Name: it.SubmitterName,
				Role: it.SubmitterRole, TeamID: derefID(it.SubmitterTeamID), Team: it.SubmitterTeam},
			SubmittedAt: it.SubmittedAt, ReviewedAt: it.ReviewedAt, ReviewNote: it.ReviewNote,
			VerifyConclusion: it.VerifyConclusion, SourceIncidentID: it.SourceIncidentID,
			SourceTaskID: it.SourceTaskID, SourceTaskNo: it.SourceTaskNo, SourceTaskTitle: it.SourceTaskTitle,
			Version: it.Version, CreatedAt: it.CreatedAt}
		if it.OwnerID != nil {
			row.Owner = &dto.UserBrief{ID: *it.OwnerID, EmpNo: it.OwnerEmpNo, Name: it.OwnerName,
				Role: it.OwnerRole, Team: it.OwnerTeam}
		}
		if it.ReviewedBy != nil {
			row.Reviewer = &dto.UserBrief{ID: *it.ReviewedBy, EmpNo: it.ReviewerEmpNo, Name: it.ReviewerName,
				Role: it.ReviewerRole, Team: it.ReviewerTeam}
		}
		row.Overdue = it.DueDate != "" && it.DueDate < today && it.Status != "closed" && it.Status != "verified"
		out = append(out, row)
	}
	return out
}
