package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type OrgService struct {
	base
	Q *query.Queries
}

func NewOrgService(repo *repository.Repository) *OrgService {
	return &OrgService{base: base{repo: repo}, Q: query.New(repo)}
}

// 对外类型统一由 dto 定义，业务层只保留别名。
type (
	UserRow    = dto.UserRow
	UserInput  = dto.UserInput
	ShiftInput = dto.ShiftInput
	DictInput  = dto.DictInput
)

func parseID(s string) uint64 {
	var v uint64
	for _, c := range s {
		if c < '0' || c > '9' {
			return v
		}
		v = v*10 + uint64(c-'0')
	}
	return v
}

func (s *OrgService) CreateUser(p principal.Principal, in UserInput) (*UserRow, error) {
	if strings.TrimSpace(in.EmpNo) == "" || strings.TrimSpace(in.Name) == "" {
		return nil, apperr.BadRequest("工号与姓名不能为空")
	}
	if in.Role != "admin" && in.Role != "supervisor" && in.Role != "duty" {
		return nil, apperr.BadRequest("角色不合法")
	}
	if dup, _ := s.repo.CountUsersByEmpNo(in.EmpNo); dup > 0 {
		return nil, apperr.Duplicate("工号已存在")
	}
	if in.Email != "" {
		if dup, _ := s.repo.EmailInUse(in.Email, 0); dup {
			return nil, apperr.Duplicate("邮箱已存在")
		}
	}
	pwd := in.Password
	if pwd == "" {
		pwd = "123456"
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	var email *string
	if in.Email != "" {
		email = &in.Email
	}
	var teamID *uint64
	if tid := parseID(in.TeamID); tid > 0 {
		teamID = &tid
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	id, err := s.repo.InsertUser(in.EmpNo, in.Name, email, in.Phone, in.Role, teamID, string(hash), status, time.Now())
	if err != nil {
		return nil, err
	}
	s.audit(p, "user.create", "user", uintToString(id), map[string]string{"emp_no": in.EmpNo, "name": in.Name, "role": in.Role})
	rows := s.Q.ListUsers(in.EmpNo, "", "", 0)
	return &rows[0], nil
}

func (s *OrgService) UpdateUser(p principal.Principal, id uint64, in UserInput) error {
	u, err := s.repo.FindUserByID(id)
	if err != nil {
		return apperr.NotFound("用户不存在")
	}
	if u.Role == "admin" {
		return apperr.Rule("管理员账号不允许编辑")
	}
	if in.Email != "" {
		if dup, _ := s.repo.EmailInUse(in.Email, id); dup {
			return apperr.Duplicate("邮箱已存在")
		}
	}
	var email *string
	if in.Email != "" {
		email = &in.Email
	}
	var teamID *uint64
	if tid := parseID(in.TeamID); tid > 0 {
		teamID = &tid
	}
	updates := map[string]interface{}{"name": in.Name, "email": email, "phone": in.Phone, "team_id": teamID, "updated_at": time.Now()}
	if in.Role != "" {
		updates["role"] = in.Role
	}
	if in.Status != "" {
		updates["status"] = in.Status
	}
	if err := s.repo.UpdateUser(id, updates); err != nil {
		return err
	}
	s.audit(p, "user.update", "user", uintToString(id), in)
	return nil
}

func (s *OrgService) SetUserStatus(p principal.Principal, id uint64, status string) error {
	if status != "active" && status != "disabled" {
		return apperr.BadRequest("账号状态不合法")
	}
	u, err := s.repo.FindUserByID(id)
	if err != nil {
		return apperr.NotFound("用户不存在")
	}
	if u.Role == "admin" {
		return apperr.Rule("管理员账号不允许停用")
	}
	if u.ID == p.UserID && status == "disabled" {
		return apperr.Rule("不能停用当前登录账号")
	}
	if status == "disabled" {
		openTasks, _ := s.repo.CountOpenTasks(id)
		openIncidents, _ := s.repo.CountOpenIncidents(id)
		if openTasks+openIncidents > 0 {
			return apperr.Rule("该人员仍有在办任务或未闭合故障，请先在「人员交接」中转移后停用")
		}
	}
	if err := s.repo.SetUserStatus(id, status, time.Now()); err != nil {
		return err
	}
	s.audit(p, "user.status", "user", uintToString(id), map[string]string{"status": status})
	return nil
}

func (s *OrgService) ResetPassword(p principal.Principal, id uint64, password, confirm string) error {
	if password == "" && confirm == "" {
		password = "123456"
	} else {
		if len(password) < 6 {
			return apperr.BadRequest("新密码长度不得少于 6 位")
		}
		if password != confirm {
			return apperr.BadRequest("两次输入的密码不一致")
		}
	}
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		return apperr.NotFound("用户不存在")
	}
	if user.Role == "admin" {
		return apperr.Forbidden("管理员账号受保护，不能通过人员列表修改密码")
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err := s.repo.SetUserPassword(id, string(hash), time.Now()); err != nil {
		return err
	}
	s.audit(p, "user.reset_password", "user", uintToString(id), nil)
	return nil
}

func (s *OrgService) SaveTeam(p principal.Principal, id uint64, name, desc string) error {
	if strings.TrimSpace(name) == "" {
		return apperr.BadRequest("班组名称不能为空")
	}
	now := time.Now()
	if id == 0 {
		newID, err := s.repo.InsertTeam(name, desc, now)
		if err != nil {
			return apperr.Duplicate("班组名称已存在")
		}
		s.audit(p, "team.create", "team", uintToString(newID), map[string]string{"name": name})
		return nil
	}
	if err := s.repo.UpdateTeam(id, name, desc, now); err != nil {
		return err
	}
	s.audit(p, "team.update", "team", uintToString(id), map[string]string{"name": name})
	return nil
}

func (s *OrgService) DeleteTeam(p principal.Principal, id uint64) error {
	if n, _ := s.repo.CountUsersInTeam(id); n > 0 {
		return apperr.Rule("该班组下仍有人员，无法删除")
	}
	name := s.repo.TeamName(id)
	if err := s.repo.SoftDeleteTeam(id, time.Now()); err != nil {
		return err
	}
	s.audit(p, "team.delete", "team", uintToString(id), map[string]string{"name": name})
	return nil
}

func (s *OrgService) SaveShift(p principal.Principal, in ShiftInput) error {
	if strings.TrimSpace(in.Name) == "" || in.StartTime == "" || in.EndTime == "" {
		return apperr.BadRequest("班次名称与起止时间不能为空")
	}
	now := time.Now()
	if in.ID == 0 {
		id, err := s.repo.InsertShift(in.Name, in.StartTime, in.EndTime, in.Color, now)
		if err != nil {
			return apperr.Duplicate("班次名称已存在")
		}
		s.audit(p, "shift.create", "shift", uintToString(id), in)
		return nil
	}
	if err := s.repo.UpdateShift(in.ID, in.Name, in.StartTime, in.EndTime, in.Color, now); err != nil {
		return err
	}
	s.audit(p, "shift.update", "shift", uintToString(in.ID), in)
	return nil
}

func (s *OrgService) DeleteShift(p principal.Principal, id uint64) error {
	plans, _ := s.repo.CountShiftPlans(id)
	entries, _ := s.repo.CountShiftEntries(id)
	if plans > 0 || entries > 0 {
		return apperr.Rule("该班次已被排班计划或当班记录使用，无法删除")
	}
	if err := s.repo.SoftDeleteShift(id, time.Now()); err != nil {
		return err
	}
	s.audit(p, "shift.delete", "shift", uintToString(id), nil)
	return nil
}

func (s *OrgService) SaveDict(p principal.Principal, in DictInput) error {
	if in.DictType == "" || in.Code == "" || in.Name == "" {
		return apperr.BadRequest("字典类型、编码、名称不能为空")
	}
	if in.Extra != "" && !json.Valid([]byte(in.Extra)) {
		return apperr.BadRequest("扩展字段必须是合法 JSON")
	}
	now := time.Now()
	if in.ID == 0 {
		id, err := s.repo.InsertDictItem(in.DictType, in.Code, in.Name, in.Remark, in.Extra, in.SortNo, in.Enabled, now)
		if err != nil {
			return apperr.Duplicate("同类型下字典编码已存在")
		}
		s.audit(p, "dict.create", "dict", uintToString(id), in)
		s.markAttributionDirty(in.DictType)
		return nil
	}
	if err := s.repo.UpdateDictItem(in.ID, in.Name, in.Remark, in.Extra, in.SortNo, in.Enabled, now); err != nil {
		return err
	}
	s.audit(p, "dict.update", "dict", uintToString(in.ID), in)
	s.markAttributionDirty(in.DictType)
	return nil
}

// markAttributionDirty 归因字典决定故障是否计入运维责任，变更后需回算最近 120 天的统计。
func (s *OrgService) markAttributionDirty(dictType string) {
	if dictType != "attribution" {
		return
	}
	today := dateutil.Today()
	s.markStatDirty(dateutil.AddDays(today, -119), today, "dict_attribution", "dict", 0)
}

func (s *OrgService) DeleteDict(p principal.Principal, id uint64) error {
	d, err := s.repo.FindDictItem(id)
	if err != nil {
		return apperr.NotFound("字典项不存在")
	}
	if d.DictType == "environment" {
		if used, _ := s.repo.CountProjectEnvsByCode(d.Code); used > 0 {
			return apperr.Rule("该环境已被项目使用，无法删除")
		}
	}
	if err := s.repo.DeleteDictItem(id); err != nil {
		return err
	}
	s.audit(p, "dict.delete", "dict", uintToString(id), map[string]string{"code": d.Code})
	s.markAttributionDirty(d.DictType)
	return nil
}

func (s *OrgService) UpdateSLA(p principal.Principal, items []entity.SLAPolicy) error {
	return s.tx(context.Background(), func(tx *sqlx.Tx) error {
		now := time.Now()
		for _, it := range items {
			if it.ResponseMinutes <= 0 || it.ResolveMinutes <= 0 {
				return apperr.BadRequest("响应与解决时限必须大于 0")
			}
			if err := s.repo.UpdateSLAPolicyTx(tx, it, p.UserID, now); err != nil {
				return err
			}
		}
		return s.auditTx(tx, p, "sla.update", "sla", "", items)
	})
}

func (s *OrgService) UpdateWeights(p principal.Principal, in entity.KPIWeight) error {
	if in.TaskRate < 0 || in.MissRate < 0 || in.ResponseRate < 0 || in.ImprovementRate < 0 || in.AttendanceRate < 0 || in.BonusWeight < 0 {
		return apperr.BadRequest("权重不能为负数")
	}
	if in.TaskRate+in.MissRate+in.ResponseRate+in.ImprovementRate+in.AttendanceRate != 100 {
		return apperr.BadRequest("5 项指标权重（任务完成率/巡检漏检/故障响应达标率/改进完成率/实际出勤率）合计必须等于 100")
	}
	if in.BonusWeight > 100 {
		return apperr.BadRequest("贡献加分系数范围为 0-100")
	}
	now := time.Now()
	w, err := s.repo.GetKPIWeight()
	switch {
	case dbx.IsNoRows(err):
		id, err := s.repo.InsertKPIWeight(in, p.UserID, now)
		if err != nil {
			return err
		}
		w = in
		w.ID = id
	case err != nil:
		return err
	default:
		if err := s.repo.UpdateKPIWeight(w.ID, in, p.UserID, now); err != nil {
			return err
		}
	}
	s.audit(p, "kpi.weight", "kpi_weight", uintToString(w.ID), in)
	return nil
}
