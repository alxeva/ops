<template>
  <div class="app">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-logo">OPS</div>
        <div class="brand-text">
          <div class="brand-title">{{ t('nav.brand') }}</div>
          <div class="brand-sub">Duty &amp; Incident</div>
        </div>
      </div>
      <nav class="nav">
        <div
          v-for="item in menus"
          :key="item.path"
          class="nav-item"
          :class="{ active: isActive(item.path) }"
          @click="router.push(item.path)"
        >
          <span class="nav-ico"><el-icon><component :is="item.icon" /></el-icon></span>
          <span>{{ item.label }}</span>
          <span v-if="badgeOf(item.path)" class="nav-badge">{{ badgeOf(item.path) }}</span>
        </div>
      </nav>
      <div class="side-foot">
        <div class="side-foot-line">{{ t('layout.storageNote') }}</div>
        <div class="side-foot-line">{{ t('layout.version', { v: appVersion || '…' }) }}</div>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <div class="tb-left">
          <div class="tb-title">{{ pageTitle }}</div>
          <div class="tb-crumb">{{ crumb }}</div>
        </div>
        <div class="tb-right">
          <div class="tb-shift" :class="{ off: !checkinShifts.length }">
            <template v-if="checkinShifts.length">
              <span class="shift-label">{{ ongoingShifts.length ? t('layout.onDuty') : t('layout.notOnDuty') }}</span>
              <span class="shift-name">{{ shiftText }}</span>
              <span class="shift-badge" :class="badgeCls">{{ badgeText }}</span>
              <button v-if="!allChecked" class="btn sm primary shift-btn" @click="doCheckin">{{ t('layout.checkin') }}</button>
            </template>
            <template v-else>
              <span class="shift-label">{{ t('layout.noShiftToday') }}</span>
            </template>
          </div>
          <LocaleSwitch />
          <div class="tb-date">{{ todayLabel }}</div>
          <div class="user-area">
            <div class="user-meta">
              <span class="role-tag" :class="roleClass">{{ auth.roleLabel }}</span>
              <span class="user-sep">·</span><span class="user-sub">{{ auth.user?.emp_no }}</span>
              <span class="user-sep">·</span><span class="user-sub">{{ auth.user?.team || '—' }}</span>
            </div>
            <div ref="userMenuRef" class="user-menu">
              <button class="btn ghost sm" aria-haspopup="true" @click="menuOpen = !menuOpen">
                {{ auth.user?.name }}<span class="caret">▾</span>
              </button>
              <div v-show="menuOpen" class="user-dropdown">
                <button class="menu-item" @click="onCommand('profile')">{{ t('layout.profile') }}</button>
                <button class="menu-item" @click="onCommand('password')">{{ t('layout.changePassword') }}</button>
                <button class="menu-item danger" @click="onCommand('logout')">{{ t('layout.logout') }}</button>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main class="view">
        <router-view />
      </main>
    </div>

    <el-dialog v-model="profileVisible" :title="t('layout.profile')" width="520px">
      <div class="field"><label>{{ t('layout.name') }}<span class="req">*</span></label><el-input v-model="profileForm.name" /></div>
      <div class="field"><label>{{ t('layout.empNo') }}</label><el-input :model-value="auth.user?.emp_no" disabled /></div>
      <div class="field"><label>{{ t('layout.email') }}</label><el-input v-model="profileForm.email" placeholder="name@ops.local" /></div>
      <div class="field"><label>{{ t('layout.phone') }}</label><el-input v-model="profileForm.phone" /></div>
      <div class="field"><label>{{ t('layout.role') }}</label><el-input :model-value="auth.roleLabel" disabled /></div>
      <div class="field"><label>{{ t('layout.team') }}</label><el-input :model-value="auth.user?.team || '—'" disabled /></div>
      <div class="hint">{{ t('layout.profileHint') }}</div>
      <template #footer>
        <el-button @click="profileVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="profileSaving" @click="saveProfile">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="pwdVisible" :title="t('layout.changePassword')" width="520px">
      <div class="field"><label>{{ t('layout.currentPassword') }}</label><el-input v-model="pwd.old_password" type="password" show-password :placeholder="t('layout.defaultPwdPlaceholder')" /></div>
      <div class="field"><label>{{ t('layout.newPassword') }}</label><el-input v-model="pwd.new_password" type="password" show-password :placeholder="t('layout.minPwdPlaceholder')" /></div>
      <div class="field"><label>{{ t('layout.confirmPassword') }}</label><el-input v-model="pwd.confirm_password" type="password" show-password /></div>
      <div class="hint">{{ t('layout.pwdHint') }}</div>
      <template #footer>
        <el-button @click="pwdVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="changing" @click="changePassword">{{ t('layout.changePassword') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { authApi, dashboardApi, scheduleApi, systemApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import LocaleSwitch from '@/components/LocaleSwitch.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
