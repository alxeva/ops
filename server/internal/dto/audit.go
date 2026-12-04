package dto

import "time"

// AuditRow 是审计日志列表的读模型。
type AuditRow struct {
	ID           uint64    `json:"id,string"`
	TraceID      string    `json:"trace_id"`
	OperatorID   *uint64   `json:"operator_id,string,omitempty"`
	OperatorName string    `json:"operator_name"`
	Action       string    `json:"action"`
	ObjectType   string    `json:"object_type"`
	ObjectID     string    `json:"object_id"`
	Detail       string    `json:"detail"`
	CreatedAt    time.Time `json:"created_at"`
}

// AuditQuery 是审计日志列表的筛选条件。
type AuditQuery struct {
	OperatorName string
	Action       string
	ObjectType   string
	DateFrom     string
	DateTo       string
	Keyword      string
	Page         int
	Size         int
}
