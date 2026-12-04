<template>
  <div class="page">
    <div class="row wrap mb">
      <div class="tabs" style="border: none; margin: 0">
        <div
          v-for="tab in TABS"
          :key="tab.value"
          class="tab"
          :class="{ active: state.tab === tab.value }"
          @click="switchTab(tab.value)"
        >
          {{ tab.label }}
        </div>
      </div>
      <div class="spacer"></div>
      <button class="btn sm" @click="printPage">{{ $t('reports.printExportPdf') }}</button>
    </div>

    <div class="card mb">
      <div class="card-body" style="padding: 9px 12px">
        <div class="row wrap" style="gap: 12px; align-items: center">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
            <span class="muted small">{{ $t('reports.staff') }}</span>
            <select v-model="state.staffId" class="select sm" style="width: 132px" @change="load">
              <option value="all">{{ $t('reports.allStaff') }}</option>
              <option v-for="u in staffOptions" :key="u.id" :value="String(u.id)">{{ u.name }}</option>
            </select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
            <span class="muted small">{{ $t('reports.project') }}</span>
            <select v-model="state.projectId" class="select sm" style="width: 150px" @change="load">
              <option value="">{{ $t('reports.allProjects') }}</option>
              <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
            </select>
          </div>
          <span v-if="state.tab === 'trend'" class="badge green" style="flex-shrink: 0">{{ $t('reports.recalcBadge') }}</span>
          <template v-else-if="state.tab === 'time'">
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">{{ $t('reports.granularity') }}</span>
              <select v-model="state.granularity" class="select sm" style="width: 88px" @change="load">
                <option value="month">{{ $t('reports.gMonth') }}</option>
                <option value="quarter">{{ $t('reports.gQuarter') }}</option>
                <option value="year">{{ $t('reports.gYear') }}</option>
              </select>
            </div>
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">{{ $t('reports.periodsCount') }}</span>
              <select v-model.number="state.periods" class="select sm" style="width: 88px" @change="load">
                <option :value="6">{{ $t('reports.last6Periods') }}</option>
                <option :value="12">{{ $t('reports.last12Periods') }}</option>
              </select>
            </div>
          </template>
          <template v-else>
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">{{ $t('reports.timeRange') }}</span>
              <select v-model="state.rangeKey" class="select sm" style="width: 104px" @change="load">
                <option v-for="o in RANGE_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </div>
          </template>
          <span class="badge purple" style="margin-left: auto">{{ $t('reports.projectColon', { name: selectedProjectName }) }}</span>
        </div>
        <div class="hint" style="margin-top: 6px">{{ rangeHint }}</div>
      </div>
    </div>

    <template v-if="state.tab === 'trend'">
      <div class="card mb">
        <div class="card-body" style="padding: 10px 12px">
          <div class="row wrap" style="gap: 10px; align-items: center">
            <span class="badge green">{{ $t('reports.recalcBadge') }}</span>
            <span class="small">
              {{ $t('reports.settledPrefix') }} <span class="strong" :class="{ nil: statMeta?.settled_days == null }">{{ statMeta?.settled_days ?? '—' }}</span> {{ $t('reports.settledSuffix') }} · {{ $t('reports.latestPrefix') }}
              <span class="strong"><span :class="{ nil: (statMeta?.last_settled || '—') === '—' }">{{ statMeta?.last_settled || '—' }}</span></span>
            </span>
            <span class="badge gray">{{ $t('reports.caliberVersion') }} <span :class="{ nil: statMeta?.caliber_version == null }">{{ statMeta?.caliber_version ?? '—' }}</span></span>
            <span class="badge blue">{{ $t('reports.scopeColon', { scope: trendScope }) }}</span>
            <span class="muted xs" style="margin-left: auto">{{ $t('reports.recalcNote') }}</span>
          </div>
          <div class="hint" style="margin-top: 6px">{{ trendHint }}</div>
        </div>
      </div>

      <div class="card mb">
        <div class="card-head">
          <div class="card-title">{{ $t('reports.rateTrendTitle') }}<span class="muted xs">{{ $t('reports.last30Sub') }}</span></div>
          <span class="muted xs">{{ $t('reports.unitPercent') }}</span>
        </div>
        <div class="card-body"><div ref="rateChartRef" class="chart" style="height: 320px" /></div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('reports.incidentTrendTitle') }}<span class="muted xs">{{ $t('reports.last30Sub') }}</span></div>
          <span class="muted xs">{{ $t('reports.unitCount') }}</span>
        </div>
        <div class="card-body"><div ref="countChartRef" class="chart" style="height: 300px" /></div>
      </div>
    </template>

    <template v-else>
      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ reportTitle }}</div>
          <span class="muted xs">{{ $t('reports.realtimeNote') }}</span>
        </div>
        <div class="card-body tight">
          <el-table
            :data="displayRows"
            v-loading="loading"
            class="report-tbl"
            :empty-text="$t('reports.noStatData')"
            :row-class-name="rowClass"
            style="width: 100%"
          >
            <el-table-column :label="dimLabel" min-width="180">
              <template #default="{ row }">
                <div v-if="row.key === '__total__'" class="strong">{{ $t('reports.total') }}</div>
                <template v-else>
                  <div class="strong">{{ rowName(row) }}</div>
                  <div class="muted xs">{{ subLabel(row) }}</div>
                </template>
              </template>
            </el-table-column>
            <el-table-column :label="$t('reports.metric.taskRate')" min-width="110" align="right">
              <template #default="{ row }">
                <span class="strong">{{ pct(row.task_rate) }}</span>
                <div class="muted xs">{{ row.task_done || 0 }} / {{ row.task_due || 0 }}</div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.missed')" width="100" align="right">
              <template #default="{ row }">{{ row.missed || 0 }}</template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.incidents')" min-width="140" align="right">
              <template #default="{ row }">
                <span class="strong">{{ row.inc_total || 0 }}</span>
                <div class="muted xs">
                  P1 {{ row.inc_p1 || 0 }} · P2 {{ row.inc_p2 || 0 }} · P3 {{ row.inc_p3 || 0 }} · P4 {{ row.inc_p4 || 0 }}
                </div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.avgResponse')" width="100" align="right">
              <template #default="{ row }">{{ minutes(row.avg_response) }}</template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.avgResolve')" width="100" align="right">
              <template #default="{ row }">{{ minutes(row.avg_close) }}</template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.duty')" min-width="200" align="right">
              <template #default="{ row }">
                <template v-if="state.tab === 'project'">
                  <span class="muted">—</span>
                </template>
                <template v-else>
                  <span class="strong">{{ row.actual_duty || 0 }} / {{ row.expected_duty || 0 }}</span>
                  <div class="muted xs">
                    {{ $t('reports.dutyDetail', { rate: pct(row.duty_rate), leave: row.leave_days || 0, backup: row.backup_days || 0, vacancy: row.vacancy_days || 0 }) }}
                  </div>
                </template>
              </template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.impRate')" min-width="120" align="right">
              <template #default="{ row }">
                <span class="strong">{{ pct(row.imp_rate) }}</span>
                <div class="muted xs">{{ row.imp_done || 0 }} / {{ row.imp_total || 0 }}</div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div class="card mt">
        <div class="card-head">
          <div class="card-title">{{ $t('reports.caliberTitle') }} <span class="muted xs">{{ $t('reports.caliberSubtitle') }}</span></div>
        </div>
        <div class="card-body">
          <el-table :data="caliberRows" style="width: 100%">
            <el-table-column :label="$t('reports.col.metric')" width="150">
              <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
            </el-table-column>
            <el-table-column prop="rule" :label="$t('reports.col.rule')" min-width="260">
              <template #default="{ row }"><span class="small">{{ row.rule }}</span></template>
            </el-table-column>
            <el-table-column :label="$t('reports.col.process')" width="260" align="right">
              <template #default="{ row }"><span class="mono small">{{ row.process }}</span></template>
            </el-table-column>
          </el-table>
          <div class="hint mt">
            {{ $t('reports.settlementNote') }}
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import * as echarts from 'echarts'
import dayjs from 'dayjs'
import { useI18n } from 'vue-i18n'
import { analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { pct, roleLabel } from '@/utils/format'

const { t } = useI18n()
const meta = useMetaStore()

const TABS = computed(() => [
  { value: 'staff', label: t('reports.tabStaff') },
  { value: 'project', label: t('reports.tabProject') },
  { value: 'time', label: t('reports.tabTime') },
  { value: 'trend', label: t('reports.tabTrend') }
])

const RANGE_OPTIONS = computed(() => [
  { value: '7', label: t('reports.range7') },
  { value: '30', label: t('reports.range30') },
  { value: '90', label: t('reports.range90') },
  { value: 'month', label: t('reports.rangeMonth') },
  { value: 'quarter', label: t('reports.rangeQuarter') },
  { value: 'year', label: t('reports.rangeYear') }
])

const state = reactive({
  tab: 'staff',
  staffId: 'all',
  projectId: '',
  rangeKey: '30',
  granularity: 'month',
  periods: 6
})

// 人员筛选候选：排除管理员账号（管理员不参与统计报表）
const staffOptions = computed(() => meta.users.filter((u) => u.role !== 'admin'))

const rawRows = ref<any[]>([])
const apiSummary = ref<any>(null)
const trend = ref<any[]>([])
const statMeta = ref<any>(null)
const loading = ref(false)

const rateChartRef = ref<HTMLDivElement | null>(null)
const countChartRef = ref<HTMLDivElement | null>(null)
let rateChart: any = null
let countChart: any = null

const DIM_LABEL: Record<string, string> = { staff: 'reports.dimStaff', project: 'reports.dimProject', time: 'reports.dimPeriod' }
const REPORT_TITLE: Record<string, string> = { staff: 'reports.titleStaff', project: 'reports.titleProject', time: 'reports.titleTime' }

const dimLabel = computed(() => t(DIM_LABEL[state.tab] || 'reports.dimStaff'))
const reportTitle = computed(() => t(REPORT_TITLE[state.tab] || 'reports.report'))

const selectedProjectName = computed(() =>
  state.projectId ? meta.project(state.projectId)?.name || state.projectId : t('reports.allProjects')
)

function rangeOf(key: string) {
  const now = dayjs()
  if (key === '7') return { from: now.subtract(6, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.range7') }
  if (key === '30') return { from: now.subtract(29, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.range30') }
  if (key === '90') return { from: now.subtract(89, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.range90') }
  if (key === 'month') return { from: now.startOf('month').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.rangeMonth') }
  if (key === 'quarter') {
    const startMonth = Math.floor(now.month() / 3) * 3
    return { from: now.month(startMonth).startOf('month').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.rangeQuarter') }
  }
  return { from: now.startOf('year').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: t('reports.rangeYear') }
}

function timeRange() {
  const to = dayjs().format('YYYY-MM-DD')
  let start = dayjs().startOf('month')
  if (state.granularity === 'quarter') {
    start = start.month(Math.floor(start.month() / 3) * 3)
    start = start.subtract((state.periods - 1) * 3, 'month')
  } else if (state.granularity === 'year') {
    start = start.startOf('year').subtract(state.periods - 1, 'year')
  } else {
    start = start.subtract(state.periods - 1, 'month')
  }
  const from = start.format('YYYY-MM-DD')
  return {
    from,
    to,
    label: state.granularity === 'month' ? t('reports.byMonth') : state.granularity === 'quarter' ? t('reports.byQuarter') : t('reports.byYear')
  }
}

const currentRange = computed(() => (state.tab === 'time' ? timeRange() : rangeOf(state.rangeKey)))

const rangeHint = computed(() => {
  if (state.tab === 'trend') {
    return t('reports.trendRangeHint')
  }
  const r = rangeOf(state.rangeKey)
  return t('reports.rangeHint', { from: r.from, to: r.to, label: r.label })
})

const rows = computed(() => {
  if (state.tab === 'staff' && state.staffId !== 'all') {
    return rawRows.value.filter((r) => r.key === state.staffId)
  }
  if (state.tab === 'project' && state.projectId) {
    return rawRows.value.filter((r) => r.key === state.projectId)
  }
  return rawRows.value
})

const summaryRow = computed(() => {
  if (state.tab === 'staff' && state.staffId !== 'all') {
    return rawRows.value.find((r) => r.key === state.staffId) || apiSummary.value
  }
  if (state.tab === 'project' && state.projectId) {
    return rawRows.value.find((r) => r.key === state.projectId) || apiSummary.value
  }
  return apiSummary.value
})

const displayRows = computed(() => {
  const list = [...rows.value]
  if (summaryRow.value) {
    list.push({ ...summaryRow.value, key: '__total__', name: t('reports.total') })
  }
  return list
})

const caliberRows = computed(() => {
  const s = summaryRow.value || {}
  return [
    {
      name: t('reports.metric.taskRate'),
      rule: t('reports.rule.taskRate'),
      process: `${s.task_done || 0} ÷ ${s.task_due || 0} = ${s.task_rate == null ? '—' : `${s.task_rate}%`}`
    },
    {
      name: t('reports.caliberName.missed'),
      rule: t('reports.rule.missed'),
      process: `${s.missed || 0} ${t('reports.unitItem')}`
    },
    {
      name: t('reports.caliberName.incident'),
      rule: t('reports.rule.incident'),
      process: t('reports.caliberIncidentProcess', {
        total: s.inc_total || 0,
        p1: s.inc_p1 || 0,
        p2: s.inc_p2 || 0,
        p3: s.inc_p3 || 0,
        p4: s.inc_p4 || 0
      })
    },
    {
      name: t('reports.caliberName.avgResponse'),
      rule: t('reports.rule.avgResponse'),
      process: s.avg_response == null ? '—' : t('reports.minutes', { v: s.avg_response })
    },
    {
      name: t('reports.caliberName.avgResolve'),
      rule: t('reports.rule.avgResolve'),
      process: s.avg_close == null ? '—' : t('reports.minutes', { v: s.avg_close })
    },
    {
      name: t('reports.caliberName.duty'),
      rule: t('reports.rule.duty'),
      process: t('reports.caliberDutyProcess', {
        expected: s.expected_duty || 0,
        actual: s.actual_duty || 0,
        leave: s.leave_days || 0,
        backup: s.backup_days || 0,
        vacancy: s.vacancy_days || 0,
        rate: s.duty_rate == null ? '—' : `${s.duty_rate}%`
      })
    },
    {
      name: t('reports.col.impRate'),
      rule: t('reports.rule.impRate'),
      process: `${s.imp_done || 0} ÷ ${s.imp_total || 0} = ${s.imp_rate == null ? '—' : `${s.imp_rate}%`}`
    }
  ]
})

const trendScope = computed(() => {
  if (state.staffId !== 'all') {
    const u = meta.user(state.staffId)
    return u ? u.name : t('reports.dimStaff')
  }
  return state.projectId ? selectedProjectName.value : t('reports.allStaffShort')
})

const trendHint = computed(() => t('reports.trendHint'))

const minutes = (v?: number | null) => (v === null || v === undefined ? '—' : t('reports.minutes', { v }))

const round1 = (v: number) => Math.round(v * 10) / 10
const rate = (n: number, d: number) => (d > 0 ? round1((n / d) * 100) : null)

function rowName(row: any) {
  if (state.tab === 'staff') return meta.user(row.key)?.name || row.name || row.key
  if (state.tab === 'project') return meta.project(row.key)?.name || row.name || row.key
  return periodLabel(row.key)
}

function subLabel(row: any) {
  if (state.tab === 'staff') {
    const u = meta.user(row.key)
    if (!u) return row.key
    const role = roleLabel(u.role)
    return u.team ? `${u.team} · ${role}` : `${u.emp_no || ''} ${role}`.trim()
  }
  if (state.tab === 'project') {
    return meta.project(row.key)?.code || row.key
  }
  return row._range || periodRangeText(row.key, state.granularity)
}

function periodLabel(key: string) {
  if (state.granularity === 'quarter') {
    const [y, q] = key.split('-Q')
    return t('reports.periodQuarter', { year: y, q })
  }
  if (state.granularity === 'year') return t('reports.periodYear', { year: key })
  const [y, m] = key.split('-')
  return t('reports.periodMonth', { year: y, month: Number(m) })
}

function rowClass({ row }: { row: any }) {
  return row.key === '__total__' ? 'total-row' : ''
}

function periodKeyOf(monthKey: string) {
  const d = dayjs(`${monthKey}-01`)
  if (state.granularity === 'quarter') {
    const q = Math.floor(d.month() / 3) + 1
    return `${d.year()}-Q${q}`
  }
  if (state.granularity === 'year') return String(d.year())
  return monthKey
}

function periodRangeText(key: string, granularity: string) {
  if (granularity === 'month') {
    const d = dayjs(`${key}-01`)
    return `${d.format('YYYY-MM-DD')} ~ ${d.endOf('month').format('YYYY-MM-DD')}`
  }
  if (granularity === 'quarter') {
    const [y, qStr] = key.split('-Q')
    const q = Number(qStr)
    const start = dayjs(`${y}-01-01`).month((q - 1) * 3)
    return `${start.format('YYYY-MM-DD')} ~ ${start.add(2, 'month').endOf('month').format('YYYY-MM-DD')}`
  }
  return `${key}-01-01 ~ ${key}-12-31`
}

function emptyAgg(key: string) {
  return {
    key,
    name: key,
    _range: periodRangeText(key, state.granularity),
    task_due: 0,
    task_done: 0,
    missed: 0,
    inc_total: 0,
    inc_p1: 0,
    inc_p2: 0,
    inc_p3: 0,
    inc_p4: 0,
    expected_duty: 0,
    actual_duty: 0,
    leave_days: 0,
    backup_days: 0,
    vacancy_days: 0,
    imp_total: 0,
    imp_done: 0,
    ops_inc: 0,
    _respSum: 0,
    _respW: 0,
    _respRateSum: 0,
    _respRateW: 0,
    _closeSum: 0,
    _closeW: 0
  }
}

function aggregateTime(monthly: any[]) {
  const map = new Map<string, any>()
  monthly.forEach((r) => {
    const key = periodKeyOf(r.key)
    let a = map.get(key)
    if (!a) {
      a = emptyAgg(key)
      map.set(key, a)
    }
    a.task_due += r.task_due || 0
    a.task_done += r.task_done || 0
    a.missed += r.missed || 0
    a.inc_total += r.inc_total || 0
    a.inc_p1 += r.inc_p1 || 0
    a.inc_p2 += r.inc_p2 || 0
    a.inc_p3 += r.inc_p3 || 0
    a.inc_p4 += r.inc_p4 || 0
    a.expected_duty += r.expected_duty || 0
    a.actual_duty += r.actual_duty || 0
    a.leave_days += r.leave_days || 0
    a.backup_days += r.backup_days || 0
    a.vacancy_days += r.vacancy_days || 0
    a.imp_total += r.imp_total || 0
    a.imp_done += r.imp_done || 0
    a.ops_inc += r.ops_inc || 0
    const w = r.inc_total > 0 ? r.inc_total : 1
    if (r.avg_response != null) {
      a._respSum += r.avg_response * w
      a._respW += w
    }
    if (r.resp_rate != null) {
      a._respRateSum += r.resp_rate * w
      a._respRateW += w
    }
    if (r.avg_close != null) {
      a._closeSum += r.avg_close * w
      a._closeW += w
    }
  })
  return [...map.values()]
    .map((a) => {
      const row = { ...a }
      row.task_rate = rate(row.task_done, row.task_due)
      row.duty_rate = rate(row.actual_duty, row.expected_duty)
      row.imp_rate = rate(row.imp_done, row.imp_total)
      row.avg_response = a._respW ? round1(a._respSum / a._respW) : null
      row.resp_rate = a._respRateW ? round1(a._respRateSum / a._respRateW) : null
      row.avg_close = a._closeW ? round1(a._closeSum / a._closeW) : null
      delete row._respSum
      delete row._respW
      delete row._respRateSum
      delete row._respRateW
      delete row._closeSum
      delete row._closeW
      return row
    })
    .sort((x, y) => y.key.localeCompare(x.key))
}

async function load() {
  if (state.tab === 'trend') {
    await loadTrend()
    return
  }
  loading.value = true
  try {
    const { from, to } = currentRange.value
    const res = await analyticsApi.report({
      dim: state.tab,
      from,
      to,
      project_id: state.projectId
    })
    const list = res?.rows || []
    rawRows.value = state.tab === 'time' ? aggregateTime(list) : list
    apiSummary.value = res?.summary || null
  } finally {
    loading.value = false
  }
}

async function loadTrend() {
  loading.value = true
  try {
    const to = dayjs().subtract(1, 'day').format('YYYY-MM-DD')
    const from = dayjs(to).subtract(29, 'day').format('YYYY-MM-DD')
    trend.value = (await analyticsApi.trend({ from, to, project_id: state.projectId })) || []
    await renderTrendCharts()
  } finally {
    loading.value = false
  }
}

async function loadStatMeta() {
  try {
    statMeta.value = await analyticsApi.statMeta()
  } catch {
    // 结算概况失败不阻塞页面
  }
}

async function switchTab(value: string) {
  state.tab = value
  disposeCharts()
  await load()
}

async function renderTrendCharts() {
  if (state.tab !== 'trend') return
  await nextTick()
  const labels = trend.value.map((p: any) => dayjs(p.date).format('MM-DD'))

  if (rateChartRef.value) {
    if (!rateChart) rateChart = echarts.init(rateChartRef.value)
    rateChart.setOption(
      {
        tooltip: { trigger: 'axis' },
        legend: { top: 0, data: [t('reports.metric.taskRate'), t('reports.metric.attendanceRate'), t('reports.metric.responseRateFull')] },
        grid: { left: 48, right: 24, top: 46, bottom: 36 },
        xAxis: { type: 'category', data: labels, axisLabel: { color: '#7b8499' } },
        yAxis: { type: 'value', min: 0, max: 100, axisLabel: { formatter: '{value}%' }, splitLine: { lineStyle: { color: '#eef1f7' } } },
        series: [
          { name: t('reports.metric.taskRate'), type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#2563eb' }, data: trend.value.map((p: any) => p.task_rate) },
          { name: t('reports.metric.attendanceRate'), type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#16a34a' }, data: trend.value.map((p: any) => p.duty_rate) },
          { name: t('reports.metric.responseRateFull'), type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#d97706' }, data: trend.value.map((p: any) => p.resp_rate) }
        ]
      },
      true
    )
  }

  if (countChartRef.value) {
    if (!countChart) countChart = echarts.init(countChartRef.value)
    countChart.setOption(
      {
        tooltip: { trigger: 'axis' },
        legend: { top: 0, data: [t('reports.chartIncidents'), t('reports.chartMissed')] },
        grid: { left: 44, right: 24, top: 46, bottom: 36 },
        xAxis: { type: 'category', data: labels, axisLabel: { color: '#7b8499' } },
        yAxis: { type: 'value', minInterval: 1, splitLine: { lineStyle: { color: '#eef1f7' } } },
        series: [
          { name: t('reports.chartIncidents'), type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#dc2626' }, data: trend.value.map((p: any) => p.inc_total) },
          { name: t('reports.chartMissed'), type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#7c3aed' }, data: trend.value.map((p: any) => p.missed) }
        ]
      },
      true
    )
  }
}

function disposeCharts() {
  rateChart?.dispose()
  rateChart = null
  countChart?.dispose()
  countChart = null
}

function onResize() {
  rateChart?.resize()
  countChart?.resize()
}

function printPage() {
  window.print()
}

onMounted(async () => {
  window.addEventListener('resize', onResize)
  await Promise.all([loadStatMeta(), load()])
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  disposeCharts()
})
</script>
