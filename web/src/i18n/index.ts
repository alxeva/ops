import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import en from './locales/en'
import ja from './locales/ja'
import ko from './locales/ko'
import es from './locales/es'
import elementZhCn from 'element-plus/es/locale/lang/zh-cn'
import elementEn from 'element-plus/es/locale/lang/en'
import elementJa from 'element-plus/es/locale/lang/ja'
import elementKo from 'element-plus/es/locale/lang/ko'
import elementEs from 'element-plus/es/locale/lang/es'

export const LOCALE_KEY = 'ops_locale'
export const SUPPORTED_LOCALES = ['zh-CN', 'en', 'ja', 'ko', 'es'] as const
export type Locale = (typeof SUPPORTED_LOCALES)[number]

export const LOCALE_OPTIONS: Array<{ value: Locale; label: string }> = [
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en', label: 'English' },
  { value: 'ja', label: '日本語' },
  { value: 'ko', label: '한국어' },
  { value: 'es', label: 'Español' }
]

export const EP_LOCALES: Record<Locale, unknown> = {
  'zh-CN': elementZhCn,
  en: elementEn,
  ja: elementJa,
  ko: elementKo,
  es: elementEs
}

export function detectLocale(): Locale {
  try {
    const saved = localStorage.getItem(LOCALE_KEY) as Locale | null
    if (saved && (SUPPORTED_LOCALES as readonly string[]).includes(saved)) return saved
  } catch {
    // localStorage 不可用时按浏览器语言回退
  }
  const lang = (navigator.language || '').toLowerCase()
  if (lang.startsWith('zh')) return 'zh-CN'
  if (lang.startsWith('ja')) return 'ja'
  if (lang.startsWith('ko')) return 'ko'
  if (lang.startsWith('es')) return 'es'
  return 'en'
}

export const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: detectLocale(),
  fallbackLocale: 'zh-CN',
  messages: { 'zh-CN': zhCN, en, ja, ko, es }
})

export function currentLocale(): Locale {
  return i18n.global.locale.value as Locale
}

export function setLocale(locale: Locale) {
  i18n.global.locale.value = locale
  try {
    localStorage.setItem(LOCALE_KEY, locale)
  } catch {
    // 忽略持久化失败
  }
  document.documentElement.lang = locale
}

export function elementLocale() {
  return EP_LOCALES[currentLocale()]
}

export function t(key: string, params?: Record<string, unknown>): string {
  return i18n.global.t(key, params ?? {})
}
