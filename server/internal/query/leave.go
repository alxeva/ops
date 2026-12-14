package query

import (
	"strings"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/principal"
)

// LeaveJoinSelect / LeaveJoinTables 是请假单读取关联人员、班组、审批人与班次的公共片段。
const LeaveJoinSelect = `leave_requests.*,
	COALESCE(u.name, '') AS user_name, COALESCE(u.emp_no, '') AS user_emp_no, COALESCE(u.role, '') AS user_role,
	u.team_id AS user_team_id, COALESCE(ut.name, '') AS user_team,
	COALESCE(ap.name, '') AS approver_name, COALESCE(ap.emp_no, '') AS approver_emp_no, COALESCE(ap.role, '') AS approver_role,
	COALESCE(apt.name, '') AS approver_team,
	COALESCE(sh.name, '') AS shift_name, COALESCE(sh.start_time, '') AS shift_start,
	COALESCE(sh.end_time, '') AS shift_end, COALESCE(sh.color, '') AS shift_color`

// LeaveJoinTables 是 LeaveJoinSelect 依赖的关联表。
var LeaveJoinTables = []string{
	"LEFT JOIN sys_user u ON u.id = leave_requests.user_id AND u.deleted_at IS NULL",
	"LEFT JOIN teams ut ON ut.id = u.team_id AND ut.deleted_at IS NULL",
	"LEFT JOIN sys_user ap ON ap.id = leave_requests.approver_id AND ap.deleted_at IS NULL",
	"LEFT JOIN teams apt ON apt.id = ap.team_id AND apt.deleted_at IS NULL",
	"LEFT JOIN shifts sh ON sh.id = leave_requests.shift_id AND sh.deleted_at IS NULL",
}

// LeaveJoined 是请假单与人员/班组/审批人/班次关联后的原始读取行。
type LeaveJoined struct {
	entity.LeaveRequest
	UserName      string
	UserEmpNo     string
	UserRole      string
	UserTeamID    *uint64
	UserTeam      string
	ApproverName  string
	ApproverEmpNo string
	ApproverRole  string
	ApproverTeam  string
	ShiftName     string
	ShiftStart    string
	ShiftEnd      string
	ShiftColor    string
}

type leaveBackupJoined struct {
	entity.LeaveBackup
	BackupName   string
	BackupEmpNo  string
	BackupRole   string
	BackupTeamID *uint64
	BackupTeam   string
}

