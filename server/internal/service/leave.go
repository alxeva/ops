package service

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type LeaveService struct {
	base
	Sched     *ScheduleService
	Tasks     *TaskService
	Incidents *IncidentService
}

func NewLeaveService(repo *repository.Repository) *LeaveService {
	return &LeaveService{base: base{repo: repo}}
}

type (
	LeaveBackupView = dto.LeaveBackupView
	LeaveRow        = dto.LeaveRow
	LeaveQuery      = dto.LeaveQuery
	LeaveInput      = dto.LeaveInput
	BackupInput     = dto.BackupInput
	ApproveInput    = dto.ApproveInput
	ApproveResult   = dto.ApproveResult
)

// leaveJoined、leaveJoinSelect、leaveJoinTables 供统计等模块复用请假单读取片段。
type leaveJoined = query.LeaveJoined

const leaveJoinSelect = query.LeaveJoinSelect

var leaveJoinTables = query.LeaveJoinTables

func (s *LeaveService) mapLeaveJoined(leaves []leaveJoined) []LeaveRow {
	return query.New(s.repo).MapLeaveJoined(leaves)
}

func (s *LeaveService) List(p principal.Principal, q LeaveQuery) ([]LeaveRow, int64) {
	return query.New(s.repo).ListLeaves(p, q)
}

func (s *LeaveService) Get(id uint64) (*LeaveRow, error) {
	return query.New(s.repo).GetLeave(id)
}

// Create 本人发起请假。
func (s *LeaveService) Create(p principal.Principal, in LeaveInput) (uint64, error) {
	if in.StartDate == "" || in.EndDate == "" || in.ShiftID == "" {
		return 0, apperr.BadRequest("请假日期与班次不能为空")
	}
	if in.Mode == "" {
		in.Mode = "full"
	}
	if in.Mode == "hours" {
		if in.StartTime == "" || in.EndTime == "" || in.StartTime >= in.EndTime {
			return 0, apperr.BadRequest("按小时请假需填写合法的起止时间")
		}
	}
	if strings.TrimSpace(in.Reason) == "" {
		return 0, apperr.BadRequest("请填写请假原因")
	}
	if in.StartDate < dateutil.Today() {
		return 0, apperr.Rule("只能对今天及以后的排班发起请假")
	}
	if in.EndDate < in.StartDate {
		return 0, apperr.BadRequest("结束日期不得早于开始日期")
	}
	days := dateutil.DaysBetween(in.StartDate, in.EndDate)
	if len(days) > 31 {
		return 0, apperr.BadRequest("单次请假不得超过 31 天")
	}
	uid := p.UserID
	shiftID := parseID(in.ShiftID)
	if _, err := s.repo.ShiftByID(shiftID); err != nil {
		return 0, apperr.BadRequest("班次不存在")
	}
	// 时间重叠
	overlap, err := s.repo.LeaveOverlapCount(uid, in.StartDate, in.EndDate)
	if err != nil {
		return 0, err
	}
	if overlap > 0 {
		return 0, apperr.Conflict("该时间段已有请假申请，请勿重复提交")
	}
	// 必须存在排班（区间内投影一次算完）
	projByDay, _ := s.Sched.projectionRange(in.StartDate, in.EndDate)
	for _, d := range days {
		found := false
		for _, e := range projByDay[d] {
			if e.UserID == uid && e.ShiftID == shiftID && e.Status == "normal" && e.LeaveID == nil {
				found = true
				break
			}
		}
		if !found {
			return 0, apperr.Rulef("%s 没有该班次的排班，无法请假", d)
		}
	}
	id, err := s.repo.InsertLeave(repository.LeaveRecord{UserID: uid, StartDate: in.StartDate,
		EndDate: in.EndDate, ShiftID: shiftID, Mode: in.Mode, StartTime: in.StartTime, EndTime: in.EndTime,
		Reason: in.Reason})
	if err != nil {
		return 0, err
	}
	s.audit(p, "leave.create", "leave", uintToString(id), in)
	return id, nil
}

