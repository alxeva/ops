<template>
  <div class="app">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-logo">OPS</div>
        <div class="brand-text">
          <div class="brand-title">运维值班平台</div>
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
        <div class="side-foot-line">数据存储：服务端 MySQL</div>
        <div class="side-foot-line">版本 v{{ appVersion || '…' }}</div>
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
              <span class="shift-label">{{ ongoingShifts.length ? '当班' : '未到班' }}</span>
              <span class="shift-name">{{ shiftText }}</span>
              <span class="shift-badge" :class="badgeCls">{{ badgeText }}</span>
              <button v-if="!allChecked" class="btn sm primary shift-btn" @click="doCheckin">签到</button>
            </template>
            <template v-else>
              <span class="shift-label">今日无班</span>
            </template>
          </div>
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
                <button class="menu-item" @click="onCommand('profile')">个人资料</button>
                <button class="menu-item" @click="onCommand('password')">修改密码</button>
                <button class="menu-item danger" @click="onCommand('logout')">退出登录</button>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main class="view">
        <router-view />
      </main>
    </div>

    <el-dialog v-model="profileVisible" title="个人资料" width="520px">
      <div class="field"><label>姓名<span class="req">*</span></label><el-input v-model="profileForm.name" /></div>
      <div class="field"><label>工号</label><el-input :model-value="auth.user?.emp_no" disabled /></div>
      <div class="field"><label>邮箱</label><el-input v-model="profileForm.email" placeholder="name@ops.local" /></div>
      <div class="field"><label>手机</label><el-input v-model="profileForm.phone" /></div>
      <div class="field"><label>角色</label><el-input :model-value="auth.roleLabel" disabled /></div>
      <div class="field"><label>班组</label><el-input :model-value="auth.user?.team || '—'" disabled /></div>
      <div class="hint">工号、角色与班组由管理员维护；资料修改会写入审计日志。</div>
      <template #footer>
        <el-button @click="profileVisible = false">取消</el-button>
        <el-button type="primary" :loading="profileSaving" @click="saveProfile">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="pwdVisible" title="修改密码" width="520px">
      <div class="field"><label>当前密码</label><el-input v-model="pwd.old_password" type="password" show-password placeholder="默认 123456" /></div>
      <div class="field"><label>新密码</label><el-input v-model="pwd.new_password" type="password" show-password placeholder="至少 6 位" /></div>
      <div class="field"><label>确认新密码</label><el-input v-model="pwd.confirm_password" type="password" show-password /></div>
      <div class="hint">新密码长度不少于 6 位，修改后需重新登录。</div>
      <template #footer>
        <el-button @click="pwdVisible = false">取消</el-button>
        <el-button type="primary" :loading="changing" @click="changePassword">修改密码</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { authApi, dashboardApi, scheduleApi, systemApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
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
    { path: '/dashboard', label: '值班台', icon: 'Odometer' },
    { path: '/schedule', label: '排班管理', icon: 'Calendar' },
    { path: '/tasks', label: '任务中心', icon: 'List' },
    { path: '/incidents', label: '故障管理', icon: 'Warning' },
    { path: '/attribution', label: '归因分析', icon: 'PieChart' },
    { path: '/approvals', label: '审批中心', icon: 'Checked', roles: ['admin', 'supervisor'] },
    { path: '/projects', label: '项目管理', icon: 'Folder' },
    { path: '/improvements', label: '改进计划', icon: 'TrendCharts' },
    { path: '/templates', label: '巡检模板', icon: 'DocumentChecked', roles: ['admin', 'supervisor'] },
    { path: '/knowledge', label: '知识库', icon: 'Notebook' },
    { path: '/reports', label: '统计报表', icon: 'DataLine', roles: ['admin', 'supervisor'] },
    { path: '/jobs', label: '后台任务', icon: 'Timer', roles: ['admin', 'supervisor'] },
    { path: '/kpi', label: 'KPI 考核', icon: 'Trophy', roles: ['admin', 'supervisor'] },
    { path: '/webhook', label: '告警接入', icon: 'Connection', roles: ['admin'] },
    { path: '/admin', label: '基础配置', icon: 'Setting', roles: ['admin'] },
    { path: '/audit', label: '审计日志', icon: 'Tickets', roles: ['admin', 'supervisor'] }
  ]
  return all.filter((m) => auth.can(m.roles))
})

