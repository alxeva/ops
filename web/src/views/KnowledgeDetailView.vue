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
            <span v-if="isDraft" class="badge amber">草稿</span>
          </div>
          <div class="btn-row">
            <button class="btn sm" @click="router.push('/knowledge')">返回列表</button>
            <button class="btn sm primary" @click="router.push(`/knowledge/${article.id}/edit`)">{{ editLabel }}</button>
            <button v-if="canDelete" class="btn sm danger" @click="remove">删除</button>
          </div>
        </div>
        <div class="card-body">
          <div v-if="isDraft" class="kb-banner amber mb">这是你的草稿，仅你可见。发布后其他同事才能看到与引用。</div>
          <div v-else-if="draft" class="kb-banner blue mb">
            你有未发布的修改（{{ fmtTime(draft.updated_at) }}），下方展示的仍是已发布版本。
            <div class="spacer"></div>
            <button class="btn sm" @click="router.push(`/knowledge/${article.id}/edit`)">继续编辑</button>
          </div>
          <div class="detail-meta mb">
            <span>创建：{{ fmtTime(createdAt) }} · <span :class="{ nil: (article.author?.name || '—') === '—' }">{{ article.author?.name || '—' }}</span></span>
            <span>更新：{{ fmtTime(article.updated_at) }}</span>
            <span>版本：v{{ versions.length }}</span>
          </div>
          <div class="mb">
            <template v-if="article.project_name">
              <a class="link" @click="router.push(`/projects/${article.project_id}`)">项目：{{ article.project_name }}</a>
            </template>
            <span v-else class="badge gray">全部项目</span>
            <template v-if="article.article_type === 'incident' && categoryName">
              &emsp;<span class="badge red">归类：{{ categoryName }}</span>
            </template>
            <template v-if="article.template_item_id">
              &emsp;<a class="link" @click="router.push('/templates')">巡检条目 #{{ article.template_item_id }}</a>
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
          <div class="card-title">修改历史</div>
        </div>
        <el-table :data="versions" empty-text="草稿发布后会生成首个版本快照" style="width: 100%">
          <el-table-column label="版本" width="60">
            <template #default="{ row }">v{{ row.version_no }}</template>
          </el-table-column>
          <el-table-column label="时间" width="150">
            <template #default="{ row }"><span class="xs">{{ fmtTime(row.created_at) }}</span></template>
          </el-table-column>
          <el-table-column label="修改人" width="100">
            <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.actor_name || '—') === '—' }">{{ row.actor_name || '—' }}</span></span></template>
          </el-table-column>
          <el-table-column label="说明" min-width="220">
            <template #default="{ row }"><span class="xs">{{ row.summary || '' }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="180">
            <template #default="{ row }">
              <button class="btn-link xs" @click="openSnapshot(row)">查看快照</button>
              <button v-if="canRestore" class="btn-link xs" @click="restore(row)">恢复此版本</button>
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
        <div class="empty">知识条目不存在或尚未发布</div>
        <div class="tc mt"><button class="btn" @click="router.push('/knowledge')">返回知识库</button></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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
const articleId = route.params.id as string
const auth = useAuthStore()
const meta = useMetaStore()
const detail = ref<any>(null)
const loading = ref(false)

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

const KB_TYPES: Record<string, string> = { project: '项目知识', incident: '故障知识', inspection: '巡检知识' }
const KB_TYPE_CLS: Record<string, string> = { project: 'purple', incident: 'red', inspection: 'blue' }

const article = computed(() => detail.value?.article || {})
const draft = computed(() => detail.value?.draft || null)
const versions = computed<any[]>(() => detail.value?.versions || [])
const isDraft = computed(() => article.value.status === 'draft')
const isAuthor = computed(() => Boolean(article.value.author?.id && String(article.value.author.id) === String(auth.user?.id)))
const createdAt = computed(() => article.value.created_at || versions.value[versions.value.length - 1]?.created_at)
const editLabel = computed(() => (isDraft.value ? '继续编辑草稿' : isAuthor.value ? '编辑' : '参与编辑'))
const canDelete = computed(() => auth.isManager)
const canRestore = computed(() => !isDraft.value && (auth.isManager || isAuthor.value))
const categoryName = computed(() => article.value.category_name || meta.dictLabel('incident_category', article.value.category) || '')
const rendered = computed(() => DOMPurify.sanitize(md.render(article.value.content || '')))

const snapshotVisible = ref(false)
const snapshot = ref<any>(null)
const snapshotTitle = computed(() =>
  snapshot.value ? `v${snapshot.value.version_no} 快照 · ${fmtTime(snapshot.value.created_at)}` : '版本快照'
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
      `将把当前内容另存为新版本，并把正文恢复为 v${v.version_no} 的快照。恢复后如需再回退，仍可在修改历史中找到当前版本。确认恢复？`,
      '恢复历史版本',
      { type: 'warning', confirmButtonText: `恢复 v${v.version_no}` }
    )
  } catch {
    return
  }
  await knowledgeApi.restore(article.value.id, v.version_no)
  ElMessage.success(`已恢复至 v${v.version_no}`)
  await load()
}

function openSnapshot(v: any) {
  snapshot.value = v
  snapshotVisible.value = true
}

async function remove() {
  try {
    await ElMessageBox.confirm(`删除「${article.value.title}」后不可恢复，确认删除？`, isDraft.value ? '删除草稿' : '删除知识条目', {
      type: 'warning',
      confirmButtonText: '删除'
    })
  } catch {
    return
  }
  await knowledgeApi.remove(article.value.id)
  ElMessage.success('已删除')
  router.push('/knowledge')
}

onMounted(load)
</script>
