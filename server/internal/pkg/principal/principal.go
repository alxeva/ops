package principal

type Principal struct {
	UserID   uint64
	EmpNo    string
	Name     string
	Email    string
	Phone    string
	Role     string
	TeamID   uint64
	TeamName string
	JTI      string
}

func (p Principal) IsManager() bool { return p.Role == "admin" || p.Role == "supervisor" }
func (p Principal) IsAdmin() bool   { return p.Role == "admin" }

func (p Principal) CanManage() bool { return p.IsManager() }
