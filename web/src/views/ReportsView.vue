<template>
  <div class="page">
    <div class="row wrap mb">
      <div class="tabs" style="border: none; margin: 0">
        <div
          v-for="t in TABS"
          :key="t.value"
          class="tab"
          :class="{ active: state.tab === t.value }"
          @click="switchTab(t.value)"
        >
          {{ t.label }}
        </div>
      </div>
      <div class="spacer"></div>
      <button class="btn sm" @click="printPage">打印 / 导出 PDF</button>
    </div>

    <div class="card mb">
      <div class="card-body" style="padding: 9px 12px">
        <div class="row wrap" style="gap: 12px; align-items: center">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
            <span class="muted small">人员</span>
            <select v-model="state.staffId" class="select sm" style="width: 132px" @change="load">
              <option value="all">全部人员</option>
              <option v-for="u in staffOptions" :key="u.id" :value="String(u.id)">{{ u.name }}</option>
            </select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
            <span class="muted small">项目</span>
            <select v-model="state.projectId" class="select sm" style="width: 150px" @change="load">
              <option value="">全部项目</option>
              <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
            </select>
          </div>
          <span v-if="state.tab === 'trend'" class="badge green" style="flex-shrink: 0">增量重算 · 每日对账</span>
          <template v-else-if="state.tab === 'time'">
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">粒度</span>
              <select v-model="state.granularity" class="select sm" style="width: 88px" @change="load">
                <option value="month">月</option>
                <option value="quarter">季度</option>
                <option value="year">年</option>
              </select>
            </div>
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">周期数</span>
              <select v-model.number="state.periods" class="select sm" style="width: 88px" @change="load">
                <option :value="6">近 6 期</option>
                <option :value="12">近 12 期</option>
              </select>
            </div>
          </template>
          <template v-else>
            <div class="inline-form" style="gap: 6px; flex-wrap: nowrap; flex-shrink: 0">
              <span class="muted small">时间范围</span>
              <select v-model="state.rangeKey" class="select sm" style="width: 104px" @change="load">
                <option v-for="o in RANGE_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </div>
          </template>
          <span class="badge purple" style="margin-left: auto">项目：{{ selectedProjectName }}</span>
        </div>
        <div class="hint" style="margin-top: 6px">{{ rangeHint }}</div>
      </div>
    </div>

    <template v-if="state.tab === 'trend'">
      <div class="card mb">
        <div class="card-body" style="padding: 10px 12px">
          <div class="row wrap" style="gap: 10px; align-items: center">
            <span class="badge green">增量重算 · 每日对账</span>
            <span class="small">
              已结算 <span class="strong" :class="{ nil: statMeta?.settled_days == null }">{{ statMeta?.settled_days ?? '—' }}</span> 天 · 最新
              <span class="strong"><span :class="{ nil: (statMeta?.last_settled || '—') === '—' }">{{ statMeta?.last_settled || '—' }}</span></span>
            </span>
            <span class="badge gray">口径版本 <span :class="{ nil: statMeta?.caliber_version == null }">{{ statMeta?.caliber_version ?? '—' }}</span></span>
            <span class="badge blue">范围：{{ trendScope }}</span>
            <span class="muted xs" style="margin-left: auto">历史数据修正后秒级重算，每日再全窗对账</span>
          </div>
          <div class="hint" style="margin-top: 6px">{{ trendHint }}</div>
        </div>
      </div>

      <div class="card mb">
        <div class="card-head">
          <div class="card-title">完成率与出勤率走势<span class="muted xs">近 30 天 · 截至昨日</span></div>
          <span class="muted xs">单位：%</span>
        </div>
        <div class="card-body"><div ref="rateChartRef" class="chart" style="height: 320px" /></div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">故障与漏检走势<span class="muted xs">近 30 天 · 截至昨日</span></div>
          <span class="muted xs">单位：单 / 项</span>
        </div>
        <div class="card-body"><div ref="countChartRef" class="chart" style="height: 300px" /></div>
      </div>
    </template>

    <template v-else>
      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ reportTitle }}</div>
          <span class="muted xs">明细实时计算；走势与历史区间读取定时统计结果</span>
        </div>
        <div class="card-body tight">
          <el-table
            :data="displayRows"
            v-loading="loading"
            class="report-tbl"
            empty-text="所选区间暂无统计数据"
            :row-class-name="rowClass"
            style="width: 100%"
          >
            <el-table-column :label="dimLabel" min-width="180">
              <template #default="{ row }">
                <div v-if="row.key === '__total__'" class="strong">合计</div>
                <template v-else>
                  <div class="strong">{{ rowName(row) }}</div>
                  <div class="muted xs">{{ subLabel(row) }}</div>
                </template>
              </template>
            </el-table-column>
            <el-table-column label="任务完成率" min-width="110" align="right">
              <template #default="{ row }">
                <span class="strong">{{ pct(row.task_rate) }}</span>
                <div class="muted xs">{{ row.task_done || 0 }} / {{ row.task_due || 0 }}</div>
              </template>
            </el-table-column>
            <el-table-column label="检查项漏检" width="100" align="right">
              <template #default="{ row }">{{ row.missed || 0 }}</template>
            </el-table-column>
            <el-table-column label="故障数（P1/P2/P3/P4）" min-width="140" align="right">
              <template #default="{ row }">
                <span class="strong">{{ row.inc_total || 0 }}</span>
                <div class="muted xs">
                  P1 {{ row.inc_p1 || 0 }} · P2 {{ row.inc_p2 || 0 }} · P3 {{ row.inc_p3 || 0 }} · P4 {{ row.inc_p4 || 0 }}
                </div>
              </template>
            </el-table-column>
            <el-table-column label="平均响应" width="100" align="right">
              <template #default="{ row }">{{ minutes(row.avg_response) }}</template>
            </el-table-column>
            <el-table-column label="平均处置" width="100" align="right">
              <template #default="{ row }">{{ minutes(row.avg_close) }}</template>
            </el-table-column>
            <el-table-column label="应到 / 实到（请假 · 顶班 · 空缺）" min-width="200" align="right">
              <template #default="{ row }">
                <template v-if="state.tab === 'project'">
                  <span class="muted">—</span>
                </template>
                <template v-else>
                  <span class="strong">{{ row.actual_duty || 0 }} / {{ row.expected_duty || 0 }}</span>
                  <div class="muted xs">
                    出勤率 {{ pct(row.duty_rate) }} · 请假 {{ row.leave_days || 0 }} · 顶班 {{ row.backup_days || 0 }} · 空缺 {{ row.vacancy_days || 0 }}
                  </div>
                </template>
              </template>
            </el-table-column>
            <el-table-column label="改进项完成率" min-width="120" align="right">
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
          <div class="card-title">口径说明 <span class="muted xs">每个数字怎么算出来的</span></div>
        </div>
        <div class="card-body">
          <el-table :data="caliberRows" style="width: 100%">
            <el-table-column label="指标" width="150">
              <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
            </el-table-column>
            <el-table-column prop="rule" label="计算口径" min-width="260">
              <template #default="{ row }"><span class="small">{{ row.rule }}</span></template>
            </el-table-column>
            <el-table-column label="当前筛选下的计算过程" width="260" align="right">
              <template #default="{ row }"><span class="mono small">{{ row.process }}</span></template>
            </el-table-column>
          </el-table>
          <div class="hint mt">
            结算方式：写操作在同一事务内登记受影响日期，提交后秒级增量重算，每日再以 120 天窗口全量对账兜底；
            任务、当班、请假、故障、改进变化都会触发对应日期重算，走势与历史报表读取结算结果，保证口径一致、可回溯。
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
import { analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { pct, ROLE_LABEL } from '@/utils/format'

const meta = useMetaStore()

const TABS = [
  { value: 'staff', label: '按人员' },
  { value: 'project', label: '按项目' },
  { value: 'time', label: '按时间' },
  { value: 'trend', label: '走势' }
]

const RANGE_OPTIONS = [
  { value: '7', label: '近 7 天' },
  { value: '30', label: '近 30 天' },
  { value: '90', label: '近 90 天' },
  { value: 'month', label: '本月' },
  { value: 'quarter', label: '本季度' },
  { value: 'year', label: '本年' }
]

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

const DIM_LABEL: Record<string, string> = { staff: '人员', project: '项目', time: '周期' }
const REPORT_TITLE: Record<string, string> = { staff: '按人员报表', project: '按项目报表', time: '按时间报表' }

const dimLabel = computed(() => DIM_LABEL[state.tab] || '人员')
const reportTitle = computed(() => REPORT_TITLE[state.tab] || '报表')

const selectedProjectName = computed(() =>
  state.projectId ? meta.project(state.projectId)?.name || state.projectId : '全部项目'
)

function rangeOf(key: string) {
  const now = dayjs()
  if (key === '7') return { from: now.subtract(6, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '近 7 天' }
  if (key === '30') return { from: now.subtract(29, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '近 30 天' }
  if (key === '90') return { from: now.subtract(89, 'day').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '近 90 天' }
  if (key === 'month') return { from: now.startOf('month').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '本月' }
  if (key === 'quarter') {
    const startMonth = Math.floor(now.month() / 3) * 3
    return { from: now.month(startMonth).startOf('month').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '本季度' }
  }
  return { from: now.startOf('year').format('YYYY-MM-DD'), to: now.format('YYYY-MM-DD'), label: '本年' }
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
  return { from, to, label: state.granularity === 'month' ? '按月' : state.granularity === 'quarter' ? '按季度' : '按年' }
}

const currentRange = computed(() => (state.tab === 'time' ? timeRange() : rangeOf(state.rangeKey)))

const rangeHint = computed(() => {
  if (state.tab === 'trend') {
    return '走势展示截至昨日的结算结果（增量重算 + 每日对账），人员与项目筛选同样生效；历史数据修正后自动重算。'
  }
  const r = rangeOf(state.rangeKey)
  return `统计区间：${r.from} ~ ${r.to}（${r.label}）；明细表实时计算，走势与历史区间取统计结果。`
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
    list.push({ ...summaryRow.value, key: '__total__', name: '合计' })
  }
  return list
})

const caliberRows = computed(() => {
  const s = summaryRow.value || {}
  return [
    {
      name: '任务完成率',
      rule: '已完成任务数 ÷ 应完成任务数。任务日期不晚于今天才算“应完成”，未来日期的任务不计入分母。',
      process: `${s.task_done || 0} ÷ ${s.task_due || 0} = ${s.task_rate == null ? '—' : `${s.task_rate}%`}`
    },
    {
      name: '检查项漏检数',
      rule: '统计区间内任务日期已到期、但检查项仍未勾选的数量（跨模板汇总，含计划任务）。',
      process: `${s.missed || 0} 项`
    },
    {
      name: '故障数量与等级分布',
      rule: '按故障单“登记时间”落在区间内计数；等级取登记时填写的 P1-P4。登记人用于人员维度归属。',
      process: `${s.inc_total || 0} 单（P1 ${s.inc_p1 || 0} / P2 ${s.inc_p2 || 0} / P3 ${s.inc_p3 || 0} / P4 ${s.inc_p4 || 0}）`
    },
    {
      name: '平均响应时长',
      rule: '第一条非“登记”时间线记录的时间 − 登记时间，取平均。无任何跟进记录的故障不计入平均，但计入响应达标率的分母。',
      process: s.avg_response == null ? '—' : `${s.avg_response} 分钟`
    },
    {
      name: '平均处置时长',
      rule: '关闭时间 − 登记时间，仅统计已关闭故障。',
      process: s.avg_close == null ? '—' : `${s.avg_close} 分钟`
    },
    {
      name: '实际出勤（应到 / 实到）',
      rule: '应到 = 截至今天的计划班次（含管理员手工换班/取消/加派）；实到 = 实际当班记录（含顶班与加派，请假空缺不计）；出勤率 = 实到 ÷ 应到，上限 100%。请假、顶班、空缺为对照项。项目维度不适用，显示“—”。',
      process: `应到 ${s.expected_duty || 0} 班次 / 实到 ${s.actual_duty || 0} 班次 / 请假 ${s.leave_days || 0} / 顶班 ${s.backup_days || 0} / 空缺 ${s.vacancy_days || 0}，出勤率 ${s.duty_rate == null ? '—' : `${s.duty_rate}%`}`
    },
    {
      name: '改进项完成率',
      rule: '状态为“已验证”或“已关闭”的改进项 ÷ 区间内创建的改进项。',
      process: `${s.imp_done || 0} ÷ ${s.imp_total || 0} = ${s.imp_rate == null ? '—' : `${s.imp_rate}%`}`
    }
  ]
})

const trendScope = computed(() => {
  if (state.staffId !== 'all') {
    const u = meta.user(state.staffId)
    return u ? u.name : '人员'
  }
  return state.projectId ? selectedProjectName.value : '全员'
})

const trendHint = computed(
  () =>
    '走势直接读取已结算的日统计表，不再实时聚合；任务、当班、请假、故障、改进任一项数据被修正，对应日期的统计会自动重算并更新曲线。'
)

const minutes = (v?: number | null) => (v === null || v === undefined ? '—' : `${v} 分钟`)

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
    const role = ROLE_LABEL[u.role] || u.role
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
    return `${y} 年 Q${q} 季度`
  }
  if (state.granularity === 'year') return `${key} 年`
  const [y, m] = key.split('-')
  return `${y} 年 ${Number(m)} 月`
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
        legend: { top: 0, data: ['任务完成率', '实际出勤率', '故障响应达标率'] },
        grid: { left: 48, right: 24, top: 46, bottom: 36 },
        xAxis: { type: 'category', data: labels, axisLabel: { color: '#7b8499' } },
        yAxis: { type: 'value', min: 0, max: 100, axisLabel: { formatter: '{value}%' }, splitLine: { lineStyle: { color: '#eef1f7' } } },
        series: [
          { name: '任务完成率', type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#2563eb' }, data: trend.value.map((p: any) => p.task_rate) },
          { name: '实际出勤率', type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#16a34a' }, data: trend.value.map((p: any) => p.duty_rate) },
          { name: '故障响应达标率', type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#d97706' }, data: trend.value.map((p: any) => p.resp_rate) }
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
        legend: { top: 0, data: ['故障数', '漏检项'] },
        grid: { left: 44, right: 24, top: 46, bottom: 36 },
        xAxis: { type: 'category', data: labels, axisLabel: { color: '#7b8499' } },
        yAxis: { type: 'value', minInterval: 1, splitLine: { lineStyle: { color: '#eef1f7' } } },
        series: [
          { name: '故障数', type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#dc2626' }, data: trend.value.map((p: any) => p.inc_total) },
          { name: '漏检项', type: 'line', smooth: true, connectNulls: true, itemStyle: { color: '#7c3aed' }, data: trend.value.map((p: any) => p.missed) }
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
