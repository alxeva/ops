<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">任何人都可以提交改进项；提交后进入「待审批」，由管理员审批通过后才进入执行。逾期未完成会在列表与看板高亮。</span>
      <span v-if="filters.project_id" class="badge purple">项目：{{ projectName }}</span>
      <div class="spacer"></div>
      <div class="tabs" style="border: none; margin: 0">
        <div class="tab" :class="{ active: view === 'list' }" @click="switchView('list')">列表</div>
        <div class="tab" :class="{ active: view === 'kanban' }" @click="switchView('kanban')">看板</div>
      </div>
      <button class="btn primary" style="margin-left: 8px" @click="openCreate">提交改进项</button>
    </div>

    <div class="card mb">
      <div class="card-body" style="padding: 9px 12px">
        <div class="row" style="gap: 14px; flex-wrap: nowrap">
          <div class="inline-form">
            <span class="muted small">状态</span>
            <el-select v-model="filters.status" size="small" style="width: 112px" @change="search">
              <el-option label="全部" value="all" />
              <el-option v-for="(label, k) in STATUS_LABEL" :key="k" :label="label" :value="k" />
            </el-select>
          </div>
          <div class="inline-form">
            <span class="muted small">责任人</span>
            <el-select v-model="filters.owner" size="small" style="width: 104px" @change="search">
              <el-option label="全部" value="all" />
              <el-option label="只看我的" value="me" />
            </el-select>
          </div>
          <div class="inline-form">
            <span class="muted small">项目</span>
            <el-select v-model="filters.project_id" size="small" clearable filterable placeholder="全部项目" style="width: 150px" @change="search">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
          <span class="spacer"></span>
          <span v-if="stats.pending" class="badge amber">待审批 {{ stats.pending }}</span>
          <span class="badge blue">进行中 {{ stats.ongoing }}</span>
          <span class="badge green">已完成 {{ stats.done }}</span>
          <span v-if="stats.overdue" class="badge red">逾期 {{ stats.overdue }}</span>
        </div>
      </div>
    </div>

    <div v-if="view === 'list'" class="card">
      <div class="card-body tight">
        <div v-loading="loading" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>编号</th>
                <th>问题描述</th>
                <th>项目</th>
                <th>提交人</th>
                <th>责任人</th>
                <th>优先级</th>
                <th>截止时间</th>
                <th>状态</th>
                <th>来源</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.id" :class="{ 'row-overdue': isOverdue(row) }">
                <td class="mono muted">{{ row.improvement_no }}</td>
                <td>
                  <div class="strong"><a class="btn-link" @click="goDetail(row)">{{ row.title }}</a></div>
                  <div v-if="isOverdue(row)" class="xs" style="color: #b91c1c">已逾期 {{ overdueDays(row) }} 天</div>
                </td>
                <td>
                  <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
                  <span v-else class="muted xs">未关联项目</span>
                </td>
                <td class="xs"><span :class="{ nil: (row.submitter?.name || '—') === '—' }">{{ row.submitter?.name || '—' }}</span></td>
                <td>
                  <template v-if="row.owner?.name">{{ row.owner.name }}</template>
                  <span v-else class="muted">待指派</span>
                </td>
                <td><span class="badge" :class="priorityBadge(row.priority)">{{ priorityLabel(row.priority) }}优先级</span></td>
                <td :class="isOverdue(row) ? 'strong' : 'muted'" :style="isOverdue(row) ? 'color:#b91c1c' : ''"><span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span></td>
                <td><span class="badge" :class="statusBadge(row.status)">{{ statusLabel(row.status) }}</span></td>
                <td class="xs">
                  <a v-if="row.source_incident_id" class="btn-link" @click="$router.push(`/incidents/${row.source_incident_id}`)">故障单</a>
                  <span v-else class="muted">手工登记</span>
                </td>
              </tr>
              <tr v-if="!rows.length">
                <td colspan="9"><div class="empty"><div class="big">◌</div>没有符合条件的改进项</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">共 {{ total }} 条 · 第 {{ page }} / {{ totalPages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="stepPage(-1)">上一页</button>
        <button class="btn sm" :disabled="page >= totalPages" @click="stepPage(1)">下一页</button>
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
                <span class="badge" :class="priorityBadge(row.priority)">{{ priorityLabel(row.priority) }}优先级</span>
              </div>
              <div class="strong mt-s" style="font-size: 12.5px; line-height: 1.5">{{ row.title }}</div>
              <div class="xs muted mt-s">{{ row.owner?.name || '待指派' }} · 截止 <span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span></div>
              <div class="row mt-s" style="justify-content: space-between">
                <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
                <span v-else class="muted xs">未关联项目</span>
                <span v-if="isOverdue(row)" class="badge red">逾期{{ overdueDays(row) }}天</span>
              </div>
              <div v-if="row.source_incident_id" class="xs mt-s">
                <a class="btn-link" @click.stop="$router.push(`/incidents/${row.source_incident_id}`)">来源 故障单</a>
              </div>
            </div>
            <div v-if="!rowsByStatus(col).length" class="empty" style="padding: 16px 6px">暂无</div>
          </div>
        </div>
      </div>
      <div v-if="rejectedCount" class="hint mt">另有 {{ rejectedCount }} 项已驳回，可在列表视图查看。</div>
    </div>

    <div class="card mt">
      <div class="card-head"><div class="card-title">口径说明</div></div>
      <div class="card-body">
        <div class="hint">
          改进项完成率 = 状态为「已验证 / 已关闭」的改进项 ÷ 统计区间内创建的改进项；逾期判定 = 截止日期早于今天且状态未到「已验证 / 已关闭」。改进项与来源故障单、来源巡检任务均保留 ID 关联，可从任意一侧跳转。
        </div>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" title="新建改进项" width="660px">
      <div class="field">
        <label>问题描述<span class="req">*</span></label>
        <el-input v-model="form.title" placeholder="一句话描述要解决的问题" />
      </div>
      <div class="field">
        <label>所属项目<span class="req">*</span></label>
        <el-select v-model="form.project_id" filterable style="width: 100%">
          <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
        </el-select>
      </div>
      <div class="field-row">
        <div class="field">
          <label>截止时间<span class="req">*</span></label>
          <el-date-picker v-model="form.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </div>
        <div class="field">
          <label>优先级</label>
          <el-select v-model="form.priority" style="width: 100%">
            <el-option label="高" value="high" />
            <el-option label="中" value="medium" />
            <el-option label="低" value="low" />
          </el-select>
        </div>
      </div>
      <div class="field">
        <label>根因分析</label>
        <el-input v-model="form.root_cause" type="textarea" :rows="3" placeholder="为什么会发生" />
      </div>
      <div class="field">
        <label>改进措施</label>
        <el-input v-model="form.measure" type="textarea" :rows="3" placeholder="要做什么、如何验证" />
      </div>
      <div class="hint">任何人可提交改进项，提交后状态为"待审批"，由主管审批并指派责任人后进入执行。</div>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submit">提交改进项</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { improvementApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { PRIORITY_LABEL, addDays, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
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
  project_id: (route.query.project_id as string) || ''
})

