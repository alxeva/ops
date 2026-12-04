<template>
  <div class="page">
    <div class="card">
      <div class="card-head">
        <div class="row" style="gap: 8px; align-items: center; flex-wrap: nowrap">
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">日期</span>
            <el-date-picker
              v-model="filters.date"
              type="date"
              value-format="YYYY-MM-DD"
              :clearable="false"
              style="width: 130px"
              @change="search"
            />
            <button class="btn sm" @click="quickDate(0)">今天</button>
            <button class="btn sm" @click="quickDate(1)">明天</button>
          </div>
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">状态</span>
            <el-select v-model="filters.status" style="width: 100px" @change="search">
              <el-option label="全部" value="" />
              <el-option v-for="(v, k) in TASK_STATUS" :key="k" :label="v.label" :value="k" />
            </el-select>
            <span class="muted small">负责人</span>
            <el-select :model-value="filters.mine ? 'me' : 'all'" style="width: 96px" @change="onOwnerChange">
              <el-option label="全部" value="all" />
              <el-option label="只看我的" value="me" />
            </el-select>
          </div>
          <div class="inline-form" style="gap: 4px; flex-wrap: nowrap">
            <span class="muted small">项目</span>
            <el-select v-model="filters.project_id" clearable filterable placeholder="全部" style="width: 150px" @change="search">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
        </div>
      </div>
      <div class="card-body tight">
        <div class="row wrap" style="padding: 8px 12px; gap: 8px; border-bottom: 1px solid #f1f4f7">
          <span class="badge gray">当日任务 {{ counts.all }}</span>
          <span class="badge gray">待执行 {{ counts.todo }}</span>
          <span class="badge blue">执行中 {{ counts.doing }}</span>
          <span class="badge green">已完成 {{ counts.done }}</span>
          <span v-if="counts.cancelled" class="badge gray">已取消 {{ counts.cancelled }}</span>
          <span v-if="filters.project_id" class="badge purple">项目：<span :class="{ nil: (meta.project(filters.project_id)?.name || '—') === '—' }">{{ meta.project(filters.project_id)?.name || '—' }}</span></span>
          <span class="spacer"></span>
          <button v-if="canCreateTask" class="btn sm primary" @click="openPlanTask">{{ auth.isManager ? '新建计划任务' : '新建任务' }}</button>
        </div>

        <div class="table-wrap">
          <el-table :data="rows" size="small" v-loading="loading">
            <template #empty>
              <div class="empty"><div class="big">▦</div>没有符合条件的任务，换一天或调整筛选看看</div>
            </template>
            <el-table-column label="任务编号" width="140">
              <template #default="{ row }">
                <span class="mono muted" :style="row.status === 'cancelled' ? 'text-decoration: line-through' : ''"><span :class="{ nil: (row.task_no || '—') === '—' }">{{ row.task_no || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column label="任务" min-width="220">
              <template #default="{ row }">
                <div>
                  <a class="btn-link" @click="$router.push(`/tasks/${row.id}`)">{{ row.title }}</a>
                </div>
                <div v-if="taskExtra(row)" class="muted xs">{{ taskExtra(row) }}</div>
              </template>
            </el-table-column>
            <el-table-column label="类型" width="80">
              <template #default="{ row }">
                <span class="badge" :class="row.kind === 'plan' ? 'purple' : 'gray'">
                  {{ row.kind === 'plan' ? '计划' : '巡检' }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="项目" min-width="150">
              <template #default="{ row }">
                <span v-if="row.project_name" class="badge blue">{{ row.project_name }}</span>
                <span v-else class="muted xs">—</span>
              </template>
            </el-table-column>
            <el-table-column label="环境" width="90">
              <template #default="{ row }">
                <span class="badge gray"><span :class="{ nil: (meta.envLabel(row.env_code) || row.env_code || '—') === '—' }">{{ meta.envLabel(row.env_code) || row.env_code || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column label="执行对象" width="130">
              <template #default="{ row }">
                <span
                  v-if="row.executors?.length > 1"
                  :title="row.executors.map((e: any) => e.name).join('、')"
                >{{ row.assignee?.name || '—' }} 等{{ row.executors.length }}人</span>
                <span v-else :class="{ nil: (row.assignee?.name || '—') === '—' }">{{ row.assignee?.name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="日期 / 班次" width="170">
              <template #default="{ row }">
                <span>{{ row.task_date }}</span>
                <span class="muted"> / </span>
                <span class="badge gray"><span :class="{ nil: (row.shift_name || row.task_time || '—') === '—' }">{{ row.shift_name || row.task_time || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column label="检查项" width="150">
              <template #default="{ row }">
                <span class="num">{{ row.progress?.done || 0 }}/{{ row.progress?.total || 0 }}</span>
                <span v-if="row.abnormal > 0" class="badge red" style="margin-left: 8px;">异常</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <span class="badge" :class="taskCls(row)">{{ taskLabel(row) }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">共 {{ total }} 条 · 第 {{ page }} / {{ pages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="turn(-1)">上一页</button>
        <button class="btn sm" :disabled="page >= pages" @click="turn(1)">下一页</button>
      </div>
    </div>
    <div class="hint mt-s">任务实例由巡检模板在排班生成后自动创建；请假审批通过后，当班任务自动改派给顶班人。</div>

    <el-dialog v-model="planVisible" title="新建计划任务" width="640px">
      <el-form :model="planForm" label-width="96px">
        <el-form-item label="任务标题" required>
          <el-input v-model="planForm.title" placeholder="例如：核心交易库索引优化实施" />
        </el-form-item>
        <el-form-item label="所属项目">
          <el-select v-model="planForm.project_id" clearable placeholder="不关联项目" style="width: 100%" @change="onPlanProjectChange">
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="部署环境" required>
          <el-select v-model="planForm.env_code" :disabled="!planEnvOptions.length" style="width: 100%">
            <el-option v-if="!planEnvOptions.length" label="不关联项目" value="" />
            <el-option v-for="code in planEnvOptions" :key="code" :label="meta.envLabel(code) || code" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item label="负责人" required>
          <el-select v-model="planForm.assignee_id" filterable :disabled="!auth.isManager" style="width: 100%">
            <el-option v-for="u in activeUsers" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
          <div v-if="!auth.isManager" class="muted xs" style="margin-top: 4px">值班期间新建任务，责任人固定为本人</div>
        </el-form-item>
        <el-form-item label="计划日期" required>
          <el-date-picker v-model="planForm.task_date" type="date" value-format="YYYY-MM-DD" style="width: 180px" />
          <el-time-picker v-model="planForm.task_time" value-format="HH:mm" format="HH:mm" placeholder="计划时间" style="width: 150px; margin-left: 8px" />
        </el-form-item>
        <el-form-item label="执行项" required>
          <el-input v-model="planForm.items_text" type="textarea" :rows="4" placeholder="每行一条" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="planForm.description" placeholder="变更单号、协作方等" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="planVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitPlanTask">创建任务</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { TASK_STATUS, addDays, today } from '@/utils/format'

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
const filters = reactive({ status: '', project_id: '', date: today(), mine: false })

const planVisible = ref(false)
const planForm = reactive<any>({
  title: '',
  description: '',
  project_id: '',
  env_code: '',
  task_date: today(),
  task_time: '10:00',
  assignee_id: '',
  items_text: ''
})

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
  if (row.status === 'cancelled') return '已取消'
  if (row.status === 'done') return '已完成'
  return (row.progress?.done || 0) > 0 ? '执行中' : '待执行'
}
function taskCls(row: any) {
  if (row.status === 'cancelled') return 'gray'
  if (row.status === 'done') return 'green'
  return (row.progress?.done || 0) > 0 ? 'blue' : 'gray'
}

function taskExtra(row: any) {
  const bits: string[] = []
  if (row.status === 'cancelled') {
    bits.push(`已取消：${row.cancel_reason || '—'}${row.cancelled_by_name ? `（${row.cancelled_by_name}）` : ''}`)
  }
  if (row.reassigned_from || row.origin_assignee) {
    bits.push(`顶班改派自 ${row.reassigned_from?.name || row.origin_assignee?.name || '—'}`)
  }
  if (row.handovers?.length) bits.push('已转派')
  return bits.join(' · ')
}

async function load() {
  loading.value = true
  try {
    const res = await taskApi.list({
      date: filters.date,
      status: filters.status,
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

function quickDate(offset: number) {
  filters.date = offset === 0 ? today() : addDays(today(), offset)
  search()
}

function onOwnerChange(v: any) {
  filters.mine = v === 'me'
  search()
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
  Object.assign(planForm, {
    title: '',
    description: '',
    project_id: filters.project_id,
    env_code: (project?.env_codes || [])[0] || '',
    task_date: filters.date || today(),
    task_time: '10:00',
    // 默认负责人：当前用户为非 admin 时取本人，否则取第一个可选人员（admin 不可作为负责人）
    assignee_id: auth.user && auth.user.role !== 'admin' && auth.user.id ? auth.user.id : activeUsers.value[0]?.id || '',
    items_text: ''
  })
  planVisible.value = true
}

async function submitPlanTask() {
  if (!auth.isManager) planForm.assignee_id = auth.user?.id || ''
  if (!planForm.title.trim()) {
    ElMessage.warning('请填写任务标题')
    return
  }
  if (!planForm.assignee_id) {
    ElMessage.warning('请选择负责人')
    return
  }
  if (!planForm.task_date) {
    ElMessage.warning('请选择计划日期')
    return
  }
  if (planEnvOptions.value.length && !planForm.env_code) {
    ElMessage.warning('请选择部署环境')
    return
  }
  const items = planForm.items_text
    .split('\n')
    .map((v: string) => v.trim())
    .filter(Boolean)
  if (!items.length) {
    ElMessage.warning('请至少填写一个执行项')
    return
  }
  saving.value = true
  try {
    const res = await taskApi.createPlan({
      title: planForm.title.trim(),
      description: planForm.description,
      project_id: planForm.project_id,
      env_code: planForm.env_code,
      task_date: planForm.task_date,
      task_time: planForm.task_time || '10:00',
      assignee_id: planForm.assignee_id,
      items
    })
    ElMessage.success('计划任务已创建')
    planVisible.value = false
    router.push(`/tasks/${res.id}`)
  } catch {
    // 接口错误已由请求层提示
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