function isActive(path: string) {
  const active = (route.meta.activeMenu as string) || route.path
  return active === path || active.startsWith(path + '/')
}

const pageTitle = computed(() => {
  if (route.meta.title) return route.meta.title as string
  const hit = menus.value.find((m) => route.path === m.path || route.path.startsWith(m.path + '/'))
  return hit?.label || '值班台'
})

/* 与原型各视图 crumb 完全一致 */
const crumbMap: Record<string, string> = {
  '/dashboard': '今日值班 · 待办任务 · 未闭合故障',
  '/schedule': '未来按计划投影，今天及历史记录实际当班',
  '/tasks': '巡检实例 · 计划任务 · 执行与关单',
  '/incidents': '登记 · 处置时间线 · 关闭归档',
  '/attribution': '发生次数与频率 · 归因分布 · 重复故障明细',
  '/approvals': '请假审批 · 改进项审批 · 顶班指派 · 审批留痕',
  '/projects': '项目档案 · 任务/故障/改进项归集 · 全局筛选',
  '/improvements': '问题改进项 · 根因与措施 · 逾期跟踪',
  '/templates': '按班次 / 按天 / 按周 / 按月自动生成任务实例',
  '/knowledge': '项目 / 故障 / 巡检三类知识条目 + 修改历史',
  '/knowledge/workbench': '左侧查看巡检项目下全部知识 · 右侧新建 / 编辑 · 支持 Markdown 预览',
  '/reports': '人员 / 项目 / 时间三维度 · 交叉筛选 · 口径可追溯 · 走势可回溯',
  '/jobs': '按业务日期执行 · 失败可查看错误与堆栈 · 支持补跑',
  '/kpi': '月度 / 季度 / 年度 · 权重可调 · 定时统计 · 取数可追溯',
  '/webhook': '项目 Token · Webhook 告警自动建单 · 模拟接收端',
  '/admin': '人员档案 · 班组 · 班次定义 · 数据字典',
  '/audit': '操作留痕 · 变更追溯'
}
const crumb = computed(() => {
  const key = '/' + (route.path.split('/')[1] || '')
  return crumbMap[key] || ''
})

const roleClass = computed(() => (auth.user?.role === 'supervisor' ? 'sup' : ''))

const todayLabel = computed(() => {
  const d = new Date()
  const week = ['日', '一', '二', '三', '四', '五', '六'][d.getDay()]
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} 周${week}`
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
    return ongoingShifts.value.map((s: any) => `${s.name || '班次'} ${s.start_time || ''}-${s.end_time || ''}`).join(' / ')
  }
  const n = nextShift.value
  return n ? `下一班 ${n.name || '班次'} ${n.start_time || ''}-${n.end_time || ''}` : ''
})
const badgeText = computed(() => (ongoingShifts.value.length ? (allChecked.value ? '已签到' : '未签到') : '未开始'))
const badgeCls = computed(() => (ongoingShifts.value.length ? (allChecked.value ? 'ok' : 'warn') : 'idle'))

async function doCheckin() {
  const res: any = await scheduleApi.checkin()
  const n = Number(res?.checked || 0)
  await loadOverview()
  if (n > 0) ElMessage.success(`签到成功：${n} 个班次`)
  else ElMessage.info('今日已签到')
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
      await ElMessageBox.confirm('退出后需要使用工号/邮箱重新登录，确认退出？', '退出登录', { type: 'warning' })
    } catch {
      return
    }
    await auth.logout()
    router.push('/login')
  }
}

async function saveProfile() {
  if (!profileForm.name.trim()) {
    ElMessage.warning('姓名不能为空')
    return
  }
  profileSaving.value = true
  try {
    await authApi.updateProfile({ ...profileForm })
    await auth.fetchMe()
    profileVisible.value = false
    ElMessage.success('资料已更新')
  } finally {
    profileSaving.value = false
  }
}

async function changePassword() {
  if (!pwd.old_password || !pwd.new_password) {
    ElMessage.warning('请填写当前密码与新密码')
    return
  }
  if (pwd.new_password.length < 6) {
    ElMessage.warning('新密码长度不少于 6 位')
    return
  }
  if (pwd.new_password !== pwd.confirm_password) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  changing.value = true
  try {
    await authApi.changePassword({ ...pwd })
    ElMessage.success('密码已修改，请重新登录')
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
