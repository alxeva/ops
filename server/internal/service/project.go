package service

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/repository"
)

type ProjectService struct {
	base
}

func NewProjectService(repo *repository.Repository) *ProjectService {
	return &ProjectService{base: base{repo: repo}}
}

// 对外类型统一由 dto 定义，业务层只保留别名。
type (
	ProjectRow    = dto.ProjectRow
	ProjectBrief  = dto.ProjectBrief
	ProjectDetail = dto.ProjectDetail
	ProjectInput  = dto.ProjectInput
)

func validProjectStatus(s string) bool {
	switch s {
	case "planning", "active", "paused", "done":
		return true
	}
	return false
}

func (s *ProjectService) Save(p principal.Principal, in ProjectInput) (uint64, error) {
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return 0, apperr.BadRequest("项目编号与名称不能为空")
	}
	if in.Status != "" && !validProjectStatus(in.Status) {
		return 0, apperr.BadRequest("项目状态不合法")
	}
	if in.StartDate != "" && in.EndDate != "" && in.StartDate > in.EndDate {
		return 0, apperr.BadRequest("计划结束日期不得早于开始日期")
	}
	if err := s.validateMembers(parseMemberIDs(in.MemberIDs)); err != nil {
		return 0, err
	}
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		owner := parseID(in.OwnerID)
		if owner == 0 {
			owner = p.UserID
		}
		if u, err := s.repo.FindUserByID(owner); err != nil || u.Status != "active" {
			return apperr.BadRequest("负责人不存在或已停用")
		} else if u.Role == "admin" {
			return apperr.BadRequest("负责人不能选择管理员账号")
		}
		status := in.Status
		if status == "" {
			status = "planning"
		}
		now := time.Now()
		if in.ID == 0 {
			newID, err := s.repo.InsertProjectTx(tx, in.Code, in.Name, status, owner,
				in.StartDate, in.EndDate, in.Description, in.EnvCodes, parseMemberIDs(in.MemberIDs), p.UserID, now)
			if err != nil {
				return apperr.Duplicate("项目编号已存在")
			}
			id = newID
		} else {
			proj, err := s.repo.FindProjectTx(tx, in.ID)
			if err != nil {
				return apperr.NotFound("项目不存在")
			}
			if proj.Status == "done" {
				return apperr.Rule("项目已结项，禁止修改")
			}
			codes := []string(proj.EnvCodes)
			if in.EnvCodes != nil {
				codes = in.EnvCodes
			}
			mids := []uint64(proj.MemberIDs)
			if in.MemberIDs != nil {
				mids = parseMemberIDs(in.MemberIDs)
			}
			if err := s.repo.UpdateProjectTx(tx, proj.ID, in.Name, status, owner,
				in.StartDate, in.EndDate, in.Description, codes, mids, p.UserID, now); err != nil {
				return err
			}
			id = proj.ID
		}
		return s.auditTx(tx, p, "project.save", "project", uintToString(id), in)
	})
	return id, err
}

// parseMemberIDs 解析并去重项目成员 ID。
func parseMemberIDs(raw []string) []uint64 {
	seen := map[uint64]bool{}
	out := make([]uint64, 0, len(raw))
	for _, sid := range raw {
		uid := parseID(sid)
		if uid == 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		out = append(out, uid)
	}
	return out
}

// validateMembers 校验项目参与人存在、在用且不含管理员账号。
func (s *ProjectService) validateMembers(mids []uint64) error {
	for _, uid := range mids {
		u, err := s.repo.FindUserByID(uid)
		if err != nil || u.Status != "active" {
			return apperr.BadRequest("参与人不存在或已停用")
		}
		if u.Role == "admin" {
			return apperr.BadRequest("参与人不能选择管理员账号")
		}
	}
	return nil
}

// EnsureNotClosed 校验项目未结项，供故障/改进/任务等模块复用。
func (s *ProjectService) EnsureNotClosed(projectID uint64) error {
	if projectID == 0 {
		return nil
	}
	status, err := s.repo.ProjectStatus(projectID)
	if err != nil {
		return apperr.NotFound("项目不存在")
	}
	if status == "done" {
		return apperr.Rule("项目已结项，禁止新增或变更关联数据")
	}
	return nil
}
