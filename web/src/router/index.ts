import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { t } from '@/i18n'

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true, title: 'nav.login' } },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: 'nav.dashboard' } },
      { path: 'schedule', name: 'schedule', component: () => import('@/views/ScheduleView.vue'), meta: { title: 'nav.schedule' } },
      { path: 'tasks', name: 'tasks', component: () => import('@/views/TasksView.vue'), meta: { title: 'nav.tasks' } },
      { path: 'tasks/:id', name: 'task-detail', component: () => import('@/views/TaskDetailView.vue'), meta: { title: 'nav.taskDetail', activeMenu: '/tasks' } },
      { path: 'incidents', name: 'incidents', component: () => import('@/views/IncidentsView.vue'), meta: { title: 'nav.incidents' } },
      { path: 'incidents/:id', name: 'incident-detail', component: () => import('@/views/IncidentDetailView.vue'), meta: { title: 'nav.incidentDetail', activeMenu: '/incidents' } },
      { path: 'attribution', name: 'attribution', component: () => import('@/views/AttributionView.vue'), meta: { title: 'nav.attribution' } },
      { path: 'approvals', name: 'approvals', component: () => import('@/views/ApprovalsView.vue'), meta: { title: 'nav.approvals', roles: ['admin', 'supervisor'] } },
      { path: 'projects', name: 'projects', component: () => import('@/views/ProjectsView.vue'), meta: { title: 'nav.projects' } },
      { path: 'projects/:id', name: 'project-detail', component: () => import('@/views/ProjectDetailView.vue'), meta: { title: 'nav.projectDetail', activeMenu: '/projects' } },
      { path: 'improvements', name: 'improvements', component: () => import('@/views/ImprovementsView.vue'), meta: { title: 'nav.improvements' } },
      { path: 'improvements/:id', name: 'improvement-detail', component: () => import('@/views/ImprovementDetailView.vue'), meta: { title: 'nav.improvementDetail', activeMenu: '/improvements' } },
      { path: 'templates', name: 'templates', component: () => import('@/views/TemplatesView.vue'), meta: { title: 'nav.templates', roles: ['admin', 'supervisor'] } },
      { path: 'knowledge', name: 'knowledge', component: () => import('@/views/KnowledgeView.vue'), meta: { title: 'nav.knowledge' } },
      { path: 'knowledge/new', name: 'knowledge-new', component: () => import('@/views/KnowledgeEditView.vue'), meta: { title: 'nav.knowledgeNew', activeMenu: '/knowledge' } },
      { path: 'knowledge/workbench', name: 'knowledge-workbench', component: () => import('@/views/KnowledgeWorkbenchView.vue'), meta: { title: 'nav.knowledgeWorkbench', activeMenu: '/templates', roles: ['admin', 'supervisor'] } },
      { path: 'knowledge/:id', name: 'knowledge-detail', component: () => import('@/views/KnowledgeDetailView.vue'), meta: { title: 'nav.knowledgeDetail', activeMenu: '/knowledge' } },
      { path: 'knowledge/:id/edit', name: 'knowledge-edit', component: () => import('@/views/KnowledgeEditView.vue'), meta: { title: 'nav.knowledgeEdit', activeMenu: '/knowledge' } },
      { path: 'reports', name: 'reports', component: () => import('@/views/ReportsView.vue'), meta: { title: 'nav.reports', roles: ['admin', 'supervisor'] } },
      { path: 'jobs', name: 'jobs', component: () => import('@/views/JobsView.vue'), meta: { title: 'nav.jobs', roles: ['admin', 'supervisor'] } },
      { path: 'kpi', name: 'kpi', component: () => import('@/views/KpiView.vue'), meta: { title: 'nav.kpi', roles: ['admin', 'supervisor'] } },
      { path: 'webhook', name: 'webhook', component: () => import('@/views/WebhookView.vue'), meta: { title: 'nav.webhook', roles: ['admin'] } },
      { path: 'admin', name: 'admin', component: () => import('@/views/AdminView.vue'), meta: { title: 'nav.admin', roles: ['admin'] } },
      { path: 'audit', name: 'audit', component: () => import('@/views/AuditView.vue'), meta: { title: 'nav.audit', roles: ['admin', 'supervisor'] } }
    ]
  },
  { path: '/403', name: 'forbidden', component: () => import('@/views/ForbiddenView.vue'), meta: { public: true, title: 'nav.forbidden' } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { public: true, title: 'nav.notFound' } }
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
  const titleKey = to.meta.title as string | undefined
  const title = titleKey ? t(titleKey) : 'OPS'
  document.title = title === titleKey ? 'OPS' : `${title} · OPS`
  return true
})

export default router
