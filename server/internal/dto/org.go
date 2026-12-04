package dto

// UserRow 是人员管理列表的读模型。
type UserRow struct {
	ID          uint64      `json:"id,string"`
	EmpNo       string      `json:"emp_no"`
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	Phone       string      `json:"phone"`
	Role        string      `json:"role"`
	Status      string      `json:"status"`
	TeamID      uint64      `json:"team_id,string,omitempty"`
	TeamName    string      `json:"team_name,omitempty"`
	Team        string      `json:"team,omitempty"` // team_name 的别名，供前端统一读取
	LastLoginAt interface{} `json:"last_login_at"`
}

// UserInput 是人员新建/修改入参。
type UserInput struct {
	EmpNo    string `json:"emp_no"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	TeamID   string `json:"team_id"`
	Status   string `json:"status"`
	Password string `json:"password"`
}

// ShiftInput 是班次新建/修改入参。
type ShiftInput struct {
	ID        uint64 `json:"id,string"`
	Name      string `json:"name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Color     string `json:"color"`
}

// DictInput 是字典项新建/修改入参。
type DictInput struct {
	ID       uint64 `json:"id,string"`
	DictType string `json:"dict_type"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Remark   string `json:"remark"`
	Extra    string `json:"extra"`
	SortNo   int    `json:"sort_no"`
	Enabled  bool   `json:"enabled"`
}
