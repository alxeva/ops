<template>
  <div class="page">
    <div v-if="!auth.isManager" class="warn-line mb">
      {{ $t('incidents.approvals.roleWarn', { name: auth.user?.name }) }}
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">{{ $t('incidents.approvals.leaveTitle') }} <span class="badge amber">{{ pendingTotal }}</span></div>
        <span class="hint">{{ $t('incidents.approvals.leaveHint') }}</span>
      </div>
      <div class="card-body tight">
        <div v-if="pendingRows.length" v-loading="pendingLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 140px">{{ $t('incidents.approvals.col.applicant') }}</th>
                <th>{{ $t('incidents.approvals.col.leaveShift') }}</th>
                <th>{{ $t('incidents.approvals.col.reason') }}</th>
                <th style="width: 150px">{{ $t('incidents.approvals.col.submitTime') }}</th>
                <th class="right" style="width: 130px">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in pendingRows" :key="row.id">
                <td>
                  <div class="strong"><span :class="{ nil: (row.user?.name || '—') === '—' }">{{ row.user?.name || '—' }}</span></div>
                  <div class="muted xs"><span :class="{ nil: (row.user?.team || '—') === '—' }">{{ row.user?.team || '—' }}</span> · <span :class="{ nil: (row.user?.emp_no || '—') === '—' }">{{ row.user?.emp_no || '—' }}</span></div>
                </td>
                <td>
                  <div class="strong">{{ leaveDateLabel(row) }}</div>
                  <div class="muted xs">{{ shiftLabel(row) }} · {{ $t('incidents.approvals.leaveSpan', { span: leaveSpan(row) }) }}</div>
                </td>
                <td style="max-width: 280px"><span :class="{ nil: (row.reason || '—') === '—' }">{{ row.reason || '—' }}</span></td>
                <td class="muted xs">{{ fmtTime(row.created_at) }}</td>
                <td class="right nowrap">
                  <button class="btn sm primary" :disabled="!auth.isManager" @click="openApprove(row)">{{ $t('common.approve') }}</button>
                  <button class="btn sm danger" style="margin-left: 6px" :disabled="!auth.isManager" @click="openReject(row)">{{ $t('common.reject') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="pendingLoading" class="empty"><div class="big">✓</div>{{ $t('incidents.approvals.leaveEmpty') }}</div>
      </div>
      <div class="card-foot">
        {{ $t('incidents.approvals.leaveFoot') }}
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('incidents.approvals.impTitle') }} <span class="badge amber">{{ impTotal }}</span></div>
        <span class="hint">{{ $t('incidents.approvals.impHint') }}</span>
      </div>
      <div class="card-body tight">
        <div v-if="impRows.length" v-loading="impLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 120px">{{ $t('incidents.approvals.col.no') }}</th>
                <th>{{ $t('incidents.approvals.col.issueMeasure') }}</th>
                <th style="width: 120px">{{ $t('incidents.approvals.col.project') }}</th>
                <th style="width: 90px">{{ $t('incidents.approvals.col.submitter') }}</th>
                <th style="width: 130px">{{ $t('incidents.approvals.col.ownerDue') }}</th>
                <th class="right" style="width: 90px">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in impRows" :key="row.id">
                <td class="mono muted xs">{{ row.improvement_no }}</td>
                <td>
                  <div class="strong">{{ row.title }}</div>
                  <div class="muted xs">{{ (row.measure || row.description || '—').slice(0, 60) }}</div>
                </td>
                <td>
                  <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
                  <span v-else class="muted xs">{{ $t('incidents.noProject') }}</span>
                </td>
                <td class="xs"><span :class="{ nil: (row.submitter?.name || '—') === '—' }">{{ row.submitter?.name || '—' }}</span></td>
                <td class="xs">
                  <template v-if="row.owner?.name">{{ row.owner.name }}</template>
                  <span v-else class="muted">{{ $t('incidents.approvals.assignOnApproval') }}</span>
                  <div class="muted xs">{{ $t('incidents.approvals.due', { date: row.due_date || '—' }) }}</div>
                </td>
                <td class="right nowrap">
                  <button v-if="auth.isManager" class="btn sm primary" @click="openImpReview(row)">{{ $t('incidents.approvals.review') }}</button>
                  <button v-else class="btn sm" @click="$router.push(`/improvements/${row.id}`)">{{ $t('common.view') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="impLoading" class="empty"><div class="big">✓</div>{{ $t('incidents.approvals.impEmpty') }}</div>
      </div>
      <div class="card-foot">
        {{ $t('incidents.approvals.impFoot') }}
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('incidents.approvals.recordTitle') }} <span class="badge gray">{{ recordTotal }}</span></div>
        <span class="hint">{{ $t('incidents.approvals.recordHint') }}</span>
      </div>
      <div class="card-body" style="padding: 9px 12px; border-bottom: 1px solid #f1f4f7">
        <div class="row wrap" style="gap: 12px; align-items: center">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('incidents.approvals.fApplicant') }}</span>
            <el-select v-model="recordApplicant" size="small" style="width: 124px" @change="searchRecords">
              <el-option :label="$t('common.all')" value="" />
              <el-option v-for="u in applicantOptions" :key="u.id" :label="u.name" :value="String(u.id)" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('incidents.approvals.fResult') }}</span>
            <el-select v-model="recordStatus" size="small" style="width: 104px" @change="searchRecords">
              <el-option :label="$t('common.all')" value="all" />
              <el-option :label="$t('status.leave.approved')" value="approved" />
              <el-option :label="$t('status.leave.rejected')" value="rejected" />
              <el-option :label="$t('status.leave.withdrawn')" value="revoked" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">{{ $t('incidents.approvals.fLeaveDate') }}</span>
            <el-date-picker
              v-model="recordFrom"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              :placeholder="$t('incidents.approvals.startDate')"
              style="width: 138px"
              @change="searchRecords"
            />
            <span class="muted small">{{ $t('incidents.approvals.to') }}</span>
            <el-date-picker
              v-model="recordTo"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              :placeholder="$t('incidents.approvals.endDate')"
              style="width: 138px"
              @change="searchRecords"
            />
          </div>
          <span class="spacer"></span>
          <span class="muted xs">{{ $t('incidents.approvals.filteredCount', { count: recordTotal }) }}</span>
        </div>
      </div>
      <div class="card-body tight">
        <div v-if="recordRows.length" v-loading="recordLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 120px">{{ $t('incidents.approvals.col.applicant') }}</th>
                <th style="width: 220px">{{ $t('incidents.approvals.col.date') }}</th>
                <th>{{ $t('incidents.approvals.col.reason') }}</th>
                <th style="width: 80px">{{ $t('incidents.approvals.col.result') }}</th>
                <th style="width: 120px">{{ $t('incidents.approvals.col.approverBackup') }}</th>
                <th style="width: 140px">{{ $t('incidents.approvals.col.approveTime') }}</th>
                <th>{{ $t('incidents.approvals.col.comment') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in recordRows" :key="row.id">
                <td class="strong"><span :class="{ nil: (row.user?.name || '—') === '—' }">{{ row.user?.name || '—' }}</span></td>
                <td style="white-space: nowrap">
                  <div>{{ leaveDateLabel(row) }}</div>
                  <div class="muted xs">{{ leaveSpan(row) }}</div>
                </td>
                <td class="muted"><span :class="{ nil: (row.reason || '—') === '—' }">{{ row.reason || '—' }}</span></td>
                <td><span class="badge" :class="leaveBadge(row.status)">{{ leaveLabel(row.status) }}</span></td>
                <td class="xs">
                  <div><span :class="{ nil: (row.approver?.name || '—') === '—' }">{{ row.approver?.name || '—' }}</span></div>
                  <div v-if="(row.backups || []).length" class="muted xs">{{ $t('incidents.approvals.backupPrefix', { names: backupNames(row) }) }}</div>
                </td>
                <td class="muted xs">{{ fmtTime(row.decided_at) }}</td>
                <td class="muted xs"><span :class="{ nil: (row.comment || '—') === '—' }">{{ row.comment || '—' }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="recordLoading" class="empty"><div class="big">◌</div>{{ hasRecordFilter ? $t('incidents.approvals.recordFilteredEmpty') : $t('incidents.approvals.recordEmpty') }}</div>
      </div>
      <div class="card-foot pager">
        <span class="pager-info">{{ $t('incidents.pager.info', { total: recordTotal, page: recordPageSafe, pages: recordPages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="recordPageSafe <= 1 || recordLoading" @click="recordPage--; loadRecords()">{{ $t('incidents.pager.prev') }}</button>
        <button class="btn sm" :disabled="recordPageSafe >= recordPages || recordLoading" @click="recordPage++; loadRecords()">{{ $t('incidents.pager.next') }}</button>
      </div>
    </div>

    <el-dialog
      v-model="approveVisible"
      :title="$t('incidents.approvals.approveTitle', { name: currentRow?.user?.name || '', date: currentRow ? leaveDateLabel(currentRow) : '' })"
      width="680px"
    >
      <div v-if="currentRow" class="info-grid mb">
        <div><div class="k">{{ $t('incidents.approvals.info.leaveDate') }}</div><div class="v">{{ leaveDateLabel(currentRow) }}</div></div>
        <div><div class="k">{{ $t('incidents.approvals.info.leaveSpan') }}</div><div class="v">{{ leaveSpan(currentRow) }}</div></div>
        <div><div class="k">{{ $t('incidents.approvals.info.shifts') }}</div><div class="v">{{ $t('incidents.approvals.info.shiftCount', { count: approveRows.length, days: approveRows.length }) }}</div></div>
        <div><div class="k">{{ $t('incidents.approvals.info.reason') }}</div><div class="v"><span :class="{ nil: (currentRow.reason || '—') === '—' }">{{ currentRow.reason || '—' }}</span></div></div>
        <div><div class="k">{{ $t('incidents.approvals.info.dutyTasks') }}</div><div class="v">{{ $t('incidents.approvals.info.dutyTaskCount', { count: leaveTaskTotal }) }}</div></div>
      </div>

      <div v-if="!approveRows.length" class="warn-line mb">{{ $t('incidents.approvals.noScheduleWarn') }}</div>
      <template v-else>
        <div v-for="row in approveRows" :key="row.date" class="field">
          <label>{{ $t('incidents.approvals.backupLabel', { date: row.date, weekday: weekdayOf(row.date), shift: row.shift_name }) }}<span class="muted xs">{{ $t('incidents.approvals.leaveEmptyHint') }}</span></label>
          <el-select v-model="row.backup_user_id" filterable style="width: 100%">
            <el-option v-if="hasSameShift(row.date)" :label="$t('incidents.approvals.skipAssign')" value="" />
            <el-option
              v-for="u in backupCandidates"
              :key="u.id"
              :label="`${u.name} · ${u.team || '—'}${isSameShift(row.date, u) ? $t('incidents.approvals.sameShiftSuffix') : ''}`"
              :value="u.id"
              :disabled="isSameShift(row.date, u)"
            />
          </el-select>
          <div class="hint mt-s">
            {{ $t('incidents.approvals.shiftHint', { shift: row.shift_name, time: row.shift_time, count: taskCountFor(row) }) }}
          </div>
          <div v-if="hasSameShift(row.date)" class="hint mt-s">
            {{ $t('incidents.approvals.sameShiftHint', { names: sameShiftNames(row.date) }) }}
          </div>
          <div v-else class="hint mt-s" style="color: #b45309">
            {{ $t('incidents.approvals.mustAssignHint') }}
          </div>
        </div>
        <div v-if="approveRows.length > 1" class="hint mb">
          {{ $t('incidents.approvals.multiShiftHint', { count: approveRows.length }) }}
        </div>
      </template>

      <div class="field">
        <label>{{ $t('incidents.approvals.comment') }}</label>
        <el-input v-model="approveComment" :placeholder="$t('incidents.approvals.commentPh')" />
      </div>

      <div class="hint mb">{{ $t('incidents.approvals.backupSelectHint') }}</div>
      <div class="warn-line">
        {{ $t('incidents.approvals.effectWarn', { count: leaveTaskTotal }) }}
      </div>

      <template #footer>
        <button class="btn" @click="approveVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="submitting" @click="submitApprove">{{ $t('incidents.approvals.approveSubmit') }}</button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="rejectVisible"
      :title="$t('incidents.approvals.rejectTitle', { name: currentRow?.user?.name || '', date: currentRow ? leaveDateLabel(currentRow) : '' })"
      width="540px"
    >
      <div v-if="currentRow" class="hint mb">
        {{ $t('incidents.approvals.rejectSummary', { name: currentRow.user?.name, date: leaveDateLabel(currentRow), span: leaveSpan(currentRow), reason: currentRow.reason || '—' }) }}
      </div>
      <div class="field">
        <label>{{ $t('incidents.approvals.rejectComment') }}<span class="req">*</span></label>
        <el-input v-model="rejectComment" type="textarea" :rows="3" :placeholder="$t('incidents.approvals.rejectPh')" />
      </div>
      <div class="hint">{{ $t('incidents.approvals.rejectFootHint') }}</div>
      <template #footer>
        <button class="btn" @click="rejectVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn danger" :disabled="submitting" @click="submitReject">{{ $t('incidents.approvals.rejectSubmit') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="impVisible" :title="$t('incidents.approvals.impDlgTitle', { no: currentImp?.improvement_no || '' })" width="640px">
      <div v-if="currentImp" class="hint mb">{{ currentImp.title }}</div>
      <div class="field">
        <label>{{ $t('incidents.approvals.result') }}</label>
        <el-radio-group v-model="impForm.result">
          <el-radio value="approve">{{ $t('incidents.approvals.resultApprove') }}</el-radio>
          <el-radio value="reject">{{ $t('incidents.approvals.resultReject') }}</el-radio>
        </el-radio-group>
      </div>
      <div v-if="impForm.result === 'approve'" class="field">
        <label>{{ $t('incidents.approvals.assignOwner') }}<span class="req">*</span></label>
        <el-select v-model="impForm.owner_id" filterable style="width: 100%">
          <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）· ${u.team || '—'}`" :value="u.id" />
        </el-select>
        <div class="hint">{{ $t('incidents.approvals.ownerHint') }}</div>
      </div>
      <div class="field">
        <label>{{ impForm.result === 'reject' ? $t('incidents.approvals.rejectReason') : $t('incidents.approvals.comment') }}<span v-if="impForm.result === 'reject'" class="req">*</span></label>
        <el-input
          v-model="impForm.comment"
          type="textarea"
          :rows="3"
          :placeholder="impForm.result === 'reject' ? $t('incidents.approvals.rejectCommentPh') : $t('incidents.approvals.approveCommentPh')"
        />
      </div>
      <template #footer>
        <button class="btn" @click="impVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="submitting" @click="submitImpReview">{{ $t('common.confirm') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { improvementApi, leaveApi, scheduleApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { addDays, fmtTime, statusLabel } from '@/utils/format'

const auth = useAuthStore()
const meta = useMetaStore()
const { t, tm, rt } = useI18n()

const submitting = ref(false)

const pendingRows = ref<any[]>([])
const pendingTotal = ref(0)
const pendingLoading = ref(false)

const impRows = ref<any[]>([])
const impTotal = ref(0)
const impLoading = ref(false)

const recordStatus = ref('all')
const recordApplicant = ref('')
// 审批记录申请人筛选候选：排除管理员账号
const applicantOptions = computed(() => meta.users.filter((u) => u.role !== 'admin'))
const recordFrom = ref('')
const recordTo = ref('')
const recordRows = ref<any[]>([])
const recordTotal = ref(0)
const recordPage = ref(1)
const recordSize = 10
const recordLoading = ref(false)

const approveVisible = ref(false)
const rejectVisible = ref(false)
const impVisible = ref(false)
const currentRow = ref<any>(null)
const currentImp = ref<any>(null)
const approveRows = ref<Array<{ date: string; shift_name: string; shift_time: string; backup_user_id: string }>>([])
const leaveTasks = ref<any[]>([])
// 请假区间内每天同班次实际在岗的其他人员
const sameShiftByDate = ref<Record<string, any[]>>({})
const approveComment = ref('')
const rejectComment = ref('')
const impForm = reactive({ result: 'approve', owner_id: '', comment: '' })

// 顶班人可选全部在岗人员（排除管理员账号）；同班次人员仅用于提示与排序。
const backupCandidates = computed(() =>
  meta.users.filter(
    (u) =>
      (u.status || 'active') === 'active' &&
      u.role !== 'admin' &&
      String(u.id) !== String(currentRow.value?.user_id)
  )
)

function sameShiftOn(date: string) {
  return sameShiftByDate.value[date] || []
}

function hasSameShift(date: string) {
  return sameShiftOn(date).length > 0
}

function sameShiftNames(date: string) {
  return sameShiftOn(date).map((u) => u.name).join(t('incidents.separator')) || '—'
}

function isSameShift(date: string, user: any) {
  return sameShiftOn(date).some((u) => String(u.id) === String(user.id))
}


const recordPages = computed(() => Math.max(1, Math.ceil(recordTotal.value / recordSize)))
const recordPageSafe = computed(() => Math.min(Math.max(1, recordPage.value), recordPages.value))
const hasRecordFilter = computed(
  () => !!recordApplicant.value || recordStatus.value !== 'all' || !!recordFrom.value || !!recordTo.value
)
const leaveTaskTotal = computed(() => leaveTasks.value.filter((t) => t.status !== 'cancelled').length)

function dateList(start: string, end: string) {
  const out: string[] = []
  if (!start || !end) return out
  let d = start
  let guard = 0
  while (d <= end && guard < 62) {
    out.push(d)
    d = addDays(d, 1)
    guard++
  }
  return out
}

function leaveDateLabel(row: any) {
  if (!row) return ''
  const dates = dateList(row.start_date, row.end_date)
  if (!dates.length) return row.start_date || '—'
  return dates.length > 1
    ? t('incidents.approvals.dateRange', { start: dates[0], end: dates[dates.length - 1], count: dates.length })
    : dates[0]
}

function leaveSpan(row: any) {
  if (!row) return ''
  if (row.mode === 'hours') return `${row.start_time || ''}-${row.end_time || ''}`
  return t('incidents.approvals.fullDay')
}

function shiftLabel(row: any) {
  if (!row?.shift) return '—'
  return `${row.shift.name} ${row.shift.start_time}-${row.shift.end_time}`
}

function weekdayOf(date: string) {
  if (!date) return ''
  const d = new Date(`${date}T00:00:00`)
  // 星期文案复用 common.weekdays 数组
  const list = tm('common.weekdays') as unknown as string[]
  return Array.isArray(list) ? String(rt(list[d.getDay()] as any)) : ''
}

function backupNames(row: any) {
  const names = (row.backups || []).map((b: any) => b.backup_user?.name).filter(Boolean)
  return names.length ? Array.from(new Set(names)).join(t('incidents.separator')) : '—'
}

function leaveBadge(status: string) {
  return ({ approved: 'green', rejected: 'red', revoked: 'gray' } as Record<string, string>)[status] || 'gray'
}

// 请假状态文案统一走 status.leave.*
function leaveLabel(status: string) {
  return statusLabel('leave', status)
}

function taskCountFor(row: { date: string }) {
  const shiftId = currentRow.value?.shift?.id
  return leaveTasks.value.filter(
    (t) => t.status !== 'cancelled' && t.task_date === row.date && String(t.shift_id) === String(shiftId)
  ).length
}

async function loadPending() {
  pendingLoading.value = true
  try {
    const res = await leaveApi.pending({ all: true })
    pendingRows.value = res.list || []
    pendingTotal.value = res.total || 0
  } finally {
    pendingLoading.value = false
  }
}

async function loadImprovements() {
  impLoading.value = true
  try {
    const res = await improvementApi.list({ status: 'pending', all: true, with_stats: false })
    impRows.value = res.list || []
    impTotal.value = res.total || 0
  } finally {
    impLoading.value = false
  }
}

async function loadRecords() {
  recordLoading.value = true
  try {
    const params: Record<string, any> = {
      page: recordPage.value,
      size: recordSize,
      statuses: recordStatus.value === 'all' ? 'approved,rejected,revoked' : recordStatus.value
    }
    if (recordApplicant.value) params.user_id = recordApplicant.value
    if (recordFrom.value) params.date_from = recordFrom.value
    if (recordTo.value) params.date_to = recordTo.value
    const res = await leaveApi.records(params)
    recordRows.value = res.list || []
    recordTotal.value = res.total || 0
    const pages = Math.max(1, Math.ceil(recordTotal.value / recordSize))
    if (recordPage.value > pages) {
      // 筛选后总页数变小，回退到最后一页重取一次。
      recordPage.value = pages
      const retry = await leaveApi.records({ ...params, page: pages })
      recordRows.value = retry.list || []
      recordTotal.value = retry.total || 0
    }
  } finally {
    recordLoading.value = false
  }
}

function searchRecords() {
  recordPage.value = 1
  void loadRecords()
}

async function refreshAll() {
  await Promise.all([loadPending(), loadImprovements(), loadRecords()])
}

function weekStartOf(date: string) {
  const d = new Date(`${date}T00:00:00`)
  const day = d.getDay()
  d.setDate(d.getDate() + (day === 0 ? -6 : 1 - day))
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

async function openApprove(row: any) {
  currentRow.value = row
  approveComment.value = ''
  leaveTasks.value = []
  sameShiftByDate.value = {}
  approveRows.value = dateList(row.start_date, row.end_date).map((date) => {    const existing = (row.backups || []).find((b: any) => b.date === date)
    return {
      date,
      shift_name: row.shift?.name || '—',
      shift_time: row.shift ? `${row.shift.start_time}-${row.shift.end_time}` : '',
      backup_user_id: existing?.backup_user?.id || ''
    }
  })
  approveVisible.value = true
  const dates = dateList(row.start_date, row.end_date)
  const weeks = Array.from(new Set(dates.map((d) => weekStartOf(d))))
  try {
    const [res, ...cals] = await Promise.all([
      taskApi.list({
        assignee: row.user_id,
        date_from: row.start_date,
        date_to: row.end_date,
        all: true
      }),
      ...weeks.map((w) => scheduleApi.calendar(w))
    ])
    leaveTasks.value = res.list || []
    const map: Record<string, any[]> = {}
    const shiftID = String(row.shift_id || '')
    for (const cal of cals) {
      for (const r of cal?.rows || []) {
        for (const c of r.cells || []) {
          if (c.date < row.start_date || c.date > row.end_date) continue
          for (const e of c.entries || []) {
            if (String(e.shift?.id) !== shiftID || e.status !== 'normal') continue
            const u = e.user
            if (!u?.id || String(u.id) === String(row.user_id)) continue
            const list = map[c.date] || (map[c.date] = [])
            if (!list.some((x) => String(x.id) === String(u.id))) list.push(u)
          }
        }
      }
    }
    sameShiftByDate.value = map
  } catch {
    leaveTasks.value = []
    sameShiftByDate.value = {}
  }
}

async function submitApprove() {
  if (!currentRow.value) return
  const required = approveRows.value.find((r) => !r.backup_user_id && !hasSameShift(r.date))
  if (required) {
    ElMessage.warning(t('incidents.approvals.msg.noSameShift', { date: required.date }))
    return
  }
  const conflict = approveRows.value.find(
    (r) => r.backup_user_id && sameShiftOn(r.date).some((u) => String(u.id) === String(r.backup_user_id))
  )
  if (conflict) {
    ElMessage.warning(t('incidents.approvals.msg.conflict', { date: conflict.date }))
    return
  }
  submitting.value = true
  try {
    const backups = approveRows.value
      .filter((r) => r.backup_user_id)
      .map((r) => ({ date: r.date, backup_user_id: r.backup_user_id }))
    const res = await leaveApi.approve(currentRow.value.id, { backups, comment: approveComment.value })
    ElMessage.success(
      t('incidents.approvals.msg.approved', {
        moved: res.moved_tasks || 0,
        cancelled: res.cancelled_tasks || 0,
        vacancy: res.vacancy_dates || 0
      })
    )
    approveVisible.value = false
    await Promise.all([loadPending(), loadRecords()])
  } finally {
    submitting.value = false
  }
}

function openReject(row: any) {
  currentRow.value = row
  rejectComment.value = ''
  rejectVisible.value = true
}

async function submitReject() {
  if (!currentRow.value) return
  if (!rejectComment.value.trim()) {
    ElMessage.warning(t('incidents.approvals.msg.rejectCommentRequired'))
    return
  }
  submitting.value = true
  try {
    await leaveApi.reject(currentRow.value.id, rejectComment.value.trim())
    ElMessage.success(t('incidents.approvals.msg.rejected'))
    rejectVisible.value = false
    await Promise.all([loadPending(), loadRecords()])
  } finally {
    submitting.value = false
  }
}

function openImpReview(row: any) {
  currentImp.value = row
  Object.assign(impForm, {
    result: 'approve',
    owner_id: row.owner?.id || '',
    comment: ''
  })
  impVisible.value = true
}

async function submitImpReview() {
  if (!currentImp.value) return
  if (impForm.result === 'approve' && !impForm.owner_id) {
    ElMessage.warning(t('incidents.approvals.msg.ownerRequired'))
    return
  }
  if (impForm.result === 'reject' && !impForm.comment.trim()) {
    ElMessage.warning(t('incidents.approvals.msg.impRejectCommentRequired'))
    return
  }
  submitting.value = true
  try {
    if (impForm.result === 'approve') {
      await improvementApi.approve(currentImp.value.id, {
        owner_id: impForm.owner_id,
        due_date: currentImp.value.due_date || '',
        comment: impForm.comment
      })
      ElMessage.success(t('incidents.approvals.msg.impApproved'))
    } else {
      await improvementApi.reject(currentImp.value.id, impForm.comment.trim())
      ElMessage.success(t('incidents.approvals.msg.impRejected'))
    }
    impVisible.value = false
    await loadImprovements()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await refreshAll()
})
</script>
