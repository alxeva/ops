import dayjs from 'dayjs'

export const fmtTime = (v?: string | null, pattern = 'YYYY-MM-DD HH:mm') => (v ? dayjs(v).format(pattern) : '—')
export const fmtDate = (v?: string | null) => (v ? dayjs(v).format('YYYY-MM-DD') : '—')
export const today = () => dayjs().format('YYYY-MM-DD')
export const weekStart = (base = dayjs()) => {
  const day = (base.day() + 6) % 7
  return base.subtract(day, 'day').format('YYYY-MM-DD')
}
export const addDays = (date: string, n: number) => dayjs(date).add(n, 'day').format('YYYY-MM-DD')
export const pct = (v?: number | null) => (v === null || v === undefined ? '—' : `${v}%`)

export const ROLE_LABEL: Record<string, string> = { admin: '管理员', supervisor: '主管', duty: '值班员' }

export const TASK_STATUS: Record<string, { label: string; type: string }> = {
  todo: { label: '待执行', type: 'info' },
  doing: { label: '执行中', type: 'warning' },
  done: { label: '已完成', type: 'success' },
  cancelled: { label: '已取消', type: 'info' }
}

export const INCIDENT_STATUS: Record<string, { label: string; type: string }> = {
  open: { label: '待响应', type: 'danger' },
  processing: { label: '处理中', type: 'warning' },
  resolved: { label: '已解决', type: 'primary' },
  closed: { label: '已关闭', type: 'success' },
  reopened: { label: '已重开', type: 'danger' }
}

export const LEVEL_TYPE: Record<string, string> = { P1: 'danger', P2: 'warning', P3: 'primary', P4: 'info' }

export const IMPROVEMENT_STATUS: Record<string, { label: string; type: string }> = {
  pending: { label: '待审批', type: 'warning' },
  rejected: { label: '已驳回', type: 'danger' },
  ongoing: { label: '推进中', type: 'warning' },
  evaluating: { label: '待验证', type: 'primary' },
  verified: { label: '已验证', type: 'success' },
  closed: { label: '已关闭', type: 'info' }
}

export const LEAVE_STATUS: Record<string, { label: string; type: string }> = {
  pending: { label: '待审批', type: 'warning' },
  approved: { label: '已批准', type: 'success' },
  rejected: { label: '已驳回', type: 'danger' },
  withdrawn: { label: '已撤回', type: 'info' },
  revoked: { label: '已销假', type: 'info' }
}

export const PLAN_STATUS: Record<string, { label: string; type: string }> = {
  disabled: { label: '已停用', type: 'info' },
  pending: { label: '未生效', type: 'warning' },
  expired: { label: '已过期', type: 'info' },
  active: { label: '生效中', type: 'success' }
}

export const KB_STATUS: Record<string, { label: string; type: string }> = {
  draft: { label: '草稿', type: 'info' },
  pending: { label: '待审核', type: 'warning' },
  published: { label: '已发布', type: 'success' },
  offline: { label: '已下线', type: 'info' }
}

export const PRIORITY_LABEL: Record<string, string> = { high: '高', medium: '中', low: '低' }
export const FREQ_LABEL: Record<string, string> = { shift: '按班次', day: '每日', week: '每周', month: '每月' }
export const PLAN_KIND_LABEL: Record<string, string> = { cycle: '周期任务', plan: '计划任务' }
