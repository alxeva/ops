<template>
  <div class="page" v-loading="loading">
    <div class="card">
      <div class="card-head">
        <div class="card-title">
          {{ headTitle }}
          <span v-if="editing && !editingDraft" class="badge gray">保存草稿不影响已发布内容</span>
        </div>
        <div class="btn-row">
          <button class="btn sm" @click="cancel">取消</button>
          <button class="btn sm" :disabled="saving" @click="submit(false)">保存草稿</button>
          <button class="btn sm primary" :disabled="saving" @click="publish">发布</button>
        </div>
      </div>
      <div class="card-body">
        <div class="form-grid">
          <label class="field">
            <span>类型<span class="req">*</span></span>
            <select v-model="form.article_type" class="select" @change="onTypeChange">
              <option v-for="(label, code) in KB_TYPES" :key="code" :value="code">{{ label }}</option>
            </select>
          </label>
          <label class="field">
            <span>标题<span class="req">*</span></span>
            <input v-model="form.title" class="input" placeholder="例如：核心交易系统巡检与应急手册" />
          </label>
          <div class="field">
            <span>标签</span>
            <div class="tag-input">
              <span v-for="(t, idx) in form.tags" :key="t" class="tag-input-chip">
                {{ t }}<button type="button" class="tag-x" title="移除" @click="removeTag(idx)">×</button>
              </span>
              <input
                v-model="tagDraft"
                class="tag-input-el"
                placeholder="输入后回车添加"
                @keydown="onTagKeydown"
                @blur="addTag"
              />
            </div>
            <div class="hint mt-s">回车或逗号添加，点击 × 删除，最多 10 个</div>
          </div>
          <label class="field">
            <span>关联项目</span>
            <select v-model="form.project_id" class="select">
              <option value="">全部项目（所有项目适用）</option>
              <option v-for="p in meta.projects" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
            </select>
          </label>
          <label v-if="form.article_type === 'incident'" class="field">
            <span>关联故障归类<span class="req">*</span></span>
            <select v-model="form.category" class="select">
              <option value="">请选择故障归类</option>
              <option v-for="d in meta.dictItems('incident_category')" :key="d.code" :value="d.code">{{ d.name }}</option>
            </select>
            <div class="hint mt-s">处置同归类故障时，会自动带出本条知识</div>
          </label>
          <label v-if="form.article_type === 'inspection'" class="field">
            <span>巡检模板<span class="req">*</span></span>
            <select v-model="form.template_id" class="select" @change="form.template_item_id = ''">
              <option value="">请选择巡检模板</option>
              <option v-for="t in templates" :key="t.id" :value="String(t.id)">{{ t.name }}</option>
            </select>
          </label>
          <label v-if="form.article_type === 'inspection'" class="field">
            <span>关联巡检条目<span class="req">*</span></span>
            <select v-model="form.template_item_id" class="select" :disabled="!form.template_id">
              <option value="">请选择巡检条目</option>
              <option v-for="it in currentItems" :key="it.id" :value="String(it.id)">{{ it.title }}</option>
            </select>
            <div class="hint mt-s">仅可选择当前巡检模板下的条目；执行该条目时自动展示本条知识</div>
          </label>
        </div>

        <div class="field">
          <span>正文<span class="req">*</span></span>
          <MarkdownEditor v-model="form.content" placeholder="用 Markdown 记录步骤、判断依据、常见坑与处置经验" />
          <div class="hint mt-s">支持 Markdown（标题、列表、代码、链接、图片）；图片会压缩后随正文保存在本地。</div>
        </div>

        <div class="hint">保存草稿仅自己可见，不会影响其他同事看到的已发布内容；发布后才正式生效并生成版本快照。</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { knowledgeApi, templateApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import MarkdownEditor from '@/components/MarkdownEditor.vue'

const route = useRoute()
const router = useRouter()
const meta = useMetaStore()
const loading = ref(false)
const saving = ref(false)
const editing = computed(() => Boolean(route.params.id))
const editingDraft = ref(false)
const originTitle = ref('')
const templates = ref<any[]>([])
const tagDraft = ref('')

const KB_TYPES: Record<string, string> = { project: '项目知识', incident: '故障知识', inspection: '巡检知识' }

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
  if (!editing.value) return '新建知识条目'
  return (editingDraft.value ? '编辑草稿 · ' : '编辑知识 · ') + originTitle.value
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
    ElMessage.warning('知识信息未加载完成，请返回后重试')
    return false
  }
  if (!form.title.trim()) {
    ElMessage.warning('请填写知识标题')
    return false
  }
  if (!form.content.trim()) {
    ElMessage.warning('请填写正文内容')
    return false
  }
  if (form.article_type === 'incident' && !form.category) {
    ElMessage.warning('故障处置知识请选择故障归类')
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
      ElMessage.success('已发布，所有同事现在都能看到')
    } else {
      ElMessage.success('草稿已保存，仅你自己可见')
    }
    router.push(`/knowledge/${id}`)
  } finally {
    saving.value = false
  }
}

async function publish() {
  if (!validate()) return
  const res = await ElMessageBox.prompt(
    '发布后将立即对所有同事可见，并生成版本快照。可填写本次发布说明：',
    '发布知识条目',
    {
      inputType: 'textarea',
      inputPlaceholder: '例如：补充主从延迟排查步骤（可选）',
      confirmButtonText: '确认发布',
      cancelButtonText: '取消'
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
