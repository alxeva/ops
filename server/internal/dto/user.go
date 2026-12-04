package dto

// UserBrief 是各页面共用的用户简要信息（负责人、处理人、审批人等）。
type UserBrief struct {
	ID     uint64 `json:"id,string"`
	EmpNo  string `json:"emp_no"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	TeamID uint64 `json:"team_id,string,omitempty"`
	Team   string `json:"team,omitempty"`
}
