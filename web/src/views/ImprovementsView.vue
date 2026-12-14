<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">{{ $t('improvements.hint') }}</span>
      <span v-if="filters.project_id" class="badge purple">{{ $t('improvements.projectBadge', { name: projectName }) }}</span>
      <div class="spacer"></div>
      <div class="tabs" style="border: none; margin: 0">
        <div class="tab" :class="{ active: view === 'list' }" @click="switchView('list')">{{ $t('improvements.tabList') }}</div>
        <div class="tab" :class="{ active: view === 'kanban' }" @click="switchView('kanban')">{{ $t('improvements.tabKanban') }}</div>
      </div>
      <button class="btn primary" style="margin-left: 8px" @click="openCreate">{{ $t('improvements.submitImprovement') }}</button>
    </div>

    <div class="card mb">
      <div class="card-body" style="padding: 9px 12px">
        <div class="row" style="gap: 14px; flex-wrap: nowrap">
          <div class="inline-form">
            <span class="muted small">{{ $t('common.status') }}</span>
            <el-select v-model="filters.status" size="small" style="width: 112px" @change="search">
              <el-option :label="$t('common.all')" value="all" />
              <el-option v-for="opt in statusOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </div>
          <div class="inline-form">
            <span class="muted small">{{ $t('improvements.ownerLabel') }}</span>
            <el-select v-model="filters.owner" size="small" style="width: 104px" @change="search">
              <el-option :label="$t('common.all')" value="all" />
              <el-option :label="$t('improvements.onlyMine')" value="me" />
            </el-select>
          </div>
          <div class="inline-form">
            <span class="muted small">{{ $t('improvements.projectLabel') }}</span>
            <el-select v-model="filters.project_id" size="small" clearable filterable :placeholder="$t('improvements.allProjects')" style="width: 150px" @change="search">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
          <span class="spacer"></span>
          <span v-if="stats.pending" class="badge amber">{{ $t('improvements.statPending', { n: stats.pending }) }}</span>
          <span class="badge blue">{{ $t('improvements.statOngoing', { n: stats.ongoing }) }}</span>
          <span class="badge green">{{ $t('improvements.statDone', { n: stats.done }) }}</span>
          <span v-if="stats.overdue" class="badge red">{{ $t('improvements.statOverdue', { n: stats.overdue }) }}</span>
        </div>
      </div>
    </div>

    <div v-if="view === 'list'" class="card">
      <div class="card-body tight">
        <div v-loading="loading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('improvements.colNo') }}</th>
                <th>{{ $t('improvements.fieldTitle') }}</th>
                <th>{{ $t('improvements.projectLabel') }}</th>
                <th>{{ $t('improvements.colSubmitter') }}</th>
                <th>{{ $t('improvements.ownerLabel') }}</th>
                <th>{{ $t('improvements.fieldPriority') }}</th>
                <th>{{ $t('improvements.fieldDue') }}</th>
                <th>{{ $t('common.status') }}</th>
                <th>{{ $t('improvements.sourceLabel') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.id" :class="{ 'row-overdue': isOverdue(row) }">
                <td class="mono muted">{{ row.improvement_no }}</td>
                <td>
                  <div class="strong"><a class="btn-link" @click="goDetail(row)">{{ row.title }}</a></div>
                  <div v-if="isOverdue(row)" class="xs" style="color: #b91c1c">{{ $t('improvements.overdueDays', { days: overdueDays(row) }) }}</div>
                </td>
                <td>
                  <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
                  <span v-else class="muted xs">{{ $t('improvements.noProject') }}</span>
                </td>
                <td class="xs"><span :class="{ nil: (row.submitter?.name || '—') === '—' }">{{ row.submitter?.name || '—' }}</span></td>
                <td>
                  <template v-if="row.owner?.name">{{ row.owner.name }}</template>
                  <span v-else class="muted">{{ $t('improvements.unassigned') }}</span>
                </td>
                <td><span class="badge" :class="priorityBadge(row.priority)">{{ $t('improvements.priorityTag', { level: priorityLabel(row.priority) }) }}</span></td>
                <td :class="isOverdue(row) ? 'strong' : 'muted'" :style="isOverdue(row) ? 'color:#b91c1c' : ''"><span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span></td>
                <td><span class="badge" :class="statusBadge(row.status)">{{ statusLabel(row.status) }}</span></td>
                <td class="xs">
                  <a v-if="row.source_incident_id" class="btn-link" @click="$router.push(`/incidents/${row.source_incident_id}`)">{{ $t('improvements.sourceIncident') }}</a>
                  <span v-else class="muted">{{ $t('improvements.sourceManual') }}</span>
                </td>
              </tr>
              <tr v-if="!rows.length">
                <td colspan="9"><div class="empty"><div class="big">◌</div>{{ $t('improvements.emptyList') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">{{ $t('improvements.pagerInfo', { total, page, pages: totalPages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="stepPage(-1)">{{ $t('improvements.prevPage') }}</button>
        <button class="btn sm" :disabled="page >= totalPages" @click="stepPage(1)">{{ $t('improvements.nextPage') }}</button>
      </div>
    </div>

    <div v-else v-loading="loading">
      <div class="kanban">
        <div v-for="col in KANBAN_COLUMNS" :key="col" class="kanban-col">
          <div class="kanban-head">
            <span class="badge" :class="statusBadge(col)">{{ statusLabel(col) }}</span>
            <span class="muted xs">{{ rowsByStatus(col).length }}</span>
          </div>
          <div class="kanban-body">
            <div
              v-for="row in rowsByStatus(col)"
              :key="row.id"
              class="kanban-card"
              :class="{ overdue: isOverdue(row) }"
              @click="goDetail(row)"
            >
              <div class="row" style="justify-content: space-between">
                <span class="mono xs muted">{{ row.improvement_no }}</span>
                <span class="badge" :class="priorityBadge(row.priority)">{{ $t('improvements.priorityTag', { level: priorityLabel(row.priority) }) }}</span>
              </div>
              <div class="strong mt-s" style="font-size: 12.5px; line-height: 1.5">{{ row.title }}</div>
              <div class="xs muted mt-s">{{ row.owner?.name || $t('improvements.unassigned') }} · {{ $t('improvements.dueDate') }} <span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span></div>
              <div class="row mt-s" style="justify-content: space-between">
                <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
                <span v-else class="muted xs">{{ $t('improvements.noProject') }}</span>
                <span v-if="isOverdue(row)" class="badge red">{{ $t('improvements.kanbanOverdue', { days: overdueDays(row) }) }}</span>
              </div>
              <div v-if="row.source_incident_id" class="xs mt-s">
                <a class="btn-link" @click.stop="$router.push(`/incidents/${row.source_incident_id}`)">{{ $t('improvements.sourceIncidentLink') }}</a>
              </div>
            </div>
            <div v-if="!rowsByStatus(col).length" class="empty" style="padding: 16px 6px">{{ $t('improvements.kanbanEmpty') }}</div>
          </div>
        </div>
      </div>
      <div v-if="rejectedCount" class="hint mt">{{ $t('improvements.rejectedHint', { count: rejectedCount }) }}</div>
    </div>

    <div class="card mt">
      <div class="card-head"><div class="card-title">{{ $t('improvements.caliberTitle') }}</div></div>
      <div class="card-body">
        <div class="hint">
          {{ $t('improvements.caliberText') }}
        </div>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="$t('improvements.createTitle')" width="660px">
      <div class="field">
        <label>{{ $t('improvements.fieldTitle') }}<span class="req">*</span></label>
        <el-input v-model="form.title" :placeholder="$t('improvements.titlePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldProject') }}<span class="req">*</span></label>
        <el-select v-model="form.project_id" filterable style="width: 100%">
          <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
        </el-select>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.fieldDue') }}<span class="req">*</span></label>
          <el-date-picker v-model="form.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </div>
        <div class="field">
          <label>{{ $t('improvements.fieldPriority') }}</label>
          <el-select v-model="form.priority" style="width: 100%">
            <el-option :label="priorityLabel('high')" value="high" />
            <el-option :label="priorityLabel('medium')" value="medium" />
            <el-option :label="priorityLabel('low')" value="low" />
          </el-select>
        </div>
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldRootCause') }}</label>
        <el-input v-model="form.root_cause" type="textarea" :rows="3" :placeholder="$t('improvements.rootCausePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldMeasure') }}</label>
        <el-input v-model="form.measure" type="textarea" :rows="3" :placeholder="$t('improvements.measurePlaceholder')" />
      </div>
      <div class="hint">{{ $t('improvements.createHint') }}</div>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submit">{{ $t('improvements.submitImprovement') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { improvementApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { priorityLabel, addDays, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const meta = useMetaStore()
const rows = ref<any[]>([])
const kanbanRows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const view = ref<'list' | 'kanban'>('list')
const stats = ref({ pending: 0, ongoing: 0, done: 0, overdue: 0 })
const filters = reactive({
  status: 'all',
  owner: 'all' as 'all' | 'me',
  project_id: ''
})

const KANBAN_COLUMNS = ['pending', 'ongoing', 'verified', 'closed']

const form = reactive<any>({
  title: '',
  project_id: '',
  priority: 'medium',
  due_date: addDays(today(), 14),
  root_cause: '',
  measure: ''
})

const projectName = computed(() => meta.projects.find((p) => String(p.id) === String(filters.project_id))?.name || '')
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / size)))
const rejectedCount = computed(() => kanbanRows.value.filter((r) => r.status === 'rejected').length)
const statusOptions = computed(() =>
  ['pending', 'rejected', 'evaluating', 'ongoing', 'verified', 'closed'].map((k) => ({ value: k, label: t(`status.improvement.${k}`) }))
)

const priorityBadge = (p: string) => ({ high: 'red', medium: 'amber', low: 'gray' } as Record<string, string>)[p] || 'gray'
const statusBadge = (status: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const statusLabel = (status: string) => (status ? t(`status.improvement.${status}`) : status || '—')
const isOverdue = (row: any) =>
  !!row?.due_date && row.due_date < today() && row.status !== 'closed' && row.status !== 'verified' && row.status !== 'rejected'
const overdueDays = (row: any) => {
  if (!row?.due_date) return 0
  return Math.max(0, Math.round((new Date(today()).getTime() - new Date(row.due_date).getTime()) / 86400000))
}
const rowsByStatus = (status: string) => kanbanRows.value.filter((r: any) => r.status === status)

function queryValue(value: unknown) {
  return typeof value === 'string' ? value : ''
}

function initFromRoute() {
  const status = queryValue(route.query.status)
  const validStatuses = statusOptions.value.map((opt) => opt.value)
  filters.status = status === 'all' || validStatuses.includes(status) ? status : 'all'
  filters.owner = queryValue(route.query.owner) === 'me' || queryValue(route.query.mine) === 'true' ? 'me' : 'all'
  filters.project_id = queryValue(route.query.project_id)
  view.value = queryValue(route.query.view) === 'kanban' ? 'kanban' : 'list'
  const requestedPage = Number(queryValue(route.query.page))
  page.value = Number.isInteger(requestedPage) && requestedPage > 0 ? requestedPage : 1
}

function syncRoute() {
  const query: Record<string, string> = {}
  if (filters.status !== 'all') query.status = filters.status
  if (filters.owner === 'me') query.owner = 'me'
  if (filters.project_id) query.project_id = filters.project_id
  if (view.value === 'kanban') query.view = 'kanban'
  if (view.value === 'list' && page.value > 1) query.page = String(page.value)
  const target = router.resolve({ path: '/improvements', query }).fullPath
  syncedFullPath = target
  // 筛选和页码写入 URL，进入详情后可通过 return_to 原样恢复。
  router.replace({ path: '/improvements', query })
}

let syncedFullPath = ''

function buildParams(extra: any = {}) {
  const params: any = {
    status: filters.status === 'all' ? '' : filters.status,
    project_id: filters.project_id
  }
  if (filters.owner === 'me') params.mine = true
  return { ...params, ...extra }
}

function applyStats(s: any) {
  stats.value = {
    pending: s?.pending || 0,
    ongoing: s?.ongoing || 0,
    done: s?.done || 0,
    overdue: s?.overdue || 0
  }
}

async function load() {
  loading.value = true
  syncRoute()
  try {
    if (view.value === 'kanban') {
      const res = await improvementApi.list(buildParams({ all: true }))
      kanbanRows.value = res.list || []
      total.value = res.total || 0
      applyStats(res.stats)
    } else {
      const res = await improvementApi.list(buildParams({ page: page.value, size }))
      rows.value = res.list || []
      total.value = res.total || 0
      applyStats(res.stats)
      if (page.value > totalPages.value) {
        page.value = totalPages.value
        syncRoute()
        const fixed = await improvementApi.list(buildParams({ page: page.value, size }))
        rows.value = fixed.list || []
        total.value = fixed.total || 0
        applyStats(fixed.stats)
      }
    }
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function switchView(next: 'list' | 'kanban') {
  if (view.value === next) return
  view.value = next
  page.value = 1
  load()
}

function stepPage(delta: number) {
  const next = Math.min(Math.max(1, page.value + delta), totalPages.value)
  if (next === page.value) return
  page.value = next
  load()
}

function goDetail(row: any) {
  router.push({
    path: `/improvements/${row.id}`,
    query: { return_to: syncedFullPath || route.fullPath }
  })
}

async function openCreate() {
  await meta.load()
  Object.assign(form, {
    title: '',
    project_id: filters.project_id || meta.projects[0]?.id || '',
    priority: 'medium',
    due_date: addDays(today(), 14),
    root_cause: '',
    measure: ''
  })
  dialogVisible.value = true
}

async function submit() {
  if (!form.title.trim()) {
    ElMessage.warning(t('improvements.warnTitleRequired'))
    return
  }
  if (!form.project_id) {
    ElMessage.warning(t('improvements.warnProjectRequired'))
    return
  }
  if (!form.due_date) {
    ElMessage.warning(t('improvements.warnDueRequired'))
    return
  }
  saving.value = true
  try {
    const res = await improvementApi.create({
      title: form.title,
      description: form.title,
      project_id: form.project_id,
      due_date: form.due_date,
      priority: form.priority,
      root_cause: form.root_cause,
      measure: form.measure
    })
    ElMessage.success(t('improvements.submitSuccess'))
    dialogVisible.value = false
    router.push({
      path: `/improvements/${res.id}`,
      query: { return_to: syncedFullPath || route.fullPath }
    })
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
    if ((fullPath !== '/improvements' && !fullPath.startsWith('/improvements?')) || fullPath === syncedFullPath) return
    initFromRoute()
    load()
  }
)
</script>
