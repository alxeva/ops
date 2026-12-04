<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">{{ $t('improvements.project.pageHint') }}</span>
      <span class="spacer"></span>
      <button v-if="auth.isManager" class="btn primary" @click="openCreate">{{ $t('improvements.project.createBtn') }}</button>
      <span v-else class="badge gray">{{ $t('improvements.project.readonlyBadge') }}</span>
    </div>

    <div v-loading="loading" class="grid g-2">
      <div v-for="row in rows" :key="row.id" class="card" style="cursor: pointer" @click="goDetail(row)">
        <div class="card-head">
          <div class="card-title">{{ row.name }}</div>
          <span class="badge" :class="statusBadge(row.status)">{{ statusLabel(row.status) }}</span>
        </div>
        <div class="card-body">
          <div class="row wrap muted xs" style="gap: 10px; margin-bottom: 10px">
            <span class="mono">{{ row.code }}</span>
            <span>{{ periodText(row) }}</span>
            <span>{{ $t('improvements.project.ownerColon') }}<span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></span>
          </div>

          <div class="row wrap" style="gap: 6px; margin-bottom: 10px">
            <span class="muted xs">{{ $t('improvements.project.envColon') }}</span>
            <template v-if="row.env_codes?.length">
              <span v-for="env in row.env_codes" :key="env" class="badge" :class="envBadge(env)" :title="env">
                {{ envLabel(env) }}
              </span>
            </template>
            <span v-else class="muted xs">—</span>
          </div>

          <div class="hint" style="margin-bottom: 12px"><span :class="{ nil: (row.description || '—') === '—' }">{{ row.description || '—' }}</span></div>

          <div class="grid g-3" style="gap: 8px">
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">{{ $t('improvements.project.kpiToday') }}</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px">{{ row.today_done || 0 }} / {{ row.today_tasks || 0 }}</div>
            </div>
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">{{ $t('improvements.project.kpiOpenIncidents') }}</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px" :style="row.open_incidents ? 'color:#b91c1c' : ''">{{ row.open_incidents || 0 }}</div>
            </div>
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">{{ $t('improvements.project.kpiOngoingImp') }}</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px">{{ row.ongoing_improvements || 0 }}</div>
            </div>
          </div>

          <div class="row wrap mt" style="gap: 6px">
            <span class="muted xs">{{ $t('improvements.project.membersColon') }}</span>
            <span class="badge gray"><span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></span>
            <span class="badge gray">{{ $t('improvements.project.memberCountBadge', { count: row.member_count || 0 }) }}</span>
          </div>
        </div>
      </div>

      <div v-if="!rows.length && !loading" class="card">
        <div class="card-body"><div class="empty"><div class="big">◌</div>{{ $t('improvements.project.emptyList') }}</div></div>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="$t('improvements.project.createTitle')" width="720px">
      <div class="field-row">
        <div class="field">
          <label>{{ $t('improvements.project.fieldName') }}<span class="req">*</span></label>
          <el-input v-model="form.name" :placeholder="$t('improvements.project.namePlaceholder')" />
        </div>
        <div class="field">
          <label>{{ $t('improvements.project.fieldCode') }}<span class="req">*</span></label>
          <el-input v-model="form.code" :placeholder="$t('improvements.project.codePlaceholder')" />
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
        <div class="hint">{{ $t('improvements.project.envsHint') }}</div>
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
        <button class="btn" @click="dialogVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submit">{{ $t('improvements.project.saveBtn') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { projectApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { today } from '@/utils/format'

const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()
const meta = useMetaStore()
const rows = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)

const envList = computed(() => meta.envItems.map((d) => d.code))
// 参与人候选：排除管理员账号
const memberCandidates = computed(() => meta.users.filter((u) => u.role !== 'admin'))
const PROJECT_STATUS: Record<string, { badge: string }> = {
  planning: { badge: 'gray' },
  active: { badge: 'blue' },
  paused: { badge: 'amber' },
  done: { badge: 'green' }
}

const form = reactive<any>({
  code: '',
  name: '',
  status: 'planning',
  owner_id: '',
  start_date: '',
  end_date: '',
  env_codes: ['prod'],
  member_ids: [],
  description: ''
})

const statusOptions = computed(() => Object.keys(PROJECT_STATUS).map((k) => ({ value: k, label: t(`improvements.project.status.${k}`) })))
const envLabel = (code: string) => meta.envLabel(code)
const envBadge = (code: string) => ({ prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' } as Record<string, string>)[code] || 'gray'
const statusLabel = (status: string) => (status ? t(`improvements.project.status.${status}`) : status || '—')
const statusBadge = (status: string) => PROJECT_STATUS[status]?.badge || 'gray'
const periodText = (p: any) => (p.end_date ? `${p.start_date || '—'} ~ ${p.end_date}` : t('improvements.project.periodLongTerm', { date: p.start_date || '—' }))

async function load() {
  loading.value = true
  try {
    const res = await projectApi.list()
    rows.value = res || []
  } finally {
    loading.value = false
  }
}

function goDetail(row: any) {
  router.push(`/projects/${row.id}`)
}

async function openCreate() {
  await meta.load()
  Object.assign(form, {
    code: '',
    name: '',
    status: 'planning',
    owner_id: auth.user?.role !== 'admin' && auth.user?.id ? auth.user.id : memberCandidates.value[0]?.id || '',
    start_date: today(),
    end_date: '',
    env_codes: ['prod'],
    member_ids: [],
    description: ''
  })
  dialogVisible.value = true
}

async function submit() {
  if (!form.code.trim() || !form.name.trim()) {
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
    ElMessage.success(t('improvements.project.created'))
    dialogVisible.value = false
    // 立即刷新全局下拉数据，避免改进项/故障等页面选不到新项目
    await Promise.all([load(), meta.load(true)])
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
})
</script>
