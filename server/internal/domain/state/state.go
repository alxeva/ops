package state

import "fmt"

// Machine 定义一类业务对象的状态流转。
type Machine struct {
	Name        string
	Transitions map[string][]string
	Initial     string
	Terminals   []string
}

func (m Machine) Can(from, to string) bool {
	for _, t := range m.Transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func (m Machine) Must(from, to string) error {
	if from == to {
		return nil
	}
	if !m.Can(from, to) {
		return fmt.Errorf("%s 状态不允许从 %s 流转到 %s", m.Name, from, to)
	}
	return nil
}

var Leave = Machine{
	Name: "请假单",
	Transitions: map[string][]string{
		"pending":  {"approved", "rejected", "revoked"},
		"approved": {"revoked"},
		"rejected": {},
		"revoked":  {},
	},
	Initial:   "pending",
	Terminals: []string{"rejected", "revoked"},
}

var Task = Machine{
	Name: "任务",
	Transitions: map[string][]string{
		"todo":      {"doing", "done", "cancelled"},
		"doing":     {"done", "cancelled"},
		"done":      {},
		"cancelled": {},
	},
	Initial:   "todo",
	Terminals: []string{"done", "cancelled"},
}

var Incident = Machine{
	Name: "故障单",
	Transitions: map[string][]string{
		"open":       {"processing", "resolved", "closed"},
		"processing": {"resolved", "closed"},
		"resolved":   {"processing", "closed"},
		// closed 为终态：重开走专用 Reopen 接口（含权限控制），不允许经跟进改状态
	},
	Initial:   "open",
	Terminals: []string{"closed"},
}

var Improvement = Machine{
	Name: "改进项",
	Transitions: map[string][]string{
		"pending":    {"ongoing", "rejected"},
		"rejected":   {"pending"},
		"ongoing":    {"evaluating", "verified"},
		"evaluating": {"ongoing", "verified"},
		"verified":   {"closed", "ongoing"},
		"closed":     {},
	},
	Initial:   "pending",
	Terminals: []string{"closed"},
}

var Knowledge = Machine{
	Name: "知识",
	Transitions: map[string][]string{
		"draft":     {"published"},
		"published": {"draft"},
	},
	Initial:   "draft",
	Terminals: []string{},
}

var SchedulePlan = Machine{
	Name: "排班计划",
	Transitions: map[string][]string{
		"disabled": {"active", "pending"},
		"pending":  {"active", "disabled", "expired"},
		"active":   {"disabled", "expired"},
		"expired":  {"disabled"},
	},
	Initial: "pending",
}

var DutyEntry = Machine{
	Name: "当班记录",
	Transitions: map[string][]string{
		"normal":   {"unfilled"},
		"unfilled": {"normal"},
	},
	Initial: "normal",
}
