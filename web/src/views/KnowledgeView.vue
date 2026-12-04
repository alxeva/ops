<template>
  <div class="page">
    <div class="card">
      <div class="filter-bar">
        <div class="field inline">
          <label>{{ $t('common.type') }}</label>
          <select v-model="filters.type" class="select sm" @change="onFilter">
            <option value="all">{{ $t('common.all') }}</option>
            <option v-for="(label, code) in KB_TYPES" :key="code" :value="code">{{ label }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>{{ $t('knowledge.project') }}</label>
          <select v-model="filters.project" class="select sm" @change="onFilter">
            <option value="all">{{ $t('knowledge.allProjects') }}</option>
            <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>{{ $t('knowledge.incidentCategory') }}</label>
          <select v-model="filters.category" class="select sm" @change="onFilter">
            <option value="all">{{ $t('knowledge.allCategories') }}</option>
            <option v-for="d in meta.dictItems('incident_category')" :key="d.code" :value="d.code">{{ d.name }}</option>
          </select>
        </div>
        <div class="field inline">
          <label>{{ $t('common.keyword') }}</label>
          <input v-model="filters.keyword" class="input sm" :placeholder="$t('knowledge.searchPlaceholder')" @input="onKeyword" />
        </div>
        <div class="btn-row" style="margin-left: auto">
          <button class="btn sm primary" @click="createNew">{{ $t('knowledge.createNew') }}</button>
        </div>
      </div>

      <el-table
        :data="rows"
        v-loading="loading"
        :empty-text="$t('knowledge.empty')"
        style="width: 100%"
        @row-click="open"
      >
        <el-table-column :label="$t('knowledge.colNo')" width="92">
          <template #default="{ row }"><span class="xs nowrap">{{ kbNo(row.id) }}</span></template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.colTitle')" min-width="260">
          <template #default="{ row }">
            <a class="link" @click.stop="open(row)">{{ row.title }}</a>
            <span v-if="row.status === 'draft'" class="badge amber" style="margin-left: 6px">{{ $t('status.kb.draft') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('common.type')" width="96">
          <template #default="{ row }">
            <span class="badge" :class="KB_TYPE_CLS[row.article_type] || 'gray'">{{ KB_TYPES[row.article_type] || row.article_type }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.project')" min-width="100">
          <template #default="{ row }">
            <a v-if="row.project_name" class="link" @click.stop="router.push(`/projects/${row.project_id}`)">{{ row.project_name }}</a>
            <span v-else class="badge gray">{{ $t('knowledge.allProjects') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.colRelation')" min-width="100">
          <template #default="{ row }">
            <div class="xs">
              <template v-if="row.template_item_id">
                <a class="link" @click.stop="router.push('/templates')">{{ $t('knowledge.inspectionItemNo', { no: row.template_item_id }) }}</a>
              </template>
              <template v-if="row.article_type === 'incident' && categoryOf(row)">
                <span v-if="row.template_item_id">&emsp;</span>
                <span class="badge red">{{ $t('knowledge.categoryOf', { name: categoryOf(row) }) }}</span>
              </template>
              <span v-if="!row.template_item_id && !(row.article_type === 'incident' && categoryOf(row))" class="muted xs">{{ $t('knowledge.noRelation') }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.colTags')" min-width="100">
          <template #default="{ row }">
            <span v-for="t in row.tags || []" :key="t" class="tag">{{ t }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.colUpdatedAt')" width="136">
          <template #default="{ row }"><span class="xs nowrap">{{ fmtTime(row.updated_at) }}</span></template>
        </el-table-column>
        <el-table-column :label="$t('knowledge.colAuthor')" width="88">
          <template #default="{ row }"><span class="xs nowrap"><span :class="{ nil: (row.author?.name || '—') === '—' }">{{ row.author?.name || '—' }}</span></span></template>
        </el-table-column>
      </el-table>

      <div v-if="total > 0" class="card-foot pager">
        <span class="pager-info">{{ $t('knowledge.pagerInfo', { total, page, pages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="turn(-1)">{{ $t('knowledge.prevPage') }}</button>
        <button class="btn sm" :disabled="page >= pages" @click="turn(1)">{{ $t('knowledge.nextPage') }}</button>
      </div>
    </div>

    <div class="hint mt-s">
      {{ $t('knowledge.listHint') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { knowledgeApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime } from '@/utils/format'

const router = useRouter()
const { t } = useI18n()
const meta = useMetaStore()
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const filters = reactive({ type: 'all', project: 'all', category: 'all', keyword: '' })

// 知识类型展示名走 i18n
const KB_TYPES = computed<Record<string, string>>(() => ({
  project: t('knowledge.typeProject'),
  incident: t('knowledge.typeIncident'),
  inspection: t('knowledge.typeInspection')
}))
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
