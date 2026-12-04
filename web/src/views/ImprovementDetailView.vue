<template>
  <div class="page" v-if="detail">
    <div class="row mb">
      <a class="btn-link" @click="router.push('/improvements')">← 返回改进计划</a>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="drawer-section">
          <div class="drawer-section-title">基本信息</div>
          <div class="detail-top mb" style="flex-direction: column; gap: 6px">
            <div class="detail-title" style="font-size: 14.5px">{{ imp.title }}</div>
            <div class="detail-meta">
              <span class="badge" :class="statusBadge(imp.status)">{{ statusLabel(imp.status) }}</span>
              <span class="badge" :class="priorityBadge(imp.priority)">{{ priorityLabel(imp.priority) }}优先级</span>
              <span>编号：<span class="mono">{{ imp.improvement_no }}</span></span>
              <span>责任人：<template v-if="imp.owner?.name">{{ imp.owner.name }}</template><span v-else class="muted">审批时指派</span></span>
              <span :class="{ strong: imp.overdue }" :style="imp.overdue ? 'color:#b91c1c' : ''">
                截止：<span :class="{ nil: (imp.due_date || '—') === '—' }">{{ imp.due_date || '—' }}</span><template v-if="imp.overdue">（逾期 {{ overdueDays }} 天）</template>
              </span>
              <span>
                <span v-if="imp.project_name" class="badge purple">{{ imp.project_name }}</span>
                <span v-else class="muted xs">未关联项目</span>
              </span>
            </div>
          </div>

          <div class="info-grid">
            <div><div class="k">问题描述</div><div class="v small"><span :class="{ nil: (imp.description || imp.title || '—') === '—' }">{{ imp.description || imp.title || '—' }}</span></div></div>
            <div>
              <div class="k">来源</div>
              <div class="v small">
                <a v-if="sourceIncident" class="btn-link" @click="router.push(`/incidents/${sourceIncident.id}`)">故障单 {{ sourceIncident.incident_no }}</a>
                <template v-if="sourceIncident && imp.source_task_id"> · </template>
                <a v-if="imp.source_task_id" class="btn-link" @click="router.push(`/tasks/${imp.source_task_id}`)">
                  巡检任务 {{ imp.source_task_title || imp.source_task_no || imp.source_task_id }}
                </a>
                <span v-if="!sourceIncident && !imp.source_task_id">手工登记</span>
              </div>
            </div>
            <div><div class="k">根因分析</div><div class="v small"><span :class="{ nil: (imp.root_cause || '—') === '—' }">{{ imp.root_cause || '—' }}</span></div></div>
            <div><div class="k">改进措施</div><div class="v small"><span :class="{ nil: (imp.measure || imp.description || '—') === '—' }">{{ imp.measure || imp.description || '—' }}</span></div></div>
            <div style="grid-column: 1 / -1">
              <div class="k">提交与审批</div>
              <div class="v small">
                提交人：<span :class="{ nil: (imp.submitter?.name || '—') === '—' }">{{ imp.submitter?.name || '—' }}</span><template v-if="imp.submitted_at"> · {{ fmtTime(imp.submitted_at) }}</template>
                <template v-if="imp.reviewed_at || reviewerName">
                  <br />审批人：<span :class="{ nil: (imp.reviewer?.name || reviewerName || '—') === '—' }">{{ imp.reviewer?.name || reviewerName || '—' }}</span> · {{ fmtTime(imp.reviewed_at) }}
                  <template v-if="imp.review_note"><br />意见：{{ imp.review_note }}</template>
                </template>
                <template v-else><br /><span class="muted">尚未审批</span></template>
              </div>
            </div>
          </div>

          <div v-if="imp.verify_conclusion" class="warn-line mt-s">验证结论：{{ imp.verify_conclusion }}</div>
        </div>

        <div class="drawer-divider"></div>

        <div class="drawer-section">
          <div class="row" style="align-items: center; margin-bottom: 8px">
            <span class="drawer-section-title" style="margin-bottom: 0">推进记录</span>
            <span class="badge gray">{{ logs.length }} 条</span>
            <span class="spacer"></span>
          </div>
          <div class="timeline">
            <div v-for="log in logsSorted" :key="log.id" class="tl-item">
              <div class="tl-head">
                <span class="strong"><span :class="{ nil: (log.actor_name || '—') === '—' }">{{ log.actor_name || '—' }}</span></span>
                <span class="tl-time">{{ fmtTime(log.created_at) }}</span>
              </div>
              <div class="tl-text"><span :class="{ nil: (log.content || '—') === '—' }">{{ log.content || '—' }}</span></div>
            </div>
            <div v-if="!logs.length" class="hint">暂无推进记录</div>
          </div>
        </div>
      </div>
      <div v-if="canLog || isEditor" class="card-foot" style="display: flex; gap: 8px">
        <button v-if="canLog" class="btn primary" @click="openProgress">+ 添加推进记录</button>
        <button v-if="isEditor" class="btn" @click="openResubmit">{{ editLabel }}</button>
      </div>
    </div>

    <el-dialog v-model="resubmitVisible" :title="editLabel" width="660px">
      <div class="field">
        <label>问题描述<span class="req">*</span></label>
        <el-input v-model="resubmitForm.title" placeholder="一句话描述要解决的问题" />
      </div>
      <div class="field">
        <label>所属项目<span class="req">*</span></label>
        <el-select v-model="resubmitForm.project_id" filterable style="width: 100%">
          <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
        </el-select>
      </div>
      <div class="field-row">
        <div class="field">
          <label>截止时间<span class="req">*</span></label>
          <el-date-picker v-model="resubmitForm.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </div>
        <div class="field">
          <label>优先级</label>
          <el-select v-model="resubmitForm.priority" style="width: 100%">
            <el-option label="高" value="high" />
            <el-option label="中" value="medium" />
            <el-option label="低" value="low" />
          </el-select>
        </div>
      </div>
      <div class="field">
        <label>根因分析</label>
        <el-input v-model="resubmitForm.root_cause" type="textarea" :rows="3" placeholder="为什么会发生" />
      </div>
      <div class="field">
        <label>改进措施</label>
        <el-input v-model="resubmitForm.measure" type="textarea" :rows="3" placeholder="要做什么、如何验证" />
      </div>
      <div class="hint">该改进项已被驳回，可按驳回意见修改后重新提交；保存后状态将回到「待审批」。</div>
      <template #footer>
        <button class="btn" @click="resubmitVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitResubmit">修改并重新提交</button>
      </template>
    </el-dialog>

    <el-dialog v-model="progressVisible" :title="`添加推进记录 · ${imp.improvement_no || ''}`" width="580px">
      <div class="field">
        <label>记录内容<span class="req">*</span></label>
        <el-input v-model="progressForm.content" type="textarea" :rows="4" placeholder="记录推进情况，例如：已完成 12 条慢查询索引优化，剩余 8 条" />
        <div class="hint">记录将以你的名义写入推进时间线。</div>
      </div>
      <div class="field mt-s">
        <label>推进后状态</label>
        <el-radio-group v-model="progressForm.status" style="display: flex; flex-wrap: wrap; gap: 12px">
          <el-radio value="">保持当前状态</el-radio>
          <el-radio v-for="s in progressStatusOptions" :key="s" :value="s">{{ statusLabel(s) }}</el-radio>
        </el-radio-group>
      </div>
      <div v-if="progressForm.status === 'verified' || progressForm.status === 'closed'" class="field mt-s">
        <label>验证结论<span class="req">*</span></label>
        <el-input v-model="progressForm.conclusion" type="textarea" :rows="3" placeholder="例如：已连续观察 3 周无复现，指标恢复正常" />
      </div>
      <template #footer>
        <button class="btn" @click="progressVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitProgress">保存记录</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { improvementApi, incidentApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { PRIORITY_LABEL, addDays, fmtTime, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const improvementId = route.params.id as string
const auth = useAuthStore()
const meta = useMetaStore()
const detail = ref<any>(null)
const sourceIncident = ref<any>(null)
const saving = ref(false)
const resubmitVisible = ref(false)
const progressVisible = ref(false)

const resubmitForm = reactive<any>({ title: '', project_id: '', priority: 'medium', due_date: '', root_cause: '', measure: '' })
const progressForm = reactive<any>({ content: '', status: '', conclusion: '' })

const imp = computed(() => detail.value?.improvement || {})
const logs = computed(() => detail.value?.logs || [])
const logsSorted = computed(() =>
  logs.value.slice().sort((a: any, b: any) => String(a.created_at || '').localeCompare(String(b.created_at || '')))
)
const IMPROVEMENT_STATUS: Record<string, string> = {
  pending: '待审批',
  rejected: '已驳回',
  evaluating: '待评估',
  ongoing: '进行中',
  verified: '已验证',
  closed: '已关闭'
}
const progressStatusOptions = computed(() =>
  Object.keys(IMPROVEMENT_STATUS).filter((k) => k !== 'pending' && k !== 'rejected' && k !== imp.value.status)
)
const reviewLog = computed(() => logs.value.find((l: any) => l.log_type === 'review'))
const reviewerName = computed(() => reviewLog.value?.actor_name || '')
const overdueDays = computed(() => {
  if (!imp.value.due_date) return 0
  return Math.max(0, Math.round((new Date(today()).getTime() - new Date(imp.value.due_date).getTime()) / 86400000))
})
const canLog = computed(
  () =>
    Boolean(imp.value.owner?.id) &&
    imp.value.owner?.id === auth.user?.id &&
    imp.value.status !== 'pending' &&
    imp.value.status !== 'rejected' &&
    imp.value.status !== 'closed'
)
const isEditor = computed(() => {
  const isSubmitter = imp.value.submitter?.id === auth.user?.id
  return imp.value.status === 'rejected' && isSubmitter
})
const editLabel = computed(() => '修改并重新提交')

const priorityBadge = (p: string) => ({ high: 'red', medium: 'amber', low: 'gray' } as Record<string, string>)[p] || 'gray'
const priorityLabel = (p: string) => PRIORITY_LABEL[p] || p || '—'
const statusBadge = (s: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[s] || 'gray'
const statusLabel = (s?: string) => (s ? IMPROVEMENT_STATUS[s] || s : '—')

async function load() {
  detail.value = await improvementApi.detail(improvementId)
  sourceIncident.value = null
  const sourceId = imp.value.source_incident_id
  if (sourceId) {
    try {
      const res = await incidentApi.detail(sourceId)
      sourceIncident.value = res?.incident || null
    } catch {
      sourceIncident.value = null
    }
  }
}

function openResubmit() {
  Object.assign(resubmitForm, {
    title: imp.value.title || '',
    project_id: imp.value.project_id || '',
    priority: imp.value.priority || 'medium',
    due_date: imp.value.due_date && imp.value.due_date >= today() ? imp.value.due_date : addDays(today(), 14),
    root_cause: imp.value.root_cause || '',
    measure: imp.value.measure || ''
  })
  resubmitVisible.value = true
}

async function submitResubmit() {
  if (!resubmitForm.title.trim()) {
    ElMessage.warning('请填写问题描述')
    return
  }
  if (!resubmitForm.project_id) {
    ElMessage.warning('请选择所属项目')
    return
  }
  if (!resubmitForm.due_date) {
    ElMessage.warning('请填写截止时间')
    return
  }
  saving.value = true
  try {
    await improvementApi.update(improvementId, {
      ...resubmitForm,
      description: resubmitForm.title
    })
    ElMessage.success('已修改并重新提交，等待主管审批')
    resubmitVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openProgress() {
  progressForm.content = ''
  progressForm.status = ''
  progressForm.conclusion = ''
  progressVisible.value = true
}

async function submitProgress() {
  const target = progressForm.status as string
  if (!progressForm.content.trim()) {
    ElMessage.warning('请填写记录内容')
    return
  }
  if ((target === 'verified' || target === 'closed') && !progressForm.conclusion.trim()) {
    ElMessage.warning('转已验证 / 已关闭请填写验证结论')
    return
  }
  saving.value = true
  try {
    await improvementApi.progress(improvementId, { ...progressForm })
    ElMessage.success(target ? `记录已添加，状态更新为「${statusLabel(target)}」` : '推进记录已添加')
    progressVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
})
</script>
