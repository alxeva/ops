<template>
  <div class="page">
    <div class="row mb">
      <span class="hint">{{ $t('system.jobs.hint') }}</span>
      <div class="spacer"></div>
      <div class="field inline">
        <label>{{ $t('system.jobs.refreshInterval') }}</label>
        <el-select v-model="refreshSec" size="small" style="width: 130px">
          <el-option v-for="o in REFRESH_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
      </div>
      <span v-if="refreshSec > 0" class="muted xs">{{ $t('system.jobs.lastRefresh', { time: lastRefresh || '—' }) }}</span>
    </div>

    <div class="grid g-4 mb">
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.jobs.jobTypes') }}</div>
        <div class="kpi-v">{{ JOB_TYPES.length }}</div>
        <div class="kpi-sub">{{ $t('system.jobs.jobTypesSub') }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.jobs.latestFailed') }}</div>
        <div class="kpi-v" :class="{ alert: latestFailed > 0 }">{{ latestFailed }}</div>
        <div class="kpi-sub">{{ $t('system.jobs.latestFailedSub') }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.jobs.pendingRanges') }}</div>
        <div class="kpi-v">{{ meta?.pending_ranges ?? 0 }}</div>
        <div class="kpi-sub">{{ $t('system.jobs.pendingRangesSub') }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.jobs.lastSettled') }}</div>
        <div class="kpi-v sm" :class="{ nil: !meta?.last_settled }">{{ meta?.last_settled || '—' }}</div>
        <div class="kpi-sub">{{ $t('system.jobs.caliberVersion', { version: meta?.caliber_version ?? '—' }) }}</div>
      </div>
    </div>

    <div class="job-split">
      <div class="job-list" v-loading="latestLoading">
        <div
          v-for="j in jobCards"
          :key="j.type"
          class="card job-item"
          :class="{ active: j.type === selectedType, failed: j.row?.status === 'failed' && !j.row?.missed, missed: j.row?.missed, running: j.row?.status === 'running' }"
          @click="selectJob(j.type)"
        >
          <div class="job-item-head">
            <div class="strong">{{ jobName(j.type) }}</div>
            <span class="badge" :class="statusClass(j.row)">{{ statusText(j.row) }}</span>
          </div>
          <div class="job-item-plan">
            <span class="muted xs">{{ $t('system.jobs.schedule') }}</span>
            <span>{{ j.row?.schedule || '—' }}</span>
            <span class="spacer"></span>
            <span class="muted xs">{{ $t('system.jobs.nextRun', { time: j.row?.next_run || '—' }) }}</span>
          </div>
          <div v-if="hasRun(j.row)" class="job-item-meta">
            <span class="mono">{{ j.row.biz_date }}</span>
            <span class="muted">·</span>
            <span class="mono">{{ fmtTime(j.row.started_at, 'MM-DD HH:mm:ss') }}</span>
            <span class="muted">·</span>
            <span>{{ duration(j.row) }}</span>
            <span class="muted">·</span>
            <span>{{ $t('system.jobs.rowsCount', { count: j.row.affected_rows }) }}</span>
          </div>
          <div v-else class="job-item-meta">{{ $t('system.jobs.notRun') }}</div>
          <div v-if="j.row?.missed" class="job-item-err">
            {{ $t('system.jobs.missedTip') }}
          </div>
          <div v-else-if="j.row?.status === 'failed'" class="job-item-err">{{ j.row.error_msg || $t('system.jobs.noErrorMsg') }}</div>
        </div>
      </div>

      <div class="card job-detail">
        <div class="card-head">
          <div class="card-title">
            {{ jobName(selectedType) }} · {{ $t('system.jobs.records') }}
            <span class="muted xs">{{ selectedLatest?.schedule }}</span>
          </div>
          <div class="row">
            <el-select v-model="recStatus" size="small" style="width: 110px" @change="reloadRecords">
              <el-option :label="$t('system.jobs.allStatus')" value="" />
              <el-option :label="$t('system.jobs.statusSuccess')" value="success" />
              <el-option :label="$t('system.jobs.statusFailed')" value="failed" />
              <el-option :label="$t('system.jobs.statusRunning')" value="running" />
            </el-select>
            <button
              v-if="selectedLatest?.status === 'failed' && auth.isAdmin"
              class="btn sm primary"
              :disabled="running"
              @click="rerun(selectedLatest)"
            >
              {{ $t('system.jobs.rerunLatest') }}
            </button>
            <button
              v-if="auth.isAdmin && selectedReplayable"
              class="btn sm"
              @click="openCatchUp"
            >
              {{ $t('system.jobs.catchUpNow') }}
            </button>
          </div>
        </div>
        <div class="card-body tight">
          <div class="tbl-wrap job-tbl" v-loading="recLoading">
            <table class="tbl">
              <thead>
                <tr>
                  <th style="width: 110px">{{ $t('system.jobs.bizDate') }}</th>
                  <th style="width: 90px">{{ $t('common.status') }}</th>
                  <th style="width: 70px" class="right">{{ $t('system.jobs.attempts') }}</th>
                  <th style="width: 90px" class="right">{{ $t('system.jobs.affectedRows') }}</th>
                  <th style="width: 170px">{{ $t('system.jobs.execTime') }}</th>
                  <th style="width: 90px" class="right">{{ $t('system.jobs.duration') }}</th>
                  <th style="width: 130px" class="right">{{ $t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody>
                <template v-for="row in recRows" :key="row.id">
                  <tr>
                    <td class="nowrap">{{ row.biz_date }}</td>
                    <td>
                      <span class="badge" :class="row.status === 'failed' ? 'red' : row.status === 'running' ? 'amber' : 'green'">
                        {{ statusText(row) }}
                      </span>
                    </td>
                    <td class="right">{{ row.attempt }}</td>
                    <td class="right">{{ row.affected_rows }}</td>
                    <td class="muted xs nowrap">{{ fmtTime(row.started_at, 'YYYY-MM-DD HH:mm:ss') }}</td>
                    <td class="right nowrap"><span :class="{ nil: duration(row) === '—' }">{{ duration(row) }}</span></td>
                    <td class="right nowrap">
                      <button class="btn sm" @click="toggleDetail(row)">
                        {{ expandedId === row.id ? $t('common.collapse') : $t('common.detail') }}
                      </button>
                      <button v-if="row.status === 'failed' && auth.isAdmin" class="btn sm" @click="rerun(row)">{{ $t('system.jobs.rerun') }}</button>
                    </td>
                  </tr>
                  <tr v-if="expandedId === row.id" class="expand-row">
                    <td colspan="7">
                      <div class="job-expand">
                        <div class="job-expand-meta">
                          <div><span class="muted xs">{{ $t('system.jobs.task') }}</span><b>{{ $t('system.jobs.typeWithCode', { name: jobName(row.job_type), code: row.job_type }) }}</b></div>
                          <div><span class="muted xs">{{ $t('system.jobs.bizDate') }}</span><b class="mono">{{ row.biz_date }}</b></div>
                          <div><span class="muted xs">{{ $t('common.status') }}</span><b>{{ $t('system.jobs.attemptSummary', { n: row.attempt, rows: row.affected_rows }) }}</b></div>
                          <div><span class="muted xs">{{ $t('system.jobs.duration') }}</span><b>{{ duration(row) }}<span v-if="row.attempt > 1" class="muted xs">{{ $t('system.jobs.withRetryGap') }}</span></b></div>
                          <div><span class="muted xs">{{ $t('system.jobs.startedAt') }}</span><b class="mono">{{ fmtTime(row.started_at, 'YYYY-MM-DD HH:mm:ss') }}</b></div>
                          <div><span class="muted xs">{{ $t('system.jobs.finishedAt') }}</span><b class="mono">{{ fmtTime(row.finished_at, 'YYYY-MM-DD HH:mm:ss') }}</b></div>
                        </div>
                        <div class="detail-label">
                          {{ $t('system.jobs.detailLabel') }}
                          <span class="muted xs">{{ $t('system.jobs.attemptsSummary', { n: row.attempt }) }}</span>
                        </div>
                        <div v-if="attemptLoading && expandedId === row.id" class="hint sm">{{ $t('common.loading') }}</div>
                        <div v-else-if="attemptsOf(row).length" class="attempt-list">
                          <div
                            v-for="a in attemptsOf(row)"
                            :key="a.id"
                            class="attempt-item"
                            :class="a.status"
                          >
                            <div class="attempt-head">
                              <span class="badge" :class="a.status === 'failed' ? 'red' : 'green'">
                                {{ a.status === 'failed' ? $t('system.jobs.attemptFailed', { n: a.attempt }) : $t('system.jobs.attemptSuccess', { n: a.attempt }) }}
                              </span>
                              <span class="muted xs mono">{{ fmtTime(a.started_at, 'YYYY-MM-DD HH:mm:ss') }}</span>
                              <span class="muted xs">{{ $t('system.jobs.durationWith', { duration: duration(a) }) }}</span>
                              <span class="muted xs">{{ $t('system.jobs.rowsCount', { count: a.affected_rows }) }}</span>
                            </div>
                            <template v-if="a.status === 'failed'">
                              <pre class="job-error">{{ a.error_msg || $t('system.jobs.noErrorMsg') }}</pre>
                              <pre v-if="a.error_stack" class="job-stack">{{ a.error_stack }}</pre>
                            </template>
                            <div v-else class="hint sm">{{ $t('system.jobs.runSuccess') }}</div>
                          </div>
                        </div>
                        <div v-else class="empty sm">{{ $t('system.jobs.noAttempts') }}</div>
                      </div>
                    </td>
                  </tr>
                </template>
                <tr v-if="!recRows.length">
                  <td colspan="7"><div class="empty">{{ $t('system.jobs.emptyRecords') }}</div></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div v-if="recTotal" class="card-foot pager">
          <span class="pager-info">{{ $t('system.pager', { total: recTotal, page: recPage, pages: recPages }) }}</span>
          <span class="spacer"></span>
          <button class="btn sm" :disabled="recPage <= 1" @click="recPage--; loadRecords()">{{ $t('system.prevPage') }}</button>
          <button class="btn sm" :disabled="recPage >= recPages" @click="recPage++; loadRecords()">{{ $t('system.nextPage') }}</button>
        </div>
      </div>
    </div>

    <el-dialog v-model="catchUpVisible" :title="$t('system.jobs.catchUpTitle', { name: jobName(catchUpForm.jobType) })" width="560px">
      <div class="field">
        <label>{{ $t('system.jobs.task') }}</label>
        <div class="catchup-task">
          <b>{{ jobName(catchUpForm.jobType) }}</b>
          <span class="muted xs">{{ catchUpForm.jobType }}</span>
        </div>
      </div>
      <div class="field">
        <label>{{ $t('system.jobs.planDate') }}<span class="req">*</span></label>
        <el-date-picker
          v-model="catchUpForm.date"
          type="date"
          value-format="YYYY-MM-DD"
          :placeholder="$t('system.jobs.planDatePlaceholder')"
          style="width: 100%"
          :clearable="false"
          :disabled-date="catchUpDisabledDate"
        />
      </div>
      <div class="hint">{{ $t('system.jobs.catchUpHint') }}</div>
      <template #footer>
        <button class="btn" @click="catchUpVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="running" @click="doCatchUp">{{ running ? $t('system.jobs.running') : $t('system.jobs.startCatchUp') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import dayjs from 'dayjs'
import { analyticsApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtTime } from '@/utils/format'

const { t } = useI18n()
const auth = useAuthStore()

// 任务类型清单：展示文案统一走 system.jobs.types.* 文案
const JOB_TYPES: { type: string; replayable?: boolean }[] = [
  { type: 'duty_materialize' },
  { type: 'duty_refresh', replayable: false },
  { type: 'task_generate' },
  { type: 'report_settle' },
  { type: 'kpi_settle' },
  { type: 'stat_reconcile' }
]
const selectedReplayable = computed(
  () => JOB_TYPES.find((j) => j.type === selectedType.value)?.replayable !== false
)

const latest = ref<Record<string, any>>({})
const latestLoading = ref(false)
const selectedType = ref(JOB_TYPES[0].type)
const selectedLatest = computed(() => latest.value[selectedType.value])
const latestFailed = computed(
  () => JOB_TYPES.filter((j) => latest.value[j.type]?.status === 'failed').length
)
const jobCards = computed(() => JOB_TYPES.map((j) => ({ ...j, row: latest.value[j.type] })))

const meta = ref<any>(null)

// 刷新间隔选项：label 随语言变化，用 computed 保持响应
const REFRESH_OPTIONS = computed(() => [
  { label: t('system.jobs.refreshOff'), value: 0 },
  { label: t('system.jobs.refresh5s'), value: 5 },
  { label: t('system.jobs.refresh10s'), value: 10 },
  { label: t('system.jobs.refresh30s'), value: 30 },
  { label: t('system.jobs.refresh1m'), value: 60 },
  { label: t('system.jobs.refresh5m'), value: 300 }
])
const refreshSec = ref(0)
const lastRefresh = ref('')
let refreshTimer: number | undefined

function startRefreshTimer() {
  stopRefreshTimer()
  if (refreshSec.value > 0) {
    refreshTimer = window.setInterval(refreshAll, refreshSec.value * 1000)
  }
}

function stopRefreshTimer() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = undefined
  }
}

watch(refreshSec, () => {
  startRefreshTimer()
  // 切换间隔后立即刷新一次，便于确认刷新生效
  if (refreshSec.value > 0) {
    refreshAll()
  }
})

const recRows = ref<any[]>([])
const recTotal = ref(0)
const recPage = ref(1)
const recStatus = ref('')
const recLoading = ref(false)
const recSize = 20
const recPages = computed(() => Math.max(1, Math.ceil(recTotal.value / recSize)))

const expandedId = ref<number | string | null>(null)
const running = ref(false)
const attempts = ref<Record<string, any[]>>({})
const attemptLoading = ref(false)
const catchUpVisible = ref(false)
const catchUpForm = reactive<{ jobType: string; date: string }>({
  jobType: 'duty_materialize',
  date: ''
})

function jobName(type: string) {
  if (!type) return ''
  const key = `system.jobs.types.${type}`
  const text = t(key)
  return text === key ? type : text
}

function hasRun(row: any) {
  return Number(row?.id) > 0
}

function statusText(row: any) {
  if (row?.missed) return t('system.jobs.statusMissed')
  if (!hasRun(row)) return t('system.jobs.statusNever')
  if (row.status === 'running') return t('system.jobs.statusRunning')
  return row.status === 'failed' ? t('system.jobs.statusFailed') : t('system.jobs.statusSuccess')
}

function statusClass(row: any) {
  if (row?.missed) return 'red'
  if (!hasRun(row)) return 'gray'
  if (row.status === 'running') return 'amber'
  return row.status === 'failed' ? 'red' : 'green'
}

function duration(row: any) {
  if (!row.started_at || !row.finished_at) return '—'
  const ms = dayjs(row.finished_at).diff(dayjs(row.started_at))
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

async function loadLatest(silent = true) {
  if (!silent) {
    latestLoading.value = true
  }
  try {
    const list = await analyticsApi.latestJobs()
    const map: Record<string, any> = {}
    for (const row of list || []) {
      map[row.job_type] = row
    }
    latest.value = map
    lastRefresh.value = dayjs().format('HH:mm:ss')
  } catch {
    if (!silent) {
      latest.value = {}
    }
  } finally {
    if (!silent) {
      latestLoading.value = false
    }
  }
}

async function loadMeta() {
  try {
    meta.value = await analyticsApi.statMeta()
  } catch {
    // 概况失败不阻塞任务状态
  }
}

async function loadRecords(silent = false) {
  if (!silent) {
    recLoading.value = true
  }
  try {
    const res = await analyticsApi.jobs({
      job_type: selectedType.value,
      status: recStatus.value,
      page: recPage.value,
      size: recSize
    })
    recRows.value = res.list || []
    recTotal.value = res.total || 0
  } catch {
    if (!silent) {
      recRows.value = []
      recTotal.value = 0
    }
  } finally {
    if (!silent) {
      recLoading.value = false
    }
  }
}

function refreshAll() {
  loadLatest(true)
  loadMeta()
  loadRecords(true)
}

function selectJob(type: string) {
  if (type === selectedType.value) {
    return
  }
  selectedType.value = type
  recStatus.value = ''
  recPage.value = 1
  recRows.value = []
  recTotal.value = 0
  expandedId.value = null
  attempts.value = {}
  loadRecords()
}

function reloadRecords() {
  recPage.value = 1
  expandedId.value = null
  attempts.value = {}
  loadRecords()
}

function toggleDetail(row: any) {
  if (expandedId.value === row.id) {
    expandedId.value = null
    return
  }
  expandedId.value = row.id
  loadAttempts(row)
}

function attemptsOf(row: any) {
  return attempts.value[String(row.id)] || []
}

async function loadAttempts(row: any) {
  const key = String(row.id)
  if (attempts.value[key]) {
    return
  }
  attemptLoading.value = true
  try {
    const list = await analyticsApi.jobAttempts({ run_id: row.id })
    attempts.value = { ...attempts.value, [key]: list || [] }
  } catch {
    attempts.value = { ...attempts.value, [key]: [] }
  } finally {
    attemptLoading.value = false
  }
}

async function rerun(row: any) {
  if (!auth.isAdmin) {
    ElMessage.warning(t('system.jobs.adminOnlyRerun'))
    return
  }
  running.value = true
  try {
    // T+1 任务（报表结算/统计对账/KPI 结算）漏跑时缺的是「预期业务日期」（昨天）的成功记录，
    // 而不是最新执行记录的日期，两者可能错开一天
    const date = row.expected_biz_date || row.biz_date
    await analyticsApi.runJob({ job_type: row.job_type, from: date, to: date })
    ElMessage.success(t('system.jobs.rerunDone'))
  } finally {
    running.value = false
    attempts.value = {}
    refreshAll()
  }
}

function openCatchUp() {
  if (!selectedReplayable.value) {
    ElMessage.warning(t('system.jobs.noManualCatchUp'))
    return
  }
  catchUpForm.jobType = selectedType.value
  // 默认补今天的班次：单日期选择，T+1 任务提交时自动换算为业务日期（昨天）
  catchUpForm.date = dayjs().format('YYYY-MM-DD')
  catchUpVisible.value = true
}

// 计划日期 → 业务日期的偏移天数（T+1 任务为 -1，其余为 0），由后端随任务状态下发；
// 后端未下发时（旧版本服务）按任务类型兜底，避免过渡期误判
const FALLBACK_BIZ_OFFSET: Record<string, number> = { report_settle: -1, stat_reconcile: -1 }

function catchUpOffset(): number {
  const row = jobCards.value.find((j) => j.type === catchUpForm.jobType)?.row
  if (row && row.biz_date_offset !== undefined) return Number(row.biz_date_offset) || 0
  return FALLBACK_BIZ_OFFSET[catchUpForm.jobType] || 0
}

// 补跑日期上限：计划日期最大为今天（后端会把 T+1 任务换算成昨天的业务日期）
function catchUpDisabledDate(d: Date) {
  return dayjs(d).format('YYYY-MM-DD') > dayjs().format('YYYY-MM-DD')
}

// 漏跑卡片提示：展示该班的计划执行时刻
function missedPlanText(row: any): string {
  const schedule = row?.schedule || ''
  return t('system.jobs.missedPlan', {
    date: dayjs().format('YYYY-MM-DD'),
    schedule: schedule ? schedule.replace(/^每日\s*/, '') : ''
  }).trim()
}

async function doCatchUp() {
  if (!catchUpForm.date) {
    ElMessage.warning(t('system.jobs.planDateRequired'))
    return
  }
  running.value = true
  try {
    // 计划日期 → 业务日期：T+1 任务（偏移 -1）补「今天的班次」实际结算昨天的数据
    const offset = catchUpOffset()
    const bizDate = dayjs(catchUpForm.date).add(offset, 'day').format('YYYY-MM-DD')
    await analyticsApi.runJob({
      job_type: catchUpForm.jobType,
      from: bizDate,
      to: bizDate
    })
    ElMessage.success(t('system.jobs.catchUpDone'))
    catchUpVisible.value = false
  } finally {
    running.value = false
    refreshAll()
  }
}

onMounted(() => {
  loadLatest(false)
  loadMeta()
  loadRecords()
})

onBeforeUnmount(stopRefreshTimer)
</script>

<style scoped>
/* 撑满主区域：顶栏 54px 由 .view 之外占用，页面底部保留 24px 内边距 */
.page {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 54px);
}
.page > .row,
.page > .grid { flex: 0 0 auto; }
.job-split {
  flex: 1 1 auto;
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 14px;
  align-items: stretch;
  min-height: 0;
}
.job-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.job-list > .card + .card { margin-top: 0; }
.job-item {
  padding: 10px 12px;
  cursor: pointer;
  border-left: 3px solid transparent;
  transition: border-color 0.15s, background 0.15s, box-shadow 0.15s;
}
.job-item:hover { border-color: #cbd5e1; }
.job-item.active {
  border-color: #bfdbfe;
  background: #f8fbff;
  box-shadow: inset 0 0 0 1px #dbeafe;
}
.job-item.failed,
.job-item.missed { border-left-color: #dc2626; }
.job-item.running { border-left-color: #f59e0b; }
.job-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.job-item-plan {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  font-size: 11.5px;
  color: #475569;
}
.job-item-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin-top: 6px;
  font-size: 11.5px;
  color: #64748b;
}
.job-item-err {
  margin-top: 6px;
  padding: 4px 6px;
  border-radius: 5px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #b91c1c;
  font-size: 11.5px;
  line-height: 1.5;
  max-height: 38px;
  overflow: hidden;
  word-break: break-word;
}
.job-detail {
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.job-detail .card-head { flex-wrap: wrap; flex: 0 0 auto; }
.job-detail .row { gap: 8px; }
.job-detail .card-body { flex: 1 1 auto; min-height: 0; display: flex; }
.job-tbl { flex: 1 1 auto; min-height: 0; overflow: auto; }
.job-tbl thead th { position: sticky; top: 0; z-index: 1; }
.job-detail .card-foot { flex: 0 0 auto; }
.attempt-list { display: flex; flex-direction: column; gap: 8px; }
.attempt-item {
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: #fff;
}
.attempt-item.failed { border-color: #fecaca; background: #fffafa; }
.attempt-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.attempt-item .job-error,
.attempt-item .job-stack { margin-top: 6px; }
.attempt-item .job-stack { max-height: 220px; }
.hint.sm { font-size: 12px; }
.catchup-task {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 7px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: #f8fafc;
}
.expand-row > td {
  background: #fafbfc;
  padding: 0;
}
.job-expand {
  padding: 10px 14px 12px 26px;
  border-left: 3px solid #dbeafe;
}
.job-expand-meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px 16px;
}
.job-expand-meta > div { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.job-expand-meta b { font-size: 12px; font-weight: 600; color: #334155; }
.detail-label {
  font-size: 12px;
  color: #64748b;
  margin: 12px 0 6px;
}
.job-error {
  margin: 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #b91c1c;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-word;
}
.job-stack {
  margin: 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: #0f172a;
  color: #e2e8f0;
  font-size: 11.5px;
  line-height: 1.6;
  max-height: 340px;
  overflow: auto;
  white-space: pre;
}
.kpi-v.sm { font-size: 18px; }
@media (max-width: 1180px) {
  .job-split { grid-template-columns: 280px minmax(0, 1fr); }
}
@media (max-width: 900px) {
  .job-split { grid-template-columns: minmax(0, 1fr); }
  .job-tbl { max-height: 520px; }
  .job-expand-meta { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
