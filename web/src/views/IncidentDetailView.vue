<template>
  <div class="page" v-if="detail" v-loading="loading">
    <div class="row mb">
      <a class="btn-link" @click="router.push('/incidents')">← 返回故障列表</a>
    </div>

    <div class="card">
      <div class="card-head" style="align-items: flex-start">
        <div>
          <div class="detail-title">
            <span class="badge" :class="levelCls(incident.level)">{{ incident.level }}</span>
            <span style="margin: 0 6px">{{ incident.title }}</span>
            <span class="badge" :class="incidentCls(incident.status)">{{ incidentLabel(incident.status) }}</span>
          </div>
          <div class="detail-meta">
            <span class="mono meta-no">{{ incident.incident_no }}</span>
            <div class="meta-grid">
              <div class="meta-item"><span class="meta-k">登记人</span><span class="meta-v"><span :class="{ nil: (incident.reporter?.name || '—') === '—' }">{{ incident.reporter?.name || '—' }}</span> · {{ fmtTime(incident.created_at) }}</span></div>
              <div class="meta-item"><span class="meta-k">处置人</span><span class="meta-v"><span :class="{ nil: ownerNames === '—' }">{{ ownerNames }}</span></span></div>
              <div class="meta-item"><span class="meta-k">响应</span><span class="meta-v">{{ responseText }}</span></div>
              <div class="meta-item"><span class="meta-k">{{ incident.closed_at ? '处置耗时' : '已持续' }}</span><span class="meta-v">{{ durationText }}</span></div>
              <div class="meta-item">
                <span class="meta-k">项目</span>
                <span class="meta-v">
                  <span v-if="incident.project_name" class="badge blue">{{ incident.project_name }}</span>
                  <span v-else class="muted">未关联项目</span>
                </span>
              </div>
              <div class="meta-item">
                <span class="meta-k">环境</span>
                <span class="meta-v">
                  <span v-if="incident.env_code" class="badge gray">{{ envLabel }}</span>
                  <span v-else class="muted">未指定</span>
                </span>
              </div>
              <div class="meta-item"><span class="meta-k">归类</span><span class="meta-v">{{ categoryLabel }}</span></div>
              <div v-if="incident.attribution" class="meta-item">
                <span class="meta-k">归因</span>
                <span class="meta-v">{{ attributionLabel }}
                  <span v-if="incident.ops_responsible" class="badge red">运维责任</span>
                </span>
              </div>
            </div>
          </div>
        </div>
        <div class="row wrap">
          <template v-if="!isClosed">
            <button class="btn sm" @click="openNote()">添加跟进</button>
            <button v-if="canHandover" class="btn sm" @click="openHandover">转派处置</button>
            <button class="btn sm primary" @click="openClose">关闭故障单</button>
          </template>
          <template v-else>
            <span class="badge green">已关闭</span>
            <button v-if="auth.isManager" class="btn sm" @click="openAttribution">修订归因</button>
            <button v-if="auth.isManager" class="btn sm" @click="reopen">重开故障</button>
          </template>
          <button
            class="btn sm"
            :disabled="improvements.length > 0"
            :title="improvements.length ? '已生成改进项' : ''"
            @click="openImprovement"
          >
            生成改进项
          </button>
        </div>
      </div>

      <div class="card-body">
        <div class="info-grid">
          <div>
            <div class="k">影响范围</div>
            <div class="v"><span :class="{ nil: (incident.scope || '—') === '—' }">{{ incident.scope || '—' }}</span></div>
          </div>
          <div>
            <div class="k">来源</div>
            <div class="v">
              <a v-if="sourceTask" class="btn-link" @click="router.push(`/tasks/${sourceTask.id}`)">
                巡检任务：{{ sourceTask.title }}（{{ sourceTask.task_date }}）
              </a>
              <span v-else>独立登记</span>
            </div>
          </div>
          <div>
            <div class="k">关联改进项</div>
            <div class="v">
              <template v-if="improvements.length">
                <template v-for="(m, i) in improvements" :key="m.id">
                  <a class="btn-link" @click="router.push(`/improvements/${m.id}`)">{{ m.improvement_no }}</a>
                  <span v-if="i < improvements.length - 1">、</span>
                </template>
              </template>
              <span v-else class="muted">—</span>
            </div>
          </div>
          <div>
            <div class="k">故障归类</div>
            <div class="v">
              <span class="badge gray">{{ categoryLabel }}</span>
              <span class="muted xs"> 同类故障用于统计发生次数与频率</span>
            </div>
          </div>
          <div>
            <div class="k">归因结论</div>
            <div class="v">
              <template v-if="incident.attribution">
                {{ attributionLabel }}
                <span v-if="incident.ops_responsible" class="badge red">运维责任</span>
                <span v-else class="badge gray">非运维责任</span>
              </template>
              <span v-else class="muted">关闭时填写</span>
            </div>
          </div>
        </div>
        <div class="divider"></div>
        <div class="k small muted mb-s" style="margin-bottom: 6px">现象描述</div>
        <div class="small" style="white-space: pre-wrap"><span :class="{ nil: (incident.description || '—') === '—' }">{{ incident.description || '—' }}</span></div>
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card">
        <div class="card-head">
          <div class="card-title">处置跟进时间线</div>
          <span class="muted xs">{{ timeline.length }} 条</span>
        </div>
        <div class="card-body">
          <div v-if="!timeline.length" class="empty"><div class="big">▦</div>暂无处理记录</div>
          <div v-else class="timeline">
            <div
              v-for="item in timeline"
              :key="item.id"
              class="tl-item"
              :class="item.event_type === 'create' || item.event_type === 'handover' ? 'accent' : item.event_type === 'close' ? 'ok' : ''"
            >
              <div class="tl-head">
                <span class="strong">{{ item.actor_name || '系统' }}</span>
                <span class="tl-time">{{ fmtTime(item.created_at) }}</span>
                <span v-if="item.event_type === 'close'" class="badge green">关闭</span>
                <span v-else-if="item.event_type === 'create'" class="badge gray">登记</span>
                <span v-else-if="item.event_type === 'handover'" class="badge purple">转派</span>
                <span v-else-if="item.event_type === 'owner_sync'" class="badge blue">责任人调整</span>
              </div>
              <div class="tl-text">{{ item.content }}</div>
            </div>
          </div>
        </div>
        <div class="card-foot row">
          <template v-if="!isClosed">
            <button class="btn sm" @click="openNote()">添加跟进</button>
            <span class="muted xs">跟进会记录操作人与时间</span>
          </template>
          <span v-else class="muted xs">故障已关闭，时间线已归档</span>
        </div>
      </div>

      <div class="card" style="margin-top: 0">
        <div class="card-head" style="flex-wrap: wrap; align-items: flex-start">
          <div class="card-title">知识参考 <span class="muted xs">归类 + 项目 + 标签匹配</span></div>
          <div class="btn-row">
            <button class="btn sm" @click="createKnowledge">沉淀为知识条目</button>
            <a class="btn-link xs" @click="router.push('/knowledge')">知识库 →</a>
          </div>
        </div>
        <div class="card-body tight">
          <div class="kb-ref-list">
            <div v-if="!recommendations.length" class="empty">
              <div class="big">▦</div>没有匹配到同归类/同项目/同标签的处置知识，关闭故障后建议把根因与措施沉淀为知识条目
            </div>
            <div v-for="rec in recommendations" :key="rec.article?.id" class="kb-ref">
              <div class="kb-ref-head">
                <span class="badge gray">{{ kbTypeLabel(rec.article?.article_type) }}</span>
                <a class="kb-ref-title kb-ref-link" @click="previewKnowledge(rec)">{{ rec.article?.title }}</a>
                <span class="kb-ref-reason">{{ rec.reason || (rec.reasons || []).join('、') }}</span>
              </div>
              <div class="kb-ref-excerpt">
                {{ excerpt(rec.article?.content) }}<template v-if="String(rec.article?.content || '').length > 130">…</template>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="handovers.length" class="card mt">
      <div class="card-head">
        <div class="card-title">处置转派记录</div>
        <span class="muted xs">共 {{ handovers.length }} 次</span>
      </div>
      <div class="card-body tight">
        <el-table :data="handovers" size="small" :show-header="false">
          <el-table-column label="转派" min-width="220">
            <template #default="{ row }">
              <span class="strong"><span :class="{ nil: (row.from_name || '—') === '—' }">{{ row.from_name || '—' }}</span> → <span :class="{ nil: (row.to_name || '—') === '—' }">{{ row.to_name || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column label="时间 / 操作人" width="240">
            <template #default="{ row }">
              <span class="muted xs">{{ fmtTime(row.created_at) }} · 操作人 <span :class="{ nil: (row.actor_name || '—') === '—' }">{{ row.actor_name || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column label="转派说明" min-width="220">
            <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.reason || '—') === '—' }">{{ row.reason || '—' }}</span></span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="noteVisible" title="添加处置跟进" width="600px">
      <el-form :model="noteForm" label-width="96px">
        <el-form-item label="跟进内容" required>
          <el-input
            v-model="noteForm.content"
            type="textarea"
            :rows="4"
            placeholder="例如：已切换流量至备节点，业务恢复；正在联系厂商更换硬件"
          />
        </el-form-item>
        <el-form-item label="同时更新状态">
          <el-select v-model="noteForm.status" style="width: 100%">
            <el-option label="保持不变" value="" />
            <el-option label="处理中" value="processing" />
            <el-option label="已解决" value="resolved" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="noteVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitNote">提交跟进</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="closeVisible" :title="`关闭故障单 · ${incident.incident_no || ''}`" width="680px">
      <div style="padding: 8px 10px; background: #fff7f7; border: 1px solid #ffd7d7; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: #b42318">
        关闭必须填写原因、措施、根因与归因结论；归因用于重复故障分析与运维责任提醒，提交后仍可由管理员修订。
      </div>
      <el-form :model="closeForm" label-width="96px">
        <el-form-item label="故障原因" required>
          <el-input v-model="closeForm.reason" type="textarea" :rows="2" placeholder="直接原因，例如：光模块老化导致链路丢包" />
        </el-form-item>
        <el-form-item label="处置措施" required>
          <el-input
            v-model="closeForm.actions"
            type="textarea"
            :rows="3"
            placeholder="已采取的动作与验证结果，例如：更换光模块并观察 24 小时无复现"
          />
        </el-form-item>
        <el-form-item label="根因分析" required>
          <el-input v-model="closeForm.root_cause" type="textarea" :rows="3" placeholder="为什么会发生、如何避免再次发生" />
        </el-form-item>
        <el-form-item label="归因结论" required>
          <el-select v-model="closeForm.attribution" placeholder="请选择归因结论" style="width: 100%">
            <el-option v-for="d in attributionOptions" :key="d.code" :label="d.label" :value="d.code" />
          </el-select>
          <div class="muted" style="font-size: 12px">变更、配置、巡检监控、容量四类视为运维责任，反复发生时会进入重点提醒。</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitClose">确认关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="attributionVisible" :title="`修订归因 · ${incident.incident_no || ''}`" width="560px">
      <div style="padding: 8px 10px; background: #f6f8fc; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: var(--ops-muted)">
        归因修订会记入时间线与审计日志，并影响重复故障的运维责任判定。
      </div>
      <el-form :model="attributionForm" label-width="90px">
        <el-form-item label="归因结论" required>
          <el-select v-model="attributionForm.attribution" style="width: 100%">
            <el-option v-for="d in attributionOptions" :key="d.code" :label="d.label" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="修订说明" required>
          <el-input v-model="attributionForm.reason" type="textarea" :rows="3" placeholder="例如：复盘确认由变更脚本缺少校验导致" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="attributionVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitAttribution">保存归因</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="handoverVisible" title="转派故障处置" width="560px">
      <el-form :model="handoverForm" label-width="90px">
        <el-form-item label="接收人" required>
          <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%">
            <el-option
              v-for="u in handoverTargets"
              :key="u.id"
              :label="`${u.name}（${u.emp_no}）`"
              :value="u.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="转派说明" required>
          <el-input v-model="handoverForm.reason" type="textarea" :rows="3" placeholder="例如：原处置人休假，转派同组同事继续跟进" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handoverVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitHandover">确认转派</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="improvementVisible" title="生成改进项" width="680px">
      <div style="padding: 8px 10px; background: #f6f8fc; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: var(--ops-muted)">
        来源故障单：{{ incident.incident_no }} {{ incident.title }}（{{ incident.level }}，{{ statusLabel(incident.status) }}）
      </div>
      <el-form :model="improvementForm" label-width="96px">
        <el-form-item label="问题描述" required>
          <el-input v-model="improvementForm.title" placeholder="一句话描述要解决的问题" />
        </el-form-item>
        <el-form-item label="改进描述" required>
          <el-input v-model="improvementForm.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="根因分析" required>
          <el-input v-model="improvementForm.root_cause" type="textarea" :rows="3" placeholder="为什么会发生" />
        </el-form-item>
        <el-form-item label="改进措施" required>
          <el-input v-model="improvementForm.measure" type="textarea" :rows="3" placeholder="要做什么、如何验证" />
        </el-form-item>
        <el-form-item label="关联项目" required>
          <el-select v-model="improvementForm.project_id" style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="improvementForm.priority" style="width: 140px">
            <el-option v-for="(label, code) in PRIORITY_LABEL" :key="code" :label="label" :value="code" />
          </el-select>
          <el-date-picker
            v-model="improvementForm.due_date"
            type="date"
            value-format="YYYY-MM-DD"
            placeholder="截止日期"
            style="margin-left: 8px; width: 180px"
          />
        </el-form-item>
        <el-form-item label="负责人">
          <el-select v-model="improvementForm.owner_id" filterable clearable style="width: 100%">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="improvementVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitImprovement">提交改进项</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="kbVisible" size="680px">
      <template #header>
        <div class="kb-drawer-head">
          <span class="kb-drawer-title">{{ kbArticle?.title || '知识详情' }}</span>
          <span class="badge gray">{{ kbTypeLabel(kbArticle?.article_type) }}</span>
        </div>
      </template>
      <div v-loading="kbLoading" class="kb-drawer-body">
        <div class="muted" style="font-size: 12px; margin-bottom: 10px">
          <span v-if="kbArticle?.category_name">归类：{{ kbArticle.category_name }}</span>
          <span v-if="kbArticle?.project_name"><template v-if="kbArticle?.category_name"> · </template>项目：{{ kbArticle.project_name }}</span>
          <span> · 更新：{{ fmtTime(kbArticle?.updated_at) }}</span>
          <a class="btn-link xs" style="margin-left: 10px" @click="openKbDetail">打开完整详情页 →</a>
        </div>
        <div style="white-space: pre-wrap; line-height: 1.8; font-size: 13px">{{ kbArticle?.content || '（暂无正文）' }}</div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { improvementApi, incidentApi, knowledgeApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { PRIORITY_LABEL, fmtTime, addDays, today } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const incidentId = route.params.id as string
const auth = useAuthStore()
const meta = useMetaStore()
const detail = ref<any>(null)
const sourceTask = ref<any>(null)
const improvements = ref<any[]>([])
const recommendations = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const noteVisible = ref(false)
const closeVisible = ref(false)
const attributionVisible = ref(false)
const handoverVisible = ref(false)
const improvementVisible = ref(false)
const kbVisible = ref(false)
const kbLoading = ref(false)
const kbArticle = ref<any>(null)

const incident = computed(() => detail.value?.incident || {})
const timeline = computed(() => detail.value?.timeline || [])
const handovers = computed(() => timeline.value.filter((t: any) => t.event_type === 'handover'))
const isClosed = computed(() => incident.value.status === 'closed')
const canHandover = computed(() => {
  if (isClosed.value) return false
  const ownerId = incident.value.owner?.id
  return Boolean(ownerId && auth.user && String(ownerId) === String(auth.user.id)) || auth.isManager
})

const LEVEL_CLS: Record<string, string> = { P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' }
const levelCls = (level?: string) => LEVEL_CLS[level || ''] || 'gray'

const INCIDENT_STATUS: Record<string, [string, string]> = {
  open: ['待处理', 'gray'],
  processing: ['处理中', 'blue'],
  resolved: ['已解决', 'purple'],
  closed: ['已关闭', 'green']
}
const incidentLabel = (st?: string) => INCIDENT_STATUS[st || '']?.[0] || st || '—'
const incidentCls = (st?: string) => INCIDENT_STATUS[st || '']?.[1] || 'gray'

const envLabel = computed(() => meta.envLabel(incident.value.env_code) || '—')
const categoryLabel = computed(
  () => incident.value.category_name || meta.dictLabel('incident_category', incident.value.category) || '未归类'
)
const attributionLabel = computed(
  () => incident.value.attribution_name || meta.dictLabel('attribution', incident.value.attribution) || '未归因'
)

const attributionOptions = computed(() =>
  meta.dictItems('attribution').map((d) => {
    let ops = false
    try {
      ops = Boolean(JSON.parse((d as any).extra || '{}').ops_responsible)
    } catch {
      ops = false
    }
    return { code: d.code, label: d.name + (ops ? '（运维责任）' : '') }
  })
)

const handoverTargets = computed(() =>
  meta.users.filter((u) => String(u.id) !== String(incident.value.owner?.id || ''))
)

const noteForm = reactive({ content: '', status: '' })
const closeForm = reactive({ reason: '', actions: '', root_cause: '', attribution: '' })
const attributionForm = reactive({ attribution: '', reason: '' })
const handoverForm = reactive({ to_user_id: '', reason: '' })
const improvementForm = reactive<any>({
  title: '',
  description: '',
  root_cause: '',
  measure: '',
  project_id: '',
  priority: 'medium',
  due_date: '',
  owner_id: ''
})

const STATUS_LABEL: Record<string, string> = {
  open: '待响应',
  processing: '处理中',
  resolved: '已解决',
  closed: '已关闭',
  reopened: '已重开'
}

const KB_TYPE_LABEL: Record<string, string> = {
  incident: '故障处置',
  inspection: '巡检知识',
  project: '项目知识',
  standard: '标准规范'
}

const statusLabel = (s?: string) => (s ? STATUS_LABEL[s] || s : '—')
const kbTypeLabel = (s?: string) => (s ? KB_TYPE_LABEL[s] || s : '知识')

function excerpt(text?: string) {
  const now = String(text || '').replace(/\s+/g, ' ')
  return now.length > 130 ? now.slice(0, 130) : now
}

function fmtDuration(ms: number) {
  const mins = Math.max(0, Math.floor(ms / 60000))
  if (mins < 60) return `${mins} 分钟`
  const hours = Math.floor(mins / 60)
  const rest = mins % 60
  if (hours < 24) return rest ? `${hours} 小时 ${rest} 分` : `${hours} 小时`
  const days = Math.floor(hours / 24)
  return `${days} 天 ${hours % 24} 小时`
}

const responseText = computed(() => {
  const inc = incident.value
  if (inc.response_minutes !== null && inc.response_minutes !== undefined) {
    const v = inc.response_minutes
    if (v < 60) return `${v} 分钟`
    return `${Math.floor(v / 60)} 小时 ${v % 60} 分`
  }
  if (inc.first_response_at && inc.created_at) {
    return fmtDuration(new Date(inc.first_response_at).getTime() - new Date(inc.created_at).getTime())
  }
  return '未响应'
})

const durationText = computed(() => {
  const inc = incident.value
  if (!inc.created_at) return '—'
  const end = inc.closed_at ? new Date(inc.closed_at).getTime() : Date.now()
  return fmtDuration(end - new Date(inc.created_at).getTime())
})

// 全部责任人（自动指派可能有当班人/顶班人多人）
const ownerNames = computed(() => {
  const inc = incident.value
  const list = (inc.owners || []).map((o: any) => o.name).filter(Boolean)
  if (!list.length && inc.owner?.name) list.push(inc.owner.name)
  return list.join('、') || '—'
})

async function load() {
  // 字典懒加载设计下本页不会自动拉取，环境/归类等中文标签依赖字典数据
  await meta.load()
  loading.value = true
  try {
    const res = await incidentApi.detail(incidentId)
    detail.value = res
    const inc = res?.incident || {}
    sourceTask.value = null
    if (inc.source_task_id) {
      try {
        const t = await taskApi.detail(inc.source_task_id)
        sourceTask.value = t?.task || null
      } catch {
        sourceTask.value = null
      }
    }
    try {
      const imps = await improvementApi.list({ all: true, source_incident_id: incidentId, with_stats: false })
      improvements.value = imps?.list || []
    } catch {
      improvements.value = []
    }
    recommendations.value = (await knowledgeApi.recommend({ incident_id: incidentId })) || []
  } finally {
    loading.value = false
  }
}

function openNote(preset = '') {
  noteForm.content = ''
  noteForm.status = preset
  noteVisible.value = true
}

async function submitNote() {
  if (!noteForm.content.trim()) {
    ElMessage.warning('请填写跟进内容')
    return
  }
  saving.value = true
  try {
    await incidentApi.note(incidentId, { content: noteForm.content, status: noteForm.status })
    ElMessage.success('跟进已记录')
    noteVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openClose() {
  Object.assign(closeForm, {
    reason: '',
    actions: '',
    root_cause: '',
    attribution: incident.value.attribution || ''
  })
  closeVisible.value = true
}

async function submitClose() {
  if (!closeForm.reason.trim()) {
    ElMessage.warning('请填写故障原因')
    return
  }
  if (!closeForm.actions.trim()) {
    ElMessage.warning('请填写处置措施')
    return
  }
  if (!closeForm.root_cause.trim()) {
    ElMessage.warning('请填写根因分析')
    return
  }
  if (!closeForm.attribution) {
    ElMessage.warning('请选择归因结论')
    return
  }
  saving.value = true
  try {
    await incidentApi.close(incidentId, { ...closeForm })
    ElMessage.success('故障已关闭，归因已记录')
    closeVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function reopen() {
  const { value } = await ElMessageBox.prompt('请填写重开原因，重开后状态回到处理中，原关闭结论保留在时间线中。', '重开故障', {
    inputPlaceholder: '例如：复盘发现根因未消除，同类告警再次出现',
    inputValidator: (v) => Boolean(v && v.trim()) || '重开原因不能为空'
  })
  await incidentApi.reopen(incidentId, value)
  ElMessage.success('故障单已重开')
  await load()
}

function openAttribution() {
  attributionForm.attribution = incident.value.attribution || ''
  attributionForm.reason = ''
  attributionVisible.value = true
}

async function submitAttribution() {
  if (!attributionForm.attribution) {
    ElMessage.warning('请选择归因结论')
    return
  }
  if (!attributionForm.reason.trim()) {
    ElMessage.warning('请填写修订说明')
    return
  }
  saving.value = true
  try {
    await incidentApi.attribution(incidentId, { ...attributionForm })
    ElMessage.success('归因已更新')
    attributionVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openHandover() {
  handoverForm.to_user_id = handoverTargets.value[0]?.id || ''
  handoverForm.reason = ''
  handoverVisible.value = true
}

async function submitHandover() {
  if (!handoverForm.to_user_id) {
    ElMessage.warning('请选择接收人')
    return
  }
  if (!handoverForm.reason.trim()) {
    ElMessage.warning('请填写转派说明')
    return
  }
  saving.value = true
  try {
    await incidentApi.handover(incidentId, { ...handoverForm })
    ElMessage.success('故障已转派')
    handoverVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openImprovement() {
  Object.assign(improvementForm, {
    title: `【${incident.value.incident_no}】${incident.value.title} - 改进项`,
    description: incident.value.description || incident.value.title || '',
    root_cause: '',
    measure: '',
    project_id: incident.value.project_id || '',
    priority: 'medium',
    due_date: addDays(today(), 14),
    owner_id: incident.value.owner?.id || auth.user?.id || ''
  })
  improvementVisible.value = true
}

async function submitImprovement() {
  if (
    !improvementForm.title.trim() ||
    !improvementForm.description.trim() ||
    !improvementForm.root_cause.trim() ||
    !improvementForm.measure.trim()
  ) {
    ElMessage.warning('请填写问题描述、改进描述、根因与措施')
    return
  }
  if (!improvementForm.project_id) {
    ElMessage.warning('请选择关联项目')
    return
  }
  if (!improvementForm.due_date) {
    ElMessage.warning('请选择截止日期')
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.improvement(incidentId, { ...improvementForm })
    ElMessage.success('改进项已创建')
    improvementVisible.value = false
    router.push(`/improvements/${res.id}`)
  } finally {
    saving.value = false
  }
}

function createKnowledge() {
  router.push({
    path: '/knowledge/new',
    query: {
      type: 'incident',
      category: incident.value.category || '',
      project_id: incident.value.project_id || ''
    }
  })
}

async function previewKnowledge(rec: any) {
  kbArticle.value = rec?.article || null
  kbVisible.value = true
  if (!rec?.article?.id) return
  kbLoading.value = true
  try {
    const res = await knowledgeApi.detail(rec.article.id)
    kbArticle.value = res?.article || rec.article
  } catch {
    // 保持推荐列表中的摘要信息
  } finally {
    kbLoading.value = false
  }
}

function openKbDetail() {
  const id = kbArticle.value?.id
  if (!id) return
  kbVisible.value = false
  router.push(`/knowledge/${id}`)
}

onMounted(load)
</script>

<style scoped>
/* 详情头部元信息：标签定宽 + 值右对齐，两列网格保证整行对齐 */
.meta-no {
  color: #64748b;
  font-size: 12px;
}
.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 24px;
  width: 100%;
}
.meta-item {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.meta-k {
  flex: 0 0 56px;
  color: #94a3b8;
  text-align: justify;
  text-align-last: justify;
}
.meta-v {
  color: #475569;
  min-width: 0;
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
}
/* 知识参考：标题为可点击链接 */
.kb-ref-link {
  cursor: pointer;
  color: #2563eb;
}
.kb-ref-link:hover {
  text-decoration: underline;
}
/* 知识抽屉头部 */
.kb-drawer-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.kb-drawer-title {
  font-size: 15px;
  font-weight: 600;
  color: #1f2937;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kb-drawer-body {
  font-size: 13px;
}
</style>
