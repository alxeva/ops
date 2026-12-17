<template>
  <div class="page">
    <div class="mb">
      <div class="row wrap" style="align-items: center; gap: 10px">
        <div class="tabs" style="border: none; margin: 0">
          <div class="tab" :class="{ active: periodType === 'month' }" @click="switchPeriodType('month')">{{ $t('reports.ptMonth') }}</div>
          <div class="tab" :class="{ active: periodType === 'quarter' }" @click="switchPeriodType('quarter')">{{ $t('reports.ptQuarter') }}</div>
          <div class="tab" :class="{ active: periodType === 'year' }" @click="switchPeriodType('year')">{{ $t('reports.ptYear') }}</div>
        </div>
        <div class="spacer"></div>
        <button class="btn sm" @click="printPage">{{ $t('reports.printExportPdf') }}</button>
      </div>
      <div class="row wrap" style="margin-top: 10px; gap: 12px; align-items: center">
        <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
          <span class="muted small">{{ $t('reports.period') }}</span>
          <select v-model="period" class="select sm" style="width: 150px" @change="reloadAll">
            <option v-for="p in periodOptions" :key="p" :value="p">{{ periodLabel(p) }}</option>
          </select>
        </div>
        <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
          <span class="muted small">{{ $t('reports.project') }}</span>
          <select v-model="projectId" class="select sm" style="width: 150px" @change="reloadAll">
            <option value="">{{ $t('reports.allProjects') }}</option>
            <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
          </select>
        </div>
        <span class="hint">{{ periodRange }}</span>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">{{ $t('reports.weightConfigTitle') }}</div>
        <div class="row">
          <span class="badge gray">{{ $t('reports.weightSum', { sum: weightSum }) }}</span>
          <button v-if="auth.isManager" class="btn sm primary" @click="openWeights">{{ $t('reports.adjustWeights') }}</button>
          <span v-else class="badge amber">{{ $t('reports.managerOnly') }}</span>
        </div>
      </div>
      <div class="card-body">
        <div class="row wrap" style="gap: 8px">
          <span v-for="item in WEIGHT_ITEMS" :key="item.key" class="badge blue">{{ item.label }} {{ weightOf(item.key) }}</span>
        </div>
        <div class="hint mt-s">{{ $t('reports.weightHint') }}</div>
      </div>
      <div class="card-foot">
        {{ $t('reports.formulaFoot') }}
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">
          {{ $t('reports.kpiTrendTitle') }}<span class="muted xs">{{ $t('reports.trendPeriodsLabel', { n: trendPeriods, scope: trendScope }) }}</span>
        </div>
        <div class="row">
          <span class="badge" :class="pendingRanges ? 'amber' : 'green'">
            {{ pendingRanges ? $t('reports.pendingRanges', { n: pendingRanges }) : $t('reports.jobsOk') }}
          </span>
          <span class="badge green">{{ $t('reports.recalcBadge') }}</span>
          <span class="muted xs">{{ $t('reports.latestSettledPrefix') }} <span :class="{ nil: (statMeta?.last_settled || '—') === '—' }">{{ statMeta?.last_settled || '—' }}</span></span>
        </div>
      </div>
      <div class="card-body">
        <div class="row wrap" style="gap: 8px; align-items: center; margin-bottom: 8px">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('reports.staff') }}</span>
            <select v-model="trendStaff" class="select sm" style="width: 150px" @change="loadTrend">
              <option value="all">{{ $t('reports.allStaffAvg') }}</option>
              <option v-for="u in staffOptions" :key="u.id" :value="String(u.id)">{{ u.name }}</option>
            </select>
          </div>
          <span class="hint">{{ $t('reports.trendStaffHint') }}</span>
        </div>
        <div style="position: relative; height: 300px">
          <div ref="kpiTrendChartRef" class="chart" style="height: 300px" />
          <div
            v-if="!trend.length"
            class="empty"
            style="position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; background: #fff"
          >
            {{ $t('reports.noTrendData') }}
          </div>
        </div>
        <div class="hint mt-s">
          {{ $t('reports.trendFoot') }}
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('reports.staffKpiTitle', { period: periodLabel(period) }) }}</div>
        <div class="row">
          <span class="badge green">{{ $t('reports.scheduledStat') }}</span>
          <span class="muted xs">{{ $t('reports.sortHint') }}</span>
        </div>
      </div>
      <div class="card-body tight">
        <el-table
          :data="kpi?.rows || []"
          v-loading="loading"
          :empty-text="$t('reports.noKpiData')"
          @row-click="openDetail"
          style="width: 100%"
        >
          <el-table-column :label="$t('reports.col.rank')" width="60" align="center">
            <template #default="{ $index }"><span class="muted">{{ $index + 1 }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.person')" min-width="150">
            <template #default="{ row }">
              <div class="strong"><span :class="{ nil: (row.user?.name || '—') === '—' }">{{ row.user?.name || '—' }}</span></div>
              <div class="muted xs">{{ row.user?.team || $t('reports.ungrouped') }} · <span :class="{ nil: roleLabel(row.user?.role) === '—' }">{{ roleLabel(row.user?.role) }}</span></div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>{{ $t('reports.metric.taskRate') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.weightOf', { w: weightOf('task_rate') }) }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.task_rate) }}</span>
              <div class="muted xs">{{ row.raw?.task_done || 0 }}/{{ row.raw?.task_due || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>{{ $t('reports.metric.missRate') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.weightOf', { w: weightOf('miss_rate') }) }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.miss_rate) }}</span>
              <div class="muted xs">{{ row.raw?.missed || 0 }} {{ $t('reports.unitItem') }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>{{ $t('reports.metric.responseRate') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.weightOf', { w: weightOf('response_rate') }) }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.response_rate) }}</span>
              <div class="muted xs">{{ row.raw?.resp_ok || 0 }}/{{ row.raw?.resp_n || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>{{ $t('reports.metric.improvementRate') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.weightOf', { w: weightOf('improvement_rate') }) }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.improvement_rate) }}</span>
              <div class="muted xs">{{ row.raw?.imp_done || 0 }}/{{ row.raw?.imp_total || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>{{ $t('reports.metric.attendanceRate') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.weightOf', { w: weightOf('attendance_rate') }) }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.attendance_rate) }}</span>
              <div class="muted xs">{{ row.raw?.actual || 0 }}/{{ row.raw?.expected || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="150" align="right">
            <template #header>{{ $t('reports.col.bonus') }}<br /><span class="muted xs" style="font-weight: 400">{{ $t('reports.bonusSub') }} · {{ $t('reports.weightOf', { w: weightOf('bonus_weight') + '%' }) }}</span></template>
            <template #default="{ row }">
              <span class="strong" style="color: #15803d">+{{ num(row.bonus) }}</span>
              <div class="muted xs">{{ contributionSummary(row) }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.totalScore')" width="96" align="right">
            <template #default="{ row }">
              <span class="kpi-score" :class="scoreClass(row.total_score)">{{ num(row.total_score) }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-foot">
        {{ $t('reports.dataSourceFoot') }}
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('reports.sourceTitle') }}</div>
      </div>
      <div class="card-body">
        <el-table :data="sourceRows" style="width: 100%">
          <el-table-column :label="$t('reports.col.metric')" width="150">
            <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.source')" min-width="280">
            <template #default="{ row }"><span class="small">{{ row.source }}</span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="weightsVisible" :title="$t('reports.weightDialogTitle')" width="640px">
      <div class="hint mb">{{ $t('reports.weightDialogHint') }}</div>
      <div v-for="item in WEIGHT_ITEMS" :key="item.key" class="weight-item mb">
        <div class="row" style="justify-content: space-between; align-items: center">
          <span class="strong small">{{ item.label }}</span>
          <span class="strong small">{{ weightDraft[item.key] }}</span>
        </div>
        <el-slider v-model="weightDraft[item.key]" :min="0" :max="100" :step="1" style="margin: 4px 2px 0" />
        <div class="muted xs" style="line-height: 1.5; margin-top: 4px">{{ item.source }}</div>
      </div>
      <div class="row" style="justify-content: space-between; margin-top: 6px">
        <span class="badge" :class="draftSum === 100 ? 'gray' : 'red'">{{ $t('reports.weightSum', { sum: draftSum }) }}</span>
        <span class="muted xs">{{ $t('reports.normalizeHint') }}</span>
      </div>
      <template #footer>
        <button class="btn" @click="weightsVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn" @click="resetWeights">{{ $t('reports.resetDefaults') }}</button>
        <button class="btn primary" :disabled="weightInvalid || weightSaving" @click="saveWeights">{{ $t('reports.saveWeights') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" :title="detailTitle" width="860px">
      <template v-if="detailRow">
        <div class="row mb" style="align-items: center; gap: 8px">
          <span class="kpi-score" :class="scoreClass(detailRow.total_score)" style="font-size: 24px">
            {{ num(detailRow.total_score) }}
          </span>
          <span class="hint">
            {{ $t('reports.detailScoreLine', { period: periodLabel(period), base: num(baseScore), bonus: num(detailRow.bonus) }) }}
          </span>
        </div>
        <el-table :data="detailItems" style="width: 100%">
          <el-table-column :label="$t('reports.col.metric')" min-width="120">
            <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.rawData')" min-width="220" align="right">
            <template #default="{ row }"><span class="small" :style="row.isBonus ? { whiteSpace: 'pre-line' } : undefined">{{ row.raw }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.score')" width="96" align="right">
            <template #default="{ row }">
              <span :style="row.isBonus ? { color: '#15803d' } : undefined">{{ row.isBonus ? '+' + num(row.score) : num(row.score) }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.weight')" width="72" align="right">
            <template #default="{ row }"><span>{{ row.isBonus ? row.weight + '%' : row.weight }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('reports.col.weighted')" width="90" align="right">
            <template #default="{ row }">
              <span :style="row.isBonus ? { color: '#15803d' } : undefined">{{ row.isBonus ? '+' + num(row.weighted) : num(row.weighted) }}</span>
            </template>
          </el-table-column>
        </el-table>
        <div class="hint mt">
          {{ $t('reports.detailFormulaHead', { used: weightsUsed }) }}
          <template v-for="(it, idx) in scoredItems" :key="it.key">{{ idx ? ' + ' : '' }}{{ num(it.score) }}×{{ it.weight }}</template>
          {{ $t('reports.detailFormulaTail', { used: weightsUsed, base: num(baseScore), bonusRaw: num(bonusItem?.score), bonusWeight: bonusWeightFactor, bonus: num(detailRow.bonus) }) }}<span class="strong">{{ num(detailRow.total_score) }}</span>{{ $t('reports.detailFormulaEnd') }}
        </div>
        <div class="hint mt-s">
          {{ $t('reports.sharedWeightHint') }}
        </div>
        <div class="hint mt-s">
          {{ $t('reports.checkEntryHint') }}
        </div>
      </template>
      <template #footer>
        <button class="btn" @click="detailVisible = false">{{ $t('common.close') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import * as echarts from 'echarts'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { adminApi, analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { roleLabel } from '@/utils/format'

const { t } = useI18n()
const meta = useMetaStore()
const auth = useAuthStore()

const WEIGHT_ITEMS = computed(() => [
  {
    key: 'task_rate',
    label: t('reports.metric.taskRate'),
    source: t('reports.src.taskRate')
  },
  {
    key: 'miss_rate',
    label: t('reports.metric.missRate'),
    source: t('reports.src.missRate')
  },
  {
    key: 'response_rate',
    label: t('reports.metric.responseRateFull'),
    source: t('reports.src.responseRate')
  },
  {
    key: 'improvement_rate',
    label: t('reports.metric.improvementRate'),
    source: t('reports.src.improvementRate')
  },
  {
    key: 'attendance_rate',
    label: t('reports.metric.attendanceRate'),
    source: t('reports.src.attendanceRate')
  },
  {
    key: 'bonus_weight',
    label: t('reports.metric.contributionBonus'),
    source: t('reports.src.bonusWeight')
  }
])

const DEFAULT_WEIGHTS = { task_rate: 30, miss_rate: 20, response_rate: 20, improvement_rate: 15, attendance_rate: 15, bonus_weight: 100 }

const pad = (n: number) => String(n).padStart(2, '0')
const defaultPeriod = (type: string) => {
  const d = new Date()
  if (type === 'quarter') return `${d.getFullYear()}-Q${Math.floor(d.getMonth() / 3) + 1}`
  if (type === 'year') return String(d.getFullYear())
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`
}

const periodType = ref('month')
const period = ref(defaultPeriod('month'))
const projectId = ref('')
const kpi = ref<any>(null)
const loading = ref(false)
const statMeta = ref<any>(null)

const periodLabel = (value: string) => {
  if (!value) return '—'
  if (value.includes('-Q')) {
    const [y, q] = value.split('-Q')
    return t('reports.periodQuarter', { year: y, q })
  }
  if (value.includes('-')) {
    const [y, m] = value.split('-')
    return t('reports.periodMonth', { year: y, month: Number(m) })
  }
  return t('reports.periodYear', { year: value })
}

const periodOptions = computed(() => {
  const d = new Date()
  const out: string[] = []
  if (periodType.value === 'month') {
    let y = d.getFullYear()
    let m = d.getMonth() + 1
    for (let i = 0; i < 12; i++) {
      out.push(`${y}-${pad(m)}`)
      m--
      if (m === 0) {
        m = 12
        y--
      }
    }
  } else if (periodType.value === 'quarter') {
    let y = d.getFullYear()
    let q = Math.floor(d.getMonth() / 3) + 1
    for (let i = 0; i < 12; i++) {
      out.push(`${y}-Q${q}`)
      q--
      if (q === 0) {
        q = 4
        y--
      }
    }
  } else {
    const y = d.getFullYear()
    for (let i = 0; i < 3; i++) out.push(String(y - i))
  }
  return out
})

const weights = computed(() => kpi.value?.weights || DEFAULT_WEIGHTS)
const weightOf = (key: string) => weights.value?.[key] ?? 0
const weightSum = computed(() => WEIGHT_ITEMS.value.slice(0, 5).reduce((sum, item) => sum + Number(weights.value?.[item.key] || 0), 0))
const pendingRanges = computed(() => Number(statMeta.value?.pending_ranges || 0))

const num = (v: any) => {
  if (v === null || v === undefined || v === '') return '—'
  const n = Number(v)
  return Number.isFinite(n) ? Math.round(n * 10) / 10 : v
}
const contributionSummary = (row: any) => {
  const raw = row?.raw || {}
  return t('reports.contributionShort', {
    knowledge: raw.knowledge_count || 0,
    task: raw.task_reg_count || 0,
    incident: raw.incident_reg_count || 0,
    improvement: raw.improvement_adopted_count || 0
  })
}
const scoreClass = (v: any) => {
  const n = Number(v)
  if (!Number.isFinite(n) || v === null || v === undefined) return ''
  if (n >= 90) return 'good'
  if (n >= 75) return 'mid'
  return 'bad'
}

const periodRange = computed(() =>
  kpi.value?.period_start && kpi.value?.period_end ? `${kpi.value.period_start} ~ ${kpi.value.period_end}` : '—'
)

const trendStaff = ref('all')
const trend = ref<any[]>([])
const trendPeriods = computed(() => (periodType.value === 'year' ? 3 : 12))
const staffOptions = computed(() => meta.users.filter((u) => u.role !== 'admin'))
const kpiTrendChartRef = ref<HTMLDivElement | null>(null)
let kpiTrendChart: any = null

const trendScope = computed(() => {
  if (trendStaff.value === 'all') return t('reports.allProjectAvg')
  const u = meta.user(trendStaff.value)
  return u ? `${u.name} · ${u.team || t('reports.ungrouped')}` : t('reports.dimStaff')
})

const sourceRows = computed(() => [
  { name: t('reports.metric.taskRate'), source: WEIGHT_ITEMS.value[0].source },
  { name: t('reports.metric.missRate'), source: WEIGHT_ITEMS.value[1].source },
  { name: t('reports.metric.responseRate'), source: WEIGHT_ITEMS.value[2].source },
  { name: t('reports.metric.improvementRate'), source: WEIGHT_ITEMS.value[3].source },
  { name: t('reports.metric.attendanceRate'), source: WEIGHT_ITEMS.value[4].source },
  {
    name: t('reports.metric.contributionBonus'),
    source: t('reports.src.bonus')
  }
])

const weightsVisible = ref(false)
const weightSaving = ref(false)
const weightDraft = reactive<any>({ ...DEFAULT_WEIGHTS })
const draftSum = computed(() => WEIGHT_ITEMS.value.slice(0, 5).reduce((sum, item) => sum + Number(weightDraft[item.key] || 0), 0))
const weightInvalid = computed(() =>
  WEIGHT_ITEMS.value.some((item) => {
    const raw = weightDraft[item.key]
    if (raw === '' || raw === null || raw === undefined) return true
    const v = Number(raw)
    return !Number.isFinite(v) || v < 0 || v > 100 || !Number.isInteger(v)
  }) || draftSum.value !== 100
)

const detailVisible = ref(false)
const detailRow = ref<any>(null)
const detailTitle = computed(() => t('reports.detailTitle', { name: detailRow.value?.user?.name || t('reports.dimStaff') }))

const detailItems = computed(() => {
  const row = detailRow.value
  if (!row) return []
  const raw = row.raw || {}
  const w = row.weights || weights.value
  const baseItems = [
    {
      key: 'task_rate',
      name: t('reports.metric.taskRate'),
      weight: Number(w?.task_rate || 0),
      score: row.scores?.task_rate,
      raw: t('reports.raw.taskRate', { done: raw.task_done || 0, due: raw.task_due || 0 }),
      isBonus: false
    },
    {
      key: 'miss_rate',
      name: t('reports.metric.missRate'),
      weight: Number(w?.miss_rate || 0),
      score: row.scores?.miss_rate,
      raw: t('reports.raw.missRate', { n: raw.missed || 0 }),
      isBonus: false
    },
    {
      key: 'response_rate',
      name: t('reports.metric.responseRateFull'),
      weight: Number(w?.response_rate || 0),
      score: row.scores?.response_rate,
      raw: t('reports.raw.responseRate', { ok: raw.resp_ok || 0, n: raw.resp_n || 0 }),
      isBonus: false
    },
    {
      key: 'improvement_rate',
      name: t('reports.col.impRate'),
      weight: Number(w?.improvement_rate || 0),
      score: row.scores?.improvement_rate,
      raw: t('reports.raw.improvementRate', { done: raw.imp_done || 0, total: raw.imp_total || 0 }),
      isBonus: false
    },
    {
      key: 'attendance_rate',
      name: t('reports.metric.attendanceRate'),
      weight: Number(w?.attendance_rate || 0),
      score: row.scores?.attendance_rate,
      raw: t('reports.raw.attendanceRate', { expected: raw.expected || 0, actual: raw.actual || 0 }),
      isBonus: false
    }
  ]
  const metricWeightUsed = baseItems
    .filter((it) => it.score != null)
    .reduce((sum, it) => sum + Number(it.weight || 0), 0)
  const items = baseItems.map((it) => ({
    ...it,
    weighted: it.score == null || !metricWeightUsed ? 0 : Math.round((Number(it.score) * it.weight / metricWeightUsed) * 10) / 10
  }))
  const bonus = Number(row.bonus || 0)
  const rawBonus =
    raw.bonus_raw != null
      ? Number(raw.bonus_raw)
      : Number(raw.knowledge_bonus || 0) + Number(raw.task_reg_bonus || 0) + Number(raw.incident_reg_bonus || 0) + Number(raw.improvement_bonus || 0)
  items.push({
    key: 'bonus',
    name: t('reports.metric.contributionBonus'),
    weight: Number(w?.bonus_weight ?? DEFAULT_WEIGHTS.bonus_weight),
    score: rawBonus,
    weighted: bonus,
    raw: t('reports.raw.contributionBonus', {
      knowledge: raw.knowledge_count || 0,
      knowledgeScore: num(raw.knowledge_bonus || 0),
      task: raw.task_reg_count || 0,
      taskScore: num(raw.task_reg_bonus || 0),
      incident: raw.incident_reg_count || 0,
      incidentScore: num(raw.incident_reg_bonus || 0),
      improvement: raw.improvement_adopted_count || 0,
      improvementScore: num(raw.improvement_bonus || 0)
    }),
    isBonus: true
  } as any)
  return items
})

const scoredItems = computed(() => detailItems.value.filter((it) => !it.isBonus && it.score != null))
const bonusItem = computed(() => detailItems.value.find((it) => it.isBonus))
// 贡献加分权重以百分比展示，实际乘数按系数 ÷ 100 生效
const bonusWeightFactor = computed(() => (Number(bonusItem.value?.weight ?? DEFAULT_WEIGHTS.bonus_weight) / 100).toFixed(2))
const weightsUsed = computed(() => scoredItems.value.reduce((sum, it) => sum + Number(it.weight || 0), 0))
const baseScore = computed(() => {
  if (!detailRow.value) return null
  if (!weightsUsed.value) return 0
  const sum = scoredItems.value.reduce((acc, it) => acc + Number(it.score) * Number(it.weight), 0)
  return Math.round((sum / weightsUsed.value) * 10) / 10
})

async function loadKpi() {
  loading.value = true
  try {
    kpi.value = await analyticsApi.kpi({
      period_type: periodType.value,
      period: period.value,
      project_id: projectId.value
    })
  } finally {
    loading.value = false
  }
}

async function loadTrend() {
  try {
    trend.value =
      (await analyticsApi.kpiTrend({
        period_type: periodType.value,
        project_id: projectId.value,
        user_id: trendStaff.value === 'all' ? '' : trendStaff.value,
        periods: trendPeriods.value
      })) || []
    await renderKpiTrend()
  } catch {
    trend.value = []
  }
}

async function renderKpiTrend() {
  await nextTick()
  if (!kpiTrendChartRef.value) return
  if (!kpiTrendChart) kpiTrendChart = echarts.init(kpiTrendChartRef.value)
  kpiTrendChart.setOption(
    {
      tooltip: { trigger: 'axis' },
      legend: { top: 0, data: [t('reports.chartAvgScore'), t('reports.chartAvgBonus')] },
      grid: { left: 46, right: 44, top: 46, bottom: 34 },
      xAxis: { type: 'category', data: trend.value.map((p: any) => p.period), axisLabel: { color: '#7b8499' } },
      yAxis: [
        { type: 'value', min: 0, splitLine: { lineStyle: { color: '#eef1f7' } } },
        { type: 'value', min: 0, splitLine: { show: false } }
      ],
      series: [
        {
          name: t('reports.chartAvgScore'),
          type: 'line',
          smooth: true,
          symbolSize: 7,
          itemStyle: { color: '#2563eb' },
          data: trend.value.map((p: any) => p.total_score)
        },
        {
          name: t('reports.chartAvgBonus'),
          type: 'line',
          smooth: true,
          symbolSize: 6,
          yAxisIndex: 1,
          itemStyle: { color: '#d97706' },
          data: trend.value.map((p: any) => p.bonus)
        }
      ]
    },
    true
  )
  kpiTrendChart.resize()
}

async function loadStatMeta() {
  try {
    statMeta.value = await analyticsApi.statMeta()
  } catch {
    // 结算概况失败不阻塞页面
  }
}

async function reloadAll() {
  await Promise.all([loadKpi(), loadTrend(), loadStatMeta()])
}

function switchPeriodType(type: string) {
  if (periodType.value === type) return
  periodType.value = type
  period.value = defaultPeriod(type)
  reloadAll()
}

function openWeights() {
  const source: any = kpi.value?.weights || DEFAULT_WEIGHTS
  WEIGHT_ITEMS.value.forEach((item) => {
    weightDraft[item.key] = Number(source[item.key] ?? DEFAULT_WEIGHTS[item.key as keyof typeof DEFAULT_WEIGHTS])
  })
  weightsVisible.value = true
}

function resetWeights() {
  Object.assign(weightDraft, DEFAULT_WEIGHTS)
}

async function saveWeights() {
  if (weightInvalid.value) {
    ElMessage.warning(t('reports.weightInvalid'))
    return
  }
  weightSaving.value = true
  try {
    await adminApi.updateWeights({ ...weightDraft })
    ElMessage.success(t('reports.weightsSaved'))
    weightsVisible.value = false
    await reloadAll()
  } finally {
    weightSaving.value = false
  }
}

function openDetail(row: any) {
  if (!row) return
  detailRow.value = row
  detailVisible.value = true
}

function printPage() {
  window.print()
}

function onResize() {
  kpiTrendChart?.resize()
}

onMounted(async () => {
  window.addEventListener('resize', onResize)
  await reloadAll()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  kpiTrendChart?.dispose()
  kpiTrendChart = null
})
</script>
