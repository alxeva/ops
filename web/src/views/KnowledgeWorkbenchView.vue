<template>
  <div class="page wb-page">
    <div class="row mb">
      <span class="hint">
        巡检知识
        <template v-if="templateName"> · {{ templateName }}</template>
        <template v-if="itemTitle"> · {{ itemTitle }}</template>
        ：左侧为该巡检项目下的全部知识，选中后在右侧编辑，默认新建。
      </span>
      <div class="spacer"></div>
      <button class="btn sm" :disabled="saving" @click="save(false)">保存草稿</button>
      <button class="btn sm primary" :disabled="saving" @click="publish">发布</button>
    </div>

    <div class="wb-split">
      <div class="card wb-left">
        <div class="card-head">
          <div class="card-title">知识列表<span class="muted xs">{{ rows.length }} 条</span></div>
          <button class="btn sm primary" @click="startNew">新建知识</button>
        </div>
        <div class="wb-list" v-loading="listLoading">
          <button
            v-for="r in rows"
            :key="r.id"
            type="button"
            class="wb-item"
            :class="{ active: form.id === String(r.id) }"
            @click="select(r)"
          >
            <div class="wb-item-head">
              <span class="strong">{{ r.title }}</span>
              <span class="badge" :class="statusClass(r.status)">{{ statusLabel(r.status) }}</span>
            </div>
            <div class="muted xs">
              {{ r.author?.name || '—' }} · 更新于 {{ fmtTime(r.updated_at, 'MM-DD HH:mm') }}
            </div>
          </button>
          <div v-if="!listLoading && !rows.length" class="empty">该巡检项目下暂无知识，点击「新建知识」开始编写</div>
        </div>
      </div>

      <div class="card wb-right">
        <div class="card-head">
          <div class="card-title">
            {{ form.id ? '编辑知识' : '新建知识' }}
            <span class="muted xs">巡检知识 · {{ itemTitle || templateName || '未指定巡检项目' }}</span>
          </div>
        </div>
        <div class="card-body wb-editor">
          <div class="field">
            <label>标题<span class="req">*</span></label>
            <el-input v-model="form.title" maxlength="120" show-word-limit placeholder="请输入知识标题" />
          </div>
          <div class="field">
            <label>标签</label>
            <el-input-tag v-model="tagList" placeholder="输入标签后按回车添加" clearable />
          </div>
          <div class="field">
            <label>关联巡检条目<span class="req">*</span></label>
            <select v-model="linkItem" class="select" :disabled="!itemOptions.length">
              <option value="">请选择巡检条目</option>
              <option v-for="it in itemOptions" :key="it.id" :value="String(it.id)">{{ it.title }}</option>
            </select>
            <div class="hint mt-s">
              仅可选择当前巡检模板<template v-if="templateLabel">（{{ templateLabel }}）</template>下的条目
            </div>
          </div>

          <div class="field">
            <label>正文<span class="req">*</span></label>
            <MarkdownEditor v-model="form.content" placeholder="用 Markdown 记录巡检步骤、判断依据与异常处置" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { knowledgeApi, templateApi } from '@/api'
import { fmtTime } from '@/utils/format'
import MarkdownEditor from '@/components/MarkdownEditor.vue'

const route = useRoute()

const projectId = String(route.query.projectId || route.query.project_id || '')
const templateId = String(route.query.templateId || route.query.template_id || '')
const templateItemId = String(route.query.templateItemId || route.query.template_item_id || '')
const itemTitle = String(route.query.itemTitle || '')
const templateName = String(route.query.templateName || '')

const templates = ref<any[]>([])
const editTemplateId = ref(templateId)
const rows = ref<any[]>([])
const listLoading = ref(false)
const saving = ref(false)
const form = reactive({ id: '', title: '', content: '' })
const tagList = ref<string[]>([])
const linkProject = ref(projectId)
const linkItem = ref(templateItemId)
let snapshot = ''

const pageTemplate = computed(() => {
  if (templateId) return templates.value.find((t) => String(t.id) === templateId) || null
  if (templateItemId) {
    return templates.value.find((t) => (t.items || []).some((it: any) => String(it.id) === templateItemId)) || null
  }
  return null
})
const activeTemplate = computed(
  () => templates.value.find((t) => String(t.id) === editTemplateId.value) || pageTemplate.value || null
)
const itemOptions = computed(() => activeTemplate.value?.items || [])
const templateLabel = computed(() => activeTemplate.value?.name || templateName)

function templateIdOfItem(itemId: string) {
  if (!itemId) return ''
  const tpl = templates.value.find((t) => (t.items || []).some((it: any) => String(it.id) === itemId))
  return tpl ? String(tpl.id) : ''
}

const STATUS: Record<string, { label: string; cls: string }> = {
  draft: { label: '草稿', cls: 'gray' },
  pending: { label: '待审核', cls: 'amber' },
  published: { label: '已发布', cls: 'green' },
  offline: { label: '已下线', cls: 'gray' }
}