func leaveDerefID(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

// MapLeaveJoined 将关联行补齐为页面读模型；备班人员按请假单批量取回。
func (q *Queries) MapLeaveJoined(leaves []LeaveJoined) []dto.LeaveRow {
	var backups []leaveBackupJoined
	if len(leaves) > 0 {
		lids := make([]uint64, 0, len(leaves))
		for _, l := range leaves {
			lids = append(lids, l.ID)
		}
		// 备班人员与请假单一次 JOIN 取回，避免逐条查询人员。
		stmt, args, err := sqlx.In(`SELECT lb.*, COALESCE(bu.name, '') AS backup_name, COALESCE(bu.emp_no, '') AS backup_emp_no,
				COALESCE(bu.role, '') AS backup_role, bu.team_id AS backup_team_id, COALESCE(bt.name, '') AS backup_team
			FROM leave_backups lb
			LEFT JOIN sys_user bu ON bu.id = lb.backup_user_id AND bu.deleted_at IS NULL
			LEFT JOIN teams bt ON bt.id = bu.team_id AND bt.deleted_at IS NULL
			WHERE lb.leave_id IN (?) ORDER BY lb.leave_date`, lids)
		if err == nil {
			_ = q.selectx(&backups, stmt, args...)
		}
	}
	bmap := map[uint64][]dto.LeaveBackupView{}
	for _, b := range backups {
		bmap[b.LeaveID] = append(bmap[b.LeaveID], dto.LeaveBackupView{Date: b.LeaveDate,
			BackupUser: dto.UserBrief{ID: b.BackupUserID, EmpNo: b.BackupEmpNo, Name: b.BackupName,
				Role: b.BackupRole, TeamID: leaveDerefID(b.BackupTeamID), Team: b.BackupTeam}})
	}
	out := make([]dto.LeaveRow, 0, len(leaves))
	for _, l := range leaves {
		row := dto.LeaveRow{LeaveRequest: l.LeaveRequest,
			User: dto.UserBrief{ID: l.UserID, EmpNo: l.UserEmpNo, Name: l.UserName, Role: l.UserRole,
				TeamID: leaveDerefID(l.UserTeamID), Team: l.UserTeam},
			Shift: entity.Shift{ID: l.ShiftID, Name: l.ShiftName, StartTime: l.ShiftStart,
				EndTime: l.ShiftEnd, Color: l.ShiftColor},
			Backups: bmap[l.ID]}
		if row.Backups == nil {
			row.Backups = []dto.LeaveBackupView{}
		}
		if l.ApproverID != nil {
			row.Approver = &dto.UserBrief{ID: *l.ApproverID, EmpNo: l.ApproverEmpNo, Name: l.ApproverName,
				Role: l.ApproverRole, Team: l.ApproverTeam}
		}
		out = append(out, row)
	}
	return out
}

// ListLeaves 读取请假列表；All 时不分页，否则用窗口函数一次带回总数。
func (q *Queries) ListLeaves(p principal.Principal, in dto.LeaveQuery) ([]dto.LeaveRow, int64) {
	var c conds
	if len(in.Statuses) > 0 {
		if stmt, args, err := sqlx.In("leave_requests.status IN (?)", in.Statuses); err == nil {
			c.add(stmt, args...)
		}
	} else if in.Status != "" {
		c.add("leave_requests.status = ?", in.Status)
	}
	if in.UserID > 0 {
		c.add("leave_requests.user_id = ?", in.UserID)
	}
	if in.DateFrom != "" {
		c.add("leave_requests.end_date >= ?", in.DateFrom)
	}
	if in.DateTo != "" {
		c.add("leave_requests.start_date <= ?", in.DateTo)
	}
	if in.Mine {
		c.add("leave_requests.user_id = ?", p.UserID)
	} else if !p.IsManager() && !in.ScopeAll {
		var backupLeaves []uint64
		_ = q.selectx(&backupLeaves, "SELECT leave_id FROM leave_backups WHERE backup_user_id = ?", p.UserID)
		if len(backupLeaves) > 0 {
			if stmt, args, err := sqlx.In("(leave_requests.user_id = ? OR leave_requests.id IN (?))",
				p.UserID, backupLeaves); err == nil {
				c.add(stmt, args...)
			}
		} else {
			c.add("leave_requests.user_id = ?", p.UserID)
		}
	}
	where := c.where()
	if in.All {
		var all []LeaveJoined
		_ = q.selectx(&all, "SELECT "+LeaveJoinSelect+" FROM leave_requests "+
			strings.Join(LeaveJoinTables, " ")+where+" ORDER BY leave_requests.id DESC", c.values()...)
		return q.MapLeaveJoined(all), int64(len(all))
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 20
	}
	stmt := "SELECT " + LeaveJoinSelect
	if !in.SkipCount {
		stmt += ", COUNT(*) OVER() AS total_count"
	}
	stmt += " FROM leave_requests " + strings.Join(LeaveJoinTables, " ") +
		where + " ORDER BY leave_requests.id DESC LIMIT ? OFFSET ?"
	args := append(append([]interface{}{}, c.values()...), in.Size, (in.Page-1)*in.Size)
	var leaves []LeaveJoined
	var total int64
	if in.SkipCount {
		_ = q.selectx(&leaves, stmt, args...)
	} else {
		// 总数由窗口函数随列表一起返回，省掉单独的 COUNT 查询。
		var rows []struct {
			LeaveJoined
			TotalCount int64 `db:"total_count"`
		}
		_ = q.selectx(&rows, stmt, args...)
		if len(rows) > 0 {
			total = rows[0].TotalCount
			leaves = make([]LeaveJoined, 0, len(rows))
			for _, r := range rows {
				leaves = append(leaves, r.LeaveJoined)
			}
		} else if in.Page > 1 {
			// 仅越界页需要回查总数；第 1 页为空说明结果就是 0 条。
			_ = q.getx(&total, "SELECT COUNT(*) FROM leave_requests"+where, c.values()...)
		}
	}
	return q.MapLeaveJoined(leaves), total
}

// GetLeave 读取请假单详情：一条 JOIN 直接取回关联名称。
func (q *Queries) GetLeave(id uint64) (*dto.LeaveRow, error) {
	var joined []LeaveJoined
	if err := q.selectx(&joined, "SELECT "+LeaveJoinSelect+" FROM leave_requests "+
		strings.Join(LeaveJoinTables, " ")+" WHERE leave_requests.id = ?", id); err != nil || len(joined) == 0 {
		return nil, apperr.NotFound("请假单不存在")
	}
	rows := q.MapLeaveJoined(joined)
	return &rows[0], nil
}

// PendingLeavesCount 返回待审批请假数量。
func (q *Queries) PendingLeavesCount() int64 {
	var n int64
	_ = q.getx(&n, "SELECT COUNT(*) FROM leave_requests WHERE status = ?", "pending")
	return n
}
