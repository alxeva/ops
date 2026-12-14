<template>
  <div class="page" v-loading="loading">
    <template v-if="detail">
      <div class="card">
        <div class="card-head">
          <div class="card-title">
            {{ article.title }}
            <span class="badge" :class="KB_TYPE_CLS[article.article_type] || 'gray'">
              {{ KB_TYPES[article.article_type] || article.article_type }}
            </span>
            <span v-if="isDraft" class="badge amber">{{ $t('status.kb.draft') }}</span>
          </div>
          <div class="btn-row">
            <button class="btn sm" @click="backToList">{{ $t('knowledge.backToList') }}</button>
            <button class="btn sm primary" @click="router.push(`/knowledge/${article.id}/edit`)">{{ editLabel }}</button>
            <button v-if="canDelete" class="btn sm danger" @click="remove">{{ $t('common.delete') }}</button>
          </div>
        </div>
        <div class="card-body">
          <div v-if="isDraft" class="kb-banner amber mb">{{ $t('knowledge.draftBanner') }}</div>
          <div v-else-if="draft" class="kb-banner blue mb">
            {{ $t('knowledge.unpublishedBanner', { time: fmtTime(draft.updated_at) }) }}
            <div class="spacer"></div>
            <button class="btn sm" @click="router.push(`/knowledge/${article.id}/edit`)">{{ $t('knowledge.continueEdit') }}</button>
          </div>
          <div class="detail-meta mb">
            <span>{{ $t('knowledge.createdLabel') }}{{ fmtTime(createdAt) }} · <span :class="{ nil: (article.author?.name || '—') === '—' }">{{ article.author?.name || '—' }}</span></span>
            <span>{{ $t('knowledge.updatedLabel') }}{{ fmtTime(article.updated_at) }}</span>
            <span>{{ $t('knowledge.versionLabel') }}v{{ versions.length }}</span>
          </div>
          <div class="mb">
            <template v-if="article.project_name">
              <a class="link" @click="router.push(`/projects/${article.project_id}`)">{{ $t('knowledge.projectColon', { name: article.project_name }) }}</a>
            </template>
            <span v-else class="badge gray">{{ $t('knowledge.allProjects') }}</span>
            <template v-if="article.article_type === 'incident' && categoryName">
              &emsp;<span class="badge red">{{ $t('knowledge.categoryOf', { name: categoryName }) }}</span>
            </template>
            <template v-if="article.template_item_id">
              &emsp;<a class="link" @click="router.push('/templates')">{{ $t('knowledge.inspectionItemNo', { no: article.template_item_id }) }}</a>
            </template>
          </div>
          <div class="mb">
            <span v-for="t in article.tags || []" :key="t" class="tag">{{ t }}</span>
          </div>
          <div class="kb-content md-body" v-html="rendered"></div>
        </div>
      </div>

      <div class="card mt">
        <div class="card-head">
          <div class="card-title">{{ $t('knowledge.revisionHistory') }}</div>
        </div>
        <el-table :data="versions" :empty-text="$t('knowledge.revisionsEmpty')" style="width: 100%">
          <el-table-column :label="$t('knowledge.colVersion')" width="60">
            <template #default="{ row }">v{{ row.version_no }}</template>
          </el-table-column>
          <el-table-column :label="$t('common.time')" width="150">
            <template #default="{ row }"><span class="xs">{{ fmtTime(row.created_at) }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('knowledge.colRevisor')" width="100">
            <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.actor_name || '—') === '—' }">{{ row.actor_name || '—' }}</span></span></template>
          </el-table-column>
          <el-table-column :label="$t('knowledge.colSummary')" min-width="220">
            <template #default="{ row }"><span class="xs">{{ row.summary || '' }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('common.actions')" width="180">
            <template #default="{ row }">
              <button class="btn-link xs" @click="openSnapshot(row)">{{ $t('knowledge.viewSnapshot') }}</button>
              <button v-if="canRestore" class="btn-link xs" @click="restore(row)">{{ $t('knowledge.restoreVersion') }}</button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <el-dialog v-model="snapshotVisible" :title="snapshotTitle" width="760px">
        <template v-if="snapshot">
          <div class="mb">
            <b>{{ snapshot.title }}</b>
            <span class="badge" :class="KB_TYPE_CLS[snapshot.article_type] || 'gray'" style="margin-left: 6px">
              {{ KB_TYPES[snapshot.article_type] || snapshot.article_type }}
            </span>
          </div>
          <div class="mb">
            <span v-for="t in snapshotTags" :key="t" class="tag">{{ t }}</span>
          </div>
          <div class="kb-content md-body" v-html="snapshotHtml"></div>
        </template>
      </el-dialog>
    </template>

    <div v-else-if="!loading" class="card">
      <div class="card-body">
        <div class="empty">{{ $t('knowledge.notFound') }}</div>
        <div class="tc mt"><button class="btn" @click="backToList">{{ $t('knowledge.backToKb') }}</button></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'
import { knowledgeApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { fmtTime } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const articleId = route.params.id as string
const listReturnPath = computed(() => {
  const target = route.query.return_to
  if (typeof target !== 'string' || (target !== '/knowledge' && !target.startsWith('/knowledge?'))) {
    return '/knowledge'
  }
  return target
})
const backToList = () => router.push(listReturnPath.value)
const auth = useAuthStore()
const meta = useMetaStore()
const detail = ref<any>(null)
const loading = ref(false)

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

// 知识类型展示名走 i18n
const KB_TYPES = computed<Record<string, string>>(() => ({
  project: t('knowledge.typeProject'),
  incident: t('knowledge.typeIncident'),
  inspection: t('knowledge.typeInspection')
}))
const KB_TYPE_CLS: Record<string, string> = { project: 'purple', incident: 'red', inspection: 'blue' }

const article = computed(() => detail.value?.article || {})
const draft = computed(() => detail.value?.draft || null)
const versions = computed<any[]>(() => detail.value?.versions || [])
const isDraft = computed(() => article.value.status === 'draft')
const isAuthor = computed(() => Boolean(article.value.author?.id && String(article.value.author.id) === String(auth.user?.id)))
const createdAt = computed(() => article.value.created_at || versions.value[versions.value.length - 1]?.created_at)
const editLabel = computed(() => (isDraft.value ? t('knowledge.continueDraft') : isAuthor.value ? t('common.edit') : t('knowledge.contributeEdit')))
const canDelete = computed(() => auth.isManager)
const canRestore = computed(() => !isDraft.value && (auth.isManager || isAuthor.value))
const categoryName = computed(() => article.value.category_name || meta.dictLabel('incident_category', article.value.category) || '')
const rendered = computed(() => DOMPurify.sanitize(md.render(article.value.content || '')))

const snapshotVisible = ref(false)
const snapshot = ref<any>(null)
const snapshotTitle = computed(() =>
  snapshot.value ? t('knowledge.snapshotTitle', { no: snapshot.value.version_no, time: fmtTime(snapshot.value.created_at) }) : t('knowledge.snapshotDefault')
)
const snapshotHtml = computed(() => DOMPurify.sanitize(md.render(snapshot.value?.content || '')))
const snapshotTags = computed(() => parseTags(snapshot.value?.tags))

function parseTags(raw: any): string[] {
  if (!raw) return []
  if (Array.isArray(raw)) return raw
  try {
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr : []
  } catch {
    return String(raw)
      .split(',')
      .map((v) => v.trim())
      .filter(Boolean)
  }
}

async function load() {
  loading.value = true
  try {
    detail.value = await knowledgeApi.detail(articleId)
  } finally {
    loading.value = false
  }
}

async function restore(v: any) {
  try {
    await ElMessageBox.confirm(
      t('knowledge.restoreConfirm', { no: v.version_no }),
      t('knowledge.restoreTitle'),
      { type: 'warning', confirmButtonText: t('knowledge.restoreConfirmBtn', { no: v.version_no }) }
    )
  } catch {
    return
  }
  await knowledgeApi.restore(article.value.id, v.version_no)
  ElMessage.success(t('knowledge.restoredTo', { no: v.version_no }))
  await load()
}

function openSnapshot(v: any) {
  snapshot.value = v
  snapshotVisible.value = true
}

async function remove() {
  try {
    await ElMessageBox.confirm(t('knowledge.deleteConfirm', { title: article.value.title }), isDraft.value ? t('knowledge.deleteDraftTitle') : t('knowledge.deleteEntryTitle'), {
      type: 'warning',
      confirmButtonText: t('common.delete')
    })
  } catch {
    return
  }
  await knowledgeApi.remove(article.value.id)
  ElMessage.success(t('common.deleteSuccess'))
  backToList()
}

onMounted(load)
</script>
