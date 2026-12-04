import axios from 'axios'
import { ElMessage } from 'element-plus'
import { LOCALE_KEY, i18n } from '@/i18n'

export const TOKEN_KEY = 'ops_token'

const http = axios.create({ baseURL: '/api/v1', timeout: 20000 })

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers = config.headers || {}
    config.headers.Authorization = `Bearer ${token}`
  }
  // 后端按此头返回对应语言的错误信息
  config.headers = config.headers || {}
  config.headers['X-Language'] = localStorage.getItem(LOCALE_KEY) || i18n.global.locale.value
  return config
})

http.interceptors.response.use(
  (res) => {
    const body = res.data
    if (body && typeof body.code === 'number' && body.code !== 0) {
      showError(body.message || i18n.global.t('common.requestFailed'))
      return Promise.reject(new Error(body.message || i18n.global.t('common.requestFailed')))
    }
    return body ? body.data : null
  },
  (error) => {
    const status = error.response?.status
    const message =
      error.response?.data?.message ||
      (status ? i18n.global.t('common.requestFailedWithStatus', { status }) : i18n.global.t('common.networkError'))
    // 记录失败详情并用后端返回的 X-Request-Id 与后端日志对照
    console.error(
      `[http] ${(error.config?.method || 'get').toUpperCase()} ${error.config?.url || ''} 失败`,
      {
        status,
        message,
        requestId: error.response?.headers?.['x-request-id'],
        data: error.response?.data,
      }
    )
    if (status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      if (!location.pathname.startsWith('/login')) {
        const back = encodeURIComponent(location.pathname + location.search)
        location.href = `/login?redirect=${back}`
      }
    } else {
      showError(message)
    }
    return Promise.reject(new Error(message))
  }
)

// 相同文案 1.5s 内只弹一次（并发重复报错去重）；不同文案各自弹窗，不互相吞掉
const shownAt = new Map<string, number>()
function showError(message: string) {
  const now = Date.now()
  if (now - (shownAt.get(message) ?? 0) < 1500) return
  if (shownAt.size > 50) shownAt.clear()
  shownAt.set(message, now)
  ElMessage.error({ message, grouping: true })
}

export default http
