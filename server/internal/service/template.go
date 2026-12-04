package service

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type TemplateService struct {
	base
	Tasks *TaskService
}

func NewTemplateService(repo *repository.Repository) *TemplateService {
	return &TemplateService{base: base{repo: repo}}
}

type (
	TemplateItemView  = dto.TemplateItemView
	TemplateRow       = dto.TemplateRow
	TemplateItemInput = dto.TemplateItemInput
	TemplateInput     = dto.TemplateInput
)

func (s *TemplateService) List(keyword string, projectID uint64, activeOnly bool) []TemplateRow {
	return query.New(s.repo).ListTemplates(keyword, projectID, activeOnly)
}

func (s *TemplateService) Save(p principal.Principal, in TemplateInput) (uint64, error) {
	if !p.IsManager() {
		return 0, apperr.Forbidden("仅主管或管理员可维护巡检模板")
	}
	if strings.TrimSpace(in.Name) == "" {
		return 0, apperr.BadRequest("模板名称不能为空")
	}
	switch in.Freq {
	case "shift", "day", "week", "month":
	default:
		return 0, apperr.BadRequest("巡检频次不合法")
	}
	items := make([]TemplateItemInput, 0, len(in.Items))
	for _, it := range in.Items {
		if strings.TrimSpace(it.Title) == "" {
			continue
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return 0, apperr.BadRequest("至少需要一个检查项")
	}
	// 适用班次：可多选，空 = 全部班次；去重并校验存在
	shiftMap := s.repo.ShiftMap()
	shiftIDs := make(entity.IDList, 0, len(in.ShiftIDs))
	shiftSeen := map[uint64]bool{}
	for _, raw := range in.ShiftIDs {
		id := parseID(raw)
		if id == 0 || shiftSeen[id] {
			continue
		}
		if _, ok := shiftMap[id]; !ok {
			return 0, apperr.BadRequest("适用班次不存在或已删除")
		}
		shiftSeen[id] = true
		shiftIDs = append(shiftIDs, id)
	}
	// 指定责任人：可多个，空 = 当班人共担；去重并校验存在/启用，且不允许管理员
	ownerIDs := make(entity.IDList, 0, len(in.OwnerIDs))
	ownerSeen := map[uint64]bool{}
	for _, raw := range in.OwnerIDs {
		id := parseID(raw)
		if id == 0 || ownerSeen[id] {
			continue
		}
		u, err := s.repo.FindUserByID(id)
		if err != nil || u.Status != "active" {
			return 0, apperr.BadRequest("责任人不存在或已停用")
		}
		if u.Role == "admin" {
			return 0, apperr.BadRequest("责任人不能选择管理员账号")
		}
		ownerSeen[id] = true
		ownerIDs = append(ownerIDs, id)
	}
	projectID := parseID(in.ProjectID)
	if projectID > 0 {
		if err := (&ProjectService{base: s.base}).EnsureNotClosed(projectID); err != nil {
			return 0, err
		}
		// 部署环境必须属于项目已启用的环境
		if strings.TrimSpace(in.EnvCode) != "" {
			proj, err := s.repo.ProjectByID(projectID)
			if err != nil {
				return 0, apperr.BadRequest("项目不存在")
			}
			found := false
			for _, c := range proj.EnvCodes {
				if c == in.EnvCode {
					found = true
					break
				}
			}
			if !found {
				return 0, apperr.BadRequest("部署环境不在所属项目已启用的环境中")
			}
		}
	}
	var projectPtr *uint64
	if projectID > 0 {
		projectPtr = &projectID
	}
	rec := repository.TemplateRecord{ID: in.ID, Name: in.Name, Freq: in.Freq, ShiftIDs: shiftIDs,
		OwnerIDs: ownerIDs, ProjectID: projectPtr, EnvCode: in.EnvCode, Active: in.Active,
		Version: in.Version, Operator: p.UserID}
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		now := time.Now()
		if in.ID > 0 {
			tpl, err := s.repo.TemplateByIDTx(tx, in.ID)
			if err != nil {
				return apperr.NotFound("巡检模板不存在")
			}
			if in.Version != 0 && tpl.Version != in.Version {
				return apperr.VersionConflict("模板已被他人修改，请刷新后重试")
			}
			rec.ID, rec.Version = tpl.ID, tpl.Version
			if err := s.repo.UpdateTemplateTx(tx, rec); err != nil {
				return err
			}
			if err := s.repo.DeleteTemplateItemsTx(tx, tpl.ID); err != nil {
				return err
			}
			id = tpl.ID
		} else {
			newID, err := s.repo.InsertTemplateTx(tx, rec)
			if err != nil {
				return err
			}
			id = newID
		}
		for i, it := range items {
			if err := s.repo.InsertTemplateItemTx(tx, id, i+1, it.Title, it.Required, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	action := "template.create"
	if in.ID > 0 {
		action = "template.update"
	}
	s.audit(p, action, "inspection_template", uintToString(id), map[string]interface{}{"name": in.Name, "freq": in.Freq})
	// 新增/修改后立即同步今日任务：todo 任务原位刷新、缺失槽位幂等补生成、多余槽位自动取消
	s.syncTodayTasks(id)
	return id, nil
}

// syncTodayTasks 模板变更后立即同步今日任务；失败仅记录日志，不阻断保存。
func (s *TemplateService) syncTodayTasks(id uint64) {
	if s.Tasks == nil {
		return
	}
	if err := s.Tasks.SyncTemplateToday(id); err != nil {
		svcLog.Warnf("模板变更后同步今日任务失败: %v", err)
	}
}

func (s *TemplateService) SetStatus(p principal.Principal, id uint64, active bool) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可维护巡检模板")
	}
	n, err := s.repo.SetTemplateActive(id, active, p.UserID, time.Now())
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.NotFound("巡检模板不存在")
	}
	s.audit(p, "template.status", "inspection_template", uintToString(id), map[string]bool{"active": active})
	// 启停后立即同步今日任务：启用补生成，停用取消未开始的
	s.syncTodayTasks(id)
	return nil
}

func (s *TemplateService) Delete(p principal.Principal, id uint64) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可维护巡检模板")
	}
	if cnt := s.repo.CountTasksByTemplate(id); cnt > 0 {
		return apperr.Conflict("该模板已生成过任务，请停用而不是删除")
	}
	if err := s.repo.SoftDeleteTemplate(id, time.Now()); err != nil {
		return err
	}
	s.audit(p, "template.delete", "inspection_template", uintToString(id), nil)
	return nil
}
