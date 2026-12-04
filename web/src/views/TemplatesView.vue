<template>
  <div class="page">
    <div class="row mb">
      <span class="hint">
        模板启用后，系统按适用班次自动生成任务：责任人默认为该班次全部当班人（共担），也可指定多个责任人；按周/按月需指定责任人。
      </span>
      <div class="spacer"></div>
      <button class="btn primary" @click="openCreate">新建模板</button>
    </div>

    <div class="card">
      <div class="card-body tight">
        <el-table :data="pagedRows" v-loading="loading" empty-text="暂无巡检模板" row-key="id" style="width: 100%">
          <el-table-column label="模板" min-width="260">
            <template #default="{ row }">
              <div class="strong">{{ row.name }}</div>
              <div class="muted xs">{{ itemsBrief(row) }}</div>
            </template>
          </el-table-column>
          <el-table-column label="频次" width="110">
            <template #default="{ row }">
              <span class="badge gray">{{ FREQ_CN[row.freq] || row.freq }}</span>
            </template>
          </el-table-column>
          <el-table-column label="适用班次" min-width="120">
            <template #default="{ row }">
              <template v-if="row.shift_ids?.length">
                <span
                  v-for="sid in row.shift_ids"
                  :key="sid"
                  class="shift-tag"
                  :style="shiftTagStyle(sid)"
                >{{ shiftNameOf(sid) }}</span>
              </template>
              <span v-else class="muted">全部班次</span>
            </template>
          </el-table-column>
          <el-table-column label="所属项目" min-width="140">
            <template #default="{ row }">
              <span v-if="row.project_name" class="badge purple">{{ row.project_name }}</span>
              <span v-else class="muted xs">未关联项目</span>
            </template>
          </el-table-column>
          <el-table-column label="环境" width="100">
            <template #default="{ row }">
              <span v-if="row.env_code" class="badge" :class="ENV_CLS[row.env_code] || 'gray'">{{ meta.envLabel(row.env_code) || row.env_code }}</span>
              <span v-else class="muted xs">未指定</span>
            </template>
          </el-table-column>
          <el-table-column label="检查项" width="90" align="right">
            <template #default="{ row }">{{ row.item_count }}</template>
          </el-table-column>
          <el-table-column label="责任人" min-width="110">
            <template #default="{ row }">
              <span
                v-if="row.owners?.length > 2"
                :title="row.owners.map((o: any) => o.name).join('、')"
              >{{ row.owners.slice(0, 2).map((o: any) => o.name).join('、') }} 等{{ row.owners.length }}人</span>
              <template v-else-if="row.owners?.length">{{ row.owners.map((o: any) => o.name).join('、') }}</template>
              <span v-else class="muted">当班人</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <span class="badge" :class="row.active ? 'green' : 'gray'">{{ row.active ? '启用' : '停用' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="190" align="right">
            <template #default="{ row }">
              <span class="nowrap">
                <button class="btn sm" @click="openEdit(row)">编辑</button>
                <button class="btn sm" @click="createKnowledge(row)">知识</button>
                <button class="btn sm danger" @click="toggle(row)">{{ row.active ? '停用' : '启用' }}</button>
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div v-if="rows.length" class="card-foot pager">
        <span class="pager-info">共 {{ rows.length }} 条 · 第 {{ page }} / {{ pages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="page -= 1">上一页</button>
        <button class="btn sm" :disabled="page >= pages" @click="page += 1">下一页</button>
      </div>
    </div>
    <div class="hint mt-s">停用模板不会再生成新实例，已生成的实例保留。</div>

    <el-dialog v-model="dialogVisible" :title="form.id ? `编辑模板 · ${form.name}` : '新建巡检模板'" width="640px">
      <div class="field">
        <label>模板名称<span class="req">*</span></label>
        <input v-model="form.name" class="input" placeholder="例如：机房与基础环境巡检" />
      </div>
      <div class="field-row">
        <div class="field">
          <label>生成频次</label>
          <select v-model="form.freq" class="select">
            <option v-for="(label, code) in FREQ_CN" :key="code" :value="code">{{ label }}</option>
          </select>
        </div>
        <div class="field">
          <label>所属项目</label>
          <select v-model="form.project_id" class="select" @change="onProjectChange">
            <option value="">不关联项目</option>
            <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label>适用班次</label>
        <el-select
          v-model="form.shift_ids"
          multiple
          collapse-tags
          collapse-tags-tooltip
          placeholder="不选 = 全部班次"
          style="width: 100%"
        >
          <el-option v-for="s in meta.shifts" :key="s.id" :label="s.name" :value="String(s.id)" />
        </el-select>
        <div class="hint">可多选；不选 = 全部班次。每个适用班次各生成一条任务。</div>
      </div>
      <div class="field">
        <label>责任人</label>
        <div class="row" style="gap: 16px; margin-bottom: 6px">
          <label class="row" style="gap: 4px"><input v-model="form.ownerMode" type="radio" value="duty" /> 当班人</label>
          <label class="row" style="gap: 4px"><input v-model="form.ownerMode" type="radio" value="assign" /> 指定人员</label>
        </div>
        <el-select
          v-if="form.ownerMode === 'assign'"
          v-model="form.owner_ids"
          multiple
          collapse-tags
          collapse-tags-tooltip
          filterable
          placeholder="选择责任人"
          style="width: 100%"
        >
          <el-option v-for="u in ownerCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="String(u.id)" />
        </el-select>
        <div class="hint">
          {{ form.ownerMode === 'assign'
            ? '可指定多个责任人（不含管理员），各适用班次的任务都派给这些人员。'
            : '执行对象为该班次全部当班人，随排班/调班自动变化。' }}
        </div>
      </div>
      <div class="field">
        <label>部署环境</label>
        <select v-model="form.env_code" class="select" :disabled="!form.project_id">
          <option v-for="d in envOptions" :key="d.code" :value="d.code">{{ d.name }}</option>
        </select>
        <div class="hint">仅可选择所属项目已启用的环境；不关联项目时无需选择。</div>
      </div>
      <div class="field">
        <label>检查项（每行一条）<span class="req">*</span></label>
        <textarea v-model="form.itemsText" class="textarea" style="min-height: 110px"></textarea>
      </div>
      <div class="hint">保存后立即同步今日任务：未开始的生成任务原位刷新，多余槽位自动取消。</div>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submit">保存模板</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { templateApi } from '@/api'
import { useMetaStore } from '@/stores/meta'

const router = useRouter()
const meta = useMetaStore()
const rows = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const saving = ref(false)
const page = ref(1)
const size = 10

const FREQ_CN: Record<string, string> = { shift: '按班次', day: '按天', week: '按周', month: '按月' }
const ENV_CLS: Record<string, string> = { prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' }

const form = reactive<any>({
  id: '',
  name: '',
  freq: 'day',
  shift_ids: [] as string[],
  ownerMode: 'duty',
  owner_ids: [] as string[],
  project_id: '',
  env_code: 'prod',
  active: true,
  version: 0,
  itemsText: '',
  requiredFlags: [] as boolean[]
})

// 责任人候选：在职且非管理员
const ownerCandidates = computed(() => meta.users.filter((u: any) => u.role !== 'admin' && u.status !== 'disabled'))

const pages = computed(() => Math.max(1, Math.ceil(rows.value.length / size)))
const pagedRows = computed(() => {
  page.value = Math.min(Math.max(1, page.value), pages.value)
  const start = (page.value - 1) * size
  return rows.value.slice(start, start + size)
})

// 部署环境与所属项目联动：仅显示项目已启用的环境
const envOptions = computed(() => {
  const p: any = form.project_id ? meta.project(form.project_id) : null
  if (!p) return []
  return meta.envItems.filter((d: any) => (p.env_codes || []).includes(d.code))
})

function onProjectChange() {
  const p: any = form.project_id ? meta.project(form.project_id) : null
  const list: string[] = p?.env_codes || []
  // 仅清空不合法的环境值，不自动选中，由用户自行选择
  if (!list.includes(form.env_code)) form.env_code = ''
}

function itemsBrief(row: any) {
  const titles = (row.items || []).map((i: any) => i.title)
  const head = titles.slice(0, 2).join(' · ')
  const n = titles.length
  return n > 2 ? `${head} 等 ${n} 项` : head
}

function shiftOf(id: any) {
  return meta.shifts.find((s: any) => String(s.id) === String(id))
}
function shiftNameOf(id: any) {
  return shiftOf(id)?.name || String(id)
}
// 班次 tag 用班次配置的颜色着色（文字实色、背景/描边同色系淡化）
function shiftTagStyle(id: any) {
  const c = shiftOf(id)?.color || '#64748b'
  return { color: c, borderColor: `${c}55`, background: `${c}14` }
}

async function load() {
  loading.value = true
  try {
    rows.value = (await templateApi.list()) || []
  } finally {
    loading.value = false
  }
}

async function openCreate() {
  // 惰性加载下拉选项（项目/班次/人员/环境字典），刷新页面后首次打开弹窗时补齐
  await meta.load()
  Object.assign(form, {
    id: '',
    name: '',
    freq: 'day',
    shift_ids: [],
    ownerMode: 'duty',
    owner_ids: [],
    project_id: '',
    env_code: '',
    active: true,
    version: 0,
    itemsText: '',
    requiredFlags: []
  })
  dialogVisible.value = true
}

async function openEdit(row: any) {
  await meta.load()
  const items = row.items || []
  const owners: any[] = row.owners || []
  Object.assign(form, {
    id: row.id,
    name: row.name,
    freq: row.freq,
    shift_ids: (row.shift_ids || []).map((v: any) => String(v)),
    ownerMode: owners.length ? 'assign' : 'duty',
    owner_ids: owners.map((o: any) => String(o.id)),
    project_id: row.project_id ? String(row.project_id) : '',
    env_code: row.env_code || '',
    active: row.active,
    version: row.version,
    itemsText: items.map((i: any) => i.title).join('\n'),
    requiredFlags: items.map((i: any) => Boolean(i.required))
  })
  onProjectChange()
  dialogVisible.value = true
}

async function submit() {
  if (!form.name.trim()) {
    ElMessage.warning('请填写模板名称')
    return
  }
  const lines = String(form.itemsText || '')
    .split('\n')
    .map((s: string) => s.trim())
    .filter(Boolean)
  if (!lines.length) {
    ElMessage.warning('至少需要一个检查项')
    return
  }
  if (form.project_id && !form.env_code) {
    ElMessage.warning('请选择部署环境')
    return
  }
  if (form.freq === 'week' || form.freq === 'month') {
    if (form.ownerMode !== 'assign' || !form.owner_ids.length) {
      ElMessage.warning('按周/按月生成需指定至少一个责任人')
      return
    }
  }
  const payload: any = {
    name: form.name.trim(),
    freq: form.freq,
    shift_ids: form.shift_ids || [],
    owner_ids: form.ownerMode === 'assign' ? form.owner_ids || [] : [],
    project_id: form.project_id || '',
    env_code: form.env_code,
    active: form.active,
    items: lines.map((title: string, idx: number) => ({ title, required: form.requiredFlags[idx] !== false }))
  }
  if (form.id) {
    payload.id = form.id
    payload.version = form.version
  }
  saving.value = true
  try {
    await templateApi.save(payload)
    ElMessage.success('模板已保存')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function toggle(row: any) {
  const next = !row.active
  try {
    await templateApi.status(row.id, next)
    row.active = next
    ElMessage.success('模板状态已更新')
  } catch {
    // 请求异常已由拦截器提示，保持原状态
  }
}

function createKnowledge(row: any) {
  const query: Record<string, string> = { type: 'inspection' }
  if (row.project_id) query.projectId = row.project_id
  query.templateId = String(row.id)
  query.templateName = row.name || ''
  if (row.items?.length === 1) {
    query.templateItemId = String(row.items[0].id)
    query.itemTitle = row.items[0].title || ''
  }
  router.push({ path: '/knowledge/workbench', query })
}

onMounted(() => {
  load()
  // 环境列中文标签依赖字典，页面挂载时同步加载
  meta.load()
})
</script>
