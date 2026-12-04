<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">
        共 {{ stats.total }} 张故障单：未闭合 {{ stats.unclosed }} 张（P1 {{ stats.p1 }} 张），已关闭
        {{ stats.closed }} 张。
      </span>
      <span v-if="filters.project_id" class="badge purple">项目：<span :class="{ nil: (meta.project(filters.project_id)?.name || '—') === '—' }">{{ meta.project(filters.project_id)?.name || '—' }}</span></span>
      <div class="spacer"></div>
      <button class="btn primary" @click="openCreate">登记故障</button>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="inline-form" style="flex-wrap: nowrap">
          <el-select v-model="filters.status" style="width: 118px" @change="search">
            <el-option label="未闭合" value="unclosed" />
            <el-option label="已关闭" value="closed" />
            <el-option label="全部" value="all" />
          </el-select>
          <el-select v-model="filters.level" placeholder="全部等级" clearable style="width: 110px" @change="search">
            <el-option v-for="l in LEVELS" :key="l" :label="l" :value="l" />
          </el-select>
          <el-select v-model="filters.category" placeholder="全部归类" clearable style="width: 140px" @change="search">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <el-select
            v-model="filters.project_id"
            placeholder="全部项目"
            clearable
            filterable
            style="width: 170px"
            @change="search"
          >
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </div>
      </div>
      <div class="card-body tight">
        <div class="table-wrap">
          <el-table :data="rows" size="small" v-loading="loading">
            <template #empty>
              <div class="empty"><div class="big">▦</div>没有符合条件的故障单</div>
            </template>
            <el-table-column label="编号" width="150">
              <template #default="{ row }">
                <span class="mono muted">{{ row.incident_no }}</span>
              </template>
            </el-table-column>
            <el-table-column label="故障" min-width="240">
              <template #default="{ row }">
                <div class="strong">
                  <a class="btn-link" @click.stop="openDetail(row)">{{ row.title }}</a>
                </div>
                <div v-if="row.source_task_id" class="muted xs">来源：巡检任务异常项</div>
                <div v-else-if="row.source === 'webhook'" class="muted xs">来源：Webhook 告警自动建单</div>
              </template>
            </el-table-column>
            <el-table-column label="等级" width="76">
              <template #default="{ row }">
                <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
              </template>
            </el-table-column>
            <el-table-column label="归类" width="120">
              <template #default="{ row }">
                <span class="badge gray">{{ categoryLabel(row) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="影响范围" min-width="150">
              <template #default="{ row }">
                <span class="muted"><span :class="{ nil: (row.scope || '—') === '—' }">{{ row.scope || '—' }}</span></span>
              </template>
            </el-table-column>
            <el-table-column label="项目" min-width="130">
              <template #default="{ row }">
                <span v-if="row.project_name" class="badge blue">{{ row.project_name }}</span>
                <span v-else class="muted xs">未关联项目</span>
              </template>
            </el-table-column>
            <el-table-column label="环境" width="86">
              <template #default="{ row }">
                <span v-if="row.env_code" class="badge gray">{{ envLabel(row.env_code) }}</span>
                <span v-else class="muted xs">未指定</span>
              </template>
            </el-table-column>
            <el-table-column label="处置人" min-width="110">
              <template #default="{ row }">
                <span v-if="(row.owners || []).length > 1">{{ row.owners[0]?.name }} 等{{ row.owners.length }}人</span>
                <span v-else :class="{ nil: (row.owners?.[0]?.name || row.owner?.name || '—') === '—' }">{{ row.owners?.[0]?.name || row.owner?.name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="登记人" width="90">
              <template #default="{ row }"><span :class="{ nil: (row.reporter?.name || '—') === '—' }">{{ row.reporter?.name || '—' }}</span></template>
            </el-table-column>
            <el-table-column label="登记时间" width="140">
              <template #default="{ row }">
                <span class="muted xs">{{ fmtTime(row.created_at) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="92">
              <template #default="{ row }">
                <span class="badge" :class="incidentCls(row.status)">{{ incidentLabel(row.status) }}</span>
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

    <el-dialog v-model="createVisible" title="登记故障单" width="680px">
      <el-form :model="createForm" label-width="96px">
        <el-form-item label="故障标题" required>
          <el-input v-model="createForm.title" placeholder="简要描述现象，例如：核心交易库主从延迟超过 60s" />
        </el-form-item>
        <el-form-item label="故障等级" required>
          <el-radio-group v-model="createForm.level">
            <el-radio-button v-for="l in LEVELS" :key="l" :value="l">{{ l }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="故障归类" required>
          <el-select v-model="createForm.category" placeholder="请选择归类" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <div class="muted xs" style="width: 100%">同项目 + 同归类才会判定为重复发生</div>
        </el-form-item>
        <el-form-item label="所属项目">
          <el-select v-model="createForm.project_id" clearable filterable placeholder="不关联项目" style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="部署环境" required>
          <el-select v-model="createForm.env_code" style="width: 100%">
            <el-option v-for="e in envOptions" :key="e.code" :label="e.name" :value="e.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="影响范围">
          <el-input v-model="createForm.scope" placeholder="例如：核心交易 / 支付链路" />
        </el-form-item>
        <el-form-item label="现象描述">
          <el-input v-model="createForm.description" type="textarea" :rows="3" placeholder="补充监控指标、影响用户数、已采取的动作" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="createVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitCreate">创建故障单</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { incidentApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime } from '@/utils/format'

const router = useRouter()
const meta = useMetaStore()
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
  status: 'unclosed',
  level: '',
  category: '',
  project_id: ''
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

const INCIDENT_STATUS: Record<string, [string, string]> = {
  open: ['待处理', 'gray'],
  processing: ['处理中', 'blue'],
  resolved: ['已解决', 'purple'],
  closed: ['已关闭', 'green']
}
const incidentLabel = (st?: string) => INCIDENT_STATUS[st || '']?.[0] || st || '—'
const incidentCls = (st?: string) => INCIDENT_STATUS[st || '']?.[1] || 'gray'

const envLabel = (code?: string) => meta.envLabel(code) || '—'
const categoryLabel = (row: any) =>
  row.category_name || meta.dictLabel('incident_category', row.category) || '未归类'

function buildParams() {
  return {
    level: filters.level,
    category: filters.category,
    project_id: filters.project_id
  }
}

async function load() {
  loading.value = true
  try {
    const params: any = { ...buildParams(), page: page.value, size }
    if (filters.status === 'closed') params.status = 'closed'
    else if (filters.status === 'unclosed') params.status = 'unclosed'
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

function turn(delta: number) {
  page.value = Math.min(Math.max(1, page.value + delta), pages.value)
  load()
}

function openDetail(row: any) {
  router.push(`/incidents/${row.id}`)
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
    ElMessage.warning('请填写故障标题')
    return
  }
  if (!createForm.level) {
    ElMessage.warning('请选择故障等级')
    return
  }
  if (!createForm.category) {
    ElMessage.warning('请选择故障归类（用于重复故障识别）')
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.create({ ...createForm })
    ElMessage.success('故障单已创建')
    createVisible.value = false
    router.push(`/incidents/${res.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
