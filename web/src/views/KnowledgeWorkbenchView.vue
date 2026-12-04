<template>
  <div class="page wb-page">
    <div class="row mb">
      <span class="hint">
        {{ $t('knowledge.typeInspection') }}
        <template v-if="templateName"> · {{ templateName }}</template>
        <template v-if="itemTitle"> · {{ itemTitle }}</template>
        {{ $t('knowledge.wbHintSuffix') }}
      </span>
      <div class="spacer"></div>
      <button class="btn sm" :disabled="saving" @click="save(false)">{{ $t('knowledge.saveDraft') }}</button>
      <button class="btn sm primary" :disabled="saving" @click="publish">{{ $t('knowledge.publish') }}</button>
    </div>

    <div class="wb-split">
      <div class="card wb-left">
        <div class="card-head">
          <div class="card-title">{{ $t('knowledge.listTitle') }}<span class="muted xs">{{ $t('knowledge.countItems', { n: rows.length }) }}</span></div>
          <button class="btn sm primary" @click="startNew">{{ $t('knowledge.createNew') }}</button>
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
              <span class="badge" :class="statusClass(r.status)">{{ statusLabel('kb', r.status) }}</span>
            </div>
            <div class="muted xs">
              {{ r.author?.name || '—' }} · {{ $t('knowledge.updatedAtShort', { time: fmtTime(r.updated_at, 'MM-DD HH:mm') }) }}
            </div>
          </button>
          <div v-if="!listLoading && !rows.length" class="empty">{{ $t('knowledge.wbEmpty') }}</div>
        </div>
      </div>

      <div class="card wb-right">
        <div class="card-head">
          <div class="card-title">
            {{ form.id ? $t('knowledge.editEntry') : $t('knowledge.createNew') }}
            <span class="muted xs">{{ $t('knowledge.typeInspection') }} · {{ itemTitle || templateName || $t('knowledge.noProjectSpecified') }}</span>
          </div>
        </div>
        <div class="card-body wb-editor">
          <div class="field">
            <label>{{ $t('knowledge.title') }}<span class="req">*</span></label>
            <el-input v-model="form.title" maxlength="120" show-word-limit :placeholder="$t('knowledge.titleInputPlaceholder')" />
          </div>
          <div class="field">
            <label>{{ $t('knowledge.tags') }}</label>
            <el-input-tag v-model="tagList" :placeholder="$t('knowledge.tagEnterPlaceholder')" clearable />
          </div>
          <div class="field">
            <label>{{ $t('knowledge.linkItem') }}<span class="req">*</span></label>
            <select v-model="linkItem" class="select" :disabled="!itemOptions.length">
              <option value="">{{ $t('knowledge.selectItem') }}</option>
              <option v-for="it in itemOptions" :key="it.id" :value="String(it.id)">{{ it.title }}</option>
            </select>
            <div class="hint mt-s">
              {{ templateLabel ? $t('knowledge.itemScopeHintWithTpl', { tpl: templateLabel }) : $t('knowledge.itemScopeHint') }}
            </div>
          </div>

          <div class="field">
            <label>{{ $t('knowledge.content') }}<span class="req">*</span></label>
            <MarkdownEditor v-model="form.content" :placeholder="$t('knowledge.wbEditorPlaceholder')" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { knowledgeApi, templateApi } from '@/api'
import { fmtTime, statusLabel } from '@/utils/format'
import MarkdownEditor from '@/components/MarkdownEditor.vue'

const route = useRoute()
const { t } = useI18n()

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

// 状态徽标样式；文案统一走 status.kb.*
const STATUS_CLS: Record<string, string> = {
  draft: 'gray',
  pending: 'amber',
  published: 'green',
  offline: 'gray'
}

function statusClass(s: string) {
  return STATUS_CLS[s] || 'gray'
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
    await ElMessageBox.confirm(t('knowledge.discardConfirm'), t('knowledge.unsavedTitle'), { type: 'warning' })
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
    ElMessage.warning(t('knowledge.titleRequired'))
    return false
  }
  if (!form.content.trim()) {
    ElMessage.warning(t('knowledge.contentRequired'))
    return false
  }
  return true
}

async function publish() {
  if (!validate()) return
  const res = await ElMessageBox.prompt(
    t('knowledge.publishPrompt'),
    t('knowledge.wbPublishTitle'),
    {
      inputType: 'textarea',
      inputPlaceholder: t('knowledge.wbPublishNotePlaceholder'),
      confirmButtonText: t('knowledge.confirmPublish'),
      cancelButtonText: t('common.cancel')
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
      ElMessage.success(t('knowledge.publishedShort'))
    } else {
      ElMessage.success(t('knowledge.draftSavedShort'))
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
