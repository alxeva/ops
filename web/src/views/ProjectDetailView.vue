<template>
  <div class="page" v-if="detail">
    <div class="row mb">
      <a class="btn-link" @click="router.push('/projects')">{{ $t('improvements.project.backToProjects') }}</a>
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
            <span>{{ $t('improvements.project.ownerColon') }}<span :class="{ nil: (project.owner?.name || '—') === '—' }">{{ project.owner?.name || '—' }}</span></span>
            <span>{{ $t('improvements.project.envColon') }}</span>
            <template v-if="project.env_codes?.length">
              <span v-for="env in project.env_codes" :key="env" class="badge" :class="envBadge(env)" :title="env">{{ envLabel(env) }}</span>
            </template>
            <span v-else class="muted xs">—</span>
          </div>
        </div>
        <div class="row wrap" style="gap: 8px">
          <button v-if="auth.isManager" class="btn sm" @click="openEdit">{{ $t('improvements.project.editBtn') }}</button>
          <button v-if="project.status !== 'done'" class="btn sm" @click="goWriteKnowledge">{{ $t('improvements.project.writeKnowledge') }}</button>
          <button v-if="auth.isManager && project.status !== 'done'" class="btn sm" @click="openTask">{{ $t('improvements.project.createTaskBtn') }}</button>
          <button v-if="project.status !== 'done'" class="btn sm" @click="openImprovement">{{ $t('improvements.submitImprovement') }}</button>
          <button class="btn sm" @click="openIncident">{{ $t('improvements.project.registerIncident') }}</button>
        </div>
      </div>
      <div class="card-body">
        <div v-if="project.status === 'done'" class="warn-line mb">
          {{ $t('improvements.project.closedWarn') }}
        </div>
        <div class="hint mb"><span :class="{ nil: (project.description || '—') === '—' }">{{ project.description || '—' }}</span></div>

        <div class="grid g-4">
          <div class="card kpi">
            <div class="kpi-label">{{ $t('improvements.project.kpiToday') }}</div>
            <div class="kpi-value">{{ project.today_done || 0 }}<small>/ {{ project.today_tasks || 0 }}</small></div>
            <div class="kpi-sub">{{ $t('improvements.project.allTaskCount', { count: allTaskCount }) }}</div>
          </div>
          <div class="card kpi" :class="{ alert: openIncidents.length }">
            <div class="kpi-label">{{ $t('improvements.project.kpiOpenIncidents') }}</div>
            <div class="kpi-value">{{ openIncidents.length }}<small>/ {{ detail.incidents?.length || 0 }}</small></div>
            <div class="kpi-sub">{{ $t('improvements.project.p12Count', { count: p12Count }) }}</div>
          </div>
          <div class="card kpi">
            <div class="kpi-label">{{ $t('improvements.project.kpiOngoingImp') }}</div>
            <div class="kpi-value">{{ ongoingImprovements.length }}<small>/ {{ detail.improvements?.length || 0 }}</small></div>
            <div class="kpi-sub">{{ $t('improvements.project.overdueCount', { count: overdueImprovements }) }}</div>
          </div>
          <div class="card kpi">
            <div class="kpi-label">{{ $t('improvements.project.kpiMembers') }}</div>
            <div class="kpi-value">{{ memberCount }}<small>{{ $t('improvements.project.memberUnit') }}</small></div>
            <div class="kpi-sub"><span :class="{ nil: (project.owner?.team || '—') === '—' }">{{ project.owner?.team || '—' }}</span></div>
          </div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('improvements.project.projectTasks') }} <span class="muted xs">{{ $t('improvements.project.recent14') }}</span></div>
        <a class="btn-link" @click="router.push('/tasks')">{{ $t('improvements.project.taskCenterLink') }}</a>
      </div>
      <div class="card-body tight">
        <el-table :data="detail.tasks || []" size="small" :empty-text="$t('improvements.project.noTasks')" style="cursor: pointer" @row-click="goTask">
          <el-table-column :label="$t('improvements.project.colTask')" min-width="200">
            <template #default="{ row }">
              <div class="strong" style="font-weight: 500">{{ row.title }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="$t('improvements.project.colAssignee')" width="100">
            <template #default="{ row }"><span :class="{ nil: (row.assignee?.name || '—') === '—' }">{{ row.assignee?.name || '—' }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('improvements.project.colDate')" width="110">
            <template #default="{ row }"><span :class="{ nil: (row.task_date || '—') === '—' }">{{ row.task_date || '—' }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('improvements.project.colChecklist')" width="90">
            <template #default="{ row }">{{ row.progress?.done || 0 }} / {{ row.progress?.total || 0 }}</template>
          </el-table-column>
          <el-table-column :label="$t('improvements.project.colStatus')" width="100">
            <template #default="{ row }"><span class="badge" :class="taskBadge(row)">{{ taskLabel(row) }}</span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card" style="margin: 0">
        <div class="card-head">
          <div class="card-title">{{ $t('improvements.project.projectIncidents') }}</div>
          <a class="btn-link" @click="router.push('/incidents')">{{ $t('improvements.project.viewAll') }}</a>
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
          <div v-else class="empty"><div class="big">◌</div>{{ $t('improvements.project.noIncidents') }}</div>
        </div>
      </div>

      <div class="card" style="margin: 0">
        <div class="card-head">
          <div class="card-title">{{ $t('improvements.project.projectImprovements') }}</div>
          <a class="btn-link" @click="router.push('/improvements')">{{ $t('improvements.project.viewAll') }}</a>
        </div>
        <div class="card-body tight">
          <table v-if="(detail.improvements || []).length" class="tbl">
            <tbody>
              <tr v-for="row in (detail.improvements || []).slice(0, 6)" :key="row.id" style="cursor: pointer" @click="goImprovement(row)">
                <td>
                  <div class="strong">{{ row.title }}</div>
                  <div class="muted xs">{{ row.improvement_no }} · {{ $t('improvements.dueDate') }} <span :class="{ nil: (row.due_date || '—') === '—' }">{{ row.due_date || '—' }}</span> · {{ row.owner?.name || $t('improvements.unassigned') }}</div>
                </td>
                <td class="right"><span class="badge" :class="improvementBadge(row.status)">{{ improvementLabel(row.status) }}</span></td>
              </tr>
            </tbody>
          </table>
          <div v-else class="empty"><div class="big">◌</div>{{ $t('improvements.project.noImprovements') }}</div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('improvements.project.projectKnowledge') }}</div>
        <a class="btn-link" @click="router.push('/knowledge')">{{ $t('improvements.project.allKnowledgeLink') }}</a>
      </div>
      <div class="card-body tight">
        <table v-if="(detail.knowledge || []).length" class="tbl">
          <tbody>
            <tr v-for="row in detail.knowledge" :key="row.id" style="cursor: pointer" @click="goKnowledge(row)">
              <td class="strong">{{ row.title }}</td>
              <td class="muted xs">
                <span :class="{ nil: (articleTypeLabel(row.article_type) || row.article_type || '—') === '—' }">{{ articleTypeLabel(row.article_type) || row.article_type || '—' }}</span> · v{{ row.current_version || 1 }} ·
                {{ fmtTime(row.updated_at) }}
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty"><div class="big">◌</div>{{ $t('improvements.project.knowledgeEmpty') }}</div>
      </div>
    </div>

    <el-dialog v-model="editVisible" :title="$t('improvements.project.editTitle', { name: project.name || '' })" width="720px">
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.project.fieldName') }}<span class="req">*</span></label>
          <el-input v-model="form.name" />
        </div>
        <div class="field">
          <label>{{ $t('improvements.project.fieldCode') }}<span class="req">*</span></label>
          <el-input v-model="form.code" />
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.project.fieldOwner') }}<span class="req">*</span></label>
          <el-select v-model="form.owner_id" filterable style="width: 100%">
            <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </div>
        <div class="field">
          <label>{{ $t('improvements.project.fieldStatus') }}</label>
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-for="opt in statusOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.project.fieldStart') }}<span class="req">*</span></label>
          <el-date-picker v-model="form.start_date" type="date" value-format="YYYY-MM-DD" :placeholder="$t('improvements.project.startPlaceholder')" style="width: 100%" />
        </div>
        <div class="field">
          <label>{{ $t('improvements.project.fieldEnd') }}</label>
          <el-date-picker v-model="form.end_date" type="date" value-format="YYYY-MM-DD" :placeholder="$t('improvements.project.endPlaceholder')" style="width: 100%" />
          <div class="hint">{{ $t('improvements.project.endHint') }}</div>
        </div>
      </div>
      <div class="field">
        <label>{{ $t('improvements.project.fieldEnvs') }}<span class="req">*</span></label>
        <el-checkbox-group v-model="form.env_codes">
          <el-checkbox v-for="env in envList" :key="env" :value="env">{{ envLabel(env) }}<span class="muted xs">（{{ env }}）</span></el-checkbox>
        </el-checkbox-group>
      </div>
      <div class="field">
        <label>{{ $t('improvements.project.fieldMembers') }}</label>
        <el-select v-model="form.member_ids" multiple filterable style="width: 100%">
          <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
        </el-select>
        <div class="hint">{{ $t('improvements.project.membersHint') }}</div>
      </div>
      <div class="field">
        <label>{{ $t('improvements.project.fieldDesc') }}</label>
        <el-input v-model="form.description" type="textarea" :rows="3" />
      </div>
      <template #footer>
        <button class="btn" @click="editVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitEdit">{{ $t('improvements.project.saveBtn') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="taskVisible" :title="$t('improvements.project.planTaskTitle')" width="640px">
      <el-form :model="taskForm" label-width="96px">
        <el-form-item :label="$t('improvements.project.fieldTaskTitle')" required><el-input v-model="taskForm.title" /></el-form-item>
        <el-form-item :label="$t('tasks.formCategory')" required>
          <el-radio-group v-model="taskForm.category">
            <el-radio value="inspection">{{ $t('tasks.categoryInspection') }}</el-radio>
            <el-radio value="operation">{{ $t('tasks.categoryOperation') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="taskForm.category === 'operation'" :label="$t('tasks.operationProcess')">
          <el-input v-model="taskForm.operation_process" type="textarea" :rows="4" :placeholder="$t('tasks.operationProcessPlaceholder')" />
          <div class="muted xs" style="margin-top: 4px">{{ $t('tasks.operationProcessHint') }}</div>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldTaskDesc')"><el-input v-model="taskForm.description" type="textarea" :rows="2" /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldEnv')">
          <el-select v-model="taskForm.env_code" style="width: 100%">
            <el-option v-for="env in taskEnvs" :key="env" :label="envLabel(env)" :value="env" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldExecDate')">
          <el-date-picker v-model="taskForm.task_date" type="date" value-format="YYYY-MM-DD" />
          <el-select v-model="taskForm.shift_id" :placeholder="$t('improvements.project.shiftPlaceholder')" clearable style="width: 200px; margin-left: 8px">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldExecTime')">
          <el-time-picker v-model="taskForm.task_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('improvements.project.timePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldAssignee')" required>
          <el-select v-model="taskForm.assignee_id" filterable style="width: 100%">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="taskForm.category === 'operation' ? $t('tasks.formOperationItems') : $t('improvements.project.fieldChecklist')" required>
          <div style="width: 100%">
            <div v-for="(item, idx) in taskForm.items" :key="idx" style="display: flex; gap: 8px; margin-bottom: 8px">
              <el-input
                v-model="taskForm.items[idx]"
                :placeholder="taskForm.category === 'operation' ? $t('tasks.formOperationItemsPlaceholder') : $t('improvements.project.checklistPlaceholder')"
              />
              <el-button text type="danger" @click="taskForm.items.splice(idx, 1)">{{ $t('common.delete') }}</el-button>
            </div>
            <el-button text type="primary" @click="taskForm.items.push('')">
              {{ taskForm.category === 'operation' ? $t('tasks.formOperationItems') : $t('improvements.project.addChecklist') }}
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="taskVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitTask">{{ $t('improvements.project.create') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="incidentVisible" :title="$t('improvements.project.incidentDialogTitle')" width="640px">
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item :label="$t('improvements.project.fieldIncidentTitle')" required><el-input v-model="incidentForm.title" :placeholder="$t('improvements.project.incidentTitlePlaceholder')" /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldLevel')" required>
          <el-select v-model="incidentForm.level" style="width: 100%">
            <el-option v-for="l in ['P1', 'P2', 'P3', 'P4']" :key="l" :label="l" :value="l" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldCategory')" required>
          <el-select v-model="incidentForm.category" style="width: 100%">
            <el-option v-for="d in incidentCategories" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldIncidentProject')"><el-input :model-value="project.name" disabled /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldEnvs')">
          <el-select v-model="incidentForm.env_code" clearable style="width: 100%">
            <el-option v-for="env in taskEnvs" :key="env" :label="envLabel(env)" :value="env" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldScope')"><el-input v-model="incidentForm.scope" :placeholder="$t('improvements.project.scopePlaceholder')" /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldSymptom')"><el-input v-model="incidentForm.description" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="incidentVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitIncident">{{ $t('improvements.project.createIncidentBtn') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="improvementVisible" :title="$t('improvements.project.improvementDialogTitle')" width="660px">
      <el-form :model="improvementForm" label-width="100px">
        <el-form-item :label="$t('improvements.project.fieldImpTitle')" required><el-input v-model="improvementForm.title" maxlength="120" show-word-limit /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldImpDesc')" required><el-input v-model="improvementForm.description" type="textarea" :rows="3" /></el-form-item>
        <el-form-item :label="$t('improvements.fieldRootCause')" required><el-input v-model="improvementForm.root_cause" type="textarea" :rows="3" /></el-form-item>
        <el-form-item :label="$t('improvements.fieldMeasure')" required><el-input v-model="improvementForm.measure" type="textarea" :rows="3" /></el-form-item>
        <el-form-item :label="$t('improvements.project.fieldRelatedProject')"><el-input :model-value="`${project.name}（${project.code}）`" disabled /></el-form-item>
        <el-form-item :label="$t('improvements.fieldPriority')">
          <el-radio-group v-model="improvementForm.priority">
            <el-radio-button v-for="p in PRIORITIES" :key="p" :value="p">{{ priorityLabel(p) }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldExpectedDue')" required>
          <el-date-picker v-model="improvementForm.due_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="$t('improvements.project.fieldOwner')">
          <el-select v-model="improvementForm.owner_id" filterable clearable style="width: 100%" :placeholder="$t('improvements.project.ownerPlaceholder')">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="improvementVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitImprovement">{{ $t('common.submit') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { incidentApi, improvementApi, projectApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { priorityLabel, addDays, fmtTime, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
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
const PROJECT_STATUS: Record<string, { badge: string }> = {
  planning: { badge: 'gray' },
  active: { badge: 'blue' },
  paused: { badge: 'amber' },
  done: { badge: 'green' }
}
const PRIORITIES = ['high', 'medium', 'low']

const form = reactive<any>({ code: '', name: '', status: '', owner_id: '', start_date: '', end_date: '', env_codes: [], member_ids: [], description: '' })
const taskForm = reactive<any>({
  title: '',
  category: 'inspection',
  operation_process: '',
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
  return p.end_date ? `${p.start_date || '—'} ~ ${p.end_date}` : t('improvements.project.periodLongTerm', { date: p.start_date || '—' })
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
  return list.length ? list : [{ code: 'other', name: t('improvements.project.categoryOther') }]
})

const allTaskCount = computed(() =>
  taskStats.value.total != null ? Math.max(0, taskStats.value.total - (taskStats.value.cancelled || 0)) : detail.value?.tasks?.length || 0
)
const statusOptions = computed(() => Object.keys(PROJECT_STATUS).map((k) => ({ value: k, label: t(`improvements.project.status.${k}`) })))
const envLabel = (code: string) => meta.envLabel(code)
const envBadge = (code: string) => ({ prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' } as Record<string, string>)[code] || 'gray'
const statusLabel = (status: string) => (status ? t(`improvements.project.status.${status}`) : status || '—')
const statusBadge = (status: string) => PROJECT_STATUS[status]?.badge || 'gray'
const levelBadge = (level: string) => ({ P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' } as Record<string, string>)[level] || 'gray'
const incidentBadge = (status: string) => ({ open: 'gray', processing: 'blue', resolved: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const incidentLabel = (status: string) => (status ? t(`status.incident.${status}`) : status || '—')
const improvementBadge = (status: string) =>
  ({ pending: 'amber', rejected: 'red', evaluating: 'gray', ongoing: 'blue', verified: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const improvementLabel = (status: string) => (status ? t(`status.improvement.${status}`) : status || '—')
const articleTypeLabel = (type?: string) => (type ? t(`improvements.project.type.${type}`) : type || '—')
const taskStatusKey = (row: any) => {
  if (row.status === 'done') return 'done'
  if (row.status === 'cancelled') return 'cancelled'
  if ((row.progress?.done || 0) > 0) return 'doing'
  return 'todo'
}
const taskLabel = (row: any) => (taskStatusKey(row) ? t(`status.task.${taskStatusKey(row)}`) : '—')
const taskBadge = (row: any) => ({ done: 'green', cancelled: 'gray', doing: 'blue', todo: 'gray' } as Record<string, string>)[taskStatusKey(row)] || 'gray'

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
    ElMessage.warning(t('improvements.project.warnNameCodeRequired'))
    return
  }
  if (!form.owner_id) {
    ElMessage.warning(t('improvements.project.warnOwnerRequired'))
    return
  }
  if (!form.start_date) {
    ElMessage.warning(t('improvements.project.warnStartRequired'))
    return
  }
  if (!form.env_codes.length) {
    ElMessage.warning(t('improvements.project.warnEnvRequired'))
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
    ElMessage.success(t('improvements.project.updated'))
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
    category: 'inspection',
    operation_process: '',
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
    ElMessage.warning(t('improvements.project.warnTaskTitleRequired'))
    return
  }
  if (!taskForm.assignee_id) {
    ElMessage.warning(t('improvements.project.warnAssigneeRequired'))
    return
  }
  const items = taskForm.items.filter((v: string) => v.trim())
  if (!items.length) {
    ElMessage.warning(t('improvements.project.warnChecklistRequired'))
    return
  }
  saving.value = true
  try {
    await taskApi.createPlan({
      ...taskForm,
      operation_process: taskForm.category === 'operation' ? taskForm.operation_process : '',
      project_id: project.value.id,
      items
    })
    ElMessage.success(t('improvements.project.taskCreated'))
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
    ElMessage.warning(t('improvements.project.warnIncidentTitleRequired'))
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.create({ ...incidentForm, project_id: project.value.id })
    ElMessage.success(t('improvements.project.incidentCreated'))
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
    ElMessage.warning(t('improvements.project.warnImpRequired'))
    return
  }
  if (!improvementForm.due_date) {
    ElMessage.warning(t('improvements.project.warnDueDateRequired'))
    return
  }
  saving.value = true
  try {
    const res = await improvementApi.create({ ...improvementForm })
    ElMessage.success(t('improvements.project.impSubmitted'))
    improvementVisible.value = false
    await load()
    if (res?.id) router.push(`/improvements/${res.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
