package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// ProjectStatus 读取未删除项目的状态。
func (r *Repository) ProjectStatus(id uint64) (string, error) {
	var status string
	err := r.Get(&status, "SELECT status FROM projects WHERE id = ? AND deleted_at IS NULL", id)
	return status, err
}

// InsertProjectTx 事务内新建项目。
func (r *Repository) InsertProjectTx(tx *sqlx.Tx, code, name, status string, ownerID uint64,
	startDate, endDate, description string, envCodes []string, memberIDs []uint64, userID uint64, now time.Time) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO projects
		(code, name, status, owner_id, start_date, end_date, description, env_codes, member_ids,
		 created_at, updated_at, created_by, updated_by, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, name, status, ownerID, startDate, endDate, description,
		entity.CodeList(envCodes), entity.IDList(memberIDs), now, now, userID, userID, 0)
}

// UpdateProjectTx 事务内更新项目基础信息、环境与成员。
func (r *Repository) UpdateProjectTx(tx *sqlx.Tx, id uint64, name, status string, ownerID uint64,
	startDate, endDate, description string, envCodes []string, memberIDs []uint64, userID uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE projects SET name = ?, status = ?, owner_id = ?, start_date = ?,
		end_date = ?, description = ?, env_codes = ?, member_ids = ?, updated_by = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`),
		name, status, ownerID, startDate, endDate, description,
		entity.CodeList(envCodes), entity.IDList(memberIDs), userID, now, id)
	return err
}

// FindProjectTx 事务内读取项目实体。
func (r *Repository) FindProjectTx(tx *sqlx.Tx, id uint64) (entity.Project, error) {
	var proj entity.Project
	err := tx.Get(&proj, tx.Rebind("SELECT * FROM projects WHERE id = ? AND deleted_at IS NULL"), id)
	return proj, err
}
