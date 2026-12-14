<template>
  <div class="page" v-if="detail" v-loading="loading">
    <div class="row mb">
      <a class="btn-link" @click="backToList">{{ $t('incidents.backToList') }}</a>
    </div>

    <div class="card">
      <div class="card-head incident-head">
        <div class="detail-head-main">
          <div class="detail-title">
            <span class="badge" :class="levelCls(incident.level)">{{ incident.level }}</span>
            <span style="margin: 0 6px">{{ incident.title }}</span>
            <span class="badge" :class="incidentCls(incident.status)">{{ incidentLabel(incident.status) }}</span>
          </div>
          <div class="detail-meta">
            <span class="mono meta-no">{{ incident.incident_no }}</span>
            <div class="meta-grid">
              <div class="meta-item"><span class="meta-k">{{ $t('incidents.meta.reporter') }}</span><span class="meta-v"><span :class="{ nil: (incident.reporter?.name || '—') === '—' }">{{ incident.reporter?.name || '—' }}</span> · {{ fmtTime(incident.created_at) }}</span></div>
              <div class="meta-item"><span class="meta-k">{{ $t('incidents.meta.owner') }}</span><span class="meta-v"><span :class="{ nil: ownerNames === '—' }">{{ ownerNames }}</span></span></div>
              <div class="meta-item"><span class="meta-k">{{ $t('incidents.meta.response') }}</span><span class="meta-v">{{ responseText }}</span></div>
              <div class="meta-item"><span class="meta-k">{{ incident.closed_at ? $t('incidents.meta.elapsed') : $t('incidents.meta.duration') }}</span><span class="meta-v">{{ durationText }}</span></div>
              <div class="meta-item">
                <span class="meta-k">{{ $t('incidents.meta.project') }}</span>
                <span class="meta-v">
                  <span v-if="incident.project_name" class="badge blue">{{ incident.project_name }}</span>
                  <span v-else class="muted">{{ $t('incidents.noProject') }}</span>
                </span>
              </div>
              <div class="meta-item">
                <span class="meta-k">{{ $t('incidents.meta.env') }}</span>
                <span class="meta-v">
                  <span v-if="incident.env_code" class="badge gray">{{ envLabel }}</span>
                  <span v-else class="muted">{{ $t('incidents.noEnv') }}</span>
                </span>
              </div>
              <div class="meta-item"><span class="meta-k">{{ $t('incidents.meta.category') }}</span><span class="meta-v">{{ categoryLabel }}</span></div>
              <div v-if="incident.attribution" class="meta-item">
                <span class="meta-k">{{ $t('incidents.meta.attribution') }}</span>
                <span class="meta-v">{{ attributionLabel }}
                  <span v-if="incident.ops_responsible" class="badge red">{{ $t('incidents.opsResponsible') }}</span>
                </span>
              </div>
              <div v-else class="meta-item">
                <span class="meta-k">{{ $t('incidents.meta.attribution') }}</span>
                <span class="meta-v muted">—</span>
              </div>
            </div>
          </div>
        </div>
        <div class="row wrap">
          <template v-if="!isClosed">
            <button v-if="canHandle" class="btn sm" @click="openNote()">{{ $t('incidents.action.addFollowup') }}</button>
            <button v-if="canHandover" class="btn sm" @click="openHandover">{{ $t('incidents.action.reassign') }}</button>
            <button v-if="canHandle" class="btn sm primary" @click="openClose">{{ $t('incidents.action.close') }}</button>
          </template>
          <template v-else>
            <button v-if="auth.isManager" class="btn sm" @click="openAttribution">{{ $t('incidents.action.editAttribution') }}</button>
            <button v-if="auth.isManager" class="btn sm" @click="reopen">{{ $t('incidents.action.reopen') }}</button>
          </template>
          <button
            class="btn sm"
            :disabled="improvements.length > 0"
            :title="improvements.length ? $t('incidents.action.improvementExists') : ''"
            @click="openImprovement"
          >
            {{ $t('incidents.action.createImprovement') }}
          </button>
        </div>
      </div>

      <div class="card-body incident-overview">
        <div class="info-grid incident-facts">
          <div class="fact-item">
            <div class="k">{{ $t('incidents.info.scope') }}</div>
            <div class="v"><span :class="{ nil: (incident.scope || '—') === '—' }">{{ incident.scope || '—' }}</span></div>
          </div>
          <div class="fact-item">
            <div class="k">{{ $t('incidents.info.source') }}</div>
            <div class="v">
              <a v-if="sourceTask" class="btn-link" @click="router.push(`/tasks/${sourceTask.id}`)">
                {{ $t('incidents.sourceTask', { title: sourceTask.title, date: sourceTask.task_date }) }}
              </a>
              <span v-else>{{ $t('incidents.standalone') }}</span>
            </div>
          </div>
          <div class="fact-item">
            <div class="k">{{ $t('incidents.info.linkedImprovements') }}</div>
            <div class="v">
              <template v-if="improvements.length">
                <template v-for="(m, i) in improvements" :key="m.id">
                  <a class="btn-link" @click="router.push(`/improvements/${m.id}`)">{{ m.improvement_no }}</a>
                  <span v-if="i < improvements.length - 1">{{ $t('incidents.separator') }}</span>
                </template>
              </template>
              <span v-else class="muted">—</span>
            </div>
          </div>
        </div>
        <div class="description-block">
          <div class="description-label">{{ $t('incidents.info.desc') }}</div>
          <div class="description-content" :class="{ nil: !incident.description }">{{ incident.description || '—' }}</div>
        </div>
      </div>
    </div>

    <div v-if="similarIncidents.length" class="card mt">
      <div class="card-head">
        <div>
          <div class="card-title">{{ $t('incidents.similar.title') }} <span class="muted xs">{{ $t('incidents.timeline.count', { count: similarTotal }) }}</span></div>
          <div class="muted xs similar-hint">{{ $t('incidents.similar.hint') }}</div>
        </div>
        <a class="btn-link" @click="openAllSimilar">{{ $t('incidents.similar.viewAll') }}</a>
      </div>
      <div class="card-body tight">
        <el-table
          :data="similarIncidents"
          size="small"
          class="clickable-table"
          @row-click="openSimilar"
        >
          <el-table-column :label="$t('incidents.col.incident')" min-width="280">
            <template #default="{ row }">
              <a class="btn-link similar-title" @click.stop="openSimilar(row)">{{ row.title }}</a>
              <div class="mono muted xs">{{ row.incident_no }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="$t('incidents.col.level')" width="76">
            <template #default="{ row }"><span class="badge" :class="levelCls(row.level)">{{ row.level }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('incidents.col.status')" width="92">
            <template #default="{ row }"><span class="badge" :class="incidentCls(row.status)">{{ incidentLabel(row.status) }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('incidents.col.owner')" min-width="110">
            <template #default="{ row }"><span :class="{ nil: similarOwner(row) === '—' }">{{ similarOwner(row) }}</span></template>
          </el-table-column>
          <el-table-column :label="$t('incidents.meta.attribution')" min-width="170">
            <template #default="{ row }">
              <span>{{ similarAttribution(row) }}</span>
              <span v-if="row.ops_responsible" class="badge red">{{ $t('incidents.opsResponsible') }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('incidents.col.createdAt')" width="145">
            <template #default="{ row }"><span class="muted xs">{{ fmtTime(row.created_at) }}</span></template>
          </el-table-column>
        </el-table>
      </div>
      <div v-if="similarTotal > similarIncidents.length" class="card-foot muted xs">
        {{ $t('incidents.similar.recentFooter', { shown: similarIncidents.length, total: similarTotal }) }}
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('incidents.timeline.title') }}</div>
          <span class="muted xs">{{ $t('incidents.timeline.count', { count: timeline.length }) }}</span>
        </div>
        <div class="card-body">
          <div v-if="!timeline.length" class="empty"><div class="big">▦</div>{{ $t('incidents.timeline.empty') }}</div>
          <div v-else class="timeline">
            <div
              v-for="item in timeline"
              :key="item.id"
              class="tl-item"
              :class="item.event_type === 'create' || item.event_type === 'handover' ? 'accent' : item.event_type === 'close' ? 'ok' : ''"
            >
              <div class="tl-head">
                <span class="strong">{{ item.actor_name || $t('incidents.systemActor') }}</span>
                <span class="tl-time">{{ fmtTime(item.created_at) }}</span>
                <span v-if="item.event_type === 'close'" class="badge green">{{ $t('incidents.timeline.closed') }}</span>
                <span v-else-if="item.event_type === 'create'" class="badge gray">{{ $t('incidents.timeline.created') }}</span>
                <span v-else-if="item.event_type === 'handover'" class="badge purple">{{ $t('incidents.timeline.reassigned') }}</span>
                <span v-else-if="item.event_type === 'owner_sync'" class="badge blue">{{ $t('incidents.timeline.ownerSync') }}</span>
              </div>
              <div class="tl-text">{{ item.content }}</div>
            </div>
          </div>
        </div>
        <div class="card-foot row">
          <template v-if="!isClosed && canHandle">
            <button class="btn sm" @click="openNote()">{{ $t('incidents.action.addFollowup') }}</button>
            <span class="muted xs">{{ $t('incidents.timeline.hint') }}</span>
          </template>
          <span v-else-if="isClosed" class="muted xs">{{ $t('incidents.timeline.archivedHint') }}</span>
          <span v-else class="muted xs">{{ $t('incidents.timeline.readOnlyHint') }}</span>
        </div>
      </div>

      <div class="card" style="margin-top: 0">
        <div class="card-head" style="flex-wrap: wrap; align-items: flex-start">
          <div class="card-title">{{ $t('incidents.kb.title') }} <span class="muted xs">{{ $t('incidents.kb.subtitle') }}</span></div>
          <div class="btn-row">
            <button class="btn sm" @click="createKnowledge">{{ $t('incidents.kb.saveEntry') }}</button>
            <a class="btn-link xs" @click="router.push('/knowledge')">{{ $t('incidents.kb.goKb') }}</a>
          </div>
        </div>
        <div class="card-body tight">
          <div class="kb-ref-list">
            <div v-if="!recommendations.length" class="empty">
              <div class="big">▦</div>{{ $t('incidents.kb.empty') }}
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
        <div class="card-title">{{ $t('incidents.handover.title') }}</div>
        <span class="muted xs">{{ $t('incidents.handover.count', { count: handovers.length }) }}</span>
      </div>
      <div class="card-body tight">
        <el-table :data="handovers" size="small" :show-header="false">
          <el-table-column :label="$t('incidents.handover.colFromTo')" min-width="220">
            <template #default="{ row }">
              <span class="strong"><span :class="{ nil: (row.from_name || '—') === '—' }">{{ row.from_name || '—' }}</span> → <span :class="{ nil: (row.to_name || '—') === '—' }">{{ row.to_name || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('incidents.handover.colTimeActor')" width="240">
            <template #default="{ row }">
              <span class="muted xs">{{ fmtTime(row.created_at) }} · {{ $t('incidents.handover.actorPrefix') }} <span :class="{ nil: (row.actor_name || '—') === '—' }">{{ row.actor_name || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('incidents.handover.colReason')" min-width="220">
            <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.reason || '—') === '—' }">{{ row.reason || '—' }}</span></span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="noteVisible" :title="$t('incidents.note.title')" width="600px">
      <el-form :model="noteForm" label-width="96px">
        <el-form-item :label="$t('incidents.note.content')" required>
          <el-input
            v-model="noteForm.content"
            type="textarea"
            :rows="4"
            :placeholder="$t('incidents.note.contentPh')"
          />
        </el-form-item>
        <el-form-item :label="$t('incidents.note.updateStatus')">
          <el-select v-model="noteForm.status" style="width: 100%">
            <el-option :label="$t('incidents.note.keepStatus')" value="" />
            <el-option :label="$t('status.incident.processing')" value="processing" />
            <el-option :label="$t('status.incident.resolved')" value="resolved" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="noteVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitNote">{{ $t('incidents.note.submit') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="closeVisible" :title="$t('incidents.close.title', { no: incident.incident_no || '' })" width="680px">
      <div style="padding: 8px 10px; background: #fff7f7; border: 1px solid #ffd7d7; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: #b42318">
        {{ $t('incidents.close.notice') }}
      </div>
      <el-form :model="closeForm" label-width="96px">
        <el-form-item :label="$t('incidents.close.reason')" required>
          <el-input v-model="closeForm.reason" type="textarea" :rows="2" :placeholder="$t('incidents.close.reasonPh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.close.actions')" required>
          <el-input
            v-model="closeForm.actions"
            type="textarea"
            :rows="3"
            :placeholder="$t('incidents.close.actionsPh')"
          />
        </el-form-item>
        <el-form-item :label="$t('incidents.close.rootCause')" required>
          <el-input v-model="closeForm.root_cause" type="textarea" :rows="3" :placeholder="$t('incidents.close.rootCausePh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.close.attribution')" required>
          <el-select v-model="closeForm.attribution" :placeholder="$t('incidents.close.attributionPh')" style="width: 100%">
            <el-option v-for="d in attributionOptions" :key="d.code" :label="d.label" :value="d.code" />
          </el-select>
          <div class="muted" style="font-size: 12px">{{ $t('incidents.close.attributionHint') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitClose">{{ $t('incidents.close.submit') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="attributionVisible" :title="$t('incidents.attribution.title', { no: incident.incident_no || '' })" width="560px">
      <div style="padding: 8px 10px; background: #f6f8fc; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: var(--ops-muted)">
        {{ $t('incidents.attribution.notice') }}
      </div>
      <el-form :model="attributionForm" label-width="90px">
        <el-form-item :label="$t('incidents.close.attribution')" required>
          <el-select v-model="attributionForm.attribution" style="width: 100%">
            <el-option v-for="d in attributionOptions" :key="d.code" :label="d.label" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('incidents.attribution.reason')" required>
          <el-input v-model="attributionForm.reason" type="textarea" :rows="3" :placeholder="$t('incidents.attribution.reasonPh')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="attributionVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitAttribution">{{ $t('incidents.attribution.submit') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="handoverVisible" :title="$t('incidents.handoverDlg.title')" width="560px">
      <el-form :model="handoverForm" label-width="90px">
        <el-form-item :label="$t('incidents.handoverDlg.receiver')" required>
          <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%">
            <el-option
              v-for="u in handoverTargets"
              :key="u.id"
              :label="`${u.name}（${u.emp_no}）`"
              :value="u.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('incidents.handoverDlg.reason')" required>
          <el-input v-model="handoverForm.reason" type="textarea" :rows="3" :placeholder="$t('incidents.handoverDlg.reasonPh')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handoverVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitHandover">{{ $t('incidents.handoverDlg.submit') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="improvementVisible" :title="$t('incidents.improvement.title')" width="680px">
      <div style="padding: 8px 10px; background: #f6f8fc; border-radius: 6px; margin-bottom: 12px; font-size: 12px; color: var(--ops-muted)">
        {{ $t('incidents.improvement.source', { no: incident.incident_no, title: incident.title, level: incident.level, status: statusLabel('incident', incident.status) }) }}
      </div>
      <el-form :model="improvementForm" label-width="96px">
        <el-form-item :label="$t('incidents.improvement.problem')" required>
          <el-input v-model="improvementForm.title" :placeholder="$t('incidents.improvement.problemPh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.desc')" required>
          <el-input v-model="improvementForm.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.rootCause')" required>
          <el-input v-model="improvementForm.root_cause" type="textarea" :rows="3" :placeholder="$t('incidents.improvement.rootCausePh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.measure')" required>
          <el-input v-model="improvementForm.measure" type="textarea" :rows="3" :placeholder="$t('incidents.improvement.measurePh')" />
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.project')" required>
          <el-select v-model="improvementForm.project_id" style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.priority')">
          <el-select v-model="improvementForm.priority" style="width: 140px">
            <el-option v-for="p in PRIORITIES" :key="p" :label="priorityLabel(p)" :value="p" />
          </el-select>
          <el-date-picker
            v-model="improvementForm.due_date"
            type="date"
            value-format="YYYY-MM-DD"
            :placeholder="$t('incidents.improvement.duePh')"
            style="margin-left: 8px; width: 180px"
          />
        </el-form-item>
        <el-form-item :label="$t('incidents.improvement.owner')">
          <el-select v-model="improvementForm.owner_id" filterable clearable style="width: 100%">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="improvementVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitImprovement">{{ $t('incidents.improvement.submit') }}</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="kbVisible" size="680px">
      <template #header>
        <div class="kb-drawer-head">
          <span class="kb-drawer-title">{{ kbArticle?.title || $t('incidents.kb.detailTitle') }}</span>
          <span class="badge gray">{{ kbTypeLabel(kbArticle?.article_type) }}</span>
        </div>
      </template>
      <div v-loading="kbLoading" class="kb-drawer-body">
        <div class="muted" style="font-size: 12px; margin-bottom: 10px">
          <span v-if="kbArticle?.category_name">{{ $t('incidents.kb.category', { name: kbArticle.category_name }) }}</span>
          <span v-if="kbArticle?.project_name"><template v-if="kbArticle?.category_name"> · </template>{{ $t('incidents.kb.project', { name: kbArticle.project_name }) }}</span>
          <span> · {{ $t('incidents.kb.updated', { time: fmtTime(kbArticle?.updated_at) }) }}</span>
          <a class="btn-link xs" style="margin-left: 10px" @click="openKbDetail">{{ $t('incidents.kb.openFull') }}</a>
        </div>
        <div v-if="kbArticle?.content" class="kb-content md-body" v-html="kbContentHtml"></div>
        <div v-else style="line-height: 1.8; font-size: 13px">{{ $t('incidents.kb.noContent') }}</div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { improvementApi, incidentApi, knowledgeApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { fmtTime, addDays, today, priorityLabel, statusLabel } from '@/utils/format'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const route = useRoute()
const router = useRouter()
const incidentId = computed(() => route.params.id as string)
const listReturnPath = computed(() => {
  const target = route.query.return_to
  if (typeof target !== 'string' || (target !== '/incidents' && !target.startsWith('/incidents?'))) {
    return '/incidents'
  }
  return target
})
const backToList = () => router.push(listReturnPath.value)
const auth = useAuthStore()
const meta = useMetaStore()
const { t } = useI18n()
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

// 抽屉中的知识正文走 Markdown 渲染，与知识库详情页保持一致
const kbMd = new MarkdownIt({ html: false, linkify: true, breaks: true })
const kbContentHtml = computed(() => DOMPurify.sanitize(kbMd.render(kbArticle.value?.content || '')))

const incident = computed(() => detail.value?.incident || {})
const timeline = computed(() => detail.value?.timeline || [])
const similarIncidents = computed(() => detail.value?.similar_incidents || [])
const similarTotal = computed(() => Number(detail.value?.similar_total || 0))
const handovers = computed(() => timeline.value.filter((t: any) => t.event_type === 'handover'))
const isClosed = computed(() => incident.value.status === 'closed')
const isOwner = computed(() => {
  const uid = auth.user?.id
  if (!uid) return false
  if (String(incident.value.owner?.id || '') === String(uid)) return true
  return Array.isArray(incident.value.owners) && incident.value.owners.some((u: any) => String(u.id) === String(uid))
})
const canHandle = computed(() => Boolean(auth.isManager || (!isClosed.value && isOwner.value)))
const canHandover = computed(() => canHandle.value)

const LEVEL_CLS: Record<string, string> = { P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' }
const levelCls = (level?: string) => LEVEL_CLS[level || ''] || 'gray'

// 故障状态文案统一走 status.incident.*，这里只保留颜色语义
const INCIDENT_STATUS_CLS: Record<string, string> = {
  open: 'gray',
  processing: 'blue',
  resolved: 'purple',
  closed: 'green'
}
const incidentLabel = (st?: string) => statusLabel('incident', st)
const incidentCls = (st?: string) => INCIDENT_STATUS_CLS[st || ''] || 'gray'

const envLabel = computed(() => meta.envLabel(incident.value.env_code) || '—')
const categoryLabel = computed(
  () => incident.value.category_name || meta.dictLabel('incident_category', incident.value.category) || t('incidents.uncategorized')
)
const attributionLabel = computed(
  () => incident.value.attribution_name || meta.dictLabel('attribution', incident.value.attribution) || t('incidents.unattributed')
)

function similarOwner(row: any) {
  const names = (row.owners || []).map((u: any) => u.name).filter(Boolean)
  if (!names.length && row.owner?.name) names.push(row.owner.name)
  return names.length ? names.join(t('incidents.separator')) : '—'
}

function similarAttribution(row: any) {
  return row.attribution_name || meta.dictLabel('attribution', row.attribution) || t('incidents.unattributed')
}

function openSimilar(row: any) {
  if (!row?.id) return
  router.push({ path: `/incidents/${row.id}`, query: { return_to: listReturnPath.value } })
}

function openAllSimilar() {
  const query: Record<string, string> = { status: 'all' }
  if (incident.value.category) query.category = incident.value.category
  else query.no_category = 'true'
  if (incident.value.project_id) query.project_id = String(incident.value.project_id)
  else query.no_project = 'true'
  router.push({ path: '/incidents', query })
}

const attributionOptions = computed(() =>
  meta.dictItems('attribution').map((d) => {
    let ops = false
    try {
      ops = Boolean(JSON.parse((d as any).extra || '{}').ops_responsible)
    } catch {
      ops = false
    }
    return { code: d.code, label: d.name + (ops ? t('incidents.opsResponsibleSuffix') : '') }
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

// 知识类型文案走 incidents.kb.type.*，未知类型回退为原值
const kbTypeLabel = (s?: string) => {
  if (!s) return t('incidents.kb.typeFallback')
  const key = `incidents.kb.type.${s}`
  const text = t(key)
  return text === key ? s : text
}

// 改进项优先级候选，与 status.priority.* 对应
const PRIORITIES = ['high', 'medium', 'low']

function excerpt(text?: string) {
  const now = String(text || '').replace(/\s+/g, ' ')
  return now.length > 130 ? now.slice(0, 130) : now
}

function fmtDuration(ms: number) {
  const mins = Math.max(0, Math.floor(ms / 60000))
  if (mins < 60) return t('incidents.duration.minutes', { v: mins })
  const hours = Math.floor(mins / 60)
  const rest = mins % 60
  if (hours < 24) return rest ? t('incidents.duration.hoursMin', { h: hours, m: rest }) : t('incidents.duration.hours', { v: hours })
  const days = Math.floor(hours / 24)
  return t('incidents.duration.daysHours', { d: days, h: hours % 24 })
}

const responseText = computed(() => {
  const inc = incident.value
  if (inc.response_minutes !== null && inc.response_minutes !== undefined) {
    const v = inc.response_minutes
    if (v < 60) return t('incidents.duration.minutes', { v })
    return t('incidents.duration.hoursMin', { h: Math.floor(v / 60), m: v % 60 })
  }
  if (inc.first_response_at && inc.created_at) {
    return fmtDuration(new Date(inc.first_response_at).getTime() - new Date(inc.created_at).getTime())
  }
  return t('incidents.noResponse')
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
  return list.join(t('incidents.separator')) || '—'
})

async function load() {
  // 字典懒加载设计下本页不会自动拉取，环境/归类等中文标签依赖字典数据
  await meta.load()
  loading.value = true
  try {
    const res = await incidentApi.detail(incidentId.value)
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
      const imps = await improvementApi.list({ all: true, source_incident_id: incidentId.value, with_stats: false })
      improvements.value = imps?.list || []
    } catch {
      improvements.value = []
    }
    recommendations.value = (await knowledgeApi.recommend({ incident_id: incidentId.value })) || []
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
    ElMessage.warning(t('incidents.note.msgContentRequired'))
    return
  }
  saving.value = true
  try {
    await incidentApi.note(incidentId.value, { content: noteForm.content, status: noteForm.status })
    ElMessage.success(t('incidents.note.msgRecorded'))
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
    ElMessage.warning(t('incidents.close.msgReasonRequired'))
    return
  }
  if (!closeForm.actions.trim()) {
    ElMessage.warning(t('incidents.close.msgActionsRequired'))
    return
  }
  if (!closeForm.root_cause.trim()) {
    ElMessage.warning(t('incidents.close.msgRootCauseRequired'))
    return
  }
  if (!closeForm.attribution) {
    ElMessage.warning(t('incidents.close.msgAttributionRequired'))
    return
  }
  saving.value = true
  try {
    await incidentApi.close(incidentId.value, { ...closeForm })
    ElMessage.success(t('incidents.close.msgClosed'))
    closeVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function reopen() {
  const { value } = await ElMessageBox.prompt(t('incidents.reopen.message'), t('incidents.action.reopen'), {
    inputPlaceholder: t('incidents.reopen.placeholder'),
    inputValidator: (v) => Boolean(v && v.trim()) || t('incidents.reopen.validator')
  })
  await incidentApi.reopen(incidentId.value, value)
  ElMessage.success(t('incidents.reopen.msgReopened'))
  await load()
}

function openAttribution() {
  attributionForm.attribution = incident.value.attribution || ''
  attributionForm.reason = ''
  attributionVisible.value = true
}

async function submitAttribution() {
  if (!attributionForm.attribution) {
    ElMessage.warning(t('incidents.attribution.msgAttributionRequired'))
    return
  }
  if (!attributionForm.reason.trim()) {
    ElMessage.warning(t('incidents.attribution.msgReasonRequired'))
    return
  }
  saving.value = true
  try {
    await incidentApi.attribution(incidentId.value, { ...attributionForm })
    ElMessage.success(t('incidents.attribution.msgUpdated'))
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
    ElMessage.warning(t('incidents.handoverDlg.msgReceiverRequired'))
    return
  }
  if (!handoverForm.reason.trim()) {
    ElMessage.warning(t('incidents.handoverDlg.msgReasonRequired'))
    return
  }
  saving.value = true
  try {
    await incidentApi.handover(incidentId.value, { ...handoverForm })
    ElMessage.success(t('incidents.handoverDlg.msgReassigned'))
    handoverVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function openImprovement() {
  Object.assign(improvementForm, {
    title: t('incidents.improvement.autoTitle', { no: incident.value.incident_no, title: incident.value.title }),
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
    ElMessage.warning(t('incidents.improvement.msgFieldsRequired'))
    return
  }
  if (!improvementForm.project_id) {
    ElMessage.warning(t('incidents.improvement.msgProjectRequired'))
    return
  }
  if (!improvementForm.due_date) {
    ElMessage.warning(t('incidents.improvement.msgDueRequired'))
    return
  }
  saving.value = true
  try {
    const res = await incidentApi.improvement(incidentId.value, { ...improvementForm })
    ElMessage.success(t('incidents.improvement.msgCreated'))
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
watch(incidentId, (value, oldValue) => {
  if (value && value !== oldValue) load()
})
</script>

<style scoped>
/* 详情头部：标题与操作区分列，元信息采用上标签、下值的紧凑网格 */
.incident-head {
  align-items: flex-start;
  gap: 16px 24px;
}
.detail-head-main {
  flex: 1 1 680px;
  min-width: 0;
}
.incident-head :deep(.detail-title) {
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.incident-head :deep(.detail-title > span:nth-child(2)) {
  min-width: 0;
}
.meta-no {
  display: inline-block;
  color: #64748b;
  font-size: 12px;
  margin-bottom: 10px;
}
.incident-head :deep(.detail-meta) {
  display: block;
  margin-top: 6px;
}
.meta-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px 20px;
  width: 100%;
}
.meta-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  min-width: 0;
}
.meta-k {
  color: #94a3b8;
  font-size: 11.5px;
  line-height: 1.35;
  white-space: nowrap;
}
.meta-v {
  color: #334155;
  min-width: 0;
  max-width: 100%;
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 6px;
  font-size: 12.5px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.meta-v :deep(.badge) {
  font-weight: 500;
}
.incident-overview {
  padding: 16px 18px 18px;
}
.incident-facts {
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px 12px;
}
.fact-item {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid #edf1f5;
  border-radius: 6px;
  background: #fafbfc;
}
.fact-item .k {
  margin-bottom: 5px;
  font-size: 11.5px;
  line-height: 1.4;
}
.fact-item .v {
  color: #334155;
  font-size: 12.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.fact-item .v > span {
  overflow-wrap: anywhere;
}
.similar-hint {
  margin-top: 3px;
}
.similar-title {
  font-weight: 600;
}
:deep(.clickable-table tbody tr) {
  cursor: pointer;
}
.description-block {
  margin-top: 14px;
  padding: 12px 14px;
  border-left: 3px solid #dbeafe;
  border-radius: 0 6px 6px 0;
  background: #f8fafc;
}
.description-label {
  margin-bottom: 6px;
  color: #64748b;
  font-size: 11.5px;
  font-weight: 500;
}
.description-content {
  color: #334155;
  font-size: 13px;
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
@media (max-width: 1280px) {
  .meta-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .incident-facts { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 860px) {
  .meta-grid,
  .incident-facts { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 560px) {
  .meta-grid,
  .incident-facts { grid-template-columns: minmax(0, 1fr); }
  .incident-overview { padding: 12px; }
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
