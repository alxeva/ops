package query

import (
	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
)

// ListProjects 读取项目列表（含负责人、环境与各项统计）。
func (q *Queries) ListProjects(status, keyword string) []dto.ProjectRow {
	var c conds
	c.add("p.deleted_at IS NULL")
	if status != "" {
		c.add("p.status = ?", status)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		c.add("(p.name LIKE ? OR p.code LIKE ?)", like, like)
	}
	return q.queryProjects(c.where(), c.values()...)
}

type projectJoined struct {
	entity.Project
	OwnerEmpNo    string  `db:"owner_emp_no"`
	OwnerName     string  `db:"owner_name"`
	OwnerRole     string  `db:"owner_role"`
	OwnerTeamID   *uint64 `db:"owner_team_id"`
	OwnerTeam     string  `db:"owner_team"`
	OpenIncidents int64   `db:"open_incidents"`
	Improvements  int64   `db:"improvements"`
	Knowledge     int64   `db:"knowledge"`
	TodayTasks    int64   `db:"today_tasks"`
	TodayDone     int64   `db:"today_done"`
}

// queryProjects 一条 SQL 取回项目、负责人与各项统计，派生表各聚合一次。
func (q *Queries) queryProjects(where string, args ...interface{}) []dto.ProjectRow {
	var rows []projectJoined
	sqlText := `SELECT p.*,
			COALESCE(u.emp_no, '') AS owner_emp_no, COALESCE(u.name, '') AS owner_name,
			COALESCE(u.role, '') AS owner_role, u.team_id AS owner_team_id, COALESCE(ut.name, '') AS owner_team,
			COALESCE(oi.n, 0) AS open_incidents,
			COALESCE(im.n, 0) AS improvements, COALESCE(kn.n, 0) AS knowledge,
			COALESCE(tt.total, 0) AS today_tasks, COALESCE(tt.done, 0) AS today_done
		FROM projects p
		LEFT JOIN sys_user u ON u.id = p.owner_id AND u.deleted_at IS NULL
		LEFT JOIN teams ut ON ut.id = u.team_id AND ut.deleted_at IS NULL
		LEFT JOIN (SELECT project_id, COUNT(*) AS n FROM incidents
			WHERE status IN ('open', 'processing', 'resolved') GROUP BY project_id) oi ON oi.project_id = p.id
		LEFT JOIN (SELECT project_id, COUNT(*) AS n FROM improvements
			WHERE status IN ('pending', 'ongoing', 'evaluating', 'verified') AND deleted_at IS NULL
			GROUP BY project_id) im ON im.project_id = p.id
		LEFT JOIN (SELECT project_id, COUNT(*) AS n FROM knowledge_articles
			WHERE status = 'published' AND deleted_at IS NULL GROUP BY project_id) kn ON kn.project_id = p.id
		LEFT JOIN (SELECT project_id, COUNT(*) AS total,
				COALESCE(SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END), 0) AS done
			FROM tasks WHERE task_date = ? AND status <> 'cancelled' GROUP BY project_id) tt ON tt.project_id = p.id` +
		where + ` ORDER BY p.id`
	list := append([]interface{}{dateutil.Today()}, args...)
	_ = q.selectx(&rows, sqlText, list...)
	out := make([]dto.ProjectRow, 0, len(rows))
	for _, it := range rows {
		var ownerTeamID uint64
		if it.OwnerTeamID != nil {
			ownerTeamID = *it.OwnerTeamID
		}
		out = append(out, dto.ProjectRow{ID: it.ID, Code: it.Code, Name: it.Name, Status: it.Status,
			Owner: dto.UserBrief{ID: it.OwnerID, EmpNo: it.OwnerEmpNo, Name: it.OwnerName,
				Role: it.OwnerRole, TeamID: ownerTeamID, Team: it.OwnerTeam},
			EnvCodes: append([]string{}, it.EnvCodes...), MemberCount: int64(len(it.MemberIDs)),
			OpenIncidents: it.OpenIncidents, Improvements: it.Improvements, Knowledge: it.Knowledge,
			TodayTasks: int(it.TodayTasks), TodayDone: int(it.TodayDone),
			Description: it.Description, StartDate: it.StartDate, EndDate: it.EndDate})
	}
	return out
}

// GetProject 读取单个项目概览，未找到时返回 false。
func (q *Queries) GetProject(id uint64) (dto.ProjectRow, bool) {
	rows := q.queryProjects(" WHERE p.id = ? AND p.deleted_at IS NULL", id)
	if len(rows) == 0 {
		return dto.ProjectRow{}, false
	}
	return rows[0], true
}

// GetProjectDetail 组装项目详情：概览 + 成员 + 各关联模块的最近清单。
func (q *Queries) GetProjectDetail(id uint64, p principal.Principal) (*dto.ProjectDetail, error) {
	proj, ok := q.GetProject(id)
	if !ok {
		return nil, apperr.NotFound("项目不存在")
	}
	mids := q.ProjectMemberIDs(id)
	briefs := q.Repo.UserBriefs(mids...)
	members := make([]dto.UserBrief, 0, len(mids))
	for _, mid := range mids {
		if b, found := briefs[mid]; found {
			members = append(members, b)
		}
	}
	det := &dto.ProjectDetail{Project: proj, Members: members}
	det.Tasks = q.List(dto.TaskQuery{ProjectID: id, Size: 8})
	det.Incidents, _ = q.ListIncidents(p, dto.IncidentQuery{ProjectID: id, Size: 8, All: true})
	det.Improvements, _ = q.ListImprovements(p, dto.ImprovementQuery{ProjectID: id, Size: 8, All: true})
	det.Knowledge, _ = q.ListKnowledge(p, dto.KnowledgeQuery{ProjectID: id, Size: 8, All: true})
	return det, nil
}

// ProjectMemberIDs 读取项目成员用户 ID 列表。
func (q *Queries) ProjectMemberIDs(projectID uint64) []uint64 {
	var proj entity.Project
	if err := q.getx(&proj, "SELECT * FROM projects WHERE id = ? AND deleted_at IS NULL", projectID); err != nil {
		return nil
	}
	return proj.MemberIDs
}

// ProjectStatus 读取未删除项目的状态。
func (q *Queries) ProjectStatus(id uint64) (string, error) {
	var status string
	err := q.getx(&status, "SELECT status FROM projects WHERE id = ? AND deleted_at IS NULL", id)
	return status, err
}

// ListProjectBrief 只返回下拉选项需要的字段，避免为选项加载项目统计。
func (q *Queries) ListProjectBrief() []dto.ProjectBrief {
	out := make([]dto.ProjectBrief, 0)
	_ = q.selectx(&out, "SELECT id, code, name, status, env_codes FROM projects WHERE deleted_at IS NULL ORDER BY id")
	return out
}
