package dto

// LoginResult 登录响应。
type LoginResult struct {
	Token     string      `json:"token"`
	ExpiresIn int         `json:"expires_in"`
	User      interface{} `json:"user"`
}

// MeUser 当前登录用户资料。
type MeUser struct {
	ID     uint64 `json:"id,string"`
	EmpNo  string `json:"emp_no"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Role   string `json:"role"`
	Status string `json:"status"`
	TeamID string `json:"team_id,omitempty"`
	Team   string `json:"team"`
}

// MeResult 当前登录用户及其权限。
type MeResult struct {
	User        MeUser   `json:"user"`
	Permissions []string `json:"permissions"`
}

// ProfileInput 个人资料更新入参。
type ProfileInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}
