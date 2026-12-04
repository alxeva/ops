package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
)

const leaveDecisionTimestamp = "2006-01-02 15:04:05"

// LeaveRecord 是请假单写入所需字段。
type LeaveRecord struct {
	UserID    uint64
	StartDate string
	EndDate   string
	ShiftID   uint64
	Mode      string
	StartTime string
	EndTime   string
	Reason    string
}

func (r *Repository) LeaveByID(id uint64) (entity.LeaveRequest, error) {
	var l entity.LeaveRequest
	err := r.Get(&l, "SELECT * FROM leave_requests WHERE id = ?", id)
	return l, err
}

func (r *Repository) InsertLeave(rec LeaveRecord) (uint64, error) {
	now := time.Now()
	return r.InsertID(`INSERT INTO leave_requests
		(user_id, start_date, end_date, shift_id, mode, start_time, end_time, reason, status,
		 approver_id, decided_at, comment, revoked_at, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.UserID, rec.StartDate, rec.EndDate, rec.ShiftID, rec.Mode, rec.StartTime, rec.EndTime, rec.Reason, "pending",
		nil, "", "", "", 0, now, now)
}

// LeaveOverlapCount 统计同一人员时间区间内未结束的请假数量。
func (r *Repository) LeaveOverlapCount(userID uint64, start, end string) (int64, error) {
	var n int64
	err := r.Get(&n, `SELECT COUNT(*) FROM leave_requests
		WHERE user_id = ? AND status IN ('pending', 'approved') AND start_date <= ? AND end_date >= ?`,
		userID, end, start)
	return n, err
}

// WithdrawLeave 撤回待审批请假。
func (r *Repository) WithdrawLeave(id uint64, now time.Time) (int64, error) {
	res, err := r.Exec(`UPDATE leave_requests SET status = ?, revoked_at = ?, updated_at = ?
		WHERE id = ? AND status = ?`, "revoked", now.Format(leaveDecisionTimestamp), now, id, "pending")
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DecideLeave 更新请假审批状态（连接版）。
func (r *Repository) DecideLeave(id uint64, fromStatus, toStatus string, approverID uint64, comment string, now time.Time) (int64, error) {
	res, err := r.Exec(`UPDATE leave_requests
		SET status = ?, approver_id = ?, decided_at = ?, comment = ?, updated_at = ?
		WHERE id = ? AND status = ?`,
		toStatus, approverID, now.Format(leaveDecisionTimestamp), comment, now, id, fromStatus)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DecideLeaveTx 更新请假审批状态（事务版）。
func (r *Repository) DecideLeaveTx(tx *sqlx.Tx, id uint64, fromStatus, toStatus string, approverID uint64, comment string, now time.Time) (int64, error) {
	res, err := tx.Exec(tx.Rebind(`UPDATE leave_requests
		SET status = ?, approver_id = ?, decided_at = ?, comment = ?, updated_at = ?
		WHERE id = ? AND status = ?`),
		toStatus, approverID, now.Format(leaveDecisionTimestamp), comment, now, id, fromStatus)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RevokeLeaveTx 销假：仅允许从 approved 流转。
func (r *Repository) RevokeLeaveTx(tx *sqlx.Tx, id uint64, now time.Time) (int64, error) {
	res, err := tx.Exec(tx.Rebind(`UPDATE leave_requests SET status = ?, revoked_at = ?, updated_at = ?
		WHERE id = ? AND status = ?`), "revoked", now.Format(leaveDecisionTimestamp), now, id, "approved")
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *Repository) DeleteLeaveBackupsTx(tx *sqlx.Tx, leaveID uint64) error {
	_, err := tx.Exec(tx.Rebind("DELETE FROM leave_backups WHERE leave_id = ?"), leaveID)
	return err
}

func (r *Repository) InsertLeaveBackupTx(tx *sqlx.Tx, leaveID uint64, date string, shiftID, backupUserID uint64) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO leave_backups
		(leave_id, leave_date, shift_id, backup_user_id, created_at)
		VALUES (?, ?, ?, ?, ?)`), leaveID, date, shiftID, backupUserID, time.Now())
	return err
}

// UsersByIDs 批量读取用户实体（审批时校验顶班人状态）。
func (r *Repository) UsersByIDs(ids []uint64) ([]entity.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In("SELECT * FROM sys_user WHERE id IN (?)", ids)
	if err != nil {
		return nil, err
	}
	var users []entity.User
	err = r.Select(&users, query, args...)
	return users, err
}

// ApprovedLeavesForUsers 批量读取指定人员在区间内的已批准请假。
func (r *Repository) ApprovedLeavesForUsers(userIDs []uint64, start, end string) ([]entity.LeaveRequest, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT * FROM leave_requests
		WHERE user_id IN (?) AND status = ? AND start_date <= ? AND end_date >= ?`,
		userIDs, "approved", end, start)
	if err != nil {
		return nil, err
	}
	var lvs []entity.LeaveRequest
	err = r.Select(&lvs, query, args...)
	return lvs, err
}

// LeaveBackupRow 是顶班冲突校验读取行。
type LeaveBackupRow struct {
	LeaveDate    string `db:"leave_date"`
	BackupUserID uint64 `db:"backup_user_id"`
}

// OtherLeaveBackups 读取顶班人当天已有的其他顶班安排。
func (r *Repository) OtherLeaveBackups(dates []string, shiftID uint64, backupIDs []uint64, excludeLeaveID uint64) ([]LeaveBackupRow, error) {
	if len(dates) == 0 || len(backupIDs) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT leave_date, backup_user_id FROM leave_backups
		WHERE leave_date IN (?) AND shift_id = ? AND backup_user_id IN (?) AND leave_id <> ?`,
		dates, shiftID, backupIDs, excludeLeaveID)
	if err != nil {
		return nil, err
	}
	var rows []LeaveBackupRow
	err = r.Select(&rows, query, args...)
	return rows, err
}
