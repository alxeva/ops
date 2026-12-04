<template>
  <div class="page">
    <div v-if="!detail" class="card"><div class="card-body"><div class="empty"><div class="big">▦</div>任务不存在或已被删除</div></div></div>

    <template v-else>
      <div class="row mb">
        <a class="btn-link" @click="$router.push('/tasks')">← 返回任务列表</a>
      </div>

      <div class="card">
        <div class="card-head" style="align-items: flex-start">
          <div>
            <div class="detail-title">
              <span style="display: inline-flex; align-items: center; gap: 8px">
                <span v-if="task.project_name" class="badge blue">{{ task.project_name }}</span>
                <span>{{ task.title }}</span>
              </span>
              <span class="badge" :class="taskCls" style="margin-left: 8px">{{ taskLabel }}</span>
            </div>
            <div class="detail-meta">
              <span>{{ task.kind === 'plan' ? '计划任务' : '巡检实例' }}</span>
              <span>环境：<span class="badge gray">{{ envLabel }}</span></span>
              <span>日期：{{ task.task_date }} {{ weekdayCN(task.task_date) }}</span>
              <span>{{ task.shift_name ? `班次：${task.shift_name}` : `时间：${task.task_time || '—'}` }}</span>
              <span>负责人：<span :class="{ nil: (task.assignee?.name || '—') === '—' }">{{ task.assignee?.name || '—' }}</span></span>
              <span>
                执行对象：<template v-if="task.executors?.length">
                  <span v-for="e in task.executors" :key="e.id" class="badge gray" style="margin-left: 4px">{{ e.name }}</span>
                </template>
                <span v-else class="muted xs">—</span>
              </span>
            </div>
          </div>
          <div class="row">
            <button v-if="canEdit" class="btn sm" @click="openHandover">转派任务</button>
            <button v-if="canEdit" class="btn sm danger" @click="cancelTask">取消任务</button>
            <span v-else-if="task.status === 'cancelled'" class="badge gray">已于 {{ fmtTime(task.cancelled_at) }} 取消</span>
            <span v-else class="badge green">已于 {{ fmtTime(task.completed_at) }} 关单</span>
          </div>
        </div>

        <div v-if="task.status === 'cancelled'" class="card-body" style="padding: 10px 14px">
          <div class="warn-line">
            取消原因：<span :class="{ nil: (task.cancel_reason || '—') === '—' }">{{ task.cancel_reason || '—' }}</span>（<span :class="{ nil: (task.cancelled_by_name || '—') === '—' }">{{ task.cancelled_by_name || '—' }}</span> · {{ fmtTime(task.cancelled_at) }}）
          </div>
        </div>
        <div v-if="task.note" class="card-body" style="padding: 10px 14px">
          <div class="warn-line">{{ task.note }}</div>
        </div>
        <div v-if="task.description" class="card-body" style="padding: 0 14px 10px">
          <div class="hint">备注：{{ task.description }}</div>
        </div>

        <div class="card-body tight">
          <div class="row" style="padding: 8px 14px; border-bottom: 1px solid #f1f4f7">
            <span class="strong">检查项清单</span>
            <span class="badge gray">{{ progress.done }} / {{ progress.total }}</span>
            <div class="bar-track" style="max-width: 200px">
              <div class="bar-fill" :style="{ width: `${progressPct}%` }"></div>
            </div>
            <div class="spacer"></div>
            <span class="muted xs">异常项需转故障单后才能关单</span>
          </div>

          <div v-if="!items.length" class="empty"><div class="big">▦</div>该任务没有检查项</div>

          <div
            v-for="(row, idx) in items"
            :key="row.id"
            class="check-item"
            :class="{ done: row.done, abnormal: row.abnormal }"
          >
            <div class="ci-idx">{{ idx + 1 }}</div>
            <div class="ci-main">
              <div class="ci-title">{{ row.title }}</div>

              <div v-if="knowledgeForItem(row).length" class="ci-kb">
                <span class="muted xs">相关知识</span>
                <button
                  v-for="rec in knowledgeForItem(row).slice(0, 2)"
                  :key="rec.article.id"
                  class="kb-chip"
                  @click="$router.push(`/knowledge/${rec.article.id}`)"
                >
                  {{ rec.article.title }}
                </button>
                <span v-if="knowledgeForItem(row).length > 2" class="muted xs">
                  等 {{ knowledgeForItem(row).length }} 条
                </span>
              </div>

              <div v-if="canEdit" class="ci-choice">
                <label class="ci-radio" :title="committedSel(row) !== '' ? '已提交，请先撤销再重新选择' : ''">
                  <input
                    type="radio"
                    :name="`ci_${row.id}`"
                    value="normal"
                    :checked="selOf(row) === 'normal'"
                    :disabled="committedSel(row) !== ''"
                    @change="onSelectChange(row, $event)"
                  />
                  正常
                </label>
                <label class="ci-radio" :title="committedSel(row) !== '' ? '已提交，请先撤销再重新选择' : ''">
                  <input
                    type="radio"
                    :name="`ci_${row.id}`"
                    value="abnormal"
                    :checked="selOf(row) === 'abnormal'"
                    :disabled="committedSel(row) !== ''"
                    @change="onSelectChange(row, $event)"
                  />
                  异常
                </label>
                <span class="badge" :class="committedCls(row)" style="margin-left: 4px">{{ committedLabel(row) }}</span>
                <span class="muted xs">已提交后需先撤销，才能重新选择</span>
              </div>
              <div v-else class="ci-choice">
                <span class="badge" :class="row.abnormal ? 'red' : 'green'">
                  {{ row.abnormal ? '异常' : row.done ? '正常' : '未检查' }}
                </span>
              </div>

              <div v-if="canEdit && pendingSel[row.id] === 'normal'" class="ci-result ci-pending">
                <input
                  v-model="row.result"
                  class="input sm tk-result"
                  placeholder="填写检查结果/读数，例如：温度 24℃，正常"
                />
                <div class="spacer"></div>
                <button class="btn sm primary" @click="saveNormal(row)">保存</button>
                <button class="btn sm" @click="clearPending(row)">放弃</button>
              </div>
              <div v-else-if="!row.abnormal && row.done" class="ci-ok">
                <span class="badge green">正常</span>
                <span class="small"><span :class="{ nil: (row.result || '—') === '—' }">{{ row.result || '—' }}</span></span>
                <div v-if="canEdit" class="spacer"></div>
                <button v-if="canEdit" class="btn sm" @click="resetCommit(row)">撤销提交</button>
              </div>

              <div v-if="row.abnormal" class="ci-inc">
                <span class="badge red">异常</span>
                <template v-if="row.incident_id">
                  <a class="btn-link xs" @click="$router.push(`/incidents/${row.incident_id}`)">
                    {{ itemIncident(row)?.incident_no || '查看故障单' }} 已登记故障
                  </a>
                  <span v-if="itemIncident(row)" class="badge" :class="incidentCls(itemIncident(row).status)">
                    {{ incidentLabel(itemIncident(row).status) }}
                  </span>
                  <div v-if="canEdit" class="spacer"></div>
                  <button v-if="canEdit" class="btn sm" @click="cancelAbnormal(row)">取消异常</button>
                </template>
                <template v-else>
                  <span class="small">尚未关联故障单</span>
                  <div class="spacer"></div>
                  <button v-if="canEdit" class="btn sm" @click="openIncidentForItem(row)">补转故障单</button>
                  <button v-if="canEdit" class="btn sm" @click="cancelAbnormal(row)">取消异常</button>
                </template>
              </div>

              <div v-if="canEdit && pendingSel[row.id] === 'abnormal'" class="ci-inc">
                <span class="small">已暂存「异常」，登记故障单后生效</span>
                <div class="spacer"></div>
                <button class="btn sm primary" @click="openIncidentForItem(row)">登记故障单</button>
                <button class="btn sm" @click="clearPending(row)">放弃</button>
              </div>
            </div>
          </div>
        </div>

        <div class="card-foot row">
          <span>{{ footerHint }}</span>
          <div class="spacer"></div>
          <button
            v-if="canEdit"
            class="btn primary"
            :disabled="!canComplete"
            :title="canComplete ? '' : '请先完成所有检查项的处置（标记正常或异常，异常项需登记故障单）'"
            @click="completeTask"
          >完成任务并关单</button>
        </div>
      </div>

      <div class="card mt">
        <div class="card-head">
          <div class="card-title">
            项目相关知识 <span class="muted xs">本项目与全部项目通用知识；检查项相关知识已就近展示</span>
          </div>
          <a class="btn-link xs" @click="$router.push('/knowledge')">知识库 →</a>
        </div>
        <div class="card-body tight">
          <div class="kb-ref-list">
            <div v-if="!projectKnowledge.length" class="empty">
              <div class="big">▦</div>暂无项目相关知识，可在知识库沉淀项目架构与处置经验
            </div>
            <template v-else>
              <div class="kb-thead">
                <span>编号</span>
                <span>标题</span>
                <span>类型</span>
                <span>标签</span>
                <span>最近更新</span>
                <span>作者</span>
              </div>
              <div v-for="rec in projectKnowledge" :key="rec.article.id" class="kb-ref">
                <div class="kb-ref-head">
                  <span class="kb-no">{{ kbNo(rec.article.id) }}</span>
                  <a class="kb-ref-title kb-ref-link" @click="openKbView(rec.article)">{{ rec.article.title }}</a>
                  <span class="badge" :class="kbTypeCls(rec.article)">{{ kbTypeLabel(rec.article) }}</span>
                  <span class="kb-tags">
                    <template v-if="(rec.article.tags || []).length">
                      <span v-for="t in rec.article.tags" :key="t" class="tag">{{ t }}</span>
                    </template>
                    <span v-else class="kb-nil">—</span>
                  </span>
                  <span class="kb-updated">{{ fmtTime(rec.article.updated_at) }}</span>
                  <span class="kb-author" :class="{ 'kb-nil': !rec.article.author?.name }">{{ rec.article.author?.name || '—' }}</span>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>

      <div class="card mt">
        <div class="card-head">
          <div class="card-title">关联故障单</div>
          <span class="muted xs">由本任务异常项生成</span>
        </div>
        <div class="card-body tight">
          <el-table
            :data="linkedIncidents"
            size="small"
            :show-header="false"
            :row-style="{ cursor: 'pointer' }"
            @row-click="(row: any) => openIncView(row)"
          >
            <template #empty>
              <div class="empty"><div class="big">✓</div>本任务暂无关联故障单</div>
            </template>
            <el-table-column width="50">
              <template #default="{ row }">
                <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
              </template>
            </el-table-column>
            <el-table-column label="故障单" min-width="220">
              <template #default="{ row }">
                <div class="strong">{{ row.title }}</div>
                <div class="muted xs">{{ row.incident_no }} · {{ fmtTime(row.created_at) }}</div>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="90" align="right">
              <template #default="{ row }">
                <span class="badge" :class="incidentCls(row.status)">{{ incidentLabel(row.status) }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>
    </template>

    <el-dialog
      v-model="incidentVisible"
      :title="incidentMode === 'item' ? '异常项转故障单' : '登记故障单'"
      width="640px"
    >
      <div v-if="incidentMode === 'item'" class="warn-line" style="margin-bottom: 12px">
        异常项转故障单：{{ currentItem?.title }}，创建后自动回写故障单号；如已现场处置完成，可到故障详情中补充处置并关单。
      </div>
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item label="故障标题" required>
          <el-input v-model="incidentForm.title" placeholder="简要描述现象，例如：核心交易库主从延迟超过 60s" />
        </el-form-item>
        <el-form-item label="故障等级">
          <el-radio-group v-model="incidentForm.level">
            <el-radio-button value="P1">P1</el-radio-button>
            <el-radio-button value="P2">P2</el-radio-button>
            <el-radio-button value="P3">P3</el-radio-button>
            <el-radio-button value="P4">P4</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="故障归类" required>
          <el-select v-model="incidentForm.category" placeholder="请选择归类" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <div class="muted xs" style="width: 100%">同项目 + 同归类才会判定为重复发生</div>
        </el-form-item>
        <el-form-item label="所属项目">
          <el-select
            v-model="incidentForm.project_id"
            :disabled="incidentMode === 'item'"
            clearable
            placeholder="不关联项目"
            style="width: 100%"
            @change="onIncidentProjectChange"
          >
            <el-option label="不关联项目" value="" />
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="部署环境">
          <el-select
            v-model="incidentForm.env_code"
            :disabled="incidentMode === 'item' || !incidentEnvOptions.length"
            style="width: 100%"
          >
            <el-option v-if="!incidentEnvOptions.length" label="不关联项目" value="" />
            <el-option v-for="code in incidentEnvOptions" :key="code" :label="meta.envLabel(code) || code" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item label="影响范围">
          <el-input v-model="incidentForm.scope" placeholder="例如：核心交易 / 支付链路" />
        </el-form-item>
        <el-form-item label="标签">
          <el-select
            v-model="incidentForm.tags"
            multiple
            filterable
            allow-create
            default-first-option
            :reserve-keyword="false"
            placeholder="选择或输入标签（回车创建），同标签知识会优先推荐"
            style="width: 100%"
          >
            <el-option v-for="t in kbTagOptions" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="现象描述">
          <el-input v-model="incidentForm.description" type="textarea" :rows="4" placeholder="补充监控指标、影响用户数、已采取的动作" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="incidentVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitIncident">
          {{ incidentMode === 'item' ? '创建并关联检查项' : '创建故障单' }}
        </button>
      </template>
    </el-dialog>

    <el-dialog v-model="handoverVisible" title="转派任务" width="560px">
      <div class="warn-line" style="margin-bottom: 12px">
        转派后任务负责人 / 故障处置人立即变更；检查项进度、已填结果与时间线全部保留，接收人在自己的任务与故障列表中继续处理。人员离职、调岗等整体交接请到「基础配置 → 人员档案」办理工作交接。
      </div>
      <div style="margin-bottom: 12px; font-size: 13px">
        <span class="badge gray">任务</span>
        {{ task.title }}（{{ task.task_date }}，当前负责人 <span :class="{ nil: (task.assignee?.name || '—') === '—' }">{{ task.assignee?.name || '—' }}</span>）
      </div>
      <el-form label-width="90px">
        <el-form-item label="接收人" required>
          <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%">
            <el-option
              v-for="u in handoverCandidates"
              :key="u.id"
              :label="`${u.name} · ${ROLE_LABEL[u.role] || u.role}`"
              :value="u.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="转派说明" required>
          <el-input v-model="handoverForm.reason" type="textarea" :rows="2" placeholder="例如：原处置人休假，转派同组同事继续跟进" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="handoverVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitHandover">确认转派</button>
      </template>
    </el-dialog>

    <el-drawer
      v-model="kbViewVisible"
      :size="kbViewMax ? '92%' : '680px'"
      :close-on-press-escape="!kbViewMax"
    >
      <template #header>
        <div class="kb-dialog-head">
          <span class="kb-dialog-title">{{ kbView?.title || '知识详情' }}</span>
          <span class="badge" :class="kbTypeCls(kbView)">{{ kbTypeLabel(kbView) }}</span>
          <div class="spacer"></div>
          <button
            class="btn sm kb-max-btn"
            :title="kbViewMax ? '还原' : '加宽（加宽后可按 ESC 还原）'"
            @click="toggleKbMax"
          >
            <el-icon><component :is="kbViewMax ? 'ScaleToOriginal' : 'FullScreen'" /></el-icon>
          </button>
        </div>
      </template>
      <div class="kb-content md-body kb-dialog-body" :class="{ maxi: kbViewMax }" v-html="kbViewHtml"></div>
    </el-drawer>

    <el-drawer v-model="incViewVisible" size="620px" :close-on-press-escape="true">
      <template #header>
        <div class="kb-dialog-head">
          <span class="kb-dialog-title">{{ incView?.title || '故障详情' }}</span>
          <span class="badge" :class="levelCls(incView?.level)">{{ incView?.level || '—' }}</span>
          <span class="badge" :class="incidentCls(incView?.status)">{{ incidentLabel(incView?.status) }}</span>
        </div>
      </template>
      <div v-if="incView" v-loading="incViewLoading" class="inc-drawer-body">
        <div class="info-grid mb">
          <div><div class="k">故障编号</div><div class="v">{{ incView.incident_no || '—' }}</div></div>
          <div><div class="k">责任人</div><div class="v">{{ incOwnerNames }}</div></div>
          <div><div class="k">归类</div><div class="v">{{ meta.dictLabel('incident_category', incView.category) || '—' }}</div></div>
          <div><div class="k">部署环境</div><div class="v">{{ meta.envLabel(incView.env_code) || incView.env_code || '—' }}</div></div>
          <div><div class="k">影响范围</div><div class="v"><span :class="{ nil: !incView.scope }">{{ incView.scope || '—' }}</span></div></div>
          <div><div class="k">创建时间</div><div class="v">{{ fmtTime(incView.created_at) }}</div></div>
          <div><div class="k">关闭时间</div><div class="v"><span :class="{ nil: !incView.closed_at }">{{ fmtTime(incView.closed_at) || '—' }}</span></div></div>
        </div>
        <div v-if="(incView.tags || []).length" class="inc-tags-row">
          <span class="k" style="margin-right: 8px">标签</span>
          <span v-for="t in incView.tags" :key="t" class="tag">{{ t }}</span>
        </div>
        <div class="inc-sec-title">现象描述</div>
        <div class="inc-desc"><span :class="{ nil: !incView.description }">{{ incView.description || '—' }}</span></div>
        <div class="inc-sec-title">处置记录（{{ incViewTimeline.length }} 条）</div>
        <div v-if="!incViewTimeline.length" class="muted xs">暂无处理记录</div>
        <div v-else class="timeline">
          <div v-for="item in incViewTimeline" :key="item.id" class="tl-item" :class="{ accent: item.event_type === 'note' }">
            <div class="tl-head">
              <span class="tl-text">{{ item.event_type === 'note' ? '处理记录' : item.event_type === 'handover' ? '转派' : item.event_type === 'owner_sync' ? '责任人调整' : item.event_type }}</span>
              <span class="tl-time">{{ fmtTime(item.created_at) }}</span>
            </div>
            <div v-if="item.content" class="tl-text">{{ item.content }}</div>
            <div class="muted xs">操作人：{{ item.actor_name || '—' }}</div>
          </div>
        </div>
      </div>
      <template #footer>
        <button class="btn" @click="incViewVisible = false">关闭</button>
        <button class="btn primary" @click="$router.push(`/incidents/${incView?.id}`)">进入完整详情页</button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { incidentApi, taskApi, knowledgeApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { ROLE_LABEL, fmtTime } from '@/utils/format'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const route = useRoute()
const router = useRouter()
const taskId = route.params.id as string
const auth = useAuthStore()
const meta = useMetaStore()

const detail = ref<any>(null)
const recommendations = ref<any[]>([])
const linkedIncidents = ref<any[]>([])
const incidentVisible = ref(false)
const incidentMode = ref<'item' | 'standalone'>('item')
const handoverVisible = ref(false)
const saving = ref(false)
const currentItem = ref<any>(null)
const incidentForm = reactive<any>({ title: '', level: 'P3', category: '', project_id: '', env_code: 'prod', scope: '', tags: [], description: '' })
const handoverForm = reactive({ to_user_id: '', reason: '' })

const task = computed(() => detail.value?.task || {})
const items = computed<any[]>(() => detail.value?.items || [])
const progress = computed(() => task.value.progress || { done: 0, total: 0 })
const progressPct = computed(() => {
  const total = progress.value.total || 0
  return total ? Math.round(((progress.value.done || 0) / total) * 100) : 0
})
const canEdit = computed(
  () =>
    task.value.status !== 'done' &&
    task.value.status !== 'cancelled' &&
    (auth.isManager ||
      task.value.assignee?.id === auth.user?.id ||
      (task.value.executors || []).some((e: any) => e.id === auth.user?.id))
)
const envLabel = computed(() => meta.envLabel(task.value.env_code) || task.value.env_code || '—')
const activeUsers = computed(() => meta.users.filter((u) => u.status !== 'disabled'))
const handoverCandidates = computed(() =>
  activeUsers.value.filter((u) => u.id !== task.value.assignee?.id)
)
const footerHint = computed(() => {
  if (canEdit.value) {
    return `完成条件：${items.value.length} 个检查项全部标记为正常或异常${
      items.value.some((i) => i.abnormal) ? '，异常项需关联故障单' : ''
    }`
  }
  return task.value.status === 'cancelled' ? '任务已取消，记录不可修改' : '任务已关闭，记录不可修改'
})

// 所有检查项均已处置（标记结果）且异常项已登记故障单后，才允许关单
const canComplete = computed(() => {
  if (!canEdit.value || !items.value.length) return false
  return items.value.every((i) => i.done) && items.value.every((i) => !i.abnormal || Boolean(i.incident_id))
})

const taskLabel = computed(() => {
  if (task.value.status === 'cancelled') return '已取消'
  if (task.value.status === 'done') return '已完成'
  return (progress.value.done || 0) > 0 ? '执行中' : '待执行'
})
const taskCls = computed(() => {
  if (task.value.status === 'cancelled') return 'gray'
  if (task.value.status === 'done') return 'green'
  return (progress.value.done || 0) > 0 ? 'blue' : 'gray'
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

// 故障登记的标签候选：取本页推荐知识已有的标签
const kbTagOptions = computed(() => {
  const set = new Set<string>()
  for (const rec of [...projectKnowledge.value, ...items.value.flatMap((i: any) => knowledgeForItem(i))]) {
    for (const t of rec.article?.tags || []) set.add(t)
  }
  return Array.from(set)
})

const incidentEnvOptions = computed(() => {
  const p: any = incidentForm.project_id ? meta.project(incidentForm.project_id) : null
  const list: string[] = p?.env_codes || []
  if (incidentForm.env_code && !list.includes(incidentForm.env_code)) return [...list, incidentForm.env_code]
  return list
})

const projectKnowledge = computed(() =>
  recommendations.value.filter((rec) => !rec.article?.template_item_id).slice(0, 8)
)

const incidentMap = computed(() => {
  const map: Record<string, any> = {}
  linkedIncidents.value.forEach((i: any) => (map[String(i.id)] = i))
  return map
})

function weekdayCN(date?: string) {
  if (!date) return ''
  const day = new Date(`${date}T00:00:00`).getDay()
  return ['周日', '周一', '周二', '周三', '周四', '周五', '周六'][day] || ''
}

const KB_TYPES: Record<string, string> = { project: '项目知识', incident: '故障知识', inspection: '巡检知识' }
// 与知识库页面一致的类型配色
const KB_TYPE_CLS: Record<string, string> = { project: 'purple', incident: 'red', inspection: 'blue' }
// 知识编号：KB-0001（按 ID 四位补零）
const kbNo = (id: any) => `KB-${String(id || '').padStart(4, '0')}`
function kbTypeLabel(article: any) {
  return KB_TYPES[article?.article_type] || article?.type_name || article?.article_type || '知识'
}
function kbTypeCls(article: any) {
  return KB_TYPE_CLS[article?.article_type] || 'gray'
}

// 知识弹窗预览：markdown 渲染，支持最大化（ESC 还原）
const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
const kbView = ref<any>(null)
const kbViewVisible = ref(false)
const kbViewMax = ref(false)
const kbViewHtml = computed(() => DOMPurify.sanitize(md.render(kbView.value?.content || '')))
function toggleKbMax() {
  kbViewMax.value = !kbViewMax.value
  if (kbViewMax.value) {
    ElMessage({ message: '已加宽，按 ESC 键可还原', type: 'info', duration: 2500 })
  }
}
async function openKbView(article: any) {
  kbView.value = article
  kbViewMax.value = false
  kbViewVisible.value = true
  // 推荐接口返回轻量行不含正文，按需拉取详情
  try {
    const det: any = await knowledgeApi.detail(article.id)
    const full = det?.article || det
    if (kbView.value && String(kbView.value.id) === String(full?.id)) {
      kbView.value = { ...kbView.value, content: full?.content || '' }
    }
  } catch {
    // 请求失败时保留列表行已有信息
  }
}
// 最大化状态下 ESC 还原窗口（而不是关闭抽屉）
function onKbGlobalKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && kbViewVisible.value && kbViewMax.value) {
    e.stopPropagation()
    kbViewMax.value = false
  }
}
onMounted(() => window.addEventListener('keydown', onKbGlobalKey, true))
onUnmounted(() => window.removeEventListener('keydown', onKbGlobalKey, true))

// 关联故障单抽屉
const incView = ref<any>(null)
const incViewTimeline = ref<any[]>([])
// 全部责任人（自动指派可能有当班人/顶班人多人）
const incOwnerNames = computed(() => {
  const inc = incView.value || {}
  const list = (inc.owners || []).map((o: any) => o.name).filter(Boolean)
  if (!list.length && inc.owner?.name) list.push(inc.owner.name)
  return list.join('、') || '—'
})
const incViewVisible = ref(false)
const incViewLoading = ref(false)
async function openIncView(row: any) {
  incViewVisible.value = true
  incViewLoading.value = true
  incView.value = row
  incViewTimeline.value = []
  try {
    const res: any = await incidentApi.detail(row.id)
    incView.value = res?.incident || row
    incViewTimeline.value = res?.timeline || []
  } catch {
    // 请求失败时保留列表行已有信息
  } finally {
    incViewLoading.value = false
  }
}

function itemIncident(row: any) {
  return row.incident_id ? incidentMap.value[String(row.incident_id)] || null : null
}

function knowledgeForItem(row: any) {
  const title = String(row.title || '')
  return recommendations.value
    .filter((rec) => {
      const article = rec.article || {}
      if (article.template_item_id && row.source_item_id) {
        return String(article.template_item_id) === String(row.source_item_id)
      }
      const at = String(article.title || '')
      const hay = `${at} ${article.tags || ''}`
      return Boolean(at && title && (hay.includes(title) || title.includes(at)))
    })
    .slice(0, 3)
}

async function load() {
  detail.value = await taskApi.detail(taskId)
  syncPendingSel()
  try {
    recommendations.value = (await taskApi.knowledge(taskId)) || []
  } catch {
    recommendations.value = []
  }
  await loadLinkedIncidents()
}

async function loadLinkedIncidents() {
  try {
    const res = await incidentApi.list({
      source_task_id: taskId,
      all: true,
      with_stats: false
    })
    linkedIncidents.value = res.list || []
  } catch {
    linkedIncidents.value = []
  }
}

// 检查项选择暂存：单选仅本地暂存（不提交），保存/登记故障单后才生效
const pendingSel = reactive<Record<string, string>>({})
function committedSel(row: any): string {
  if (row.abnormal) return 'abnormal'
  return row.done ? 'normal' : ''
}
function selOf(row: any): string {
  return pendingSel[row.id] ?? committedSel(row)
}
function committedLabel(row: any) {
  return row.abnormal ? '异常' : row.done ? '正常' : '未检查'
}
function committedCls(row: any) {
  return row.abnormal ? 'red' : row.done ? 'green' : 'gray'
}
function onSelectChange(row: any, e: Event) {
  const val = (e.target as HTMLInputElement).value
  if (val === committedSel(row)) delete pendingSel[row.id]
  else pendingSel[row.id] = val
}
function clearPending(row: any) {
  delete pendingSel[row.id]
}
function syncPendingSel() {
  for (const id of Object.keys(pendingSel)) {
    const row = items.value.find((i) => String(i.id) === id)
    if (!row || committedSel(row) === pendingSel[id]) delete pendingSel[id]
  }
}
async function saveNormal(row: any) {
  if (!canEdit.value) return
  if (row.incident_id) {
    ElMessage.warning('该检查项已关联故障单，请先取消异常')
    return
  }
  try {
    await taskApi.updateItem(taskId, row.id, {
      item_id: row.id,
      abnormal: false,
      result: row.result || '正常'
    })
    ElMessage.success('已保存为正常')
    delete pendingSel[row.id]
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function cancelAbnormal(row: any) {
  const linked = Boolean(row.incident_id)
  const ok = await ElMessageBox.confirm(
    linked
      ? '将取消异常并删除关联的故障单及其处置记录（不可恢复），该检查项将回到未提交状态。确认取消异常？'
      : '取消后该检查项将回到未提交（未检查）状态。确认取消异常？',
    '取消异常',
    { type: 'warning', confirmButtonText: '确认取消', cancelButtonText: '再想想' }
  )
    .then(() => true)
    .catch(() => false)
  if (!ok) return
  try {
    if (linked) {
      await taskApi.unlinkIncident(taskId, row.id)
    } else {
      await taskApi.resetItem(taskId, row.id)
    }
    ElMessage.success(linked ? '已取消异常，关联故障单已删除' : '已取消异常标记')
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function resetCommit(row: any) {
  const ok = await ElMessageBox.confirm(
    '撤销后该检查项将回到未检查状态，可重新提交。确认撤销提交？',
    '撤销提交',
    { type: 'warning', confirmButtonText: '确认撤销', cancelButtonText: '再想想' }
  )
    .then(() => true)
    .catch(() => false)
  if (!ok) return
  try {
    await taskApi.resetItem(taskId, row.id)
    ElMessage.success('已撤销提交')
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function openIncidentForItem(row: any) {
  await meta.load()
  incidentMode.value = 'item'
  currentItem.value = row
  incidentForm.title = `${task.value.title} - ${row.title} 异常`
  incidentForm.level = 'P3'
  incidentForm.category = meta.dictItems('incident_category')[0]?.code || ''
  incidentForm.project_id = task.value.project_id || ''
  incidentForm.env_code = task.value.env_code || 'prod'
  incidentForm.scope = ''
  incidentForm.tags = []
  incidentForm.description = `来源任务：${task.value.title}（${task.value.task_date}，${
    task.value.assignee?.name || '—'
  }）\n检查项：${row.title}\n检查结果：${row.result || '—'}`
  incidentVisible.value = true
}

function onIncidentProjectChange() {
  if (incidentMode.value !== 'standalone') return
  const p: any = incidentForm.project_id ? meta.project(incidentForm.project_id) : null
  incidentForm.env_code = (p?.env_codes || [])[0] || ''
}

async function openStandaloneIncident() {
  await meta.load()
  incidentMode.value = 'standalone'
  currentItem.value = null
  incidentForm.title = ''
  incidentForm.level = 'P3'
  incidentForm.category = meta.dictItems('incident_category')[0]?.code || ''
  incidentForm.project_id = task.value.project_id || ''
  incidentForm.env_code = task.value.env_code || 'prod'
  incidentForm.scope = ''
  incidentForm.description = ''
  incidentVisible.value = true
}

async function submitIncident() {
  if (!incidentForm.title.trim()) {
    ElMessage.warning('请填写故障标题')
    return
  }
  if (!incidentForm.category) {
    ElMessage.warning('请选择故障归类')
    return
  }
  saving.value = true
  try {
    if (incidentMode.value === 'item') {
      const row = currentItem.value
      if (!row) return
      if (!row.done || !row.abnormal) {
        await taskApi.updateItem(taskId, row.id, {
          item_id: row.id,
          abnormal: true,
          result: row.result || '异常'
        })
      }
      await taskApi.createIncident(taskId, row.id, {
        title: incidentForm.title,
        level: incidentForm.level,
        category: incidentForm.category,
        scope: incidentForm.scope,
        tags: incidentForm.tags,
        description: incidentForm.description
      })
      ElMessage.success('故障已登记并关联检查项')
      incidentVisible.value = false
      await load()
    } else {
      const res = await incidentApi.create({ ...incidentForm })
      ElMessage.success('故障单已创建')
      incidentVisible.value = false
      router.push(`/incidents/${res.id}`)
    }
  } catch {
    // 接口错误已由请求层提示
  } finally {
    saving.value = false
  }
}

async function completeTask() {
  const missing = items.value.filter((i) => i.required && !i.done).length
  const noIncident = items.value.filter((i) => i.abnormal && !i.incident_id).length
  if (missing || noIncident) {
    await ElMessageBox.alert(
      `当前还有 ${missing} 个检查项未完成${
        noIncident ? `、${noIncident} 个异常项未转故障单` : ''
      }，系统将拒绝关单。`,
      '完成任务并关单',
      { type: 'warning', confirmButtonText: '知道了' }
    ).catch(() => undefined)
    return
  }
  const ok = await ElMessageBox.confirm(
    `确认 ${items.value.length} 个检查项均已完成？关单后记录不可修改。`,
    '完成任务并关单',
    { type: 'warning', confirmButtonText: '确认关单', cancelButtonText: '再想想' }
  )
    .then(() => true)
    .catch(() => false)
  if (!ok) return
  try {
    await taskApi.complete(taskId)
    ElMessage.success('任务已关单')
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function cancelTask() {
  const res = await ElMessageBox.prompt(
    `任务：${task.value.title}（${task.value.task_date}）\n取消后任务不再计入完成率与漏检统计，且不能恢复；周期巡检任务被取消后不会重新生成。请填写取消原因。`,
    '取消任务',
    {
      inputType: 'textarea',
      inputPlaceholder: '例如：设备已停用，本次巡检不再需要执行',
      inputValidator: (v) => Boolean(v && v.trim()) || '取消原因不能为空',
      confirmButtonText: '确认取消任务',
      cancelButtonText: '再想想'
    }
  ).catch(() => null)
  const value = (res as any)?.value
  if (!value) return
  try {
    await taskApi.cancel(taskId, value)
    ElMessage.success('任务已取消')
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

function openHandover() {
  handoverForm.to_user_id = handoverCandidates.value[0]?.id || ''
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
    await taskApi.handover(taskId, { ...handoverForm })
    ElMessage.success('任务已转派')
    handoverVisible.value = false
    await load()
  } catch {
    // 接口错误已由请求层提示
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
/* 项目相关知识：表头 + 列表（编号/标题/类型/标签/最近更新/作者），标题点击弹窗预览 */
.kb-ref-list {
  padding: 0 14px;
}
/* 覆盖原型样式：行内边距与表头保持一致，保证列对齐 */
.kb-ref-list .kb-ref {
  padding: 8px 0;
}
.kb-thead {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr) 88px 220px 150px 90px;
  gap: 10px;
  padding: 9px 0 7px;
  border-bottom: 1px solid #e5e7eb;
  font-size: 11.5px;
  color: #64748b;
}
.kb-thead span:last-child {
  text-align: right;
}
.kb-ref-head {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr) 88px 220px 150px 90px;
  gap: 10px;
  align-items: center;
}
.kb-no {
  color: #94a3b8;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.kb-ref-title {
  font-weight: 600;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kb-ref-link {
  cursor: pointer;
  color: #1f2937;
}
.kb-ref-link:hover {
  color: #2563eb;
  text-decoration: underline;
}
/* 检查项暂存操作区：输入框与按钮同行，保留必要间隙 */
.ci-pending {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  margin-bottom: 4px;
  flex-wrap: wrap;
}
.ci-pending .spacer {
  display: none;
}
.ci-pending .tk-result {
  flex: 0 1 360px;
  min-width: 200px;
}
.check-item {
  margin-bottom: 6px;
}
.kb-max-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  background: transparent;
  /* 与抽屉关闭按钮一致：继承标题文字色 */
  color: #1f2937;
}
.kb-max-btn:hover {
  color: #2563eb;
  background: transparent;
}
.kb-max-btn:focus,
.kb-max-btn:focus-visible {
  outline: none;
}
.kb-max-btn .el-icon {
  font-size: 16px;
}
.kb-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}
.kb-tags .tag {
  margin: 0;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.kb-updated {
  font-size: 12px;
  color: #64748b;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.kb-author {
  font-size: 12px;
  color: #475569;
  text-align: right;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.kb-nil {
  color: #cbd5e1;
}
.kb-dialog-head {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
  margin-right: 6px;
}
.kb-dialog-title {
  font-size: 15px;
  font-weight: 600;
  color: #1f2937;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kb-dialog-body {
  max-height: 100%;
  overflow-y: auto;
}
.kb-dialog-body.maxi {
  max-height: 100%;
}
/* 关联故障单抽屉 */
.inc-drawer-body {
  padding: 0 4px;
}
.inc-sec-title {
  font-size: 13px;
  font-weight: 600;
  color: #1f2937;
  margin: 14px 0 8px;
  padding-left: 8px;
  border-left: 3px solid #2563eb;
}
.inc-desc {
  font-size: 12.5px;
  color: #475569;
  line-height: 1.7;
  white-space: pre-wrap;
  background: #f8fafc;
  border: 1px solid #eef1f4;
  border-radius: 6px;
  padding: 10px 12px;
}
.inc-tags-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin: 4px 0 10px;
}
.inc-tags-row .k {
  font-size: 12px;
  color: #64748b;
}
</style>
