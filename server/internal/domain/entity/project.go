package entity

import "time"

type Project struct {
	ID          uint64   `json:"id,string"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	OwnerID     uint64   `json:"owner_id,string"`
	EnvCodes    CodeList `db:"env_codes" json:"env_codes"`
	MemberIDs   IDList   `db:"member_ids" json:"member_ids"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	Description string   `json:"description"`
	Timestamps
	CreatedBy uint64     `json:"created_by,string"`
	UpdatedBy uint64     `json:"updated_by,string"`
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}
