package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type HandoverService struct {
	base
	Q *query.Queries
}

func NewHandoverService(repo *repository.Repository) *HandoverService {
	return &HandoverService{base: base{repo: repo}, Q: query.New(repo)}
}

// 对外类型统一由 dto 定义，业务层只保留别名。
type (
	HandoverPreview = dto.HandoverPreview
	HandoverInput   = dto.HandoverInput
	HandoverStat    = dto.HandoverStat
	HandoverRow     = dto.HandoverRow
)

func (s *HandoverService) Preview(fromUserID uint64, scopes []string) (*HandoverPreview, error) {
	if fromUserID == 0 {
		return nil, apperr.BadRequest("请选择原负责人")
	}
	pv := s.Q.HandoverPreview(fromUserID, scopes)
	return &pv, nil
}

// Execute 执行人员交接，批量转移在办工作。
func (s *HandoverService) Execute(p principal.Principal, in HandoverInput) (*HandoverRow, error) {
	if !p.IsAdmin() {
		return nil, apperr.Forbidden("仅管理员可执行人员交接")
	}
	from := parseID(in.FromUserID)
	to := parseID(in.ToUserID)
	if from == 0 || to == 0 || from == to {
		return nil, apperr.BadRequest("交接双方不能为空且不能相同")
	}
	if in.EffectiveDate == "" {
		in.EffectiveDate = dateutil.Today()
	}
	if len(in.Scopes) == 0 {
		return nil, apperr.BadRequest("请选择交接范围")
	}
	fromUser, err := s.repo.FindUserByID(from)
	if err != nil {
		return nil, apperr.NotFound("原负责人不存在")
	}
	if fromUser.Role == "admin" {
		return nil, apperr.Rule("管理员不支持工作交接")
	}
	toUser, err := s.repo.FindUserByID(to)
	if err != nil || toUser.Status != "active" {
		return nil, apperr.BadRequest("接收人不存在或已停用")
	}
	if in.Type == "" {
		in.Type = "transfer"
	}
	scopeSet := map[string]bool{}
	for _, sc := range in.Scopes {
		scopeSet[sc] = true
	}
	stat := HandoverStat{}
	var hid uint64
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		now := time.Now()
		no, err := nextNo(tx, "handover", now.Format("2006"), "HO", 2)
		if err != nil {
			return err
		}
		scopesJSON, _ := json.Marshal(in.Scopes)
		hid, err = s.repo.InsertHandoverTx(tx, no, from, to, in.Type, in.EffectiveDate, string(scopesJSON),
			in.Description, in.DisableFrom, p.UserID, now)
		if err != nil {
			return err
		}
		record := func(objectType string, objectID, owner uint64) error {
			return s.repo.InsertHandoverItemTx(tx, hid, objectType, objectID, owner, to, time.Now())
		}
		if scopeSet["task"] {
			tasks, err := s.repo.ListOpenTasksTx(tx, from)
			if err != nil {
				return err
			}
			for _, t := range tasks {
				if err := s.repo.TransferTaskTx(tx, t.ID, from, to, time.Now()); err != nil {
					return err
				}
				if err := s.repo.InsertTaskHandoverTx(tx, t.ID, from, to, p.UserID, time.Now()); err != nil {
					return err
				}
				if err := record("task", t.ID, from); err != nil {
					return err
				}
				stat.Tasks++
			}
		}
		if scopeSet["incident"] {
			incidents, err := s.repo.ListOpenIncidentsTx(tx, from)
			if err != nil {
				return err
			}
			for _, it := range incidents {
				if err := s.repo.TransferIncidentTx(tx, it.ID, to, time.Now()); err != nil {
					return err
				}
				if err := record("incident", it.ID, from); err != nil {
					return err
				}
				stat.Incidents++
			}
		}
		if scopeSet["project"] {
			projects, err := s.repo.ListOwnedProjectsTx(tx, from)
			if err != nil {
				return err
			}
			projIDs := make([]uint64, 0, len(projects))
			for _, pj := range projects {
				projIDs = append(projIDs, pj.ID)
			}
			// 一次 IN 查询取回已存在的成员关系，避免逐个项目查库。
			members, err := s.repo.ExistingProjectMembersTx(tx, to, projIDs)
			if err != nil {
				return err
			}
			for _, pj := range projects {
				if err := s.repo.TransferProjectTx(tx, pj.ID, to, p.UserID, time.Now()); err != nil {
					return err
				}
				if !members[pj.ID] {
					if err := s.repo.AddProjectMemberTx(tx, pj.ID, to); err != nil {
						return err
					}
				}
				if err := record("project", pj.ID, from); err != nil {
					return err
				}
				stat.Projects++
			}
		}
		if scopeSet["schedule"] {
			plans, err := s.repo.ListActivePlansTx(tx, from, in.EffectiveDate)
			if err != nil {
				return err
			}
			for _, pl := range plans {
				if err := s.repo.TransferPlanTx(tx, pl.ID, from, to, p.UserID, time.Now()); err != nil {
					return err
				}
				if err := record("schedule_plan", pl.ID, from); err != nil {
					return err
				}
				stat.Plans++
			}
		}
		if scopeSet["improvement"] {
			imps, err := s.repo.ListOpenImprovementsTx(tx, from)
			if err != nil {
				return err
			}
			for _, im := range imps {
				if err := s.repo.TransferImprovementTx(tx, im.ID, to, time.Now()); err != nil {
					return err
				}
				if err := record("improvement", im.ID, from); err != nil {
					return err
				}
				stat.Improvements++
			}
		}
		if in.DisableFrom {
			if err := s.repo.DisableUserTx(tx, from, time.Now()); err != nil {
				return err
			}
		}
		statJSON, _ := json.Marshal(stat)
		if err := s.repo.UpdateHandoverStatTx(tx, hid, string(statJSON)); err != nil {
			return err
		}
		return s.auditTx(tx, p, "handover.execute", "handover", uintToString(hid), map[string]interface{}{
			"from": from, "to": to, "scopes": in.Scopes, "stat": stat,
		})
	})
	if err != nil {
		return nil, err
	}
	if in.DisableFrom {
		if err := s.repo.DisableUserPlans(from, time.Now()); err != nil {
			return nil, err
		}
	}
	rows := s.Q.ListHandovers()
	for _, row := range rows {
		if row.ID == hid {
			return &row, nil
		}
	}
	return nil, fmt.Errorf("handover %d not found", hid)
}
