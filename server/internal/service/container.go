package service

import (
	"ops-server/internal/pkg/auth"
	"ops-server/internal/repository"
)

// Services 汇总全部业务服务，并完成跨服务依赖注入。
type Services struct {
	Repo         *repository.Repository
	JWT          *auth.Manager
	Auth         *AuthService
	Org          *OrgService
	Projects     *ProjectService
	Templates    *TemplateService
	Tasks        *TaskService
	Sched        *ScheduleService
	Leaves       *LeaveService
	Incidents    *IncidentService
	Improvements *ImprovementService
	Knowledge    *KnowledgeService
	Analytics    *AnalyticsService
	Webhook      *WebhookService
	Handover     *HandoverService
}

func NewServices(repo *repository.Repository, jwt *auth.Manager, webhookSecret string) *Services {
	s := &Services{Repo: repo, JWT: jwt}
	s.Auth = NewAuthService(repo, jwt)
	s.Org = NewOrgService(repo)
	s.Projects = NewProjectService(repo)
	s.Templates = NewTemplateService(repo)

	s.Tasks = NewTaskService(repo)
	s.Sched = NewScheduleService(repo)
	s.Sched.Tasks = s.Tasks
	s.Tasks.Sched = s.Sched
	s.Templates.Tasks = s.Tasks

	s.Leaves = NewLeaveService(repo)
	s.Leaves.Sched = s.Sched
	s.Leaves.Tasks = s.Tasks

	s.Incidents = NewIncidentService(repo)
	s.Incidents.Projects = s.Projects
	s.Sched.Incidents = s.Incidents
	s.Leaves.Incidents = s.Incidents
	s.Improvements = NewImprovementService(repo)
	s.Improvements.Projects = s.Projects
	s.Knowledge = NewKnowledgeService(repo)

	s.Analytics = NewAnalyticsService(repo)
	s.Analytics.Sched = s.Sched
	s.Analytics.Tasks = s.Tasks
	s.Analytics.Incidents = s.Incidents
	s.Analytics.Leaves = s.Leaves
	s.Analytics.Imps = s.Improvements
	s.Analytics.Projects = s.Projects

	s.Webhook = NewWebhookService(repo, webhookSecret)
	s.Webhook.Projects = s.Projects
	s.Webhook.Incidents = s.Incidents
	s.Handover = NewHandoverService(repo)
	return s
}
