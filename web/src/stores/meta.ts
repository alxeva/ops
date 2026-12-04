import { defineStore } from 'pinia'
import { metaApi } from '@/api'
import type { OpsUser } from './auth'

export interface DictItem {
  id: string
  dict_type: string
  code: string
  name: string
  color?: string
  enabled?: boolean
}

export interface ShiftItem {
  id: string
  name: string
  start_time: string
  end_time: string
  color?: string
}

export interface TeamItem {
  id: string
  name: string
  description?: string
}

export interface ProjectItem {
  id: string
  code: string
  name: string
  status: string
  env_codes?: string[]
}

// 惰性加载时会有多个下拉框同时触发，复用在途请求避免重复拉取
let inflight: Promise<void> | null = null

// 缓存时效：超过后任何 meta.load() 都会重新拉取，
// 使其他会话新建的人员/项目/班次等在下一次打开页面或弹窗时即可见
const FRESH_MS = 30_000
let lastLoadedAt = 0

export const useMetaStore = defineStore('meta', {
  state: () => ({
    users: [] as OpsUser[],
    teams: [] as TeamItem[],
    shifts: [] as ShiftItem[],
    dicts: [] as DictItem[],
    types: [] as string[],
    projects: [] as ProjectItem[],
    loaded: false
  }),
  getters: {
    userMap: (s) => {
      const map: Record<string, OpsUser> = {}
      s.users.forEach((u) => (map[u.id] = u))
      return map
    },
    shiftMap: (s) => {
      const map: Record<string, ShiftItem> = {}
      s.shifts.forEach((v) => (map[v.id] = v))
      return map
    },
    projectMap: (s) => {
      const map: Record<string, ProjectItem> = {}
      s.projects.forEach((v) => (map[v.id] = v))
      return map
    },
    envItems: (s) => s.dicts.filter((d) => d.dict_type === 'environment' && d.enabled !== false)
  },
  actions: {
    async load(force = false) {
      const stale = Date.now() - lastLoadedAt > FRESH_MS
      if (this.loaded && !force && !stale) return
      if (inflight) return inflight
      inflight = metaApi
        .options()
        .then((data: any) => {
          this.users = data.users || []
          this.teams = data.teams || []
          this.shifts = data.shifts || []
          this.dicts = data.dicts || []
          this.types = data.types || []
          this.projects = data.projects || []
          this.loaded = true
          lastLoadedAt = Date.now()
        })
        .finally(() => {
          inflight = null
        })
      return inflight
    },
    user(id?: string) {
      return id ? this.userMap[id] : undefined
    },
    shift(id?: string) {
      return id ? this.shiftMap[id] : undefined
    },
    project(id?: string) {
      return id ? this.projectMap[id] : undefined
    },
    dictItems(type: string) {
      return this.dicts.filter((d) => d.dict_type === type)
    },
    dictLabel(type: string, code?: string) {
      if (!code) return ''
      return this.dicts.find((d) => d.dict_type === type && d.code === code)?.name || code
    },
    envLabel(code?: string) {
      return this.dictLabel('environment', code)
    }
  }
})
