package query

import (
	"sort"
	"strings"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// sortShiftList 按班次开始时间排序返回选中的班次。
func sortShiftList(shifts map[uint64]entity.Shift, ids []uint64) []entity.Shift {
	out := make([]entity.Shift, 0, len(ids))
	for _, id := range ids {
		if sh, ok := shifts[id]; ok {
			out = append(out, sh)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].StartTime < out[j].StartTime })
	return out
}

// ListPlanTemplates 读取周期性计划任务模板列表：模板与项目一条 JOIN，责任人批量解析。
func (q *Queries) ListPlanTemplates() []dto.PlanTemplateRow {
	var rows []struct {
		entity.PlanTaskTemplate
		ProjectName string
	}
	_ = q.selectx(&rows, `SELECT t.*, COALESCE(p.name, '') AS project_name
		FROM plan_task_templates t
		LEFT JOIN projects p ON p.id = t.project_id AND p.deleted_at IS NULL
		WHERE t.deleted_at IS NULL
		ORDER BY t.id DESC`)

	userSet := map[uint64]bool{}
	for _, t := range rows {
		for _, uid := range t.OwnerIDs {
			userSet[uid] = true
		}
	}
	briefs := map[uint64]dto.UserBrief{}
	if len(userSet) > 0 {
		uids := make([]uint64, 0, len(userSet))
		for uid := range userSet {
			uids = append(uids, uid)
		}
		briefs = q.Repo.UserBriefs(uids...)
	}
	out := make([]dto.PlanTemplateRow, 0, len(rows))
	for _, t := range rows {
		row := dto.PlanTemplateRow{
			ID: t.ID, Title: t.Title, Category: t.Category, Description: t.Description,
			Freq: t.Freq, IntervalVal: t.IntervalVal, Weekdays: t.Weekdays, MonthDays: t.MonthDays,
			TaskTime: t.TaskTime, OwnerMode: t.OwnerMode, StartDate: t.StartDate, EndDate: t.EndDate,
			Items: t.Items, ItemCount: len(t.Items), EnvCode: t.EnvCode, Active: t.Active,
			SkipWeekend: t.SkipWeekend, SkipHoliday: t.SkipHoliday,
			Version: t.Version, UpdatedAt: t.UpdatedAt,
		}
		if row.Weekdays == nil {
			row.Weekdays = []uint64{}
		}
		if row.MonthDays == nil {
			row.MonthDays = []uint64{}
		}
		if row.Items == nil {
			row.Items = []string{}
		}
		if len(t.OwnerIDs) > 0 {
			row.Owners = make([]dto.UserBrief, 0, len(t.OwnerIDs))
			for _, uid := range t.OwnerIDs {
				if b, ok := briefs[uid]; ok {
					row.Owners = append(row.Owners, b)
				}
			}
		}
		if t.ProjectID != nil {
			row.ProjectID = *t.ProjectID
			row.ProjectName = t.ProjectName
		}
		out = append(out, row)
	}
	return out
}

// ListTemplates 读取巡检模板列表：模板与项目一条 JOIN，检查项一次批量取回，班次/责任人批量解析。
func (q *Queries) ListTemplates(keyword string, projectID uint64, activeOnly bool) []dto.TemplateRow {
	var c conds
	c.add("t.deleted_at IS NULL")
	if kw := strings.TrimSpace(keyword); kw != "" {
		c.add("t.name LIKE ?", "%"+kw+"%")
	}
	if projectID > 0 {
		c.add("t.project_id = ?", projectID)
	}
	if activeOnly {
		c.add("t.active = ?", true)
	}
	var rows []struct {
		entity.InspectionTemplate
		ProjectName string
	}
	_ = q.selectx(&rows, `SELECT t.*, COALESCE(p.name, '') AS project_name
		FROM inspection_templates t
		LEFT JOIN projects p ON p.id = t.project_id AND p.deleted_at IS NULL`+c.where()+`
		ORDER BY t.id`, c.values()...)

	ids := make([]uint64, 0, len(rows))
	userSet := map[uint64]bool{}
	for _, t := range rows {
		ids = append(ids, t.ID)
		for _, uid := range t.OwnerIDs {
			userSet[uid] = true
		}
	}
	briefs := map[uint64]dto.UserBrief{}
	if len(userSet) > 0 {
		uids := make([]uint64, 0, len(userSet))
		for uid := range userSet {
			uids = append(uids, uid)
		}
		briefs = q.Repo.UserBriefs(uids...)
	}
	shifts := q.Repo.ShiftMap()
	itemMap := map[uint64][]dto.TemplateItemView{}
	if len(ids) > 0 {
		if stmt, args, err := sqlx.In("SELECT * FROM template_items WHERE template_id IN (?) ORDER BY sort_no", ids); err == nil {
			var items []entity.TemplateItem
			if err := q.selectx(&items, stmt, args...); err == nil {
				for _, it := range items {
					itemMap[it.TemplateID] = append(itemMap[it.TemplateID], dto.TemplateItemView{
						ID: it.ID, Title: it.Title, Required: it.Required, SortNo: it.SortNo,
					})
				}
			}
		}
	}
	out := make([]dto.TemplateRow, 0, len(rows))
	for _, t := range rows {
		row := dto.TemplateRow{
			ID: t.ID, Name: t.Name, Freq: t.Freq, EnvCode: t.EnvCode, Active: t.Active,
			Items: itemMap[t.ID], ItemCount: len(itemMap[t.ID]), Version: t.Version, UpdatedAt: t.UpdatedAt,
		}
		if row.Items == nil {
			row.Items = []dto.TemplateItemView{}
		}
		// 适用班次按开始时间排序输出
		if len(t.ShiftIDs) > 0 {
			row.ShiftIDs = t.ShiftIDs
			row.ShiftNames = make([]string, 0, len(t.ShiftIDs))
			for _, sh := range sortShiftList(shifts, t.ShiftIDs) {
				row.ShiftNames = append(row.ShiftNames, sh.Name)
			}
		}
		if len(t.OwnerIDs) > 0 {
			row.Owners = make([]dto.UserBrief, 0, len(t.OwnerIDs))
			for _, uid := range t.OwnerIDs {
				if b, ok := briefs[uid]; ok {
					row.Owners = append(row.Owners, b)
				}
			}
		}
		if t.ProjectID != nil {
			row.ProjectID = *t.ProjectID
			row.ProjectName = t.ProjectName
		}
		out = append(out, row)
	}
	return out
}
