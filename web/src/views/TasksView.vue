<template>
  <div class="page">
    <div class="card">
      <div class="card-head">
        <div class="row" style="gap: 8px; align-items: center; flex-wrap: wrap">
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('common.date') }}</span>
            <el-select v-model="filters.dateRange" style="width: 116px" @change="onDatePresetChange">
              <el-option v-for="opt in DATE_PRESETS" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
            <el-date-picker
              v-if="filters.dateRange === 'custom'"
              v-model="customRange"
              type="daterange"
              value-format="YYYY-MM-DD"
              range-separator="~"
              :start-placeholder="$t('common.startTime')"
              :end-placeholder="$t('common.endTime')"
              style="width: 230px"
              @change="onCustomRangeChange"
            />
          </div>
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('common.status') }}</span>
            <el-select v-model="filters.status" style="width: 100px" @change="search">
              <el-option :label="$t('common.all')" value="" />
              <el-option v-for="(v, k) in TASK_STATUS" :key="k" :label="$t('status.task.' + k)" :value="k" />
            </el-select>
            <span class="muted small">{{ $t('tasks.colCategory') }}</span>
            <el-select v-model="filters.category" style="width: 104px" @change="search">
              <el-option :label="$t('common.all')" value="" />
              <el-option :label="$t('tasks.categoryInspection')" value="inspection" />
              <el-option :label="$t('tasks.categoryOperation')" value="operation" />
            </el-select>
            <span class="muted small">{{ $t('tasks.owner') }}</span>
            <el-select :model-value="filters.mine ? 'me' : 'all'" style="width: 96px" @change="onOwnerChange">
              <el-option :label="$t('common.all')" value="all" />
              <el-option :label="$t('tasks.mineOnly')" value="me" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('tasks.project') }}</span>
            <el-select v-model="filters.project_id" clearable filterable :placeholder="$t('common.all')" style="width: 150px" @change="search">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
        </div>
      </div>
      <div class="card-body tight">
        <div class="row wrap" style="padding: 8px 12px; gap: 8px; border-bottom: 1px solid #f1f4f7">
          <span class="badge gray">{{ $t('tasks.badgeAll', { count: counts.all }) }}</span>
          <span class="badge gray">{{ $t('tasks.badgeTodo', { count: counts.todo }) }}</span>
          <span class="badge blue">{{ $t('tasks.badgeDoing', { count: counts.doing }) }}</span>
          <span class="badge green">{{ $t('tasks.badgeDone', { count: counts.done }) }}</span>
          <span v-if="counts.cancelled" class="badge gray">{{ $t('tasks.badgeCancelled', { count: counts.cancelled }) }}</span>
          <span v-if="filters.project_id" class="badge purple">{{ $t('tasks.badgeProjectPrefix') }}<span :class="{ nil: (meta.project(filters.project_id)?.name || '—') === '—' }">{{ meta.project(filters.project_id)?.name || '—' }}</span></span>
          <span class="spacer"></span>
          <button v-if="auth.isManager" class="btn sm" @click="openTplManager">{{ $t('tasks.planTplManager') }}</button>
          <button v-if="canCreateTask" class="btn sm primary" @click="openPlanTask">{{ auth.isManager ? $t('tasks.newPlanTask') : $t('tasks.newTask') }}</button>
        </div>

        <div class="table-wrap">
          <el-table :data="rows" size="small" v-loading="loading">
            <template #empty>
              <div class="empty"><div class="big">▦</div>{{ $t('tasks.empty') }}</div>
            </template>
            <el-table-column :label="$t('tasks.colTaskNo')" width="140">
              <template #default="{ row }">
                <span class="mono muted" :style="row.status === 'cancelled' ? 'text-decoration: line-through' : ''"><span :class="{ nil: (row.task_no || '—') === '—' }">{{ row.task_no || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colTask')" min-width="220">
              <template #default="{ row }">
                <div>
                  <a class="btn-link" @click="openDetail(row)">{{ row.title }}</a>
                </div>
                <div v-if="taskExtra(row)" class="muted xs">{{ taskExtra(row) }}</div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colCategory')" width="90">
              <template #default="{ row }">
                <span class="badge" :class="row.category === 'operation' ? 'blue' : row.kind === 'plan' ? 'purple' : 'gray'">
                  {{ row.category === 'operation' ? $t('tasks.categoryOperation') : $t('tasks.categoryInspection') }}
                </span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.project')" min-width="150">
              <template #default="{ row }">
                <span v-if="row.project_name" class="badge blue">{{ row.project_name }}</span>
                <span v-else class="muted xs">—</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.env')" width="90">
              <template #default="{ row }">
                <span v-if="meta.envLabel(row.env_code) || row.env_code" class="badge gray">{{ meta.envLabel(row.env_code) || row.env_code }}</span>
                <span v-else class="muted">—</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colExecutors')" width="130">
              <template #default="{ row }">
                <span
                  v-if="row.executors?.length > 1"
                  :title="row.executors.map((e: any) => e.name).join($t('tasks.separator'))"
                >{{ row.assignee?.name || '—' }}{{ $t('tasks.andMore', { count: row.executors.length }) }}</span>
                <span v-else :class="{ nil: (row.assignee?.name || '—') === '—' }">{{ row.assignee?.name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colDateShift')" width="170">
              <template #default="{ row }">
                <span>{{ row.task_date }}</span>
                <span class="muted"> / </span>
                <span class="badge gray"><span :class="{ nil: (row.shift_name || row.task_time || '—') === '—' }">{{ row.shift_name || row.task_time || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colItems')" width="150">
              <template #default="{ row }">
                <template v-if="row.category === 'operation'">
                  <span v-if="row.status === 'done'" class="badge green">{{ $t('tasks.itemExecuted') }}</span>
                  <span v-else class="muted xs">—</span>
                </template>
                <template v-else>
                  <span class="num">{{ row.progress?.done || 0 }}/{{ row.progress?.total || 0 }}</span>
                  <span v-if="row.abnormal > 0" class="badge red" style="margin-left: 8px;">{{ $t('tasks.itemAbnormal') }}</span>
                </template>
              </template>
            </el-table-column>
            <el-table-column :label="$t('common.status')" width="100">
              <template #default="{ row }">
                <span class="badge" :class="taskCls(row)">{{ taskLabel(row) }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">{{ $t('tasks.pagerInfo', { total, page, pages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="turn(-1)">{{ $t('tasks.prevPage') }}</button>
        <button class="btn sm" :disabled="page >= pages" @click="turn(1)">{{ $t('tasks.nextPage') }}</button>
      </div>
    </div>
    <div class="hint mt-s">{{ $t('tasks.listHint') }}</div>

    <el-dialog v-model="planVisible" :title="editingTpl ? $t('tasks.editPlanTemplate') : $t('tasks.newPlanTask')" width="640px">
      <el-form :model="planForm" label-width="96px">
        <el-form-item :label="$t('tasks.formTitle')" required>
          <el-input v-model="planForm.title" :placeholder="$t('tasks.formTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('tasks.formCategory')" required>
          <el-radio-group v-model="planForm.category" :disabled="Boolean(editingTpl)">
            <el-radio value="operation">{{ $t('tasks.categoryOperation') }}</el-radio>
            <el-radio value="inspection">{{ $t('tasks.categoryInspection') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('tasks.formProject')">
          <el-select v-model="planForm.project_id" clearable :placeholder="$t('tasks.noProject')" style="width: 100%" @change="onPlanProjectChange">
            <el-option v-for="p in meta.projects" :key="p.id" :label="$t('tasks.nameWithCode', { name: p.name, code: p.code })" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('tasks.formEnv')" required>
          <el-select v-model="planForm.env_code" :disabled="!planEnvOptions.length" style="width: 100%">
            <el-option v-if="!planEnvOptions.length" :label="$t('tasks.noProject')" value="" />
            <el-option v-for="code in planEnvOptions" :key="code" :label="meta.envLabel(code) || code" :value="code" />
          </el-select>
        </el-form-item>
        <template v-if="!tplMode">
          <el-form-item :label="$t('tasks.owner')" required>
            <el-select v-model="planForm.assignee_id" filterable :disabled="!auth.isManager" :placeholder="$t('tasks.selectOwners')" style="width: 100%">
              <el-option v-for="u in activeUsers" :key="u.id" :label="$t('tasks.nameWithCode', { name: u.name, code: u.emp_no })" :value="u.id" />
            </el-select>
            <div v-if="!auth.isManager" class="muted xs" style="margin-top: 4px">{{ $t('tasks.assigneeHint') }}</div>
          </el-form-item>
          <el-form-item :label="$t('tasks.formDate')" required>
            <el-date-picker v-model="planForm.task_date" type="date" value-format="YYYY-MM-DD" style="width: 180px" />
            <el-time-picker v-model="planForm.task_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('tasks.formTimePlaceholder')" style="width: 150px; margin-left: 8px" />
          </el-form-item>
        </template>
        <PlanRepeatFields
          v-if="auth.isManager"
          v-model:repeat="planForm.repeat"
          v-model:interval-val="planForm.interval_val"
          v-model:weekdays="planForm.weekdays"
          v-model:month-days="planForm.month_days"
          v-model:end-date="planForm.end_date"
          v-model:owner-mode="planForm.owner_mode"
        />
        <el-form-item v-if="tplMode && planForm.owner_mode === 'fixed'" :label="$t('tasks.assignOwners')" required>
          <el-select v-model="planForm.owner_ids" multiple collapse-tags collapse-tags-tooltip filterable :placeholder="$t('tasks.selectOwners')" style="width: 100%">
            <el-option v-for="u in activeUsers" :key="u.id" :label="$t('tasks.nameWithCode', { name: u.name, code: u.emp_no })" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-else-if="tplMode" :label="$t('tasks.owner')" required>
          <span class="muted small">{{ $t('tasks.ownerModeOndutyShort') }}</span>
        </el-form-item>
        <el-form-item v-if="tplMode" :label="$t('tasks.formTime')">
          <el-time-picker v-model="planForm.task_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('tasks.formTimePlaceholder')" style="width: 150px" />
        </el-form-item>
        <el-form-item v-if="planForm.category === 'operation'" :label="$t('tasks.operationProcess')">
          <el-input
            v-model="planForm.operation_process"
            type="textarea"
            :rows="4"
            :placeholder="$t('tasks.operationProcessPlaceholder')"
          />
          <div class="muted xs" style="margin-top: 4px">{{ $t('tasks.operationProcessHint') }}</div>
        </el-form-item>
        <el-form-item v-if="planForm.category !== 'operation'" :label="$t('tasks.formItems')" required>
          <el-input v-model="planForm.items_text" type="textarea" :rows="4" :placeholder="$t('tasks.formItemsPlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('common.remark')">
          <el-input v-model="planForm.description" :placeholder="$t('tasks.formRemarkPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="planVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitPlanTask">{{ editingTpl ? $t('tasks.saveTemplate') : $t('tasks.createTask') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="tplVisible" :title="$t('tasks.planTplManager')" width="880px">
      <div class="hint mb">{{ $t('tasks.planTplManagerHint') }}</div>
      <el-table :data="planTpls" v-loading="tplLoading" size="small" :empty-text="$t('tasks.noPlanTemplates')" row-key="id">
        <el-table-column :label="$t('tasks.colTask')" min-width="170">
          <template #default="{ row }">
            <div class="strong">{{ row.title }}</div>
            <div class="muted xs">{{ row.category === 'operation' ? $t('tasks.categoryOperation') : $t('tasks.categoryInspection') }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="$t('tasks.tplColRule')" min-width="190">
          <template #default="{ row }">
            <span class="badge gray">{{ tplRule(row) }}</span>
            <div class="muted xs">{{ row.task_time }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="$t('tasks.colOwners')" min-width="110">
          <template #default="{ row }">
            <span v-if="row.owner_mode === 'onduty'" class="muted">{{ $t('tasks.ownerModeOnduty') }}</span>
            <span v-else>{{ (row.owners || []).map((o: any) => o.name).join($t('tasks.separator')) || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('tasks.endDateLabel')" width="110">
          <template #default="{ row }">{{ row.end_date || $t('tasks.noEndDate') }}</template>
        </el-table-column>
        <el-table-column :label="$t('common.status')" width="80">
          <template #default="{ row }">
            <span class="badge" :class="row.active ? 'green' : 'gray'">{{ row.active ? $t('tasks.enable') : $t('tasks.disable') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('common.actions')" width="180" align="right">
          <template #default="{ row }">
            <span class="nowrap">
              <button class="btn sm" @click="editTpl(row)">{{ $t('common.edit') }}</button>
              <button class="btn sm" @click="toggleTpl(row)">{{ row.active ? $t('tasks.disable') : $t('tasks.enable') }}</button>
              <button class="btn sm danger" @click="removeTpl(row)">{{ $t('common.delete') }}</button>
            </span>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { taskApi } from '@/api'
import PlanRepeatFields from '@/components/PlanRepeatFields.vue'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { TASK_STATUS, statusLabel, addDays, today, nowTime } from '@/utils/format'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const saving = ref(false)
const counts = reactive({ all: 0, todo: 0, doing: 0, done: 0, cancelled: 0 })
const filters = reactive({ status: '', category: '', project_id: '', dateRange: '3d', dateFrom: '', dateTo: '', mine: false })
const customRange = ref<[string, string] | null>(null)

const DATE_PRESETS = computed(() => [
  { value: 'today', label: t('common.today') },
  { value: '3d', label: t('tasks.dateWithin3') },
  { value: '7d', label: t('tasks.dateWithin7') },
  { value: 'custom', label: t('tasks.dateCustom') }
])

const planVisible = ref(false)
const planForm = reactive<any>({
  title: '',
  category: 'operation',
  operation_process: '',
  description: '',
  project_id: '',
  env_code: '',
  task_date: today(),
  task_time: nowTime(),
  assignee_id: '',
  items_text: '',
  repeat: 'none',
  interval_val: 1,
  weekdays: [] as number[],
  month_days: [] as number[],
  end_date: '',
  owner_mode: 'onduty',
  owner_ids: [] as string[]
})

// 编辑周期模板时非空；新建时为 null
const editingTpl = ref<any>(null)
// 周期模式：编辑模板，或新建时选择了重复规则
const tplMode = computed(() => Boolean(editingTpl.value) || planForm.repeat !== 'none')

// 周期模板管理弹窗
const tplVisible = ref(false)
const tplLoading = ref(false)
const planTpls = ref<any[]>([])

const planEnvOptions = computed(() => {
  const p: any = planForm.project_id ? meta.project(planForm.project_id) : null
  const list: string[] = p?.env_codes || []
  if (planForm.env_code && !list.includes(planForm.env_code)) return [...list, planForm.env_code]
  return list
})
const pages = computed(() => Math.max(1, Math.ceil(total.value / size)))
// 任务负责人候选：排除停用与管理员账号
const activeUsers = computed(() => meta.users.filter((u) => u.status !== 'disabled' && u.role !== 'admin'))
// 值班员可新建任务（主管/管理员始终可见）
const canCreateTask = computed(() => auth.isManager || auth.user?.role === 'duty')

function taskLabel(row: any) {
  return statusLabel('task', row.status)
}
function taskCls(row: any) {
  if (row.status === 'cancelled') return 'gray'
  if (row.status === 'done') return 'green'
  return (row.progress?.done || 0) > 0 ? 'blue' : 'gray'
}

function taskExtra(row: any) {
  const bits: string[] = []
  if (row.status === 'cancelled') {
    let text = t('tasks.extraCancelled', { reason: row.cancel_reason || '—' })
    if (row.cancelled_by_name) text += t('tasks.extraCancelledBy', { by: row.cancelled_by_name })
    bits.push(text)
  }
  if (row.handovers?.length) bits.push(t('tasks.extraHandedOver'))
  return bits.join(' · ')
}

async function load() {
  loading.value = true
  syncRoute()
  try {
    const res = await taskApi.list({
      date_from: filters.dateFrom,
      date_to: filters.dateTo,
      status: filters.status,
      category: filters.category,
      project_id: filters.project_id,
      mine: filters.mine,
      page: page.value,
      size
    })
    rows.value = res.list || []
    total.value = res.total || 0
    Object.assign(counts, { all: 0, todo: 0, doing: 0, done: 0, cancelled: 0 }, res.counts || {})
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function onCustomRangeChange(value: [string, string] | null) {
  if (!value?.[0] || !value?.[1]) {
    applyDatePreset('3d')
    return
  }
  const matched = DATE_VALUES.find((preset) => preset !== 'custom' && matchesPreset(preset, value[0], value[1]))
  filters.dateRange = matched || 'custom'
  filters.dateFrom = value[0]
  filters.dateTo = value[1]
  search()
}

function queryValue(value: unknown) {
  return typeof value === 'string' ? value : ''
}

const DATE_VALUES = ['today', '3d', '7d', 'custom']

function presetRange(value: string) {
  const now = today()
  if (value === 'today') return { from: now, to: now }
  if (value === '3d') return { from: addDays(now, -1), to: addDays(now, 1) }
  if (value === '7d') return { from: addDays(now, -3), to: addDays(now, 3) }
  return { from: '', to: '' }
}

function matchesPreset(value: string, from: string, to: string) {
  const range = presetRange(value)
  return range.from === from && range.to === to
}

const LIST_STATE_KEY = 'ops:tasks:list-query'
const FILTER_KEYS = ['status', 'category', 'project_id', 'mine', 'page', 'date', 'date_from', 'from', 'date_to', 'to', 'dateRange', 'range']

function storedQuery(): Record<string, unknown> {
  try {
    const raw = sessionStorage.getItem(LIST_STATE_KEY)
    const parsed = raw ? JSON.parse(raw) : null
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

function initFromRoute() {
  // 从详情返回时 URL 自带完整条件；从左侧菜单进入 /tasks 时恢复本会话最近一次筛选。
  const hasExplicitQuery = FILTER_KEYS.some((key) => route.query[key] !== undefined)
  const q: Record<string, unknown> = hasExplicitQuery ? route.query : storedQuery()
  const status = queryValue(q.status)
  filters.status = Object.keys(TASK_STATUS).includes(status) ? status : ''
  const category = queryValue(q.category)
  filters.category = ['inspection', 'operation'].includes(category) ? category : ''
  filters.project_id = queryValue(q.project_id)
  filters.mine = queryValue(q.mine) === 'true'
  const requestedPage = Number(queryValue(q.page))
  page.value = Number.isInteger(requestedPage) && requestedPage > 0 ? requestedPage : 1

  const date = queryValue(q.date)
  const from = queryValue(q.date_from) || queryValue(q.from)
  const to = queryValue(q.date_to) || queryValue(q.to)
  const preset = queryValue(q.dateRange) || queryValue(q.range)
  if (/^\d{4}-\d{2}-\d{2}$/.test(date)) {
    filters.dateRange = 'custom'
    filters.dateFrom = date
    filters.dateTo = date
    customRange.value = [date, date]
  } else if (/^\d{4}-\d{2}-\d{2}$/.test(from) && /^\d{4}-\d{2}-\d{2}$/.test(to)) {
    const matched = DATE_VALUES.find((value) => value !== 'custom' && matchesPreset(value, from, to))
    filters.dateRange = matched || 'custom'
    filters.dateFrom = from
    filters.dateTo = to
    customRange.value = [from, to]
  } else if (DATE_VALUES.includes(preset) && preset !== 'custom') {
    applyDatePreset(preset, false)
  } else {
    applyDatePreset('3d', false)
  }
}

function syncRoute() {
  const query: Record<string, string> = {}
  if (filters.status) query.status = filters.status
  if (filters.category) query.category = filters.category
  if (filters.project_id) query.project_id = filters.project_id
  if (filters.mine) query.mine = 'true'
  if (page.value > 1) query.page = String(page.value)
  if (filters.dateFrom && filters.dateTo) {
    query.date_from = filters.dateFrom
    query.date_to = filters.dateTo
    if (filters.dateRange !== 'custom') query.dateRange = filters.dateRange
  }
  const target = router.resolve({ path: '/tasks', query }).fullPath
  syncedFullPath = target
  try {
    sessionStorage.setItem(LIST_STATE_KEY, JSON.stringify(query))
  } catch {
    // 浏览器禁用会话存储时仍可通过 URL 保留条件
  }
  router.replace({ path: '/tasks', query })
}

let syncedFullPath = ''

function applyDatePreset(value: string, reload = true) {
  const range = presetRange(value)
  filters.dateFrom = range.from
  filters.dateTo = range.to
  filters.dateRange = value
  customRange.value = null
  if (reload) search()
}

function onDatePresetChange(value: string) {
  if (value === 'custom') {
    customRange.value = filters.dateFrom && filters.dateTo ? [filters.dateFrom, filters.dateTo] : null
    return
  }
  applyDatePreset(value)
}

function onOwnerChange(v: any) {
  filters.mine = v === 'me'
  search()
}

function openDetail(row: any) {
  router.push({
    path: `/tasks/${row.id}`,
    query: { return_to: syncedFullPath || route.fullPath }
  })
}

function turn(delta: number) {
  page.value = Math.min(Math.max(1, page.value + delta), pages.value)
  load()
}

function onPlanProjectChange() {
  const p: any = planForm.project_id ? meta.project(planForm.project_id) : null
  planForm.env_code = (p?.env_codes || [])[0] || ''
}

async function openPlanTask() {
  // 惰性加载下拉选项（项目/人员），刷新页面后首次打开弹窗时补齐
  await meta.load()
  const project: any = filters.project_id ? meta.project(filters.project_id) : null
  const now = today()
  const defaultDate = filters.dateFrom && filters.dateFrom >= now ? filters.dateFrom : now
  Object.assign(planForm, {
    title: '',
    category: 'operation',
    operation_process: '',
    description: '',
    project_id: filters.project_id,
    env_code: (project?.env_codes || [])[0] || '',
    task_date: defaultDate,
    task_time: nowTime(),
    // 主管/管理员主动选择负责人；值班员按权限规则固定为本人。
    assignee_id: !auth.isManager && auth.user?.id ? auth.user.id : '',
    items_text: '',
    repeat: 'none',
    interval_val: 1,
    weekdays: [],
    month_days: [],
    end_date: '',
    owner_mode: 'onduty',
    owner_ids: []
  })
  editingTpl.value = null
  planVisible.value = true
}

async function openTplManager() {
  await meta.load()
  tplVisible.value = true
  await loadPlanTpls()
}

async function loadPlanTpls() {
  tplLoading.value = true
  try {
    planTpls.value = (await taskApi.planTemplates()) || []
  } finally {
    tplLoading.value = false
  }
}

// 模板重复规则的展示文案
function tplRule(row: any) {
  const n = row.interval_val || 1
  if (row.freq === 'week') {
    const days = (row.weekdays || []).map((d: number) => t(`tasks.wd${d}`)).join('/')
    return t('tasks.ruleEveryWeek', { n, days })
  }
  if (row.freq === 'month') {
    const days = (row.month_days || []).map((d: number) => `${d}${t('tasks.monthDayUnit')}`).join('/')
    return t('tasks.ruleEveryMonth', { n, days })
  }
  return t('status.freq.day')
}

// 编辑模板：复用新建弹窗，隐藏一次性字段
function editTpl(row: any) {
  editingTpl.value = row
  Object.assign(planForm, {
    title: row.title,
    category: row.category,
    operation_process: row.category === 'operation' ? row.operation_process || '' : '',
    description: row.description || '',
    project_id: row.project_id || '',
    env_code: row.env_code || '',
    task_date: row.start_date || today(),
    task_time: row.task_time || '09:00',
    assignee_id: '',
    items_text: (row.items || []).join('\n'),
    repeat: row.freq,
    interval_val: row.interval_val || 1,
    weekdays: (row.weekdays || []).map((v: any) => Number(v)),
    month_days: (row.month_days || []).map((v: any) => Number(v)),
    end_date: row.end_date || '',
    owner_mode: row.owner_mode || 'onduty',
    owner_ids: (row.owners || []).map((o: any) => o.id)
  })
  planVisible.value = true
}

async function toggleTpl(row: any) {
  const next = !row.active
  try {
    await taskApi.planTemplateStatus(row.id, next)
    row.active = next
    ElMessage.success(t('tasks.msgStatusUpdated'))
  } catch {
    // 请求异常已由拦截器提示，保持原状态
  }
}

async function removeTpl(row: any) {
  try {
    await ElMessageBox.confirm(t('tasks.msgDeleteTplConfirm', { title: row.title }), t('common.confirm'), {
      type: 'warning'
    })
  } catch {
    return
  }
  try {
    await taskApi.deletePlanTemplate(row.id)
    ElMessage.success(t('tasks.msgTplDeleted'))
    await loadPlanTpls()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function submitPlanTask() {
  if (!planForm.title.trim()) {
    ElMessage.warning(t('tasks.msgTitleRequired'))
    return
  }
  const items = planForm.category === 'operation'
    ? []
    : planForm.items_text
      .split('\n')
      .map((v: string) => v.trim())
      .filter(Boolean)
  if (planEnvOptions.value.length && !planForm.env_code) {
    ElMessage.warning(t('tasks.msgEnvRequired'))
    return
  }
  // 周期模式（新建带重复规则 / 编辑模板）走模板保存接口
  if (auth.isManager && tplMode.value) {
    if (!planForm.task_time) {
      ElMessage.warning(t('tasks.msgTimeRequired'))
      return
    }
    if (planForm.repeat === 'week' && !planForm.weekdays.length) {
      ElMessage.warning(t('tasks.msgWeekdaysRequired'))
      return
    }
    if (planForm.repeat === 'month' && !planForm.month_days.length) {
      ElMessage.warning(t('tasks.msgMonthDaysRequired'))
      return
    }
    if (planForm.owner_mode === 'fixed' && !planForm.owner_ids.length) {
      ElMessage.warning(t('tasks.msgOwnersRequired'))
      return
    }
    if (planForm.category !== 'operation' && !items.length) {
      ElMessage.warning(t('tasks.msgItemsRequired'))
      return
    }
    saving.value = true
    try {
      const payload: any = {
        title: planForm.title.trim(),
        category: planForm.category,
        operation_process: planForm.category === 'operation' ? planForm.operation_process : '',
        description: planForm.description,
        project_id: planForm.project_id,
        env_code: planForm.env_code,
        freq: planForm.repeat,
        interval_val: planForm.interval_val || 1,
        weekdays: (planForm.weekdays || []).map(Number),
        month_days: (planForm.month_days || []).map(Number),
        task_time: planForm.task_time || nowTime(),
        owner_mode: planForm.owner_mode,
        owner_ids: planForm.owner_mode === 'fixed' ? planForm.owner_ids || [] : [],
        end_date: planForm.end_date || '',
        items
      }
      if (editingTpl.value) {
        payload.id = editingTpl.value.id
        payload.version = editingTpl.value.version
      }
      await taskApi.savePlanTemplate(payload)
      ElMessage.success(t('tasks.msgPlanTemplateSaved'))
      planVisible.value = false
      editingTpl.value = null
      if (tplVisible.value) await loadPlanTpls()
      await load()
    } catch {
      // 接口错误已由请求层提示
    } finally {
      saving.value = false
    }
    return
  }
  if (!auth.isManager) planForm.assignee_id = auth.user?.id || ''
  if (!planForm.assignee_id) {
    ElMessage.warning(t('tasks.msgAssigneeRequired'))
    return
  }
  if (!planForm.task_date) {
    ElMessage.warning(t('tasks.msgDateRequired'))
    return
  }
  if (planForm.category !== 'operation' && !items.length) {
    ElMessage.warning(t('tasks.msgItemsRequired'))
    return
  }
  saving.value = true
  try {
    const res = await taskApi.createPlan({
      title: planForm.title.trim(),
      category: planForm.category,
      operation_process: planForm.category === 'operation' ? planForm.operation_process : '',
      description: planForm.description,
      project_id: planForm.project_id,
      env_code: planForm.env_code,
      task_date: planForm.task_date,
      task_time: planForm.task_time || nowTime(),
      assignee_id: planForm.assignee_id,
      items
    })
    ElMessage.success(t('tasks.msgPlanCreated'))
    planVisible.value = false
    router.push({
      path: `/tasks/${res.id}`,
      query: { return_to: syncedFullPath || route.fullPath }
    })
  } catch {
    // 接口错误已由请求层提示
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  initFromRoute()
  load()
})

watch(
  () => route.fullPath,
  (fullPath) => {
    if ((fullPath !== '/tasks' && !fullPath.startsWith('/tasks?')) || fullPath === syncedFullPath) return
    initFromRoute()
    load()
  }
)
</script>
