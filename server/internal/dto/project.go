package dto

import "ops-server/internal/domain/entity"

// ProjectRow 是项目列表/概览的读模型。
type ProjectRow struct {
	ID            uint64    `json:"id,string"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Status        string    `json:"status"`
	Owner         UserBrief `json:"owner"`
	EnvCodes      []string  `json:"env_codes"`
	MemberCount   int64     `json:"member_count"`
	OpenIncidents int64     `json:"open_incidents"`
	Improvements  int64     `json:"ongoing_improvements"`
	Knowledge     int64     `json:"knowledge_count"`
	TodayTasks    int       `json:"today_tasks"`
	TodayDone     int       `json:"today_done"`
	Description   string    `json:"description"`
	StartDate     string    `json:"start_date"`
	EndDate       string    `json:"end_date"`
}

// ProjectBrief 是项目下拉选项模型。
type ProjectBrief struct {
	ID       uint64          `json:"id,string"`
	Code     string          `json:"code"`
	Name     string          `json:"name"`
	Status   string          `json:"status"`
	EnvCodes entity.CodeList `json:"env_codes"`
}

// ProjectDetail 组合项目概览与关联清单；嵌套清单由服务层用各模块读模型填充。
type ProjectDetail struct {
	Project      ProjectRow       `json:"project"`
	Members      []UserBrief      `json:"members"`
	Tasks        []TaskRow        `json:"tasks"`
	Incidents    []IncidentRow    `json:"incidents"`
	Improvements []ImprovementRow `json:"improvements"`
	Knowledge    []KnowledgeRow   `json:"knowledge"`
}

// ProjectInput 是项目新建/修改入参。
type ProjectInput struct {
	ID          uint64   `json:"id,string"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	OwnerID     string   `json:"owner_id"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	Description string   `json:"description"`
	EnvCodes    []string `json:"env_codes"`
	MemberIDs   []string `json:"member_ids"`
}