function statusLabel(s: string) {
  return STATUS[s]?.label || s || '—'
}
function statusClass(s: string) {
  return STATUS[s]?.cls || 'gray'
}

function currentSnapshot() {
  return JSON.stringify({ title: form.title, content: form.content, tags: tagList.value })
}
function isDirty() {
  return currentSnapshot() !== snapshot
}

async function confirmDiscard() {
  if (!isDirty()) return true
  try {
    await ElMessageBox.confirm('当前内容尚未保存，切换后将丢失，确认继续？', '未保存的修改', { type: 'warning' })
    return true
  } catch {
    return false
  }
}

async function loadTemplates() {
  try {
    templates.value = (await templateApi.list()) || []
  } catch {
    templates.value = []
  }
}

async function loadList() {
  listLoading.value = true
  try {
    const res = await knowledgeApi.list({
      type: 'inspection',
      project_id: projectId,
      all: true
    })
    rows.value = res.list || []
  } catch {
    rows.value = []
  } finally {
    listLoading.value = false
  }
}

function startNew() {
  form.id = ''
  form.title = ''
  form.content = ''
  tagList.value = []
  linkProject.value = projectId
  linkItem.value = templateItemId
  editTemplateId.value = templateId || (pageTemplate.value ? String(pageTemplate.value.id) : '')
  snapshot = currentSnapshot()
}

async function select(row: any) {
  if (form.id === String(row.id)) return
  if (!(await confirmDiscard())) return
  const res = await knowledgeApi.detail(row.id)
  const base = res?.article || {}
  const src = res?.draft || base
  form.id = String(base.id || row.id)
  form.title = src.title || base.title || ''
  form.content = src.content || base.content || ''
  tagList.value = Array.isArray(src.tags) ? [...src.tags] : []
  linkProject.value = String(base.project_id || projectId)
  linkItem.value = String(base.template_item_id || '')
  editTemplateId.value =
    templateIdOfItem(linkItem.value) || templateId || (pageTemplate.value ? String(pageTemplate.value.id) : '')
  snapshot = currentSnapshot()
}

function tags() {
  return tagList.value.map((t) => t.trim()).filter(Boolean)
}

function validate() {
  if (!form.title.trim()) {
    ElMessage.warning('请填写知识标题')
    return false
  }
  if (!form.content.trim()) {
    ElMessage.warning('请填写正文内容')
    return false
  }
  return true
}

async function publish() {
  if (!validate()) return
  const res = await ElMessageBox.prompt(
    '发布后将立即对所有同事可见，并生成版本快照。可填写本次发布说明：',
    '发布巡检知识',
    {
      inputType: 'textarea',
      inputPlaceholder: '例如：补充主循环延迟排查步骤（可选）',
      confirmButtonText: '确认发布',
      cancelButtonText: '取消'
    }
  ).catch(() => null)
  if (!res) return
  await save(true, String((res as any).value || ''))
}

async function save(publishAfter: boolean, note = '') {
  if (!validate()) return
  saving.value = true
  try {
    const payload: any = {
      article_type: 'inspection',
      title: form.title.trim(),
      content: form.content,
      tags: tags(),
      project_id: linkProject.value,
      template_item_id: linkItem.value,
      version: 0
    }
    if (form.id) payload.id = form.id
    const res = await knowledgeApi.save(payload)
    const id = res?.id || form.id
    if (publishAfter) {
      await knowledgeApi.publish(id, note)
      ElMessage.success('已发布')
    } else {
      ElMessage.success('草稿已保存')
    }
    await loadList()
    await select(rows.value.find((r) => String(r.id) === String(id)) || { id })
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  startNew()
  loadTemplates()
  loadList()
})
</script>

<style scoped>
.wb-page { display: flex; flex-direction: column; }
.wb-split {
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 12px;
  align-items: stretch;
  min-height: calc(100vh - 150px);
}
.wb-left, .wb-right { display: flex; flex-direction: column; min-height: 0; margin-top: 0; }
.wb-list { padding: 6px; overflow-y: auto; max-height: calc(100vh - 210px); }
.wb-item {
  display: block;
  width: 100%;
  text-align: left;
  padding: 9px 10px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  margin-bottom: 4px;
}
.wb-item:hover { background: #f8fafc; }
.wb-item.active { background: #eff6ff; border-color: #bfdbfe; }
.wb-item-head { display: flex; align-items: center; gap: 8px; margin-bottom: 3px; }
.wb-item-head .strong { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.wb-editor { display: flex; flex-direction: column; gap: 10px; flex: 1; }
.wb-textarea {
  width: 100%;
  min-height: 380px;
  resize: vertical;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.7;
}
.wb-preview {
  min-height: 380px;
  max-height: calc(100vh - 380px);
  overflow: auto;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 12px 14px;
  background: #fff;
}
@media (max-width: 900px) {
  .wb-split { grid-template-columns: 1fr; }
  .wb-list { max-height: 220px; }
}
</style>