const KANBAN_COLUMNS = ['pending', 'ongoing', 'verified', 'closed']
const STATUS_LABEL: Record<string, string> = {
  pending: '待审批',
  rejected: '已驳回',
  evaluating: '待评估',
  ongoing: '进行中',
  verified: '已验证',
  closed: '已关闭'
}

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

const priorityBadge = (p: string) => ({ high: 'red', medium: 'amber', low: 'gray' } as Record<string, string>)[p] || 'gray'
const priorityLabel = (p: string) => PRIORITY_LABEL[p] || p || '—'
const statusBadge = (status: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const statusLabel = (status: string) => STATUS_LABEL[status] || status || '—'
const isOverdue = (row: any) =>
  !!row?.due_date && row.due_date < today() && row.status !== 'closed' && row.status !== 'verified' && row.status !== 'rejected'
const overdueDays = (row: any) => {
  if (!row?.due_date) return 0
  return Math.max(0, Math.round((new Date(today()).getTime() - new Date(row.due_date).getTime()) / 86400000))
}
const rowsByStatus = (status: string) => kanbanRows.value.filter((r: any) => r.status === status)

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
  router.push(`/improvements/${row.id}`)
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
    ElMessage.warning('请填写问题描述')
    return
  }
  if (!form.project_id) {
    ElMessage.warning('请选择所属项目')
    return
  }
  if (!form.due_date) {
    ElMessage.warning('请填写截止时间')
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
    ElMessage.success('改进项已提交，等待主管审批')
    dialogVisible.value = false
    router.push(`/improvements/${res.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
})
</script>
