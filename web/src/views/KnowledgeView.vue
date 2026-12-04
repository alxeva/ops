<template>
  <div class="page">
    <div class="card">
      <div class="filter-bar">
        <div class="field inline">
          <label>类型</label>
          <select v-model="filters.type" class="select sm" @change="onFilter">
            <option value="all">全部</option>
            <option v-for="(label, code) in KB_TYPES" :key="code" :value="code">{{ label }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>项目</label>
          <select v-model="filters.project" class="select sm" @change="onFilter">
            <option value="all">全部项目</option>
            <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>故障归类</label>
          <select v-model="filters.category" class="select sm" @change="onFilter">
            <option value="all">全部归类</option>
            <option v-for="d in meta.dictItems('incident_category')" :key="d.code" :value="d.code">{{ d.name }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>关键词</label>
          <input v-model="filters.keyword" class="input sm" placeholder="搜索标题、正文、标签" @input="onKeyword" />
        </div>
        <div class="btn-row" style="margin-left: auto">
          <button class="btn sm primary" @click="createNew">新建知识</button>
        </div>
      </div>

      <el-table
        :data="rows"
        v-loading="loading"
        empty-text="没有符合条件知识条目"
        style="width: 100%"
        @row-click="open"
      >
        <el-table-column label="编号" width="92">
          <template #default="{ row }"><span class="xs nowrap">{{ kbNo(row.id) }}</span></template>
        </el-table-column>
        <el-table-column label="标题" min-width="260">
          <template #default="{ row }">
            <a class="link" @click.stop="open(row)">{{ row.title }}</a>
            <span v-if="row.status === 'draft'" class="badge amber" style="margin-left: 6px">草稿</span>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="96">
          <template #default="{ row }">
            <span class="badge" :class="KB_TYPE_CLS[row.article_type] || 'gray'">{{ KB_TYPES[row.article_type] || row.article_type }}</span>
          </template>
        </el-table-column>
        <el-table-column label="项目" min-width="100">
          <template #default="{ row }">
            <a v-if="row.project_name" class="link" @click.stop="router.push(`/projects/${row.project_id}`)">{{ row.project_name }}</a>
            <span v-else class="badge gray">全部项目</span>
          </template>
        </el-table-column>
        <el-table-column label="关联对象" min-width="100">
          <template #default="{ row }">
            <div class="xs">
              <template v-if="row.template_item_id">
                <a class="link" @click.stop="router.push('/templates')">巡检条目 #{{ row.template_item_id }}</a>
              </template>
              <template v-if="row.article_type === 'incident' && categoryOf(row)">
                <span v-if="row.template_item_id">&emsp;</span>
                <span class="badge red">归类：{{ categoryOf(row) }}</span>
              </template>
              <span v-if="!row.template_item_id && !(row.article_type === 'incident' && categoryOf(row))" class="muted xs">未关联对象</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="标签" min-width="100">
          <template #default="{ row }">
            <span v-for="t in row.tags || []" :key="t" class="tag">{{ t }}</span>
          </template>
        </el-table-column>
        <el-table-column label="最近更新" width="136">
          <template #default="{ row }"><span class="xs nowrap">{{ fmtTime(row.updated_at) }}</span></template>
        </el-table-column>
        <el-table-column label="作者" width="88">
          <template #default="{ row }"><span class="xs nowrap"><span :class="{ nil: (row.author?.name || '—') === '—' }">{{ row.author?.name || '—' }}</span></span></template>
        </el-table-column>
      </el-table>

      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">共 {{ total }} 条 · 第 {{ page }} / {{ pages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="turn(-1)">上一页</button>
        <button class="btn sm" :disabled="page >= pages" @click="turn(1)">下一页</button>
      </div>
    </div>

    <div class="hint mt-s">
      知识条目按「巡检条目」或「故障归类 + 项目（可全部项目）」关联。草稿仅本人可见，发布后才会对所有人生效；每次发布都会生成可回溯的版本快照。
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { knowledgeApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime } from '@/utils/format'

const router = useRouter()
const meta = useMetaStore()
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const filters = reactive({ type: 'all', project: 'all', category: 'all', keyword: '' })

const KB_TYPES: Record<string, string> = { project: '项目知识', incident: '故障知识', inspection: '巡检知识' }
const KB_TYPE_CLS: Record<string, string> = { project: 'purple', incident: 'red', inspection: 'blue' }

const categoryOf = (row: any) =>
  row.category_name || (row.category ? meta.dictLabel('incident_category', row.category) : '') || ''

const kbNo = (id: any) => (id ? `KB-${String(id).padStart(4, '0')}` : '—')

const pages = computed(() => Math.max(1, Math.ceil(total.value / size)))

async function load() {
  loading.value = true
  try {
    const res = await knowledgeApi.list({
      type: filters.type === 'all' ? '' : filters.type,
      project_id: filters.project === 'all' ? '' : filters.project,
      category: filters.category === 'all' ? '' : filters.category,
      keyword: filters.keyword.trim(),
      page: page.value,
      size
    })
    rows.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function onFilter() {
  page.value = 1
  load()
}

let keywordTimer: ReturnType<typeof setTimeout> | undefined
function onKeyword() {
  page.value = 1
  if (keywordTimer) clearTimeout(keywordTimer)
  keywordTimer = setTimeout(load, 300)
}

function turn(delta: number) {
  page.value = Math.min(Math.max(1, page.value + delta), pages.value)
  load()
}

function createNew() {
  const query: Record<string, string> = { type: 'project' }
  if (filters.project !== 'all') query.projectId = filters.project
  router.push({ path: '/knowledge/new', query })
}

function open(row: any) {
  router.push(`/knowledge/${row.id}`)
}

onMounted(load)
</script>