const { t } = useI18n()
const menuOpen = ref(false)
const userMenuRef = ref<HTMLElement>()

const overview = reactive({ my_tasks: 0, todo_tasks: 0, open_incidents: 0, pending: 0 })

const pwdVisible = ref(false)
const changing = ref(false)
const pwd = reactive({ old_password: '', new_password: '', confirm_password: '' })

const profileVisible = ref(false)
const profileSaving = ref(false)
const profileForm = reactive({ name: '', email: '', phone: '' })

const menus = computed(() => {
  const all: Array<{ path: string; label: string; icon: string; roles?: string[] }> = [
    { path: '/dashboard', label: t('nav.dashboard'), icon: 'Odometer' },
    { path: '/schedule', label: t('nav.schedule'), icon: 'Calendar' },
    { path: '/tasks', label: t('nav.tasks'), icon: 'List' },
    { path: '/incidents', label: t('nav.incidents'), icon: 'Warning' },
    { path: '/attribution', label: t('nav.attribution'), icon: 'PieChart' },
    { path: '/approvals', label: t('nav.approvals'), icon: 'Checked', roles: ['admin', 'supervisor'] },
    { path: '/projects', label: t('nav.projects'), icon: 'Folder' },
    { path: '/improvements', label: t('nav.improvements'), icon: 'TrendCharts' },
    { path: '/templates', label: t('nav.templates'), icon: 'DocumentChecked', roles: ['admin', 'supervisor'] },
    { path: '/knowledge', label: t('nav.knowledge'), icon: 'Notebook' },
    { path: '/reports', label: t('nav.reports'), icon: 'DataLine', roles: ['admin', 'supervisor'] },
    { path: '/jobs', label: t('nav.jobs'), icon: 'Timer', roles: ['admin', 'supervisor'] },
    { path: '/kpi', label: t('nav.kpi'), icon: 'Trophy', roles: ['admin', 'supervisor'] },
    { path: '/webhook', label: t('nav.webhook'), icon: 'Connection', roles: ['admin'] },
    { path: '/admin', label: t('nav.admin'), icon: 'Setting', roles: ['admin'] },
    { path: '/audit', label: t('nav.audit'), icon: 'Tickets', roles: ['admin', 'supervisor'] }
  ]
  return all.filter((m) => auth.can(m.roles))
})

function isActive(path: string) {
  const active = (route.meta.activeMenu as string) || route.path
  return active === path || active.startsWith(path + '/')
}

const pageTitle = computed(() => {
  if (route.meta.title) return t(route.meta.title as string)
  const hit = menus.value.find((m) => route.path === m.path || route.path.startsWith(m.path + '/'))
  return hit?.label || t('nav.dashboard')
})

