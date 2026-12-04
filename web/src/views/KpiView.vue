<template>
  <div class="page">
    <div class="mb">
      <div class="row wrap" style="align-items: center; gap: 10px">
        <div class="tabs" style="border: none; margin: 0">
          <div class="tab" :class="{ active: periodType === 'month' }" @click="switchPeriodType('month')">月度</div>
          <div class="tab" :class="{ active: periodType === 'quarter' }" @click="switchPeriodType('quarter')">季度</div>
          <div class="tab" :class="{ active: periodType === 'year' }" @click="switchPeriodType('year')">年度</div>
        </div>
        <div class="spacer"></div>
        <button class="btn sm" @click="printPage">打印 / 导出 PDF</button>
      </div>
      <div class="row wrap" style="margin-top: 10px; gap: 12px; align-items: center">
        <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
          <span class="muted small">周期</span>
          <select v-model="period" class="select sm" style="width: 150px" @change="reloadAll">
            <option v-for="p in periodOptions" :key="p" :value="p">{{ periodLabel(p) }}</option>
          </select>
        </div>
        <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
          <span class="muted small">项目</span>
          <select v-model="projectId" class="select sm" style="width: 150px" @change="reloadAll">
            <option value="">全部项目</option>
            <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
          </select>
        </div>
        <span class="hint">{{ periodRange }}</span>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">指标权重配置</div>
        <div class="row">
          <span class="badge gray">权重合计 {{ weightSum }}</span>
          <button v-if="auth.isManager" class="btn sm primary" @click="openWeights">调整权重</button>
          <span v-else class="badge amber">仅主管/管理员可调整</span>
        </div>
      </div>
      <div class="card-body">
        <div class="row wrap" style="gap: 8px">
          <span v-for="item in WEIGHT_ITEMS" :key="item.key" class="badge blue">{{ item.label }} {{ weightOf(item.key) }}</span>
        </div>
        <div class="hint mt-s">权重由具备管理权限的角色在弹窗中统一调整并保存，普通值班员只读；保存后人员 KPI 与表头权重同步生效。</div>
      </div>
      <div class="card-foot">
        综合得分 = min(100, Σ（指标得分 × 权重）÷ Σ 参与计算的权重 + 改进项采纳加分)；某指标无数据（如无排班）时该指标不参与，权重自动归一化。采纳加分不占权重：每采纳 1 项 +2 分，单周期最多 +10 分。
        多人当班按「共担 + 加权」计：任务与故障由全部当班人共同承担，实际完成/首次跟进人的完成量 ×1.2，其他当班人 ×0.8，单人当班不乘系数；单项完成率可能高于 100% 或低于 100%，综合得分不封顶。
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">
          KPI 走势<span class="muted xs">最近 {{ trendPeriods }} 期 · {{ trendScope }}</span>
        </div>
        <div class="row">
          <span class="badge" :class="pendingRanges ? 'amber' : 'green'">
            {{ pendingRanges ? `后台任务待补跑 ${pendingRanges}` : '后台任务正常' }}
          </span>
          <span class="badge green">增量重算 · 每日对账</span>
          <span class="muted xs">最新结算 <span :class="{ nil: (statMeta?.last_settled || '—') === '—' }">{{ statMeta?.last_settled || '—' }}</span></span>
        </div>
      </div>
      <div class="card-body">
        <div class="row wrap" style="gap: 8px; align-items: center; margin-bottom: 8px">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">人员</span>
            <select v-model="trendStaff" class="select sm" style="width: 150px" @change="loadTrend">
              <option value="all">全部人员（平均）</option>
              <option v-for="u in staffOptions" :key="u.id" :value="String(u.id)">{{ u.name }}</option>
            </select>
          </div>
          <span class="hint">按人员筛选后展示该人员各期得分与关键率；选择"全部人员"则为团队平均</span>
        </div>
        <div style="position: relative; height: 300px">
          <div ref="kpiTrendChartRef" class="chart" style="height: 300px" />
          <div
            v-if="!trend.length"
            class="empty"
            style="position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; background: #fff"
          >
            暂无走势数据
          </div>
        </div>
        <div class="hint mt-s">
          每个周期由后台任务结算并持久化，原始数据修正后秒级重算、每日全窗对账；曲线用于观察得分与关键率的长期变化，不受页面实时重算影响。
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ periodLabel(period) }} 人员 KPI</div>
        <div class="row">
          <span class="badge green">定时统计</span>
          <span class="muted xs">按综合得分排序 · 点击行查看计分明细</span>
        </div>
      </div>
      <div class="card-body tight">
        <el-table
          :data="kpi?.rows || []"
          v-loading="loading"
          empty-text="当前周期暂无考核数据"
          @row-click="openDetail"
          style="width: 100%"
        >
          <el-table-column label="排名" width="60" align="center">
            <template #default="{ $index }"><span class="muted">{{ $index + 1 }}</span></template>
          </el-table-column>
          <el-table-column label="人员" min-width="150">
            <template #default="{ row }">
              <div class="strong"><span :class="{ nil: (row.user?.name || '—') === '—' }">{{ row.user?.name || '—' }}</span></div>
              <div class="muted xs">{{ row.user?.team || '未分组' }} · <span :class="{ nil: (ROLE_LABEL[row.user?.role] || row.user?.role || '—') === '—' }">{{ ROLE_LABEL[row.user?.role] || row.user?.role || '—' }}</span></div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>任务完成率<br /><span class="muted xs" style="font-weight: 400">权重 {{ weightOf('task_rate') }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.task_rate) }}</span>
              <div class="muted xs">{{ row.raw?.task_done || 0 }}/{{ row.raw?.task_due || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>巡检漏检<br /><span class="muted xs" style="font-weight: 400">权重 {{ weightOf('miss_rate') }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.miss_rate) }}</span>
              <div class="muted xs">{{ row.raw?.missed || 0 }} 项</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>响应达标率<br /><span class="muted xs" style="font-weight: 400">权重 {{ weightOf('response_rate') }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.response_rate) }}</span>
              <div class="muted xs">{{ row.raw?.resp_ok || 0 }}/{{ row.raw?.resp_n || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>改进完成率<br /><span class="muted xs" style="font-weight: 400">权重 {{ weightOf('improvement_rate') }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.improvement_rate) }}</span>
              <div class="muted xs">{{ row.raw?.imp_done || 0 }}/{{ row.raw?.imp_total || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="126" align="right">
            <template #header>实际出勤率<br /><span class="muted xs" style="font-weight: 400">权重 {{ weightOf('attendance_rate') }}</span></template>
            <template #default="{ row }">
              <span class="strong">{{ num(row.scores?.attendance_rate) }}</span>
              <div class="muted xs">{{ row.raw?.actual || 0 }}/{{ row.raw?.expected || 0 }}</div>
            </template>
          </el-table-column>
          <el-table-column min-width="122" align="right">
            <template #header>改进采纳加分<br /><span class="muted xs" style="font-weight: 400">每项 +2，上限 +10</span></template>
            <template #default="{ row }">
              <span class="strong" style="color: #15803d">+{{ num(row.bonus) }}</span>
              <div class="muted xs">采纳 {{ bonusCount(row.bonus) }} 项</div>
            </template>
          </el-table-column>
          <el-table-column label="综合得分" width="96" align="right">
            <template #default="{ row }">
              <span class="kpi-score" :class="scoreClass(row.total_score)">{{ num(row.total_score) }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-foot">
        数据来源：任务实例（任务中心）、故障单首次跟进时间（故障管理）、实际当班记录与计划投影（排班/审批）、改进项状态（改进计划）。
        历史周期读取每日定时结算的统计结果，原始数据修正后对应周期自动重算。所有记录均可点击跳转核对。
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">指标取数来源</div>
      </div>
      <div class="card-body">
        <el-table :data="sourceRows" style="width: 100%">
          <el-table-column label="指标" width="150">
            <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
          </el-table-column>
          <el-table-column label="取数来源与算法" min-width="280">
            <template #default="{ row }"><span class="small">{{ row.source }}</span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="weightsVisible" title="调整 KPI 指标权重" width="640px">
      <div class="hint mb">调整仅作用于草稿，点击「保存权重」后才生效；取消不改变当前得分。</div>
      <div v-for="item in WEIGHT_ITEMS" :key="item.key" class="weight-item mb">
        <div class="row" style="justify-content: space-between">
          <span class="strong small">{{ item.label }}</span>
          <span class="mono xs">{{ weightDraft[item.key] }}</span>
        </div>
        <input v-model.number="weightDraft[item.key]" type="range" min="0" max="60" step="5" class="w-range" />
        <div class="muted xs" style="line-height: 1.5; margin-top: 4px">{{ item.source }}</div>
      </div>
      <div class="row" style="justify-content: space-between; margin-top: 6px">
        <span class="badge gray">权重合计 {{ draftSum }}</span>
        <span class="muted xs">无数据指标不参与，权重自动归一化</span>
      </div>
      <template #footer>
        <button class="btn" @click="weightsVisible = false">取消</button>
        <button class="btn" @click="resetWeights">恢复默认</button>
        <button class="btn primary" :disabled="draftSum !== 100 || weightSaving" @click="saveWeights">保存权重</button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" :title="detailTitle" width="860px">
      <template v-if="detailRow">
        <div class="row mb" style="align-items: center; gap: 8px">
          <span class="kpi-score" :class="scoreClass(detailRow.total_score)" style="font-size: 24px">
            {{ num(detailRow.total_score) }}
          </span>
          <span class="hint">
            综合得分（{{ periodLabel(period) }}）：加权基础分 {{ num(baseScore) }} + 采纳加分 {{ num(detailRow.bonus) }}
          </span>
        </div>
        <el-table :data="detailItems" style="width: 100%">
          <el-table-column label="指标" min-width="120">
            <template #default="{ row }"><span class="strong">{{ row.name }}</span></template>
          </el-table-column>
          <el-table-column label="原始数据" min-width="220" align="right">
            <template #default="{ row }"><span class="small">{{ row.raw }}</span></template>
          </el-table-column>
          <el-table-column label="指标得分" width="96" align="right">
            <template #default="{ row }">
              <span :style="row.isBonus ? { color: '#15803d' } : undefined">{{ row.isBonus ? '+' + num(row.score) : num(row.score) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="权重" width="72" align="right">
            <template #default="{ row }"><span :class="{ nil: row.isBonus }">{{ row.isBonus ? '—' : row.weight }}</span></template>
          </el-table-column>
          <el-table-column label="加权分" width="90" align="right">
            <template #default="{ row }">
              <span :style="row.isBonus ? { color: '#15803d' } : undefined">{{ row.isBonus ? '+' + num(row.weighted) : num(row.weighted) }}</span>
            </template>
          </el-table-column>
        </el-table>
        <div class="hint mt">
          综合得分 = min(100, Σ（指标得分 × 权重）÷ Σ参与权重 + 采纳加分)。参与权重合计 {{ weightsUsed }}，加权基础分 =
          <template v-for="(it, idx) in scoredItems" :key="it.key">{{ idx ? ' + ' : '' }}{{ num(it.score) }}×{{ it.weight }}</template>
          ÷ {{ weightsUsed }} = {{ num(baseScore) }}，再加采纳分 {{ num(detailRow.bonus) }} → <span class="strong">{{ num(detailRow.total_score) }}</span>。
        </div>
        <div class="hint mt-s">
          多人当班共担加权：任务与故障由全部当班人共同承担，实际完成/首次跟进人完成量 ×1.2、其他当班人 ×0.8、单人当班 ×1.0；完成量加权后单项率可超 100%，综合得分不封顶。
          采纳加分按提交人计算：本人提交的改进项经主管审批通过（进入推进/完成状态）即可计入，与是否由其本人负责推进无关。
        </div>
        <div class="hint mt-s">
          核对入口：任务中心按负责人筛选、故障管理按登记人核对、排班管理核对班次与请假、改进计划按提交人/责任人核对。
        </div>
      </template>
      <template #footer>
        <button class="btn" @click="detailVisible = false">关闭</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import * as echarts from 'echarts'
import { ElMessage } from 'element-plus'
import { adminApi, analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { ROLE_LABEL } from '@/utils/format'

const meta = useMetaStore()
const auth = useAuthStore()

const WEIGHT_ITEMS = [
  {
    key: 'task_rate',
    label: '任务完成率',
    source: '当班共担：每人的应完成任务数 = 当日全部到期任务；完成量加权（实际完成人 ×1.2、其他当班人 ×0.8、单人 ×1.0）；完成率 = 加权完成量 ÷ 应完成数，可超 100%'
  },
  {
    key: 'miss_rate',
    label: '巡检漏检',
    source: '统计区间内到期未完成的任务计入当日全部当班人；计分 = 100 - 漏检数 × 10，下限 0'
  },
  {
    key: 'response_rate',
    label: '故障响应达标率',
    source: '故障责任人（owner_ids）全员计入分母；达标 = 首次跟进时间 - 登记时间 ≤ 等级阈值（P1 15min / P2 30min / P3 60min / P4 120min）；达标量加权（首次跟进人 ×1.2、其他责任人 ×0.8、单人 ×1.0），未跟进计为不达标'
  },
  {
    key: 'improvement_rate',
    label: '改进完成率',
    source: '状态为"已验证"或"已关闭"的改进项 ÷ 区间内创建的改进项'
  },
  {
    key: 'attendance_rate',
    label: '实际出勤率',
    source: '实到 ÷ 应到：应到 = 当班记录中的计划班次数（含手工调整；请假未顶班照计应到）；实到 = 当天有签到记录的班次数（登录操作自动签到，也可手动签到；含顶班与加派）。签到功能上线前的历史日期按当班记录计实到'
  }
]

const DEFAULT_WEIGHTS = { task_rate: 30, miss_rate: 20, response_rate: 20, improvement_rate: 15, attendance_rate: 15 }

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
    return `${y} 年 Q${q} 季度`
  }
  if (value.includes('-')) {
    const [y, m] = value.split('-')
    return `${y} 年 ${Number(m)} 月`
  }
  return `${value} 年`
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
const weightSum = computed(() => WEIGHT_ITEMS.reduce((sum, item) => sum + Number(weights.value?.[item.key] || 0), 0))
const pendingRanges = computed(() => Number(statMeta.value?.pending_ranges || 0))

const num = (v: any) => {
  if (v === null || v === undefined || v === '') return '—'
  const n = Number(v)
  return Number.isFinite(n) ? Math.round(n * 10) / 10 : v
}
const bonusCount = (v: any) => Math.round(Number(v || 0) / 2)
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
  if (trendStaff.value === 'all') return '全项目平均'
  const u = meta.user(trendStaff.value)
  return u ? `${u.name} · ${u.team || '未分组'}` : '人员'
})

const sourceRows = computed(() => [
  { name: '任务完成率', source: WEIGHT_ITEMS[0].source },
  { name: '巡检漏检', source: WEIGHT_ITEMS[1].source },
  { name: '响应达标率', source: WEIGHT_ITEMS[2].source },
  { name: '改进完成率', source: WEIGHT_ITEMS[3].source },
  { name: '实际出勤率', source: WEIGHT_ITEMS[4].source },
  {
    name: '改进项采纳加分',
    source: '本人提交、且经主管审批通过（非待审批/已驳回）的改进项数量 × 2 分，单周期上限 10 分；直接加在加权得分上，不影响权重分配'
  }
])

const weightsVisible = ref(false)
const weightSaving = ref(false)
const weightDraft = reactive<any>({ ...DEFAULT_WEIGHTS })
const draftSum = computed(() => WEIGHT_ITEMS.reduce((sum, item) => sum + Number(weightDraft[item.key] || 0), 0))

const detailVisible = ref(false)
const detailRow = ref<any>(null)
const detailTitle = computed(
  () => `KPI 计分明细 · ${detailRow.value?.user?.name || '人员'}`
)

const detailItems = computed(() => {
  const row = detailRow.value
  if (!row) return []
  const raw = row.raw || {}
  const w = row.weights || weights.value
  const items = [
    {
      key: 'task_rate',
      name: '任务完成率',
      weight: Number(w?.task_rate || 0),
      score: row.scores?.task_rate,
      raw: `加权完成 ${raw.task_done || 0} ÷ 应完成 ${raw.task_due || 0} 个到期任务（实际完成人 ×1.2 / 其他当班人 ×0.8）`,
      isBonus: false
    },
    {
      key: 'miss_rate',
      name: '巡检漏检',
      weight: Number(w?.miss_rate || 0),
      score: row.scores?.miss_rate,
      raw: `漏检 ${raw.missed || 0} 项，计分 100 - ${raw.missed || 0}×10`,
      isBonus: false
    },
    {
      key: 'response_rate',
      name: '故障响应达标率',
      weight: Number(w?.response_rate || 0),
      score: row.scores?.response_rate,
      raw: `加权达标 ${raw.resp_ok || 0} 单 ÷ 责任故障 ${raw.resp_n || 0} 单（首次跟进人 ×1.2 / 其他责任人 ×0.8；P1≤15min / P2≤30min / P3≤60min / P4≤120min）`,
      isBonus: false
    },
    {
      key: 'improvement_rate',
      name: '改进项完成率',
      weight: Number(w?.improvement_rate || 0),
      score: row.scores?.improvement_rate,
      raw: `完成 ${raw.imp_done || 0} ÷ 改进项 ${raw.imp_total || 0} 个`,
      isBonus: false
    },
    {
      key: 'attendance_rate',
      name: '实际出勤率',
      weight: Number(w?.attendance_rate || 0),
      score: row.scores?.attendance_rate,
      raw: `应到 ${raw.expected || 0} 班次，实到 ${raw.actual || 0} 班次（实到以签到记录为准）`,
      isBonus: false
    }
  ].map((it) => ({ ...it, weighted: it.score == null ? 0 : Math.round(Number(it.score) * it.weight) / 100 }))
  const bonus = Number(row.bonus || 0)
  items.push({
    key: 'bonus',
    name: '改进项采纳加分',
    weight: 0,
    score: bonus,
    weighted: bonus,
    raw: `采纳 ${bonusCount(bonus)} 项（已审批通过）× 2 分，上限 10 分`,
    isBonus: true
  } as any)
  return items
})

const scoredItems = computed(() => detailItems.value.filter((it) => !it.isBonus && it.score != null))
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
      legend: { top: 0, data: ['平均综合得分', '平均采纳加分'] },
      grid: { left: 46, right: 44, top: 46, bottom: 34 },
      xAxis: { type: 'category', data: trend.value.map((p: any) => p.period), axisLabel: { color: '#7b8499' } },
      yAxis: [
        { type: 'value', min: 0, splitLine: { lineStyle: { color: '#eef1f7' } } },
        { type: 'value', min: 0, splitLine: { show: false } }
      ],
      series: [
        {
          name: '平均综合得分',
          type: 'line',
          smooth: true,
          symbolSize: 7,
          itemStyle: { color: '#2563eb' },
          data: trend.value.map((p: any) => p.total_score)
        },
        {
          name: '平均采纳加分',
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
  WEIGHT_ITEMS.forEach((item) => {
    weightDraft[item.key] = Number(source[item.key] ?? DEFAULT_WEIGHTS[item.key as keyof typeof DEFAULT_WEIGHTS])
  })
  weightsVisible.value = true
}

function resetWeights() {
  Object.assign(weightDraft, DEFAULT_WEIGHTS)
}

async function saveWeights() {
  if (draftSum.value !== 100) {
    ElMessage.warning('权重合计须为 100')
    return
  }
  weightSaving.value = true
  try {
    await adminApi.updateWeights({ ...weightDraft })
    ElMessage.success('权重已保存，KPI 统计与表头同步更新')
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
