package service

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/state"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type ImprovementService struct {
	base
	Projects *ProjectService
}

func NewImprovementService(repo *repository.Repository) *ImprovementService {
	return &ImprovementService{base: base{repo: repo}}
}

// 对外类型统一由 dto 定义，业务层只保留别名，避免页面模型散落。
type (
	ImprovementRow    = dto.ImprovementRow
	ImprovementLogRow = dto.ImprovementLogRow
	ImprovementDetail = dto.ImprovementDetail
	ImprovementQuery  = dto.ImprovementQuery
	ImprovementStats  = dto.ImprovementStats
	ImprovementInput  = dto.ImprovementInput
	ApproveImpInput   = dto.ApproveImpInput
	ProgressInput     = dto.ProgressInput
)

func (s *ImprovementService) List(q ImprovementQuery) []ImprovementRow {
	rows, _ := query.New(s.repo).ListImprovements(principal.Principal{}, q)
	return rows
}

// ListPendingForDashboard 待批改进 topN，COUNT(*) OVER() 同时带回待批总数。
func (s *ImprovementService) ListPendingForDashboard(size int) ([]ImprovementRow, int64) {
	return query.New(s.repo).ListPendingImprovements(size)
}

func (s *ImprovementService) Create(p principal.Principal, in ImprovementInput) (uint64, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Description) == "" ||
		strings.TrimSpace(in.RootCause) == "" || strings.TrimSpace(in.Measure) == "" {
		return 0, apperr.BadRequest("标题、描述、根因、措施均为必填")
	}
	projID := parseID(in.ProjectID)
	if projID == 0 {
		return 0, apperr.BadRequest("请选择关联项目")
	}
	if s.Projects != nil {
		if err := s.Projects.EnsureNotClosed(projID); err != nil {
			return 0, err
		}
	}
	if in.DueDate == "" {
		return 0, apperr.BadRequest("请填写期望完成日期")
	}
	if in.DueDate < dateutil.Today() {
		return 0, apperr.BadRequest("期望完成日期不得早于今天")
	}
	if in.Priority == "" {
		in.Priority = "medium"
	}
	if in.Priority != "high" && in.Priority != "medium" && in.Priority != "low" {
		return 0, apperr.BadRequest("优先级不合法")
	}
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "improvement", time.Now().Format("2006"), "IMP", 2)
		if err != nil {
			return err
		}
		now := time.Now()
		var ownerArg, sourceArg *uint64
		if oid := parseID(in.OwnerID); oid > 0 {
			ownerArg = &oid
		}
		if sid := parseID(in.SourceIncidentID); sid > 0 {
			sourceArg = &sid
		}
		id, err = s.repo.InsertImprovementTx(tx, repository.ImprovementCreate{
			No: no, Title: in.Title, Description: in.Description, RootCause: in.RootCause,
			Measure: in.Measure, ProjectID: projID, Priority: in.Priority, DueDate: in.DueDate,
			SubmittedBy: p.UserID, OwnerID: ownerArg, SourceIncidentID: sourceArg, At: now,
		})
		if err != nil {
			return err
		}
		if err := s.repo.AddImprovementLogTx(tx, repository.ImprovementLogEntry{
			ImprovementID: id, LogType: "submit", Content: "提交改进项",
			FromStatus: "", ToStatus: "pending", ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return s.auditTx(tx, p, "improvement.create", "improvement", uintToString(id), in)
	})
	if err != nil {
		return 0, err
	}
	submitted := dateutil.Today()
	s.markStatDirty(submitted, submitted, "improvement_create", "improvement", id)
	return id, nil
}

// Resubmit 驳回后重新提交。
func (s *ImprovementService) Resubmit(p principal.Principal, id uint64, in ImprovementInput) error {
	it, err := s.repo.FindImprovement(id)
	if err != nil {
		return apperr.NotFound("改进项不存在")
	}
	if it.Status != "rejected" {
		return apperr.Rule("仅被驳回的改进项可重新提交")
	}
	if it.SubmittedBy != p.UserID {
		return apperr.Forbidden("只能重新提交本人发起的改进项")
	}
	if err := state.Improvement.Must(it.Status, "pending"); err != nil {
		return apperr.Rule(err.Error())
	}
	if in.DueDate != "" && in.DueDate < dateutil.Today() {
		return apperr.BadRequest("期望完成日期不得早于今天")
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status": "pending", "review_note": "", "reviewed_by": nil, "reviewed_at": nil, "updated_at": now,
	}
	if in.Title != "" {
		updates["title"] = in.Title
	}
	if in.Description != "" {
		updates["description"] = in.Description
	}
	if in.RootCause != "" {
		updates["root_cause"] = in.RootCause
	}
	if in.Measure != "" {
		updates["measure"] = in.Measure
	}
	if in.DueDate != "" {
		updates["due_date"] = in.DueDate
	}
	if err := s.repo.UpdateImprovementFields(id, updates); err != nil {
		return err
	}
	_ = s.repo.AddImprovementLog(repository.ImprovementLogEntry{
		ImprovementID: id, LogType: "submit", Content: "重新提交改进项",
		FromStatus: "rejected", ToStatus: "pending", ActorID: p.UserID, ActorName: p.Name, At: now,
	})
	s.audit(p, "improvement.resubmit", "improvement", uintToString(id), in)
	return nil
}