/* 与原型各视图 crumb 完全一致 */
const crumbMap: Record<string, string> = {
  '/dashboard': 'layout.crumbs.dashboard',
  '/schedule': 'layout.crumbs.schedule',
  '/tasks': 'layout.crumbs.tasks',
  '/incidents': 'layout.crumbs.incidents',
  '/attribution': 'layout.crumbs.attribution',
  '/approvals': 'layout.crumbs.approvals',
  '/projects': 'layout.crumbs.projects',
  '/improvements': 'layout.crumbs.improvements',
  '/templates': 'layout.crumbs.templates',
  '/knowledge': 'layout.crumbs.knowledge',
  '/knowledge/workbench': 'layout.crumbs.knowledgeWorkbench',
  '/reports': 'layout.crumbs.reports',
  '/jobs': 'layout.crumbs.jobs',
  '/kpi': 'layout.crumbs.kpi',
  '/webhook': 'layout.crumbs.webhook',
  '/admin': 'layout.crumbs.admin',
  '/audit': 'layout.crumbs.audit'
}
const crumb = computed(() => {
  const key = '/' + (route.path.split('/')[1] || '')
  const crumbKey = crumbMap[key]
  return crumbKey ? t(crumbKey) : ''
})

const roleClass = computed(() => (auth.user?.role === 'supervisor' ? 'sup' : ''))

const todayLabel = computed(() => {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const date = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
  const week = t(`common.weekdays[${d.getDay()}]`)
  return t('layout.todayLabel', { date, week })
})

function badgeOf(path: string) {
  if (path === '/approvals') return overview.pending || 0
  if (path === '/incidents') return overview.open_incidents || 0
  // 任务中心角标：主管/管理员显示当日全部未完成任务，值班员只显示本人待办
  if (path === '/tasks') return auth.isManager ? overview.todo_tasks : overview.my_tasks
  return 0
}

async function loadOverview() {
  try {
    // 一次轮询同时取角标计数与顶栏当班/签到状态
    const data = await dashboardApi.overview()
    const m = data?.metrics || {}
    overview.my_tasks = m.my_tasks || 0
    overview.todo_tasks = m.todo_tasks || 0
    overview.open_incidents = m.open_incidents || 0
    overview.pending = m.pending_approvals || 0
    checkinShifts.value = data?.shifts || []
  } catch {
    // 概览数据加载失败不影响导航
  }
}

// 侧栏底部版本号：来自健康检查（公开接口），只取一次
const appVersion = ref('')
async function loadVersion() {
  try {
    const data = await systemApi.health()
    appVersion.value = data?.version || ''
  } catch {
    // 取不到版本号时显示占位符
  }
}

// 顶部当班条：当前班次与签到状态（来自 overview 轮询，每分钟刷新）
const checkinShifts = ref<any[]>([])

// 判断班次是否正在进行：支持跨午夜班次（如 22:00-06:00）；起止相等视为覆盖全天
function isOngoing(s: any): boolean {
  const [sh, sm] = String(s.start_time || '00:00').split(':').map(Number)
  const [eh, em] = String(s.end_time || '23:59').split(':').map(Number)
  const now = new Date()
  const cur = now.getHours() * 60 + now.getMinutes()
  const start = (sh || 0) * 60 + (sm || 0)
  const end = (eh || 0) * 60 + (em || 0)
  if (start === end) return true
  if (start < end) return cur >= start && cur < end
  return cur >= start || cur < end
}

const ongoingShifts = computed(() => checkinShifts.value.filter(isOngoing))
// 未到班时展示今天最近的下一个班次
const nextShift = computed(() => {
  if (ongoingShifts.value.length) return null
  const now = new Date()
  const cur = now.getHours() * 60 + now.getMinutes()
  let best: any = null
  let bestWait = Infinity
  for (const s of checkinShifts.value) {
    const [sh, sm] = String(s.start_time || '00:00').split(':').map(Number)
    const start = (sh || 0) * 60 + (sm || 0)
    const wait = start >= cur ? start - cur : start + 1440 - cur
    if (wait < bestWait) {
      bestWait = wait
      best = s
    }
  }
  return best
})
const allChecked = computed(() => {
  const list = ongoingShifts.value.length ? ongoingShifts.value : checkinShifts.value
  return list.length > 0 && list.every((s: any) => s.checked)
})
const shiftText = computed(() => {
  if (ongoingShifts.value.length) {
    return ongoingShifts.value
      .map((s: any) => `${s.name || t('layout.shiftFallback')} ${s.start_time || ''}-${s.end_time || ''}`)
      .join(' / ')
  }
  const n = nextShift.value
  return n
    ? t('layout.nextShift', {
        name: n.name || t('layout.shiftFallback'),
        time: `${n.start_time || ''}-${n.end_time || ''}`
      })
    : ''
})
const badgeText = computed(() =>
  ongoingShifts.value.length ? (allChecked.value ? t('layout.checkedIn') : t('layout.notCheckedIn')) : t('layout.notStarted')
)
const badgeCls = computed(() => (ongoingShifts.value.length ? (allChecked.value ? 'ok' : 'warn') : 'idle'))

