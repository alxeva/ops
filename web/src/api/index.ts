import http from './http'

const clean = (params?: Record<string, any>) => {
  const out: Record<string, any> = {}
  if (!params) return out
  Object.entries(params).forEach(([k, v]) => {
    if (v !== '' && v !== null && v !== undefined) out[k] = v
  })
  return out
}

export const authApi = {
  login: (account: string, password: string) => http.post('/auth/login', { account, password }) as any,
  logout: () => http.post('/auth/logout') as any,
  me: () => http.get('/auth/me') as any,
  updateProfile: (data: any) => http.put('/auth/me/profile', data) as any,
  changePassword: (data: any) => http.put('/auth/me/password', data) as any
}

export const dashboardApi = {
  get: () => http.get('/dashboard') as any,
  overview: () => http.get('/overview') as any
}

export const metaApi = {
  options: () => http.get('/meta/options') as any
}

// 系统信息：健康检查为公开接口，返回 status / version / db_pool
export const systemApi = {
  health: () => http.get('/health') as any
}

export const scheduleApi = {
  calendar: (weekStart: string) => http.get('/schedule/calendar', { params: { week_start: weekStart } }) as any,
  cell: (date: string, userId: number | string) => http.get('/schedule/cell', { params: { date, user_id: userId } }) as any,
  plans: () => http.get('/schedule/plans') as any,
  savePlan: (data: any) => (data.id ? http.put(`/schedule/plans/${data.id}`, data) : http.post('/schedule/plans', data)) as any,
  planStatus: (id: number | string, enabled: boolean) => http.patch(`/schedule/plans/${id}/status`, { enabled }) as any,
  deletePlan: (id: number | string) => http.delete(`/schedule/plans/${id}`) as any,
  rebuild: (date?: string) => http.post('/schedule/rebuild', null, { params: clean({ date }) }) as any,
  checkin: () => http.post('/schedule/checkin') as any,
  adjust: (data: any) => http.post('/schedule/adjustments', data) as any,
  adjustments: (date: string) => http.get('/schedule/adjustments', { params: { date } }) as any,
  history: (params?: any) => http.get('/schedule/history', { params: clean(params) }) as any,
  holidays: (year?: string) => http.get('/schedule/holidays', { params: clean({ year }) }) as any,
  saveHoliday: (data: any) => (data.id ? http.put(`/schedule/holidays/${data.id}`, data) : http.post('/schedule/holidays', data)) as any,
  deleteHoliday: (id: number | string) => http.delete(`/schedule/holidays/${id}`) as any
}

export const leaveApi = {
  list: (params?: any) => http.get('/leaves', { params: clean(params) }) as any,
  create: (data: any) => http.post('/leaves', data) as any,
  withdraw: (id: number | string) => http.post(`/leaves/${id}/withdraw`) as any,
  revoke: (id: number | string) => http.post(`/leaves/${id}/revoke`) as any,
  approve: (id: number | string, data: any) => http.post(`/leaves/${id}/approve`, data) as any,
  reject: (id: number | string, comment: string) => http.post(`/leaves/${id}/reject`, { comment }) as any,
  pending: (params?: any) => http.get('/approvals/leaves', { params: clean(params) }) as any,
  records: (params?: any) => http.get('/approvals/records', { params: clean(params) }) as any
}