func (s *ImprovementService) Approve(p principal.Principal, id uint64, in ApproveImpInput) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可审批改进项")
	}
	it, err := s.repo.FindImprovement(id)
	if err != nil {
		return apperr.NotFound("改进项不存在")
	}
	if it.Status != "pending" {
		return apperr.Conflict("该改进项已处理")
	}
	if err := state.Improvement.Must(it.Status, "ongoing"); err != nil {
		return apperr.Rule(err.Error())
	}
	owner := parseID(in.OwnerID)
	if owner == 0 {
		return apperr.BadRequest("请指定负责人")
	}
	u, err := s.repo.FindUserByID(owner)
	if err != nil || u.Status != "active" {
		return apperr.BadRequest("负责人不存在或已停用")
	}
	due := it.DueDate
	if in.DueDate != "" {
		if in.DueDate < dateutil.Today() {
			return apperr.BadRequest("期望完成日期不得早于今天")
		}
		due = in.DueDate
	}
	now := time.Now()
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.ApproveImprovementTx(tx, id, owner, p.UserID, due, in.Comment, now); err != nil {
			return err
		}
		if err := s.repo.AddImprovementLogTx(tx, repository.ImprovementLogEntry{
			ImprovementID: id, LogType: "review", Content: "审批通过" + strings.TrimSpace(in.Comment),
			FromStatus: "pending", ToStatus: "ongoing", ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.audit(p, "improvement.approve", "improvement", uintToString(id), in)
	return nil
}

func (s *ImprovementService) Reject(p principal.Principal, id uint64, comment string) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可审批改进项")
	}
	if strings.TrimSpace(comment) == "" {
		return apperr.BadRequest("驳回时必须填写意见")
	}
	it, err := s.repo.FindImprovement(id)
	if err != nil {
		return apperr.NotFound("改进项不存在")
	}
	if it.Status != "pending" {
		return apperr.Conflict("该改进项已处理")
	}
	if err := state.Improvement.Must(it.Status, "rejected"); err != nil {
		return apperr.Rule(err.Error())
	}
	now := time.Now()
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.RejectImprovementTx(tx, id, p.UserID, comment, now); err != nil {
			return err
		}
		if err := s.repo.AddImprovementLogTx(tx, repository.ImprovementLogEntry{
			ImprovementID: id, LogType: "review", Content: "驳回：" + comment,
			FromStatus: "pending", ToStatus: "rejected", ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.audit(p, "improvement.reject", "improvement", uintToString(id), map[string]string{"comment": comment})
	return nil
}

func (s *ImprovementService) AddProgress(p principal.Principal, id uint64, in ProgressInput) error {
	it, err := s.repo.FindImprovement(id)
	if err != nil {
		return apperr.NotFound("改进项不存在")
	}
	owner := it.OwnerID != nil && *it.OwnerID == p.UserID
	if !owner && !p.IsManager() {
		return apperr.Forbidden("仅负责人或管理角色可推进改进项")
	}
	if it.Status == "closed" || it.Status == "pending" || it.Status == "rejected" {
		return apperr.Rule("当前状态不可推进")
	}
	if strings.TrimSpace(in.Content) == "" {
		return apperr.BadRequest("请填写推进内容")
	}
	target := in.Status
	if target == "" {
		target = it.Status
	}
	if target != it.Status {
		if err := state.Improvement.Must(it.Status, target); err != nil {
			return apperr.Rule(err.Error())
		}
	}
	if target == "verified" && strings.TrimSpace(in.Conclusion) == "" {
		return apperr.BadRequest("标记验证完成必须填写验证结论")
	}
	if target == "evaluating" || target == "ongoing" || target == "verified" {
		if it.DueDate != "" && it.DueDate < dateutil.Today() && in.DueDate == "" {
			return apperr.Rule("改进项已逾期，请先调整截止日期再推进")
		}
	}
	if in.DueDate != "" && in.DueDate < dateutil.Today() {
		return apperr.BadRequest("截止日期不得早于今天")
	}
	now := time.Now()
	updates := map[string]interface{}{"status": target, "updated_at": now}
	if in.DueDate != "" {
		updates["due_date"] = in.DueDate
	}
	if target == "verified" {
		updates["verify_conclusion"] = in.Conclusion
		updates["verified_at"] = now
	}
	if target == "closed" {
		updates["closed_at"] = now
	}
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.UpdateImprovementFieldsTx(tx, id, updates); err != nil {
			return err
		}
		logType := "progress"
		if target != it.Status {
			logType = "status"
		}
		if err := s.repo.AddImprovementLogTx(tx, repository.ImprovementLogEntry{
			ImprovementID: id, LogType: logType, Content: in.Content,
			FromStatus: it.Status, ToStatus: target, ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.audit(p, "improvement.progress", "improvement", uintToString(id), in)
	if (target == "verified" || target == "closed") && target != it.Status {
		// 验证完成/关闭会计入提交日的改进完成数
		submitted := it.SubmittedAt.Format(dateutil.DateLayout)
		s.markStatDirty(submitted, submitted, "improvement_progress", "improvement", id)
	}
	return nil
}