// Withdraw 撤回待审批请假。
func (s *LeaveService) Withdraw(p principal.Principal, id uint64) error {
	l, err := s.repo.LeaveByID(id)
	if err != nil {
		return apperr.NotFound("请假单不存在")
	}
	if l.UserID != p.UserID {
		return apperr.Forbidden("只能撤回本人的请假申请")
	}
	if l.Status != "pending" {
		return apperr.Conflict("该请假单已被处理，请刷新后重试")
	}
	if l.StartDate < dateutil.Today() {
		return apperr.Rule("请假已开始，无法撤回")
	}
	n, err := s.repo.WithdrawLeave(id, time.Now())
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.Conflict("该请假单已被处理，请刷新后重试")
	}
	s.audit(p, "leave.withdraw", "leave", uintToString(id), nil)
	return nil
}

// Approve 审批通过请假并生成顶班安排。
func (s *LeaveService) Approve(p principal.Principal, id uint64, in ApproveInput) (*ApproveResult, error) {
	if !p.IsManager() {
		return nil, apperr.Forbidden("仅主管或管理员可审批请假")
	}
	l, err := s.repo.LeaveByID(id)
	if err != nil {
		return nil, apperr.NotFound("请假单不存在")
	}
	if l.Status != "pending" {
		return nil, apperr.Conflict("该请假单已被处理，请刷新后重试")
	}
	if l.UserID == p.UserID {
		return nil, apperr.Rule("不能审批本人提交的请假")
	}
	days := dateutil.DaysBetween(l.StartDate, l.EndDate)
	projByDay, _ := s.Sched.projectionRange(l.StartDate, l.EndDate)
	// 仅保留该人员该班次实际有排班的日期
	var dutyDates []string
	for _, d := range days {
		for _, e := range projByDay[d] {
			if e.UserID == l.UserID && e.ShiftID == l.ShiftID && e.LeaveID == nil {
				dutyDates = append(dutyDates, d)
				break
			}
		}
	}
	if len(dutyDates) == 0 {
		return nil, apperr.Rule("请假区间内没有该班次排班，无需审批顶班")
	}
	// 顶班人基础信息与冲突数据一次加载，避免按人循环查库
	backupIDs := make([]uint64, 0, len(in.Backups))
	for _, b := range in.Backups {
		if bu := parseID(b.BackupUserID); bu > 0 {
			backupIDs = append(backupIDs, bu)
		}
	}
	userMap := map[uint64]entity.User{}
	if users, err := s.repo.UsersByIDs(backupIDs); err == nil {
		for _, u := range users {
			userMap[u.ID] = u
		}
	}
	backupDates := make([]string, 0, len(in.Backups))
	approvedLeaves := map[uint64][]entity.LeaveRequest{}
	otherBackups := map[string]bool{}
	if len(backupIDs) > 0 {
		if lvs, err := s.repo.ApprovedLeavesForUsers(backupIDs, l.StartDate, l.EndDate); err == nil {
			for _, lv := range lvs {
				approvedLeaves[lv.UserID] = append(approvedLeaves[lv.UserID], lv)
			}
		}
		for _, b := range in.Backups {
			if b.Date != "" {
				backupDates = append(backupDates, b.Date)
			}
		}
		if rows, err := s.repo.OtherLeaveBackups(backupDates, l.ShiftID, backupIDs, l.ID); err == nil {
			for _, r := range rows {
				otherBackups[r.LeaveDate+"|"+uintToString(r.BackupUserID)] = true
			}
		}
	}
	backupByDate := map[string]uint64{}
	for _, b := range in.Backups {
		if b.Date == "" {
			continue
		}
		bu := parseID(b.BackupUserID)
		if bu == 0 {
			continue
		}
		if bu == l.UserID {
			return nil, apperr.Rulef("%s 不能指定请假人本人顶班", b.Date)
		}
		if u, ok := userMap[bu]; !ok || u.Status != "active" {
			return nil, apperr.BadRequest("顶班人员不存在或已停用")
		}
		// 顶班人当天已有请假
		for _, lv := range approvedLeaves[bu] {
			if lv.StartDate <= b.Date && lv.EndDate >= b.Date {
				return nil, apperr.Rulef("%s 顶班人当天处于请假状态", b.Date)
			}
		}
		// 顶班人当天已有其他顶班
		if otherBackups[b.Date+"|"+uintToString(bu)] {
			return nil, apperr.Rule("该顶班人当天已安排其他顶班")
		}
		for _, e := range projByDay[b.Date] {
			if e.UserID == bu && e.ShiftID == l.ShiftID {
				return nil, apperr.Rulef("%s 顶班人当天该班次已有值班安排", b.Date)
			}
		}
		if !containsStr(dutyDates, b.Date) {
			return nil, apperr.BadRequest("顶班日期必须落在请假排班区间内")
		}
		backupByDate[b.Date] = bu
	}
	result := &ApproveResult{}
	now := time.Now()
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		n, err := s.repo.DecideLeaveTx(tx, id, "pending", "approved", p.UserID, in.Comment, now)
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.Conflict("该请假单已被处理，请刷新后重试")
		}
		for _, d := range dutyDates {
			bu := backupByDate[d]
			if bu == 0 {
				result.VacancyDates++
				continue
			}
			if err := s.repo.InsertLeaveBackupTx(tx, l.ID, d, l.ShiftID, bu); err != nil {
				return err
			}
		}
		return s.auditTx(tx, p, "leave.approve", "leave", uintToString(id), map[string]interface{}{
			"backups": in.Backups, "comment": in.Comment,
		})
	})
	if err != nil {
		return nil, err
	}
	// 同步已物化日期的当班记录与任务
	s.Sched.MaterializeDates(dutyDates)
	s.markStatDirty(l.StartDate, l.EndDate, "leave_approve", "leave", l.ID)
	if s.Tasks != nil {
		moved, err := s.Tasks.ReassignByLeave(l, backupByDate, dutyDates)
		if err != nil {
			return nil, err
		}
		// 任务与当班解耦后不再自动取消，仅统计改派数
		result.MovedTasks, result.CancelledTasks = moved, 0
	}
	// 请假审批通过后，未闭合故障的责任人自动跟随顶班人
	if s.Incidents != nil {
		_, _ = s.Incidents.SyncOwnersByDuty("请假顶班")
	}
	s.recordLeaveHistory(p, l, "审批通过请假")
	return result, nil
}

