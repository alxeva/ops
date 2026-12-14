<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">
        {{ $t('incidents.statsHint', { total: stats.total, unclosed: stats.unclosed, p1: stats.p1, closed: stats.closed }) }}
      </span>
      <span v-if="filters.project_id" class="badge purple">{{ $t('incidents.projectPrefix') }}<span :class="{ nil: (meta.project(filters.project_id)?.name || '—') === '—' }">{{ meta.project(filters.project_id)?.name || '—' }}</span></span>
      <span v-else-if="filters.no_project" class="badge purple">{{ $t('incidents.noProject') }}</span>
      <span v-if="filters.no_category" class="badge gray">{{ $t('incidents.uncategorized') }}</span>
      <div class="spacer"></div>
      <button class="btn primary" @click="openCreate">{{ $t('incidents.register') }}</button>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="inline-form" style="flex-wrap: nowrap">
          <el-select v-model="filters.status" style="width: 118px" @change="search">
            <el-option :label="$t('incidents.filter.unclosed')" value="unclosed" />
            <el-option :label="$t('incidents.filter.closed')" value="closed" />
            <el-option :label="$t('common.all')" value="all" />
          </el-select>
          <el-select v-model="filters.level" :placeholder="$t('incidents.filter.allLevels')" clearable style="width: 110px" @change="search">
            <el-option v-for="l in LEVELS" :key="l" :label="l" :value="l" />
          </el-select>
          <el-select v-model="filters.category" :placeholder="$t('incidents.filter.allCategories')" clearable style="width: 140px" @change="onCategoryChange">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <el-select
            v-model="filters.project_id"
            :placeholder="$t('incidents.filter.allProjects')"
            clearable
            filterable
            style="width: 170px"
            @change="onProjectChange"
          >
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </div>
      </div>
      <div class="card-body tight">
        <div class="table-wrap">
          <el-table :data="rows" size="small" v-loading="loading">
            <template #empty>
              <div class="empty"><div class="big">▦</div>{{ $t('incidents.emptyList') }}</div>
            </template>
            <el-table-column :label="$t('incidents.col.no')" width="150">
              <template #default="{ row }">
                <span class="mono muted">{{ row.incident_no }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.incident')" min-width="240">
              <template #default="{ row }">
                <div class="strong">
                  <a class="btn-link" @click.stop="openDetail(row)">{{ row.title }}</a>
                </div>
                <div v-if="row.source_task_id" class="muted xs">{{ $t('incidents.fromTask') }}</div>
                <div v-else-if="row.source === 'webhook'" class="muted xs">{{ $t('incidents.fromWebhook') }}</div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.level')" width="76">
              <template #default="{ row }">
                <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.category')" width="120">
              <template #default="{ row }">
                <span class="badge gray">{{ categoryLabel(row) }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.scope')" min-width="150">
              <template #default="{ row }">
                <span class="muted"><span :class="{ nil: (row.scope || '—') === '—' }">{{ row.scope || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.project')" min-width="130">
              <template #default="{ row }">
                <span v-if="row.project_name" class="badge blue">{{ row.project_name }}</span>
                <span v-else class="muted xs">{{ $t('incidents.noProject') }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.env')" width="86">
              <template #default="{ row }">
                <span v-if="row.env_code" class="badge gray">{{ envLabel(row.env_code) }}</span>
                <span v-else class="muted xs">{{ $t('incidents.noEnv') }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.owner')" min-width="110">
              <template #default="{ row }">
                <span v-if="(row.owners || []).length > 1">{{ $t('incidents.ownerCount', { name: row.owners[0]?.name, count: row.owners.length }) }}</span>
                <span v-else :class="{ nil: (row.owners?.[0]?.name || row.owner?.name || '—') === '—' }">{{ row.owners?.[0]?.name || row.owner?.name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.reporter')" width="90">
              <template #default="{ row }"><span :class="{ nil: (row.reporter?.name || '—') === '—' }">{{ row.reporter?.name || '—' }}</span></template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.createdAt')" width="140">
              <template #default="{ row }">
                <span class="muted xs">{{ fmtTime(row.created_at) }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('incidents.col.status')" width="92">
              <template #default="{ row }">
                <span class="badge" :class="incidentCls(row.status)">{{ incidentLabel(row.status) }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">{{ $t('incidents.pager.info', { total, page, pages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="turn(-1)">{{ $t('incidents.pager.prev') }}</button>
        <button class="btn sm" :disabled="page >= pages" @click="turn(1)">{{ $t('incidents.pager.next') }}</button>
      </div>
    </div>

    <el-dialog v-model="createVisible" :title="$t('incidents.create.title')" width="680px">
      <el-form :model="createForm" label-width="96px">
        <el-form-item :label="$t('incidents.form.title')" required>
          <el-input v-model="createForm.title" :placeholder="$t('incidents.form.titlePh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.form.level')" required>
          <el-radio-group v-model="createForm.level">
            <el-radio-button v-for="l in LEVELS" :key="l" :value="l">{{ l }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('incidents.form.category')" required>
          <el-select v-model="createForm.category" :placeholder="$t('incidents.form.categoryPh')" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <div class="muted xs" style="width: 100%">{{ $t('incidents.form.categoryHint') }}</div>
        </el-form-item>
        <el-form-item :label="$t('incidents.form.project')">
          <el-select v-model="createForm.project_id" clearable filterable :placeholder="$t('incidents.form.projectPh')" style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('incidents.form.env')" required>
          <el-select v-model="createForm.env_code" style="width: 100%">
            <el-option v-for="e in envOptions" :key="e.code" :label="e.name" :value="e.code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('incidents.form.scope')">
          <el-input v-model="createForm.scope" :placeholder="$t('incidents.form.scopePh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.form.desc')">
          <el-input v-model="createForm.description" type="textarea" :rows="3" :placeholder="$t('incidents.form.descPh')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="createVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitCreate">{{ $t('incidents.create.submit') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { incidentApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime, statusLabel } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const meta = useMetaStore()
const { t } = useI18n()
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const saving = ref(false)
const stats = ref({ unclosed: 0, p1: 0, closed: 0, total: 0 })
const createVisible = ref(false)

const LEVELS = ['P1', 'P2', 'P3', 'P4']
const LEVEL_CLS: Record<string, string> = { P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' }

const filters = reactive({
  status: 'all',
  level: '',
  category: '',
  no_category: false,
  project_id: '',
  no_project: false
})

const createForm = reactive<any>({
  title: '',
  level: 'P3',
  category: '',
  project_id: '',
  env_code: 'prod',
  scope: '',
  description: ''
})

const envOptions = computed(() => meta.dictItems('environment').map((d) => ({ code: d.code, name: d.name })))

const pages = computed(() => Math.max(1, Math.ceil(total.value / size)))
const levelCls = (level?: string) => LEVEL_CLS[level || ''] || 'gray'

// 故障状态文案统一走 status.incident.*，这里只保留颜色语义
const INCIDENT_STATUS_CLS: Record<string, string> = {
  open: 'gray',
  processing: 'blue',
  resolved: 'purple',
  closed: 'green'
}
const incidentLabel = (st?: string) => statusLabel('incident', st)
const incidentCls = (st?: string) => INCIDENT_STATUS_CLS[st || ''] || 'gray'

const envLabel = (code?: string) => meta.envLabel(code) || '—'
const categoryLabel = (row: any) =>
  row.category_name || meta.dictLabel('incident_category', row.category) || t('incidents.uncategorized')

function buildParams() {
  return {
    level: filters.level,
    category: filters.category,
    no_category: filters.no_category || undefined,
    project_id: filters.project_id,
    no_project: filters.no_project || undefined
  }
}

function queryValue(value: unknown) {
  return typeof value === 'string' ? value : ''
}

function initFromRoute() {
  const status = queryValue(route.query.status)
  filters.status = ['all', 'unclosed', 'closed'].includes(status) ? status : 'all'
  filters.level = queryValue(route.query.level)
  filters.no_category = queryValue(route.query.no_category) === 'true'
  filters.category = filters.no_category ? '' : queryValue(route.query.category)
  filters.no_project = queryValue(route.query.no_project) === 'true'
  filters.project_id = filters.no_project ? '' : queryValue(route.query.project_id)
  const requestedPage = Number(queryValue(route.query.page))
  page.value = Number.isInteger(requestedPage) && requestedPage > 0 ? requestedPage : 1
}

function syncRoute() {
  const query: Record<string, string> = {}
  if (filters.status !== 'all') query.status = filters.status
  if (filters.level) query.level = filters.level
  if (filters.category) query.category = filters.category
  if (filters.no_category) query.no_category = 'true'
  if (filters.project_id) query.project_id = filters.project_id
  if (filters.no_project) query.no_project = 'true'
  if (page.value > 1) query.page = String(page.value)
  const target = router.resolve({ path: '/incidents', query }).fullPath
  syncedFullPath = target
  // 仅替换当前列表历史项，避免每次翻页/筛选都产生大量后退记录。
  router.replace({ path: '/incidents', query })
}

let syncedFullPath = ''

async function load() {
  loading.value = true
  syncRoute()
  try {
    const params: any = { ...buildParams(), page: page.value, size }
    if (filters.status !== 'all') params.status = filters.status
    const res = await incidentApi.list(params)
    rows.value = res?.list || []
    total.value = res?.total || 0
    if (res?.stats) stats.value = res.stats
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function onCategoryChange() {
  filters.no_category = false
  search()
}

function onProjectChange() {
  filters.no_project = false
  search()
}

function turn(delta: number) {
  page.value = Math.min(Math.max(1, page.value + delta), pages.value)
  load()
}

function openDetail(row: any) {
  router.push({
    path: `/incidents/${row.id}`,
    query: { return_to: syncedFullPath || route.fullPath }
  })
}

function openCreate() {
  Object.assign(createForm, {
    title: '',
    level: 'P3',
    category: '',
    project_id: filters.project_id || '',
    env_code: 'prod',
    scope: '',
    description: ''
  })
  createVisible.value = true
}

async function submitCreate() {
  if (!createForm.title.trim()) {
    ElMessage.warning(t('incidents.create.msgTitleRequired'))
    return
  }
  if (!createForm.level) {
    ElMessage.warning(t('incidents.create.msgLevelRequired'))
    return
  }
  if (!createForm.category) {
    ElMessage.warning(t('incidents.create.msgCategoryRequired'))
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.create({ ...createForm })
    ElMessage.success(t('incidents.create.msgCreated'))
    createVisible.value = false
    router.push(`/incidents/${res.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  initFromRoute()
  load()
})

watch(
  () => route.fullPath,
  (fullPath) => {
    if ((fullPath !== '/incidents' && !fullPath.startsWith('/incidents?')) || fullPath === syncedFullPath) return
    initFromRoute()
    load()
  }
)
</script>
