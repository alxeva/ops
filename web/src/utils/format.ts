import dayjs from 'dayjs'
import { t } from '@/i18n'

export const fmtTime = (v?: string | null, pattern = 'YYYY-MM-DD HH:mm') => (v ? dayjs(v).format(pattern) : '—')
export const fmtDate = (v?: string | null) => (v ? dayjs(v).format('YYYY-MM-DD') : '—')
export const today = () => dayjs().format('YYYY-MM-DD')
export const nowTime = () => dayjs().format('HH:mm')
export const weekStart = (base = dayjs()) => {
  const day = (base.day() + 6) % 7
  return base.subtract(day, 'day').format('YYYY-MM-DD')
}
export const addDays = (date: string, n: number) => dayjs(date).add(n, 'day').format('YYYY-MM-DD')
export const pct = (v?: number | null) => (v === null || v === undefined ? '—' : `${v}%`)

// 状态/枚举的展示文案统一走 i18n（status.* 命名空间），这里只保留颜色语义
export const TASK_STATUS: Record<string, { type: string }> = {
  todo: { type: 'info' },
  doing: { type: 'warning' },
  done: { type: 'success' },
  cancelled: { type: 'info' }
}

export const INCIDENT_STATUS: Record<string, { type: string }> = {
  open: { type: 'danger' },
  processing: { type: 'warning' },
  resolved: { type: 'primary' },
  closed: { type: 'success' },
  reopened: { type: 'danger' }
}

export const LEVEL_TYPE: Record<string, string> = { P1: 'danger', P2: 'warning', P3: 'primary', P4: 'info' }

export const IMPROVEMENT_STATUS: Record<string, { type: string }> = {
  pending: { type: 'warning' },
  rejected: { type: 'danger' },
  ongoing: { type: 'warning' },
  evaluating: { type: 'primary' },
  verified: { type: 'success' },
  closed: { type: 'info' }
}

export const LEAVE_STATUS: Record<string, { type: string }> = {
  pending: { type: 'warning' },
  approved: { type: 'success' },
  rejected: { type: 'danger' },
  withdrawn: { type: 'info' },
  revoked: { type: 'info' }
}

export const PLAN_STATUS: Record<string, { type: string }> = {
  disabled: { type: 'info' },
  pending: { type: 'warning' },
  expired: { type: 'info' },
  active: { type: 'success' }
}

export const KB_STATUS: Record<string, { type: string }> = {
  draft: { type: 'info' },
  pending: { type: 'warning' },
  published: { type: 'success' },
  offline: { type: 'info' }
}

export const statusLabel = (kind: string, value?: string | null) => {
  if (!value) return '—'
  const key = `status.${kind}.${value}`
  const text = t(key)
  return text === key ? value : text
}

export const roleLabel = (role?: string) => (role ? t(`status.role.${role}`) : '—')
export const priorityLabel = (p?: string | null) => (p ? t(`status.priority.${p}`) : '—')
export const freqLabel = (f?: string | null) => (f ? t(`status.freq.${f}`) : '—')
export const planKindLabel = (k?: string | null) => (k ? t(`status.planKind.${k}`) : '—')