func containsStr(arr []string, s string) bool {
	for _, v := range arr {
		if v == s {
			return true
		}
	}
	return false
}

func (s *LeaveService) Reject(p principal.Principal, id uint64, comment string) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可审批请假")
	}
	if strings.TrimSpace(comment) == "" {
		return apperr.BadRequest("驳回时必须填写意见")
	}
	n, err := s.repo.DecideLeave(id, "pending", "rejected", p.UserID, comment, time.Now())
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.Conflict("该请假单已被处理，请刷新后重试")
	}
	s.audit(p, "leave.reject", "leave", uintToString(id), map[string]string{"comment": comment})
	if l, err := s.repo.LeaveByID(id); err == nil {
		s.recordLeaveHistory(p, l, "驳回请假")
	}
	return nil
}

// Revoke 销假：回退未完成任务并恢复排班。
func (s *LeaveService) Revoke(p principal.Principal, id uint64) error {
	l, err := s.repo.LeaveByID(id)
	if err != nil {
		return apperr.NotFound("请假单不存在")
	}
	if l.UserID != p.UserID {
		return apperr.Forbidden("只能销本人的请假申请")
	}
	if l.Status != "approved" {
		return apperr.Conflict("仅已批准的请假可销假")
	}
	if l.StartDate < dateutil.Today() {
		return apperr.Rule("请假已开始，无法销假")
	}
	days := dateutil.DaysBetween(l.StartDate, l.EndDate)
	now := time.Now()
	if err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		n, err := s.repo.RevokeLeaveTx(tx, id, now)
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.Conflict("该请假单已被处理，请刷新后重试")
		}
		if err := s.repo.DeleteLeaveBackupsTx(tx, id); err != nil {
			return err
		}
		return s.auditTx(tx, p, "leave.revoke", "leave", uintToString(id), nil)
	}); err != nil {
		return err
	}
	s.Sched.MaterializeDates(days)
	s.markStatDirty(l.StartDate, l.EndDate, "leave_revoke", "leave", l.ID)
	if s.Tasks != nil {
		if err := s.Tasks.RestoreByLeave(l, days); err != nil {
			return err
		}
	}
	// 销假恢复排班后，未闭合故障的责任人自动跟随当班人
	if s.Incidents != nil {
		_, _ = s.Incidents.SyncOwnersByDuty("销假恢复排班")
	}
	s.recordLeaveHistory(p, l, "销假")
	return nil
}

func (s *LeaveService) recordLeaveHistory(p principal.Principal, l entity.LeaveRequest, action string) {
	_ = s.repo.AddHistory(p, "leave", action, l.StartDate, uintToString(l.ID), l.Reason, "")
}

func (s *LeaveService) PendingCount() int64 {
	return query.New(s.repo).PendingLeavesCount()
}
