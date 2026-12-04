import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true, title: '登录' } },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: '值班台' } },
      { path: 'schedule', name: 'schedule', component: () => import('@/views/ScheduleView.vue'), meta: { title: '排班管理' } },
      { path: 'tasks', name: 'tasks', component: () => import('@/views/TasksView.vue'), meta: { title: '任务中心' } },
      { path: 'tasks/:id', name: 'task-detail', component: () => import('@/views/TaskDetailView.vue'), meta: { title: '任务详情', activeMenu: '/tasks' } },
      { path: 'incidents', name: 'incidents', component: () => import('@/views/IncidentsView.vue'), meta: { title: '故障管理' } },
      { path: 'incidents/:id', name: 'incident-detail', component: () => import('@/views/IncidentDetailView.vue'), meta: { title: '故障详情', activeMenu: '/incidents' } },
      { path: 'attribution', name: 'attribution', component: () => import('@/views/AttributionView.vue'), meta: { title: '归因分析' } },
      { path: 'approvals', name: 'approvals', component: () => import('@/views/ApprovalsView.vue'), meta: { title: '审批中心', roles: ['admin', 'supervisor'] } },
      { path: 'projects', name: 'projects', component: () => import('@/views/ProjectsView.vue'), meta: { title: '项目管理' } },
      { path: 'projects/:id', name: 'project-detail', component: () => import('@/views/ProjectDetailView.vue'), meta: { title: '项目详情', activeMenu: '/projects' } },
      { path: 'improvements', name: 'improvements', component: () => import('@/views/ImprovementsView.vue'), meta: { title: '改进计划' } },
      { path: 'improvements/:id', name: 'improvement-detail', component: () => import('@/views/ImprovementDetailView.vue'), meta: { title: '改进详情', activeMenu: '/improvements' } },
      { path: 'templates', name: 'templates', component: () => import('@/views/TemplatesView.vue'), meta: { title: '巡检模板', roles: ['admin', 'supervisor'] } },
      { path: 'knowledge', name: 'knowledge', component: () => import('@/views/KnowledgeView.vue'), meta: { title: '知识库' } },
      { path: 'knowledge/new', name: 'knowledge-new', component: () => import('@/views/KnowledgeEditView.vue'), meta: { title: '新建知识', activeMenu: '/knowledge' } },
      { path: 'knowledge/workbench', name: 'knowledge-workbench', component: () => import('@/views/KnowledgeWorkbenchView.vue'), meta: { title: '巡检知识', activeMenu: '/templates', roles: ['admin', 'supervisor'] } },
      { path: 'knowledge/:id', name: 'knowledge-detail', component: () => import('@/views/KnowledgeDetailView.vue'), meta: { title: '知识详情', activeMenu: '/knowledge' } },
      { path: 'knowledge/:id/edit', name: 'knowledge-edit', component: () => import('@/views/KnowledgeEditView.vue'), meta: { title: '编辑知识', activeMenu: '/knowledge' } },
      { path: 'reports', name: 'reports', component: () => import('@/views/ReportsView.vue'), meta: { title: '统计报表', roles: ['admin', 'supervisor'] } },
      { path: 'jobs', name: 'jobs', component: () => import('@/views/JobsView.vue'), meta: { title: '后台任务', roles: ['admin', 'supervisor'] } },
      { path: 'kpi', name: 'kpi', component: () => import('@/views/KpiView.vue'), meta: { title: 'KPI 考核', roles: ['admin', 'supervisor'] } },
      { path: 'webhook', name: 'webhook', component: () => import('@/views/WebhookView.vue'), meta: { title: '告警接入', roles: ['admin'] } },
      { path: 'admin', name: 'admin', component: () => import('@/views/AdminView.vue'), meta: { title: '基础配置', roles: ['admin'] } },
      { path: 'audit', name: 'audit', component: () => import('@/views/AuditView.vue'), meta: { title: '审计日志', roles: ['admin', 'supervisor'] } }
    ]
  },
  { path: '/403', name: 'forbidden', component: () => import('@/views/ForbiddenView.vue'), meta: { public: true, title: '无访问权限' } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { public: true, title: '页面不存在' } }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (to.meta.public) return true
  if (!auth.token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (!auth.loaded) {
    try {
      await auth.fetchMe()
    } catch {
      await auth.logout()
      return { path: '/login', query: { redirect: to.fullPath } }
    }
  }
  const roles = to.meta.roles as string[] | undefined
  if (roles && auth.user && !roles.includes(auth.user.role)) {
    return { path: '/403' }
  }
  document.title = `${to.meta.title || 'OPS'} · OPS`
  return true
})

export default router
