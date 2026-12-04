<template>
  <div class="page" v-loading="loading">
    <div class="card">
      <div class="card-head">
        <div class="card-title">
          {{ headTitle }}
          <span v-if="editing && !editingDraft" class="badge gray">{{ $t('knowledge.draftSafeBadge') }}</span>
        </div>
        <div class="btn-row">
          <button class="btn sm" @click="cancel">{{ $t('common.cancel') }}</button>
          <button class="btn sm" :disabled="saving" @click="submit(false)">{{ $t('knowledge.saveDraft') }}</button>
          <button class="btn sm primary" :disabled="saving" @click="publish">{{ $t('knowledge.publish') }}</button>
        </div>
      </div>
      <div class="card-body">
        <div class="form-grid">
          <label class="field">
            <span>{{ $t('common.type') }}<span class="req">*</span></span>
            <select v-model="form.article_type" class="select" @change="onTypeChange">
              <option v-for="(label, code) in KB_TYPES" :key="code" :value="code">{{ label }}</option>
            </select>
          </label>
          <label class="field">
            <span>{{ $t('knowledge.title') }}<span class="req">*</span></span>
            <input v-model="form.title" class="input" :placeholder="$t('knowledge.titlePlaceholder')" />
          </label>
          <div class="field">
            <span>{{ $t('knowledge.tags') }}</span>
            <div class="tag-input">
              <span v-for="(t, idx) in form.tags" :key="t" class="tag-input-chip">
                {{ t }}<button type="button" class="tag-x" :title="$t('knowledge.removeTag')" @click="removeTag(idx)">×</button>
              </span>
              <input
                v-model="tagDraft"
                class="tag-input-el"
                :placeholder="$t('knowledge.tagInputPlaceholder')"
                @keydown="onTagKeydown"
                @blur="addTag"
              />
            </div>
            <div class="hint mt-s">{{ $t('knowledge.tagHint') }}</div>
          </div>
          <label class="field">
            <span>{{ $t('knowledge.linkProject') }}</span>
            <select v-model="form.project_id" class="select">
              <option value="">{{ $t('knowledge.allProjectsScope') }}</option>
              <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
            </select>
          </label>
          <label v-if="form.article_type === 'incident'" class="field">
            <span>{{ $t('knowledge.linkCategory') }}<span class="req">*</span></span>
            <select v-model="form.category" class="select">
              <option value="">{{ $t('knowledge.selectCategory') }}</option>
              <option v-for="d in meta.dictItems('incident_category')" :key="d.code" :value="d.code">{{ d.name }}</option>
            </select>
            <div class="hint mt-s">{{ $t('knowledge.categoryHint') }}</div>
          </label>
          <label v-if="form.article_type === 'inspection'" class="field">
            <span>{{ $t('knowledge.inspectionTemplate') }}<span class="req">*</span></span>
            <select v-model="form.template_id" class="select" @change="form.template_item_id = ''">
              <option value="">{{ $t('knowledge.selectTemplate') }}</option>
              <option v-for="t in templates" :key="t.id" :value="String(t.id)">{{ t.name }}</option>
            </select>
          </label>
          <label v-if="form.article_type === 'inspection'" class="field">
            <span>{{ $t('knowledge.linkItem') }}<span class="req">*</span></span>
            <select v-model="form.template_item_id" class="select" :disabled="!form.template_id">
              <option value="">{{ $t('knowledge.selectItem') }}</option>
              <option v-for="it in currentItems" :key="it.id" :value="String(it.id)">{{ it.title }}</option>
            </select>
            <div class="hint mt-s">{{ $t('knowledge.itemHint') }}</div>
          </label>
        </div>

        <div class="field">
          <span>{{ $t('knowledge.content') }}<span class="req">*</span></span>
          <MarkdownEditor v-model="form.content" :placeholder="$t('knowledge.editorPlaceholder')" />
          <div class="hint mt-s">{{ $t('knowledge.markdownHint') }}</div>
        </div>

        <div class="hint">{{ $t('knowledge.saveDraftHint') }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { knowledgeApi, templateApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import MarkdownEditor from '@/components/MarkdownEditor.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const meta = useMetaStore()
const loading = ref(false)
const saving = ref(false)
const editing = computed(() => Boolean(route.params.id))
const editingDraft = ref(false)
const originTitle = ref('')
const templates = ref<any[]>([])
const tagDraft = ref('')

// 知识类型展示名走 i18n
const KB_TYPES = computed<Record<string, string>>(() => ({
  project: t('knowledge.typeProject'),
  incident: t('knowledge.typeIncident'),
  inspection: t('knowledge.typeInspection')
}))

const form = reactive<any>({
  id: '',
  article_type: 'project',
  title: '',
  category: '',
  project_id: '',
  template_id: '',
  template_item_id: '',
  tags: [] as string[],
  content: ''
})

const currentItems = computed(
  () => templates.value.find((t) => String(t.id) === form.template_id)?.items || []
)

function templateIdOfItem(itemId: string) {
  if (!itemId) return ''
  const tpl = templates.value.find((t) => (t.items || []).some((it: any) => String(it.id) === itemId))
  return tpl ? String(tpl.id) : ''
}

const headTitle = computed(() => {
  if (!editing.value) return t('knowledge.newEntry')
  return editingDraft.value ? t('knowledge.editDraftTitle', { title: originTitle.value }) : t('knowledge.editEntryTitle', { title: originTitle.value })
})

function addTag() {
  const parts = String(tagDraft.value || '')
    .split(/[,，、\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  parts.forEach((t) => {
    if (form.tags.length >= 10 || form.tags.includes(t)) return
    form.tags.push(t.slice(0, 20))
  })
  tagDraft.value = ''
}

function removeTag(idx: number) {
  form.tags.splice(idx, 1)
}

function onTagKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' || e.key === ',' || e.key === '，') {
    e.preventDefault()
    addTag()
  } else if (e.key === 'Backspace' && !tagDraft.value && form.tags.length) {
    form.tags.pop()
  }
}

function onTypeChange() {
  if (form.article_type !== 'incident') form.category = ''
  if (form.article_type !== 'inspection') {
    form.template_id = ''
    form.template_item_id = ''
  }
}

async function loadTemplates() {
  try {
    templates.value = (await templateApi.list()) || []
  } catch {
    templates.value = []
  }
}

function applyQuery() {
  const q = route.query
  const type = String(q.type || '')
  const templateItemId = String(q.templateItemId || q.template_item_id || '')
  form.article_type = ['project', 'incident', 'inspection'].includes(type) ? type : templateItemId ? 'inspection' : 'project'
  form.project_id = String(q.projectId || q.project_id || '')
  form.category = String(q.category || '')
  form.template_item_id = templateItemId
  form.template_id = String(q.templateId || q.template_id || '') || templateIdOfItem(templateItemId)
  form.title = String(q.title || q.sourceTitle || q.source_title || '')
}

async function load() {
  const id = route.params.id as string
  if (!id) return
  loading.value = true
  try {
    const res = await knowledgeApi.detail(id)
    const base = res?.article || {}
    const src = res?.draft || base
    editingDraft.value = base.status === 'draft'
    originTitle.value = base.title || ''
    const itemId = src.template_item_id ? String(src.template_item_id) : ''
    Object.assign(form, {
      id: base.id || id,
      article_type: src.article_type || base.article_type || 'project',
      title: src.title || base.title || '',
      category: src.category || base.category || '',
      project_id: base.project_id ? String(base.project_id) : '',
      template_id: templateIdOfItem(itemId),
      template_item_id: itemId,
      tags: Array.isArray(src.tags) ? [...src.tags] : [],
      content: src.content || base.content || ''
    })
  } finally {
    loading.value = false
  }
}

function cancel() {
  router.push(editing.value && form.id ? `/knowledge/${form.id}` : '/knowledge')
}

function validate() {
  if (editing.value && !form.id) {
    ElMessage.warning(t('knowledge.notLoadedWarn'))
    return false
  }
  if (!form.title.trim()) {
    ElMessage.warning(t('knowledge.titleRequired'))
    return false
  }
  if (!form.content.trim()) {
    ElMessage.warning(t('knowledge.contentRequired'))
    return false
  }
  if (form.article_type === 'incident' && !form.category) {
    ElMessage.warning(t('knowledge.categoryRequired'))
    return false
  }
  return true
}

async function submit(publishAfter: boolean, note = '') {
  if (!validate()) return
  const payload: any = {
    article_type: form.article_type,
    title: form.title.trim(),
    content: form.content,
    tags: form.tags,
    project_id: form.project_id || '',
    category: form.article_type === 'incident' ? form.category || '' : '',
    template_item_id: form.article_type === 'inspection' ? form.template_item_id || '' : '',
    version: 0
  }
  if (form.id) payload.id = form.id
  saving.value = true
  try {
    const res = await knowledgeApi.save(payload)
    const id = res?.id || form.id
    if (publishAfter) {
      await knowledgeApi.publish(id, note)
      ElMessage.success(t('knowledge.publishedAll'))
    } else {
      ElMessage.success(t('knowledge.draftSaved'))
    }
    router.push(`/knowledge/${id}`)
  } finally {
    saving.value = false
  }
}

async function publish() {
  if (!validate()) return
  const res = await ElMessageBox.prompt(
    t('knowledge.publishPrompt'),
    t('knowledge.publishTitle'),
    {
      inputType: 'textarea',
      inputPlaceholder: t('knowledge.publishNotePlaceholder'),
      confirmButtonText: t('knowledge.confirmPublish'),
      cancelButtonText: t('common.cancel')
    }
  ).catch(() => null)
  if (!res) return
  await submit(true, String((res as any).value || ''))
}

onMounted(async () => {
  await loadTemplates()
  if (editing.value) {
    await load()
  } else {
    applyQuery()
  }
})
</script>
