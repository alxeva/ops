<template>
  <div class="page" v-if="detail">
    <div class="row mb">
      <a class="btn-link" @click="backToList">{{ $t('improvements.backToImprovements') }}</a>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="drawer-section">
          <div class="drawer-section-title">{{ $t('improvements.basicInfo') }}</div>
          <div class="detail-top mb" style="flex-direction: column; gap: 6px">
            <div class="detail-title" style="font-size: 14.5px">{{ imp.title }}</div>
            <div class="detail-meta">
              <span class="badge" :class="statusBadge(imp.status)">{{ statusLabel(imp.status) }}</span>
              <span class="badge" :class="priorityBadge(imp.priority)">{{ $t('improvements.priorityTag', { level: priorityLabel(imp.priority) }) }}</span>
              <span>{{ $t('improvements.noColon') }}<span class="mono">{{ imp.improvement_no }}</span></span>
              <span>{{ $t('improvements.ownerColon') }}<template v-if="imp.owner?.name">{{ imp.owner.name }}</template><span v-else class="muted">{{ $t('improvements.assignOnApprove') }}</span></span>
              <span :class="{ strong: imp.overdue }" :style="imp.overdue ? 'color:#b91c1c' : ''">
                {{ $t('improvements.dueColon') }}<span :class="{ nil: (imp.due_date || '—') === '—' }">{{ imp.due_date || '—' }}</span><template v-if="imp.overdue">{{ $t('improvements.overdueParen', { days: overdueDays }) }}</template>
              </span>
              <span>
                <span v-if="imp.project_name" class="badge purple">{{ imp.project_name }}</span>
                <span v-else class="muted xs">{{ $t('improvements.noProject') }}</span>
              </span>
            </div>
          </div>

          <div class="info-grid">
            <div><div class="k">{{ $t('improvements.fieldTitle') }}</div><div class="v small"><span :class="{ nil: (imp.description || imp.title || '—') === '—' }">{{ imp.description || imp.title || '—' }}</span></div></div>
            <div>
              <div class="k">{{ $t('improvements.sourceLabel') }}</div>
              <div class="v small">
                <a v-if="sourceIncident" class="btn-link" @click="router.push(`/incidents/${sourceIncident.id}`)">{{ $t('improvements.incidentNoLink', { no: sourceIncident.incident_no }) }}</a>
                <template v-if="sourceIncident && imp.source_task_id"> · </template>
                <a v-if="imp.source_task_id" class="btn-link" @click="router.push(`/tasks/${imp.source_task_id}`)">
                  {{ $t('improvements.taskLink', { title: imp.source_task_title || imp.source_task_no || imp.source_task_id }) }}
                </a>
                <span v-if="!sourceIncident && !imp.source_task_id">{{ $t('improvements.sourceManual') }}</span>
              </div>
            </div>
            <div><div class="k">{{ $t('improvements.fieldRootCause') }}</div><div class="v small"><span :class="{ nil: (imp.root_cause || '—') === '—' }">{{ imp.root_cause || '—' }}</span></div></div>
            <div><div class="k">{{ $t('improvements.fieldMeasure') }}</div><div class="v small"><span :class="{ nil: (imp.measure || imp.description || '—') === '—' }">{{ imp.measure || imp.description || '—' }}</span></div></div>
            <div style="grid-column: 1 / -1">
              <div class="k">{{ $t('improvements.submitReview') }}</div>
              <div class="v small">
                {{ $t('improvements.submitterColon') }}<span :class="{ nil: (imp.submitter?.name || '—') === '—' }">{{ imp.submitter?.name || '—' }}</span><template v-if="imp.submitted_at"> · {{ fmtTime(imp.submitted_at) }}</template>
                <template v-if="imp.reviewed_at || reviewerName">
                  <br />{{ $t('improvements.reviewerColon') }}<span :class="{ nil: (imp.reviewer?.name || reviewerName || '—') === '—' }">{{ imp.reviewer?.name || reviewerName || '—' }}</span> · {{ fmtTime(imp.reviewed_at) }}
                  <template v-if="imp.review_note"><br />{{ $t('improvements.noteColon') }}{{ imp.review_note }}</template>
                </template>
                <template v-else><br /><span class="muted">{{ $t('improvements.notReviewed') }}</span></template>
              </div>
            </div>
          </div>

          <div v-if="imp.verify_conclusion" class="warn-line mt-s">{{ $t('improvements.verifyConclusionLine', { conclusion: imp.verify_conclusion }) }}</div>
        </div>

        <div class="drawer-divider"></div>

        <div class="drawer-section">
          <div class="row" style="align-items: center; margin-bottom: 8px">
            <span class="drawer-section-title" style="margin-bottom: 0">{{ $t('improvements.progressLog') }}</span>
            <span class="badge gray">{{ $t('improvements.logCount', { count: logs.length }) }}</span>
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
            <div v-if="!logs.length" class="hint">{{ $t('improvements.noProgressLog') }}</div>
          </div>
        </div>
      </div>
      <div v-if="canLog || isEditor" class="card-foot" style="display: flex; gap: 8px">
        <button v-if="canLog" class="btn primary" @click="openProgress">{{ $t('improvements.addProgress') }}</button>
        <button v-if="isEditor" class="btn" @click="openResubmit">{{ editLabel }}</button>
      </div>
    </div>

    <el-dialog v-model="resubmitVisible" :title="editLabel" width="660px">
      <div class="field">
        <label>{{ $t('improvements.fieldTitle') }}<span class="req">*</span></label>
        <el-input v-model="resubmitForm.title" :placeholder="$t('improvements.titlePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldProject') }}<span class="req">*</span></label>
        <el-select v-model="resubmitForm.project_id" filterable style="width: 100%">
          <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
        </el-select>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.fieldDue') }}<span class="req">*</span></label>
          <el-date-picker v-model="resubmitForm.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </div>
        <div class="field">
          <label>{{ $t('improvements.fieldPriority') }}</label>
          <el-select v-model="resubmitForm.priority" style="width: 100%">
            <el-option :label="priorityLabel('high')" value="high" />
            <el-option :label="priorityLabel('medium')" value="medium" />
            <el-option :label="priorityLabel('low')" value="low" />
          </el-select>
        </div>
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldRootCause') }}</label>
        <el-input v-model="resubmitForm.root_cause" type="textarea" :rows="3" :placeholder="$t('improvements.rootCausePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('improvements.fieldMeasure') }}</label>
        <el-input v-model="resubmitForm.measure" type="textarea" :rows="3" :placeholder="$t('improvements.measurePlaceholder')" />
      </div>
      <div class="hint">{{ $t('improvements.resubmitHint') }}</div>
      <template #footer>
        <button class="btn" @click="resubmitVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitResubmit">{{ $t('improvements.resubmit') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="progressVisible" :title="$t('improvements.progressTitle', { no: imp.improvement_no || '' })" width="580px">
      <div class="field">
        <label>{{ $t('improvements.fieldContent') }}<span class="req">*</span></label>
        <el-input v-model="progressForm.content" type="textarea" :rows="4" :placeholder="$t('improvements.contentPlaceholder')" />
        <div class="hint">{{ $t('improvements.contentHint') }}</div>
      </div>
      <div class="field mt-s">
        <label>{{ $t('improvements.fieldProgressStatus') }}</label>
        <el-radio-group v-model="progressForm.status" style="display: flex; flex-wrap: wrap; gap: 12px">
          <el-radio value="">{{ $t('improvements.keepStatus') }}</el-radio>
          <el-radio v-for="s in progressStatusOptions" :key="s" :value="s">{{ statusLabel(s) }}</el-radio>
        </el-radio-group>
      </div>
      <div v-if="progressForm.status === 'verified' || progressForm.status === 'closed'" class="field mt-s">
        <label>{{ $t('improvements.fieldConclusion') }}<span class="req">*</span></label>
        <el-input v-model="progressForm.conclusion" type="textarea" :rows="3" :placeholder="$t('improvements.conclusionPlaceholder')" />
      </div>
      <template #footer>
        <button class="btn" @click="progressVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitProgress">{{ $t('improvements.saveLog') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { improvementApi, incidentApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { priorityLabel, addDays, fmtTime, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const improvementId = route.params.id as string
const listReturnPath = computed(() => {
  const target = route.query.return_to
  if (typeof target !== 'string' || (target !== '/improvements' && !target.startsWith('/improvements?'))) {
    return '/improvements'
  }
  return target
})
const backToList = () => router.push(listReturnPath.value)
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
const IMPROVEMENT_STATUSES = ['pending', 'rejected', 'evaluating', 'ongoing', 'verified', 'closed']
const progressStatusOptions = computed(() =>
  IMPROVEMENT_STATUSES.filter((k) => k !== 'pending' && k !== 'rejected' && k !== imp.value.status)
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
const editLabel = computed(() => t('improvements.resubmit'))

const priorityBadge = (p: string) => ({ high: 'red', medium: 'amber', low: 'gray' } as Record<string, string>)[p] || 'gray'
const statusBadge = (s: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[s] || 'gray'
const statusLabel = (s?: string) => (s ? t(`status.improvement.${s}`) : '—')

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
    ElMessage.warning(t('improvements.warnTitleRequired'))
    return
  }
  if (!resubmitForm.project_id) {
    ElMessage.warning(t('improvements.warnProjectRequired'))
    return
  }
  if (!resubmitForm.due_date) {
    ElMessage.warning(t('improvements.warnDueRequired'))
    return
  }
  saving.value = true
  try {
    await improvementApi.update(improvementId, {
      ...resubmitForm,
      description: resubmitForm.title
    })
    ElMessage.success(t('improvements.resubmitSuccess'))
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
    ElMessage.warning(t('improvements.warnContentRequired'))
    return
  }
  if ((target === 'verified' || target === 'closed') && !progressForm.conclusion.trim()) {
    ElMessage.warning(t('improvements.warnConclusionRequired'))
    return
  }
  saving.value = true
  try {
    await improvementApi.progress(improvementId, { ...progressForm })
    ElMessage.success(target ? t('improvements.progressWithStatus', { status: statusLabel(target) }) : t('improvements.progressSaved'))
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
