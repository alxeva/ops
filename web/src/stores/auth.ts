import { defineStore } from 'pinia'
import { authApi } from '@/api'
import { TOKEN_KEY } from '@/api/http'

export interface OpsUser {
  id: string
  emp_no: string
  name: string
  role: string
  email?: string
  phone?: string
  team_id?: string
  team?: string
  status?: string
}

const ROLE_LABEL: Record<string, string> = {
  admin: '管理员',
  supervisor: '主管',
  duty: '值班员'
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) || '',
    user: null as OpsUser | null,
    permissions: [] as string[],
    loaded: false
  }),
  getters: {
    isLogin: (s) => Boolean(s.token),
    isAdmin: (s) => s.user?.role === 'admin',
    isManager: (s) => s.user?.role === 'admin' || s.user?.role === 'supervisor',
    roleLabel: (s) => (s.user ? ROLE_LABEL[s.user.role] || s.user.role : '')
  },
  actions: {
    async login(account: string, password: string) {
      const data = await authApi.login(account, password)
      this.token = data.token
      localStorage.setItem(TOKEN_KEY, data.token)
      this.user = data.user
      await this.fetchMe()
      return data
    },
    async fetchMe() {
      const me = await authApi.me()
      this.user = me.user
      this.permissions = me.permissions || []
      this.loaded = true
      return me
    },
    can(role?: string | string[]) {
      if (!role) return true
      const roles = Array.isArray(role) ? role : [role]
      return Boolean(this.user && roles.includes(this.user.role))
    },
    async logout() {
      try {
        if (this.token) await authApi.logout()
      } catch {
        // 忽略登出异常
      }
      this.token = ''
      this.user = null
      localStorage.removeItem(TOKEN_KEY)
    }
  }
})
