<template>
  <div class="page">
    <div v-if="!auth.isManager" class="warn-line mb">
      当前登录为值班员（{{ auth.user?.name }}），只能查看审批单。审批需由主管或管理员处理。
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">待审批请假 <span class="badge amber">{{ pendingTotal }}</span></div>
        <span class="hint">通过时按班次分别指定顶班人，系统自动按班次改派任务</span>
      </div>
      <div class="card-body tight">
        <div v-if="pendingRows.length" v-loading="pendingLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 140px">申请人</th>
                <th>请假日期 / 班次</th>
                <th>事由</th>
                <th style="width: 150px">提交时间</th>
                <th class="right" style="width: 130px">操作</th>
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
                  <div class="muted xs">{{ shiftLabel(row) }} · 请假 {{ leaveSpan(row) }}</div>
                </td>
                <td style="max-width: 280px"><span :class="{ nil: (row.reason || '—') === '—' }">{{ row.reason || '—' }}</span></td>
                <td class="muted xs">{{ fmtTime(row.created_at) }}</td>
                <td class="right nowrap">
                  <button class="btn sm primary" :disabled="!auth.isManager" @click="openApprove(row)">通过</button>
                  <button class="btn sm danger" style="margin-left: 6px" :disabled="!auth.isManager" @click="openReject(row)">驳回</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="pendingLoading" class="empty"><div class="big">✓</div>暂无待审批的请假单</div>
      </div>
      <div class="card-foot">
        审批通过效果：排班表当天按班次显示「请假 + 顶班人」；未指派顶班的班次显示「空缺」并取消待办任务。该值班员当天的巡检/计划任务按班次改派给对应顶班人，并记入审计日志。
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">待审批改进项 <span class="badge amber">{{ impTotal }}</span></div>
        <span class="hint">任何角色均可提交，由主管审批并指派责任人</span>
      </div>
      <div class="card-body tight">
        <div v-if="impRows.length" v-loading="impLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 120px">编号</th>
                <th>问题 / 措施</th>
                <th style="width: 120px">项目</th>
                <th style="width: 90px">提交人</th>
                <th style="width: 130px">责任人 / 截止</th>
                <th class="right" style="width: 90px">操作</th>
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
                  <span v-else class="muted xs">未关联项目</span>
                </td>
                <td class="xs"><span :class="{ nil: (row.submitter?.name || '—') === '—' }">{{ row.submitter?.name || '—' }}</span></td>
                <td class="xs">
                  <template v-if="row.owner?.name">{{ row.owner.name }}</template>
                  <span v-else class="muted">审批时指派</span>
                  <div class="muted xs">截止 <span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span></div>
                </td>
                <td class="right nowrap">
                  <button v-if="auth.isManager" class="btn sm primary" @click="openImpReview(row)">审批</button>
                  <button v-else class="btn sm" @click="$router.push(`/improvements/${row.id}`)">查看</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="impLoading" class="empty"><div class="big">✓</div>暂无待审批的改进项</div>
      </div>
      <div class="card-foot">
        通过时须指派责任人，改进项进入「进行中」；驳回需填写原因，提交人可修改后重新提交。审批动作写入审计日志。
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">审批记录 <span class="badge gray">{{ recordTotal }}</span></div>
        <span class="hint">按申请人 / 结果 / 请假日期筛选</span>
      </div>
      <div class="card-body" style="padding: 9px 12px; border-bottom: 1px solid #f1f4f7">
        <div class="row wrap" style="gap: 12px; align-items: center">
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">申请人</span>
            <el-select v-model="recordApplicant" size="small" style="width: 124px" @change="searchRecords">
              <el-option label="全部" value="" />
              <el-option v-for="u in applicantOptions" :key="u.id" :label="u.name" :value="String(u.id)" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">结果</span>
            <el-select v-model="recordStatus" size="small" style="width: 104px" @change="searchRecords">
              <el-option label="全部" value="all" />
              <el-option label="已通过" value="approved" />
              <el-option label="已驳回" value="rejected" />
              <el-option label="已撤回" value="revoked" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 6px; flex-wrap: nowrap">
            <span class="muted small">请假日期</span>
            <el-date-picker
              v-model="recordFrom"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              placeholder="开始日期"
              style="width: 138px"
              @change="searchRecords"
            />
            <span class="muted small">至</span>
            <el-date-picker
              v-model="recordTo"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              placeholder="结束日期"
              style="width: 138px"
              @change="searchRecords"
            />
          </div>
          <span class="spacer"></span>
          <span class="muted xs">筛选后 <span class="strong">{{ recordTotal }}</span> 条</span>
        </div>
      </div>
      <div class="card-body tight">
        <div v-if="recordRows.length" v-loading="recordLoading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 120px">申请人</th>
                <th style="width: 220px">日期</th>
                <th>事由</th>
                <th style="width: 80px">结果</th>
                <th style="width: 120px">审批人 / 顶班人</th>
                <th style="width: 140px">审批时间</th>
                <th>审批意见</th>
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
                  <div v-if="(row.backups || []).length" class="muted xs">顶班：{{ backupNames(row) }}</div>
                </td>
                <td class="muted xs">{{ fmtTime(row.decided_at) }}</td>
                <td class="muted xs"><span :class="{ nil: (row.comment || '—') === '—' }">{{ row.comment || '—' }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else v-loading="recordLoading" class="empty"><div class="big">◌</div>{{ hasRecordFilter ? '没有符合筛选条件的审批记录' : '暂无审批记录' }}</div>
      </div>
      <div class="card-foot pager">
        <span class="pager-info">共 {{ recordTotal }} 条 · 第 {{ recordPageSafe }} / {{ recordPages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="recordPageSafe <= 1 || recordLoading" @click="recordPage--; loadRecords()">上一页</button>
        <button class="btn sm" :disabled="recordPageSafe >= recordPages || recordLoading" @click="recordPage++; loadRecords()">下一页</button>
      </div>
    </div>

    <el-dialog
      v-model="approveVisible"
      :title="`审批请假 · ${currentRow?.user?.name || ''} ${currentRow ? leaveDateLabel(currentRow) : ''}`"
      width="680px"
    >
      <div v-if="currentRow" class="info-grid mb">
        <div><div class="k">请假日期</div><div class="v">{{ leaveDateLabel(currentRow) }}</div></div>
        <div><div class="k">请假时段</div><div class="v">{{ leaveSpan(currentRow) }}</div></div>
        <div><div class="k">涉及班次</div><div class="v">{{ approveRows.length }} 个（{{ approveRows.length }} 天有排班）</div></div>
        <div><div class="k">请假事由</div><div class="v"><span :class="{ nil: (currentRow.reason || '—') === '—' }">{{ currentRow.reason || '—' }}</span></div></div>
        <div><div class="k">当班任务</div><div class="v">{{ leaveTaskTotal }} 个（将按日期与班次改派）</div></div>
      </div>

      <div v-if="!approveRows.length" class="warn-line mb">该请假周期内已无排班，无法指派顶班人。</div>
      <template v-else>
        <div v-for="row in approveRows" :key="row.date" class="field">
          <label>{{ row.date }} {{ weekdayOf(row.date) }} · {{ row.shift_name }} 顶班人<span class="muted xs">（留空记为空缺）</span></label>
          <el-select v-model="row.backup_user_id" filterable style="width: 100%">
            <el-option v-if="hasSameShift(row.date)" label="暂不指派（记为空缺）" value="" />
            <el-option
              v-for="u in backupCandidates"
              :key="u.id"
              :label="`${u.name} · ${u.team || '—'}${isSameShift(row.date, u) ? '（同班次·已在岗）' : ''}`"
              :value="u.id"
              :disabled="isSameShift(row.date, u)"
            />
          </el-select>
          <div class="hint mt-s">
            {{ row.shift_name }} {{ row.shift_time }} · 当班任务 {{ taskCountFor(row) }} 个，通过后改派给该顶班人。
          </div>
          <div v-if="hasSameShift(row.date)" class="hint mt-s">
            同班次在岗：{{ sameShiftNames(row.date) }}，该班次仍有人值班，可不指派并记为空缺。
          </div>
          <div v-else class="hint mt-s" style="color: #b45309">
            该班次没有同班次在岗人员，必须指定顶班人。
          </div>
        </div>
        <div v-if="approveRows.length > 1" class="hint mb">
          该请假涉及 {{ approveRows.length }} 个班次，可分别为每个日期、每个班次指定顶班人；未指定的班次记为空缺。
        </div>
      </template>

      <div class="field">
        <label>审批意见</label>
        <el-input v-model="approveComment" placeholder="例如：已确认顶班人，注意交接未闭合故障" />
      </div>

      <div class="hint mb">顶班人从下拉中选择，已有同班次人员在岗时会标注「同班次·已在岗」且不可重复指派；此时可留空记为空缺，否则必须指定顶班人。</div>
      <div class="warn-line">
        通过后将立即生效：排班表每天按班次显示「请假 + 顶班人」或「空缺」，{{ leaveTaskTotal }} 个当班任务按日期和班次改派给顶班人；无人顶班时任务保持原负责人，不自动取消。
      </div>

      <template #footer>
        <button class="btn" @click="approveVisible = false">取消</button>
        <button class="btn primary" :disabled="submitting" @click="submitApprove">通过并保存</button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="rejectVisible"
      :title="`驳回请假 · ${currentRow?.user?.name || ''} ${currentRow ? leaveDateLabel(currentRow) : ''}`"
      width="540px"
    >
      <div v-if="currentRow" class="hint mb">
        申请人：{{ currentRow.user?.name }}；日期：{{ leaveDateLabel(currentRow) }}；时段：{{ leaveSpan(currentRow) }}；事由：<span :class="{ nil: (currentRow.reason || '—') === '—' }">{{ currentRow.reason || '—' }}</span>
      </div>
      <div class="field">
        <label>驳回意见<span class="req">*</span></label>
        <el-input v-model="rejectComment" type="textarea" :rows="3" placeholder="例如：当日仅你一人值班，无法安排顶班，请改期" />
      </div>
      <div class="hint">驳回后排班保持不变，任务不改派。</div>
      <template #footer>
        <button class="btn" @click="rejectVisible = false">取消</button>
        <button class="btn danger" :disabled="submitting" @click="submitReject">确认驳回</button>
      </template>
    </el-dialog>

    <el-dialog v-model="impVisible" :title="`审批处理 · ${currentImp?.improvement_no || ''}`" width="640px">
      <div v-if="currentImp" class="hint mb">{{ currentImp.title }}</div>
      <div class="field">
        <label>审批结论</label>
        <el-radio-group v-model="impForm.result">
          <el-radio value="approve">审批通过（指派责任人）</el-radio>
          <el-radio value="reject">驳回（要求补充）</el-radio>
        </el-radio-group>
      </div>
      <div v-if="impForm.result === 'approve'" class="field">
        <label>指派责任人<span class="req">*</span></label>
        <el-select v-model="impForm.owner_id" filterable style="width: 100%">
          <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）· ${u.team || '—'}`" :value="u.id" />
        </el-select>
        <div class="hint">审批通过后由该责任人推进，直至验证关闭。</div>
      </div>
      <div class="field">
        <label>{{ impForm.result === 'reject' ? '驳回原因' : '审批意见' }}<span v-if="impForm.result === 'reject'" class="req">*</span></label>
        <el-input
          v-model="impForm.comment"
          type="textarea"
          :rows="3"
          :placeholder="impForm.result === 'reject' ? '例如：缺少量化验收标准与责任人确认，请补充后重新提交' : '例如：措施与根因匹配，同意执行，按周同步进展'"
        />
      </div>
      <template #footer>
        <button class="btn" @click="impVisible = false">取消</button>
        <button class="btn primary" :disabled="submitting" @click="submitImpReview">确认</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { improvementApi, leaveApi, scheduleApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { addDays, fmtTime } from '@/utils/format'

const auth = useAuthStore()
const meta = useMetaStore()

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
  return sameShiftOn(date).map((u) => u.name).join('、') || '—'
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
  return dates.length > 1 ? `${dates[0]} ~ ${dates[dates.length - 1]}（${dates.length} 天）` : dates[0]
}

function leaveSpan(row: any) {
  if (!row) return ''
  if (row.mode === 'hours') return `${row.start_time || ''}-${row.end_time || ''}`
  return '全天'
}

function shiftLabel(row: any) {
  if (!row?.shift) return '—'
  return `${row.shift.name} ${row.shift.start_time}-${row.shift.end_time}`
}

function weekdayOf(date: string) {
  if (!date) return ''
  const d = new Date(`${date}T00:00:00`)
  return `周${['日', '一', '二', '三', '四', '五', '六'][d.getDay()]}`
}

function backupNames(row: any) {
  const names = (row.backups || []).map((b: any) => b.backup_user?.name).filter(Boolean)
  return names.length ? Array.from(new Set(names)).join('、') : '—'
}

function leaveBadge(status: string) {
  return ({ approved: 'green', rejected: 'red', revoked: 'gray' } as Record<string, string>)[status] || 'gray'
}

function leaveLabel(status: string) {
  return ({ approved: '已通过', rejected: '已驳回', revoked: '已撤销' } as Record<string, string>)[status] || status || '—'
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
    ElMessage.warning(`${required.date} 没有同班次在岗人员，请指定顶班人`)
    return
  }
  const conflict = approveRows.value.find(
    (r) => r.backup_user_id && sameShiftOn(r.date).some((u) => String(u.id) === String(r.backup_user_id))
  )
  if (conflict) {
    ElMessage.warning(`${conflict.date} 所选顶班人已在该班次值班，请改为空缺或选择其他人员`)
    return
  }
  submitting.value = true
  try {
    const backups = approveRows.value
      .filter((r) => r.backup_user_id)
      .map((r) => ({ date: r.date, backup_user_id: r.backup_user_id }))
    const res = await leaveApi.approve(currentRow.value.id, { backups, comment: approveComment.value })
    ElMessage.success(
      `审批通过：转派任务 ${res.moved_tasks || 0} 条，取消任务 ${res.cancelled_tasks || 0} 条，空缺 ${res.vacancy_dates || 0} 天`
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
    ElMessage.warning('驳回时必须填写意见')
    return
  }
  submitting.value = true
  try {
    await leaveApi.reject(currentRow.value.id, rejectComment.value.trim())
    ElMessage.success('已驳回该请假申请')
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
    ElMessage.warning('请指派责任人')
    return
  }
  if (impForm.result === 'reject' && !impForm.comment.trim()) {
    ElMessage.warning('驳回时必须填写审批意见')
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
      ElMessage.success('改进项已通过并指派责任人')
    } else {
      await improvementApi.reject(currentImp.value.id, impForm.comment.trim())
      ElMessage.success('已驳回该改进项')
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