export const taskApi = {
  list: (params?: any) => http.get('/tasks', { params: clean(params) }) as any,
  stats: (projectId?: number | string) => http.get('/tasks/stats', { params: clean({ project_id: projectId }) }) as any,
  detail: (id: number | string) => http.get(`/tasks/${id}`) as any,
  knowledge: (id: number | string) => http.get(`/tasks/${id}/knowledge`) as any,
  updateItem: (id: number | string, itemId: number | string, data: any) => http.patch(`/tasks/${id}/items/${itemId}`, data) as any,
  resetItem: (id: number | string, itemId: number | string) => http.patch(`/tasks/${id}/items/${itemId}/reset`, {}) as any,
  createIncident: (id: number | string, itemId: number | string, data: any) => http.post(`/tasks/${id}/items/${itemId}/incident`, data) as any,
  unlinkIncident: (id: number | string, itemId: number | string) => http.delete(`/tasks/${id}/items/${itemId}/incident`) as any,
  complete: (id: number | string) => http.post(`/tasks/${id}/complete`) as any,
  completeOperation: (id: number | string, result: string) =>
    http.post(`/tasks/${id}/operation-result`, { result }) as any,
  cancel: (id: number | string, reason: string) => http.post(`/tasks/${id}/cancel`, { reason }) as any,
  handover: (id: number | string, data: any) => http.post(`/tasks/${id}/handover`, data) as any,
  createPlan: (data: any) => http.post('/tasks/plan', data) as any,
  planTemplates: () => http.get('/tasks/plan-templates') as any,
  planTemplateInstances: (id: number | string) => http.get(`/tasks/plan-templates/${id}/instances`) as any,
  savePlanTemplate: (data: any) =>
    (data.id ? http.put(`/tasks/plan-templates/${data.id}`, data) : http.post('/tasks/plan-templates', data)) as any,
  planTemplateStatus: (id: number | string, active: boolean) => http.patch(`/tasks/plan-templates/${id}/status`, { active }) as any,
  deletePlanTemplate: (id: number | string) => http.delete(`/tasks/plan-templates/${id}`) as any,
  generate: (params?: any) => http.post('/tasks/generate', null, { params: clean(params) }) as any
}

export const templateApi = {
  list: (params?: any) => http.get('/templates', { params: clean(params) }) as any,
  save: (data: any) => (data.id ? http.put(`/templates/${data.id}`, data) : http.post('/templates', data)) as any,
  status: (id: number | string, active: boolean) => http.patch(`/templates/${id}/status`, { active }) as any,
  remove: (id: number | string) => http.delete(`/templates/${id}`) as any
}

export const incidentApi = {
  list: (params?: any) => http.get('/incidents', { params: clean(params) }) as any,
  detail: (id: number | string) => http.get(`/incidents/${id}`) as any,
  create: (data: any) => http.post('/incidents', data) as any,
  note: (id: number | string, data: any) => http.post(`/incidents/${id}/notes`, data) as any,
  close: (id: number | string, data: any) => http.post(`/incidents/${id}/close`, data) as any,
  reopen: (id: number | string, reason: string) => http.post(`/incidents/${id}/reopen`, { reason }) as any,
  attribution: (id: number | string, data: any) => http.post(`/incidents/${id}/attribution`, data) as any,
  handover: (id: number | string, data: any) => http.post(`/incidents/${id}/handover`, data) as any,
  improvement: (id: number | string, data: any) => http.post(`/incidents/${id}/improvements`, data) as any
}

export const improvementApi = {
  list: (params?: any) => http.get('/improvements', { params: clean(params) }) as any,
  detail: (id: number | string) => http.get(`/improvements/${id}`) as any,
  create: (data: any) => http.post('/improvements', data) as any,
  update: (id: number | string, data: any) => http.put(`/improvements/${id}`, data) as any,
  approve: (id: number | string, data: any) => http.post(`/improvements/${id}/approve`, data) as any,
  reject: (id: number | string, comment: string) => http.post(`/improvements/${id}/reject`, { comment }) as any,
  progress: (id: number | string, data: any) => http.post(`/improvements/${id}/logs`, data) as any
}

export const knowledgeApi = {
  list: (params?: any) => http.get('/kb/articles', { params: clean(params) }) as any,
  detail: (id: number | string) => http.get(`/kb/articles/${id}`) as any,
  save: (data: any) => (data.id ? http.put(`/kb/articles/${data.id}`, data) : http.post('/kb/articles', data)) as any,
  publish: (id: number | string, note?: string) => http.post(`/kb/articles/${id}/publish`, { note }) as any,
  remove: (id: number | string) => http.delete(`/kb/articles/${id}`) as any,
  restore: (id: number | string, version: number) => http.post(`/kb/articles/${id}/restore`, null, { params: { version } }) as any,
  recommend: (params: any) => http.get('/kb/recommend', { params: clean(params) }) as any
}