async function doCheckin() {
  const res: any = await scheduleApi.checkin()
  const n = Number(res?.checked || 0)
  await loadOverview()
  if (n > 0) ElMessage.success(t('layout.checkinSuccess', { count: n }))
  else ElMessage.info(t('layout.alreadyCheckedIn'))
}

function onDocumentClick(e: MouseEvent) {
  if (!userMenuRef.value?.contains(e.target as Node)) menuOpen.value = false
}

async function onCommand(cmd: string) {
  menuOpen.value = false
  if (cmd === 'profile') {
    profileForm.name = auth.user?.name || ''
    profileForm.email = auth.user?.email || ''
    profileForm.phone = auth.user?.phone || ''
    profileVisible.value = true
    return
  }
  if (cmd === 'password') {
    pwd.old_password = ''
    pwd.new_password = ''
    pwd.confirm_password = ''
    pwdVisible.value = true
    return
  }
  if (cmd === 'logout') {
    try {
      await ElMessageBox.confirm(t('layout.logoutConfirm'), t('layout.logout'), { type: 'warning' })
    } catch {
      return
    }
    await auth.logout()
    router.push('/login')
  }
}

async function saveProfile() {
  if (!profileForm.name.trim()) {
    ElMessage.warning(t('layout.nameRequired'))
    return
  }
  profileSaving.value = true
  try {
    await authApi.updateProfile({ ...profileForm })
    await auth.fetchMe()
    profileVisible.value = false
    ElMessage.success(t('layout.profileUpdated'))
  } finally {
    profileSaving.value = false
  }
}

async function changePassword() {
  if (!pwd.old_password || !pwd.new_password) {
    ElMessage.warning(t('layout.pwdRequired'))
    return
  }
  if (pwd.new_password.length < 6) {
    ElMessage.warning(t('layout.pwdTooShort'))
    return
  }
  if (pwd.new_password !== pwd.confirm_password) {
    ElMessage.warning(t('layout.pwdMismatch'))
    return
  }
  changing.value = true
  try {
    await authApi.changePassword({ ...pwd })
    ElMessage.success(t('layout.pwdChanged'))
    pwdVisible.value = false
    await auth.logout()
    router.push('/login')
  } finally {
    changing.value = false
  }
}

// 下拉框首次交互时才加载选项，避免进入页面就请求 meta
function onLazyMeta(e: Event) {
  const el = e.target as HTMLElement | null
  if (!el || typeof el.closest !== 'function') return
  if (el.closest('.el-select, .el-select-v2, .el-tree-select, select')) {
    void meta.load()
  }
}

let badgeTimer: number | undefined

watch(
  () => route.path,
  () => loadOverview()
)
onMounted(() => {
  loadOverview()
  loadVersion()
  // 每 60 秒刷新一次导航角标，停留在同一页面时也能及时更新
  badgeTimer = window.setInterval(loadOverview, 60000)
  document.addEventListener('click', onDocumentClick)
  document.addEventListener('focusin', onLazyMeta)
})
onBeforeUnmount(() => {
  if (badgeTimer) window.clearInterval(badgeTimer)
  document.removeEventListener('click', onDocumentClick)
  document.removeEventListener('focusin', onLazyMeta)
})
</script>
