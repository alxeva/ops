package repository

import (
	"time"

	"ops-server/internal/domain/entity"
)

// ProfileRecord 是登录用户资料读取行。
type ProfileRecord struct {
	ID       uint64  `db:"id"`
	EmpNo    string  `db:"emp_no"`
	Name     string  `db:"name"`
	Email    *string `db:"email"`
	Phone    string  `db:"phone"`
	Role     string  `db:"role"`
	TeamID   *uint64 `db:"team_id"`
	TeamName string  `db:"team_name"`
	Status   string  `db:"status"`
}

// FindUserByAccount 按工号或邮箱读取登录用户（含班组名称）。
func (r *Repository) FindUserByAccount(account string) (entity.User, string, error) {
	var row struct {
		entity.User
		TeamName string `db:"team_name"`
	}
	err := r.Get(&row, `SELECT u.*, COALESCE(t.name, '') AS team_name FROM sys_user u
		LEFT JOIN teams t ON t.id = u.team_id AND t.deleted_at IS NULL
		WHERE (u.emp_no = ? OR u.email = ?) AND u.deleted_at IS NULL`, account, account)
	return row.User, row.TeamName, err
}

func (r *Repository) FindUserByID(id uint64) (entity.User, error) {
	var user entity.User
	err := r.Get(&user, "SELECT * FROM sys_user WHERE id = ? AND deleted_at IS NULL", id)
	return user, err
}

// ProfileByID 读取当前用户完整资料（含账号状态与班组）。
func (r *Repository) ProfileByID(id uint64) (*ProfileRecord, error) {
	var row ProfileRecord
	err := r.Get(&row, `SELECT u.id, u.emp_no, u.name, u.email, u.phone, u.role,
			u.team_id, u.status, COALESCE(t.name, '') AS team_name
		FROM sys_user u LEFT JOIN teams t ON t.id = u.team_id AND t.deleted_at IS NULL
		WHERE u.id = ? AND u.deleted_at IS NULL`, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// RecordLoginFailure 记录一次登录失败，达到阈值时设置锁定。
func (r *Repository) RecordLoginFailure(id uint64, failCnt int, lockUntil *time.Time) error {
	if lockUntil != nil {
		_, err := r.Exec("UPDATE sys_user SET login_fail_cnt = ?, locked_until = ? WHERE id = ?", failCnt, lockUntil, id)
		return err
	}
	_, err := r.Exec("UPDATE sys_user SET login_fail_cnt = ? WHERE id = ?", failCnt, id)
	return err
}

// RecordLoginSuccess 清理失败计数并记录最近登录时间。
func (r *Repository) RecordLoginSuccess(id uint64, at time.Time) error {
	_, err := r.Exec("UPDATE sys_user SET login_fail_cnt = 0, locked_until = NULL, last_login_at = ? WHERE id = ?", at, id)
	return err
}

// EmailInUse 判断邮箱是否已被其它用户占用。
func (r *Repository) EmailInUse(email string, excludeID uint64) (bool, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM sys_user WHERE email = ? AND id <> ? AND deleted_at IS NULL", email, excludeID)
	return n > 0, err
}

func (r *Repository) UpdateProfile(id uint64, name string, email *string, phone string) error {
	_, err := r.Exec("UPDATE sys_user SET name = ?, email = ?, phone = ? WHERE id = ?", name, email, phone, id)
	return err
}

func (r *Repository) UpdatePassword(id uint64, hash string) error {
	_, err := r.Exec("UPDATE sys_user SET password_hash = ? WHERE id = ?", hash, id)
	return err
}