export const projectApi = {
  list: (params?: any) => http.get('/projects', { params: clean(params) }) as any,
  detail: (id: number | string) => http.get(`/projects/${id}`) as any,
  save: (data: any) => (data.id ? http.put(`/projects/${data.id}`, data) : http.post('/projects', data)) as any
}

export const analyticsApi = {
  attribution: (params?: any) => http.get('/analytics/attribution', { params: clean(params) }) as any,
  report: (data: any) => http.post('/analytics/reports/query', data) as any,
  trend: (params?: any) => http.get('/analytics/reports/trend', { params: clean(params) }) as any,
  kpi: (params?: any) => http.get('/analytics/kpi', { params: clean(params) }) as any,
  kpiTrend: (params?: any) => http.get('/analytics/kpi/trend', { params: clean(params) }) as any,
  kpiDetail: (userId: number | string, params?: any) => http.get(`/analytics/kpi/${userId}`, { params: clean(params) }) as any,
  statMeta: () => http.get('/analytics/stat/meta') as any,
  dirtyRanges: (status?: string) => http.get('/analytics/stat/dirty-ranges', { params: clean({ status }) }) as any,
  jobs: (params?: any) => http.get('/analytics/jobs', { params: clean(params) }) as any,
  latestJobs: () => http.get('/analytics/jobs/latest') as any,
  jobAttempts: (params?: any) => http.get('/analytics/jobs/attempts', { params: clean(params) }) as any,  recalc: (data: any) => http.post('/analytics/stat/recalc', data) as any,
  runJob: (data: any) => http.post('/analytics/jobs/run', data) as any
}

export const auditApi = {
  list: (params?: any) => http.get('/audit/logs', { params: clean(params) }) as any
}

export const adminApi = {
  users: (params?: any) => http.get('/admin/users', { params: clean(params) }) as any,
  createUser: (data: any) => http.post('/admin/users', data) as any,
  updateUser: (id: number | string, data: any) => http.put(`/admin/users/${id}`, data) as any,
  userStatus: (id: number | string, status: string) => http.patch(`/admin/users/${id}/status`, { status }) as any,
  resetPassword: (id: number | string, data?: { password: string; confirm: string }) =>
    http.post(`/admin/users/${id}/reset-password`, data || {}) as any,
  teams: () => http.get('/admin/teams') as any,
  saveTeam: (data: any) => (data.id ? http.put(`/admin/teams/${data.id}`, data) : http.post('/admin/teams', data)) as any,
  deleteTeam: (id: number | string) => http.delete(`/admin/teams/${id}`) as any,
  shifts: () => http.get('/admin/shifts') as any,
  saveShift: (data: any) => (data.id ? http.put(`/admin/shifts/${data.id}`, data) : http.post('/admin/shifts', data)) as any,
  deleteShift: (id: number | string) => http.delete(`/admin/shifts/${id}`) as any,
  dicts: (type?: string) => http.get('/admin/dicts', { params: clean({ type }) }) as any,
  saveDict: (data: any) => (data.id ? http.put(`/admin/dicts/${data.id}`, data) : http.post('/admin/dicts', data)) as any,
  deleteDict: (id: number | string) => http.delete(`/admin/dicts/${id}`) as any,
  sla: () => http.get('/admin/sla') as any,
  updateSla: (data: any) => http.put('/admin/sla', data) as any,
  tokens: () => http.get('/admin/webhook/tokens') as any,
  createToken: (data: any) => http.post('/admin/webhook/tokens', data) as any,
  revokeToken: (id: number | string) => http.delete(`/admin/webhook/tokens/${id}`) as any,
  simulateWebhook: (data: any) => http.post('/admin/webhook/simulate', data) as any,
  logs: (params?: any) => http.get('/admin/webhook/logs', { params: clean(params) }) as any,
  handoverPreview: (staffId: number | string, scopes: string[]) =>
    http.get('/admin/handover/preview', { params: { staff_id: staffId, scope: scopes } }) as any,
  handoverList: () => http.get('/admin/handover') as any,
  handoverExecute: (data: any) => http.post('/admin/handover', data) as any,
  weights: () => http.get('/kpi/weights') as any,
  updateWeights: (data: any) => http.put('/kpi/weights', data) as any
}
