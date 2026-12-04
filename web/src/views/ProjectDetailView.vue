<template>
  <div class="page" v-if="detail">
    <div class="row mb">
      <a class="btn-link" @click="router.push('/projects')">← 返回项目列表</a>
    </div>

    <div class="card">
      <div class="card-head" style="align-items: flex-start">
        <div>
          <div class="detail-title">
            {{ project.name }}
            <span class="badge" :class="statusBadge(project.status)">{{ statusLabel(project.status) }}</span>
          </div>
          <div class="detail-meta">
            <span class="mono">{{ project.code }}</span>
            <span>{{ periodText }}</span>
            <span>负责人：<span :class="{ nil: (project.owner?.name || '—') === '—' }">{{ project.owner?.name || '—' }}</span></span>
            <span>环境：</span>
            <template v-if="project.env_codes?.length">
              <span v-for="env in project.env_codes" :key="env" class="badge" :class="envBadge(env)" :title="env">{{ envLabel(env) }}</span>
            </template>
            <span v-else class="muted xs">—</span>
          </div>
        </div>
        <div class="row wrap" style="gap: 8px">
          <button v-if="auth.isManager" class="btn sm" @click="openEdit">编辑</button>
          <button v-if="project.status !== 'done'" class="btn sm" @click="goWriteKnowledge">写知识</button>
          <button v-if="auth.isManager && project.status !== 'done'" class="btn sm" @click="openTask">新建任务</button>
          <button v-if="project.status !== 'done'" class="btn sm" @click="openImprovement">提交改进项</button>
          <button class="btn sm" @click="openIncident">登记故障</button>
        </div>
      </div>
      <div class="card-body">
        <div v-if="project.status === 'done'" class="warn-line mb">
          项目已结项：不再生成新任务，也不能新增改进项或知识条目；如需继续推进，请先编辑项目将状态改回「进行中」。
        </div>
        <div class="hint mb"><span :class="{ nil: (project.description || '—') === '—' }">{{ project.description || '—' }}</span></div>

        <div class="grid g-4">
          <div class="card kpi">
            <div class="kpi-label">今日任务</div>
            <div class="kpi-value">{{ project.today_done || 0 }}<small>/ {{ project.today_tasks || 0 }}</small></div>
            <div class="kpi-sub">全部任务 {{ allTaskCount }} 个</div>
          </div>
          <div class="card kpi" :class="{ alert: openIncidents.length }">
            <div class="kpi-label">未闭合故障</div>
            <div class="kpi-value">{{ openIncidents.length }}<small>/ {{ detail.incidents?.length || 0 }}</small></div>
            <div class="kpi-sub">P1/P2 {{ p12Count }} 单</div>
          </div>
          <div class="card kpi">
            <div class="kpi-label">进行中改进</div>
            <div class="kpi-value">{{ ongoingImprovements.length }}<small>/ {{ detail.improvements?.length || 0 }}</small></div>
            <div class="kpi-sub">逾期 {{ overdueImprovements }} 项</div>
          </div>
          <div class="card kpi">
            <div class="kpi-label">项目成员</div>
            <div class="kpi-value">{{ memberCount }}<small>人</small></div>
            <div class="kpi-sub"><span :class="{ nil: (project.owner?.team || '—') === '—' }">{{ project.owner?.team || '—' }}</span></div>
          </div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">项目任务 <span class="muted xs">最近 14 天</span></div>
        <a class="btn-link" @click="router.push('/tasks')">任务中心 →</a>
      </div>
      <div class="card-body tight">
        <el-table :data="detail.tasks || []" size="small" empty-text="暂无任务" style="cursor: pointer" @row-click="goTask">
          <el-table-column label="任务" min-width="200">
            <template #default="{ row }">
              <div class="strong" style="font-weight: 500">{{ row.title }}</div>
            </template>
          </el-table-column>
          <el-table-column label="负责人" width="100">
            <template #default="{ row }"><span :class="{ nil: (row.assignee?.name || '—') === '—' }">{{ row.assignee?.name || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="日期" width="110">
            <template #default="{ row }"><span :class="{ nil: (row.task_date || '—') === '—' }">{{ row.task_date || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="检查项" width="90">
            <template #default="{ row }">{{ row.progress?.done || 0 }} / {{ row.progress?.total || 0 }}</template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><span class="badge" :class="taskBadge(row)">{{ taskLabel(row) }}</span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card" style="margin: 0">
        <div class="card-head">
          <div class="card-title">项目故障单</div>
          <a class="btn-link" @click="router.push('/incidents')">全部 →</a>
        </div>
        <div class="card-body tight">
          <table v-if="(detail.incidents || []).length" class="tbl">
            <tbody>
              <tr v-for="row in (detail.incidents || []).slice(0, 6)" :key="row.id" style="cursor: pointer" @click="goIncident(row)">
                <td style="width: 44px"><span class="badge" :class="levelBadge(row.level)">{{ row.level }}</span></td>
                <td>
                  <div class="strong" style="font-size: 12.5px">{{ row.title }}</div>
                  <div class="muted xs">{{ row.incident_no }} · {{ fmtTime(row.created_at) }}</div>
                </td>
                <td class="right"><span class="badge" :class="incidentBadge(row.status)">{{ incidentLabel(row.status) }}</span></td>
              </tr>
            </tbody>
          </table>
          <div v-else class="empty"><div class="big">◌</div>暂无故障单</div>
        </div>
      </div>

      <div class="card" style="margin: 0">
        <div class="card-head">
          <div class="card-title">项目改进项</div>
          <a class="btn-link" @click="router.push('/improvements')">全部 →</a>
        </div>
        <div class="card-body tight">
          <table v-if="(detail.improvements || []).length" class="tbl">
            <tbody>
              <tr v-for="row in (detail.improvements || []).slice(0, 6)" :key="row.id" style="cursor: pointer" @click="goImprovement(row)">
                <td>
                  <div class="strong">{{ row.title }}</div>
                  <div class="muted xs">{{ row.improvement_no }} · 截止 <span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span> · {{ row.owner?.name || '待指派' }}</div>
                </td>
                <td class="right"><span class="badge" :class="improvementBadge(row.status)">{{ improvementLabel(row.status) }}</span></td>
              </tr>
            </tbody>
          </table>
          <div v-else class="empty"><div class="big">◌</div>暂无改进项</div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">项目知识库</div>
        <a class="btn-link" @click="router.push('/knowledge')">全部知识 →</a>
      </div>
      <div class="card-body tight">
        <table v-if="(detail.knowledge || []).length" class="tbl">
          <tbody>
            <tr v-for="row in detail.knowledge" :key="row.id" style="cursor: pointer" @click="goKnowledge(row)">
              <td class="strong">{{ row.title }}</td>
              <td class="muted xs">
                <span :class="{ nil: (TYPE_LABEL[row.article_type] || row.article_type || '—') === '—' }">{{ TYPE_LABEL[row.article_type] || row.article_type || '—' }}</span> · v{{ row.current_version || 1 }} ·
                {{ fmtTime(row.updated_at) }}
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty"><div class="big">◌</div>还没有项目知识，可沉淀架构说明、巡检要点与故障处置经验</div>
      </div>
    </div>

    <el-dialog v-model="editVisible" :title="`编辑项目 · ${project.name || ''}`" width="720px">
      <div class="field-row">
        <div class="field">
          <label>项目名称<span class="req">*</span></label>
          <el-input v-model="form.name" />
        </div>
        <div class="field">
          <label>项目编号<span class="req">*</span></label>
          <el-input v-model="form.code" />
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>负责人<span class="req">*</span></label>
          <el-select v-model="form.owner_id" filterable style="width: 100%">
            <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </div>
        <div class="field">
          <label>状态</label>
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-for="(v, k) in PROJECT_STATUS" :key="k" :label="v.label" :value="k" />
          </el-select>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>开始时间<span class="req">*</span></label>
          <el-date-picker v-model="form.start_date" type="date" value-format="YYYY-MM-DD" placeholder="选择开始日期" style="width: 100%" />
        </div>
        <div class="field">
          <label>结束时间</label>
          <el-date-picker v-model="form.end_date" type="date" value-format="YYYY-MM-DD" placeholder="留空表示长期" style="width: 100%" />
          <div class="hint">留空表示长期项目，不设截止日期。</div>
        </div>
      </div>
      <div class="field">
        <label>部署环境<span class="req">*</span></label>
        <el-checkbox-group v-model="form.env_codes">
          <el-checkbox v-for="env in envList" :key="env" :value="env">{{ envLabel(env) }}<span class="muted xs">（{{ env }}）</span></el-checkbox>
        </el-checkbox-group>
      </div>
      <div class="field">
        <label>参与人</label>
        <el-select v-model="form.member_ids" multiple filterable style="width: 100%">
          <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
        </el-select>
        <div class="hint">管理员账号不可作为参与人</div>
      </div>
      <div class="field">
        <label>项目说明</label>
        <el-input v-model="form.description" type="textarea" :rows="3" />
      </div>
      <template #footer>
        <button class="btn" @click="editVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitEdit">保存项目</button>
      </template>
    </el-dialog>

    <el-dialog v-model="taskVisible" title="新建计划任务" width="640px">
      <el-form :model="taskForm" label-width="96px">
        <el-form-item label="任务标题" required><el-input v-model="taskForm.title" /></el-form-item>
        <el-form-item label="任务说明"><el-input v-model="taskForm.description" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="执行环境">
          <el-select v-model="taskForm.env_code" style="width: 100%">
            <el-option v-for="env in taskEnvs" :key="env" :label="envLabel(env)" :value="env" />
          </el-select>
        </el-form-item>
        <el-form-item label="执行日期">
          <el-date-picker v-model="taskForm.task_date" type="date" value-format="YYYY-MM-DD" />
          <el-select v-model="taskForm.shift_id" placeholder="班次（可空）" clearable style="width: 200px; margin-left: 8px">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="执行时间">
          <el-time-picker v-model="taskForm.task_time" value-format="HH:mm" format="HH:mm" placeholder="如 09:30" />
        </el-form-item>
        <el-form-item label="执行人" required>
          <el-select v-model="taskForm.assignee_id" filterable style="width: 100%">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="检查项" required>
          <div style="width: 100%">
            <div v-for="(item, idx) in taskForm.items" :key="idx" style="display: flex; gap: 8px; margin-bottom: 8px">
              <el-input v-model="taskForm.items[idx]" placeholder="检查项名称" />
              <el-button text type="danger" @click="taskForm.items.splice(idx, 1)">删除</el-button>
            </div>
            <el-button text type="primary" @click="taskForm.items.push('')">+ 添加检查项</el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="taskVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitTask">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="incidentVisible" title="登记故障单" width="640px">
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item label="故障标题" required><el-input v-model="incidentForm.title" placeholder="简要描述现象" /></el-form-item>
        <el-form-item label="故障等级" required>
          <el-select v-model="incidentForm.level" style="width: 100%">
            <el-option v-for="l in ['P1', 'P2', 'P3', 'P4']" :key="l" :label="l" :value="l" />
          </el-select>
        </el-form-item>
        <el-form-item label="故障归类" required>
          <el-select v-model="incidentForm.category" style="width: 100%">
            <el-option v-for="d in incidentCategories" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="所属项目"><el-input :model-value="project.name" disabled /></el-form-item>
        <el-form-item label="部署环境">
          <el-select v-model="incidentForm.env_code" clearable style="width: 100%">
            <el-option v-for="env in taskEnvs" :key="env" :label="envLabel(env)" :value="env" />
          </el-select>
        </el-form-item>
        <el-form-item label="影响范围"><el-input v-model="incidentForm.scope" placeholder="例如：核心交易 / 支付链路" /></el-form-item>
        <el-form-item label="现象描述"><el-input v-model="incidentForm.description" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="incidentVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitIncident">创建故障单</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="improvementVisible" title="提交改进项" width="660px">
      <el-form :model="improvementForm" label-width="100px">
        <el-form-item label="标题" required><el-input v-model="improvementForm.title" maxlength="120" show-word-limit /></el-form-item>
        <el-form-item label="描述" required><el-input v-model="improvementForm.description" type="textarea" :rows="3" /></el-form-item>
        <el-form-item label="根因分析" required><el-input v-model="improvementForm.root_cause" type="textarea" :rows="3" /></el-form-item>
        <el-form-item label="改进措施" required><el-input v-model="improvementForm.measure" type="textarea" :rows="3" /></el-form-item>
        <el-form-item label="关联项目"><el-input :model-value="`${project.name}（${project.code}）`" disabled /></el-form-item>
        <el-form-item label="优先级">
          <el-radio-group v-model="improvementForm.priority">
            <el-radio-button v-for="(label, k) in PRIORITY_LABEL" :key="k" :value="k">{{ label }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="期望完成日期" required>
          <el-date-picker v-model="improvementForm.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="负责人">
          <el-select v-model="improvementForm.owner_id" filterable clearable style="width: 100%" placeholder="可选，审批时可指定">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="improvementVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitImprovement">提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { incidentApi, improvementApi, projectApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { PRIORITY_LABEL, addDays, fmtTime, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
const detail = ref<any>(null)
const taskStats = ref<any>({})
const editVisible = ref(false)
const taskVisible = ref(false)
const incidentVisible = ref(false)
const improvementVisible = ref(false)
const saving = ref(false)

const envList = computed(() => meta.envItems.map((d) => d.code))
// 参与人候选：排除管理员账号
const memberCandidates = computed(() => meta.users.filter((u) => u.role !== 'admin'))
const PROJECT_STATUS: Record<string, { label: string; badge: string }> = {
  planning: { label: '筹备中', badge: 'gray' },
  active: { label: '进行中', badge: 'blue' },
  paused: { label: '已暂停', badge: 'amber' },
  done: { label: '已结项', badge: 'green' }
}
const TYPE_LABEL: Record<string, string> = { project: '项目知识', incident: '故障处置', inspection: '巡检知识' }

const form = reactive<any>({ code: '', name: '', status: '', owner_id: '', start_date: '', end_date: '', env_codes: [], member_ids: [], description: '' })
const taskForm = reactive<any>({
  title: '',
  description: '',
  env_code: 'prod',
  shift_id: '',
  task_date: today(),
  task_time: '09:00',
  assignee_id: '',
  items: ['']
})
const incidentForm = reactive<any>({ title: '', level: 'P3', category: 'other', env_code: '', scope: '', description: '' })
const improvementForm = reactive<any>({
  title: '',
  description: '',
  root_cause: '',
  measure: '',
  project_id: '',
  priority: 'medium',
  due_date: addDays(today(), 14),
  owner_id: ''
})

const project = computed(() => detail.value?.project || {})
const periodText = computed(() => {
  const p = project.value
  return `${p.start_date || '—'}${p.end_date ? ` ~ ${p.end_date}` : ' 起 · 长期'}`
})
const openIncidents = computed(() => (detail.value?.incidents || []).filter((i: any) => i.status !== 'closed'))
const p12Count = computed(() => openIncidents.value.filter((i: any) => i.level === 'P1' || i.level === 'P2').length)
const ongoingImprovements = computed(() =>
  (detail.value?.improvements || []).filter((m: any) => m.status === 'ongoing' || m.status === 'evaluating')
)
const overdueImprovements = computed(() =>
  (detail.value?.improvements || []).filter(
    (m: any) => !['closed', 'verified', 'pending', 'rejected'].includes(m.status) && m.due_date && m.due_date < today()
  ).length
)
const memberCount = computed(() => {
  const ids = new Set<string>()
  if (project.value.owner?.id) ids.add(project.value.owner.id)
  ;(detail.value?.members || []).forEach((m: any) => ids.add(m.id))
  return ids.size
})
const taskEnvs = computed(() => {
  const envs = project.value.env_codes || []
  return envs.length ? envs : envList.value
})
const incidentCategories = computed(() => {
  const list = meta.dictItems('incident_category')
  return list.length ? list : [{ code: 'other', name: '其他' }]
})

const allTaskCount = computed(() =>
  taskStats.value.total != null ? Math.max(0, taskStats.value.total - (taskStats.value.cancelled || 0)) : detail.value?.tasks?.length || 0
)
const envLabel = (code: string) => meta.envLabel(code)
const envBadge = (code: string) => ({ prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' } as Record<string, string>)[code] || 'gray'
const statusLabel = (status: string) => PROJECT_STATUS[status]?.label || status || '—'
const statusBadge = (status: string) => PROJECT_STATUS[status]?.badge || 'gray'
const levelBadge = (level: string) => ({ P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' } as Record<string, string>)[level] || 'gray'
const incidentBadge = (status: string) => ({ open: 'gray', processing: 'blue', resolved: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const incidentLabel = (status: string) => ({ open: '待处理', processing: '处理中', resolved: '已解决', closed: '已关闭', reopened: '已重开' } as Record<string, string>)[status] || status || '—'
const improvementBadge = (status: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const improvementLabel = (status: string) =>
  ({ pending: '待审批', rejected: '已驳回', evaluating: '待评估', ongoing: '进行中', verified: '已验证', closed: '已关闭' } as Record<string, string>)[status] || status || '—'
const taskLabel = (row: any) => {
  if (row.status === 'done') return '已完成'
  if (row.status === 'cancelled') return '已取消'
  if ((row.progress?.done || 0) > 0) return '执行中'
  return '待执行'
}
const taskBadge = (row: any) => ({ 已完成: 'green', 已取消: 'gray', 执行中: 'blue', 待执行: 'gray' } as Record<string, string>)[taskLabel(row)] || 'gray'

async function load() {
  const id = route.params.id as string
  const [d, stats] = await Promise.all([projectApi.detail(id), taskApi.stats(id)])
  detail.value = d
  taskStats.value = stats || {}
}

function goTask(row: any) {
  router.push(`/tasks/${row.id}`)
}
function goIncident(row: any) {
  router.push(`/incidents/${row.id}`)
}
function goImprovement(row: any) {
  router.push(`/improvements/${row.id}`)
}
function goKnowledge(row: any) {
  router.push(`/knowledge/${row.id}`)
}
function goWriteKnowledge() {
  router.push({ path: '/knowledge/new', query: { type: 'project', projectId: project.value.id } })
}

async function openEdit() {
  // 惰性加载下拉选项（人员/项目），刷新页面后首次打开弹窗时补齐
  await meta.load()
  const p = project.value
  Object.assign(form, {
    code: p.code || '',
    name: p.name || '',
    status: p.status || 'planning',
    owner_id: p.owner?.id || '',
    start_date: p.start_date || '',
    end_date: p.end_date || '',
    env_codes: [...(p.env_codes || [])],
    member_ids: (detail.value?.members || []).map((m: any) => m.id),
    description: p.description || ''
  })
  editVisible.value = true
}

async function submitEdit() {
  if (!form.name.trim() || !form.code.trim()) {
    ElMessage.warning('请填写项目名称与编号')
    return
  }
  if (!form.owner_id) {
    ElMessage.warning('请选择负责人')
    return
  }
  if (!form.start_date) {
    ElMessage.warning('请选择开始时间')
    return
  }
  if (!form.env_codes.length) {
    ElMessage.warning('请至少选择一个部署环境')
    return
  }
  saving.value = true
  try {
    await projectApi.save({
      id: project.value.id,
      code: form.code,
      name: form.name,
      status: form.status,
      owner_id: form.owner_id,
      start_date: form.start_date,
      end_date: form.end_date,
      description: form.description,
      env_codes: form.env_codes,
      member_ids: form.member_ids
    })
    ElMessage.success('项目已更新')
    editVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function openTask() {
  await meta.load()
  Object.assign(taskForm, {
    title: '',
    description: '',
    env_code: taskEnvs.value[0] || 'prod',
    shift_id: '',
    task_date: today(),
    task_time: '09:00',
    assignee_id: project.value.owner?.id || auth.user?.id || meta.users[0]?.id || '',
    items: ['']
  })
  taskVisible.value = true
}

async function submitTask() {
  if (!taskForm.title.trim()) {
    ElMessage.warning('请填写任务标题')
    return
  }
  if (!taskForm.assignee_id) {
    ElMessage.warning('请选择执行人')
    return
  }
  const items = taskForm.items.filter((v: string) => v.trim())
  if (!items.length) {
    ElMessage.warning('请至少添加一个检查项')
    return
  }
  saving.value = true
  try {
    await taskApi.createPlan({
      ...taskForm,
      project_id: project.value.id,
      items
    })
    ElMessage.success('计划任务已创建')
    taskVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openIncident() {
  Object.assign(incidentForm, {
    title: '',
    level: 'P3',
    category: incidentCategories.value[0]?.code || 'other',
    env_code: taskEnvs.value[0] || '',
    scope: '',
    description: ''
  })
  incidentVisible.value = true
}

async function submitIncident() {
  if (!incidentForm.title.trim()) {
    ElMessage.warning('请填写故障标题')
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.create({ ...incidentForm, project_id: project.value.id })
    ElMessage.success('故障单已创建')
    incidentVisible.value = false
    await load()
    if (res?.id) router.push(`/incidents/${res.id}`)
  } finally {
    saving.value = false
  }
}

function openImprovement() {
  Object.assign(improvementForm, {
    title: '',
    description: '',
    root_cause: '',
    measure: '',
    project_id: project.value.id,
    priority: 'medium',
    due_date: addDays(today(), 14),
    owner_id: ''
  })
  improvementVisible.value = true
}

async function submitImprovement() {
  if (!improvementForm.title.trim() || !improvementForm.description.trim() || !improvementForm.root_cause.trim() || !improvementForm.measure.trim()) {
    ElMessage.warning('标题、描述、根因、措施均为必填')
    return
  }
  if (!improvementForm.due_date) {
    ElMessage.warning('请填写期望完成日期')
    return
  }
  saving.value = true
  try {
    const res = await improvementApi.create({ ...improvementForm })
    ElMessage.success('改进项已提交，等待审批')
    improvementVisible.value = false
    await load()
    if (res?.id) router.push(`/improvements/${res.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
