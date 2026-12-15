<template>
  <div class="page">
    <div v-if="!detail" class="card"><div class="card-body"><div class="empty"><div class="big">▦</div>{{ $t('tasks.notFound') }}</div></div></div>

    <template v-else>
      <div class="row mb">
        <a class="btn-link" @click="backToList">{{ $t('tasks.backToList') }}</a>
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
              <span>{{ isOperation ? $t('tasks.kindOperationFull') : task.kind === 'plan' ? $t('tasks.kindPlanFull') : $t('tasks.kindInstance') }}</span>
              <span>{{ $t('tasks.envLabel') }}<span class="badge gray">{{ envLabel }}</span></span>
              <span>{{ $t('tasks.dateLabel', { date: task.task_date, weekday: weekdayName(task.task_date) }) }}</span>
              <span>{{ task.shift_name ? $t('tasks.shiftLabel', { name: task.shift_name }) : $t('tasks.timeLabel', { time: task.task_time || '—' }) }}</span>
              <span>{{ $t('tasks.ownerLabel') }}<span :class="{ nil: (task.assignee?.name || '—') === '—' }">{{ task.assignee?.name || '—' }}</span></span>
              <span>
                {{ $t('tasks.executorsLabel') }}<template v-if="task.executors?.length">
                  <span v-for="e in task.executors" :key="e.id" class="badge gray" style="margin-left: 4px">{{ e.name }}</span>
                </template>
                <span v-else class="muted xs">—</span>
              </span>
            </div>
          </div>
          <div class="row">
            <button v-if="canEdit" class="btn sm" @click="openHandover">{{ $t('tasks.handoverBtn') }}</button>
            <button v-if="canEdit" class="btn sm danger" @click="cancelTask">{{ $t('tasks.cancelBtn') }}</button>
            <span v-else-if="task.status === 'cancelled'" class="badge gray">{{ $t('tasks.cancelledAt', { time: fmtTime(task.cancelled_at) }) }}</span>
            <span v-else class="badge green">{{ $t('tasks.closedAt', { time: fmtTime(task.completed_at) }) }}</span>
          </div>
        </div>

        <div v-if="task.status === 'cancelled'" class="card-body" style="padding: 10px 14px">
          <div class="warn-line">
            {{ $t('tasks.cancelReasonLabel') }}<span :class="{ nil: (task.cancel_reason || '—') === '—' }">{{ task.cancel_reason || '—' }}</span>{{ $t('tasks.cancelMetaOpen') }}<span :class="{ nil: (task.cancelled_by_name || '—') === '—' }">{{ task.cancelled_by_name || '—' }}</span> · {{ fmtTime(task.cancelled_at) }}{{ $t('tasks.cancelMetaClose') }}
          </div>
        </div>
        <div v-if="task.note" class="card-body" style="padding: 10px 14px">
          <div class="warn-line">{{ task.note }}</div>
        </div>
        <div v-if="task.description" class="card-body" style="padding: 0 14px 10px">
          <div class="hint">{{ $t('tasks.remarkLabel', { desc: task.description }) }}</div>
        </div>
        <div v-if="isOperation && task.operation_process" class="operation-process">
          <div class="process-title">{{ $t('tasks.operationProcess') }}</div>
          <div class="process-text">{{ task.operation_process }}</div>
        </div>

        <div class="card-body tight">
          <div class="row" style="padding: 8px 14px; border-bottom: 1px solid #f1f4f7">
            <span class="strong">{{ isOperation ? $t('tasks.operationItemsTitle') : $t('tasks.checklistTitle') }}</span>
            <span class="badge gray">{{ progress.done }} / {{ progress.total }}</span>
            <div class="bar-track" style="max-width: 200px">
              <div class="bar-fill" :style="{ width: `${progressPct}%` }"></div>
            </div>
            <div class="spacer"></div>
            <span class="muted xs">{{ isOperation ? $t('tasks.operationNeedResult') : $t('tasks.abnormalNeedIncident') }}</span>
          </div>

          <div v-if="!items.length" class="empty"><div class="big">▦</div>{{ $t('tasks.noItems') }}</div>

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
                <span class="muted xs">{{ $t('tasks.relatedKnowledge') }}</span>
                <button
                  v-for="rec in knowledgeForItem(row).slice(0, 2)"
                  :key="rec.article.id"
                  class="kb-chip"
                  @click="$router.push(`/knowledge/${rec.article.id}`)"
                >
                  {{ rec.article.title }}
                </button>
                <span v-if="knowledgeForItem(row).length > 2" class="muted xs">
                  {{ $t('tasks.moreArticles', { n: knowledgeForItem(row).length }) }}
                </span>
              </div>

              <div v-if="isOperation" class="ci-operation">
                <template v-if="canEdit && !row.done">
                  <input
                    v-model="row.result"
                    class="input sm tk-result"
                    :placeholder="$t('tasks.operationResultPlaceholder')"
                    @keyup.enter="saveOperation(row)"
                  />
                  <button class="btn sm primary" @click="saveOperation(row)">{{ $t('tasks.submitOperation') }}</button>
                </template>
                <template v-else>
                  <span class="badge" :class="row.done ? 'green' : 'gray'">
                    {{ row.done ? $t('tasks.itemExecuted') : $t('tasks.itemUnchecked') }}
                  </span>
                  <span v-if="row.done" class="small operation-result">{{ row.result || '—' }}</span>
                  <button v-if="canEdit && row.done" class="btn sm" @click="resetCommit(row)">{{ $t('tasks.resetCommitBtn') }}</button>
                </template>
              </div>

              <div v-if="!isOperation && canEdit" class="ci-choice">
                <label class="ci-radio" :title="committedSel(row) !== '' ? $t('tasks.committedTitle') : ''">
                  <input
                    type="radio"
                    :name="`ci_${row.id}`"
                    value="normal"
                    :checked="selOf(row) === 'normal'"
                    :disabled="committedSel(row) !== ''"
                    @change="onSelectChange(row, $event)"
                  />
                  {{ $t('tasks.itemNormal') }}
                </label>
                <label class="ci-radio" :title="committedSel(row) !== '' ? $t('tasks.committedTitle') : ''">
                  <input
                    type="radio"
                    :name="`ci_${row.id}`"
                    value="abnormal"
                    :checked="selOf(row) === 'abnormal'"
                    :disabled="committedSel(row) !== ''"
                    @change="onSelectChange(row, $event)"
                  />
                  {{ $t('tasks.itemAbnormal') }}
                </label>
                <span class="badge" :class="committedCls(row)" style="margin-left: 4px">{{ committedLabel(row) }}</span>
                <span class="muted xs">{{ $t('tasks.committedHint') }}</span>
              </div>
              <div v-else-if="!isOperation" class="ci-choice">
                <span class="badge" :class="row.abnormal ? 'red' : 'green'">
                  {{ row.abnormal ? $t('tasks.itemAbnormal') : row.done ? $t('tasks.itemNormal') : $t('tasks.itemUnchecked') }}
                </span>
              </div>

              <div v-if="!isOperation && canEdit && pendingSel[row.id] === 'normal'" class="ci-result ci-pending">
                <input
                  v-model="row.result"
                  class="input sm tk-result"
                  :placeholder="$t('tasks.resultPlaceholder')"
                />
                <div class="spacer"></div>
                <button class="btn sm primary" @click="saveNormal(row)">{{ $t('common.save') }}</button>
                <button class="btn sm" @click="clearPending(row)">{{ $t('tasks.discard') }}</button>
              </div>
              <div v-else-if="!isOperation && !row.abnormal && row.done" class="ci-ok">
                <span class="badge green">{{ $t('tasks.itemNormal') }}</span>
                <span class="small"><span :class="{ nil: (row.result || '—') === '—' }">{{ row.result || '—' }}</span></span>
                <div v-if="canEdit" class="spacer"></div>
                <button v-if="canEdit" class="btn sm" @click="resetCommit(row)">{{ $t('tasks.resetCommitBtn') }}</button>
              </div>

              <div v-if="!isOperation && row.abnormal" class="ci-inc">
                <span class="badge red">{{ $t('tasks.itemAbnormal') }}</span>
                <template v-if="row.incident_id">
                  <a class="btn-link xs" @click="$router.push(`/incidents/${row.incident_id}`)">
                    {{ itemIncident(row)?.incident_no || $t('tasks.viewIncident') }} {{ $t('tasks.registeredIncident') }}
                  </a>
                  <span v-if="itemIncident(row)" class="badge" :class="incidentCls(itemIncident(row).status)">
                    {{ incidentLabel(itemIncident(row).status) }}
                  </span>
                  <div v-if="canEdit" class="spacer"></div>
                  <button v-if="canEdit" class="btn sm" @click="cancelAbnormal(row)">{{ $t('tasks.cancelAbnormalBtn') }}</button>
                </template>
                <template v-else>
                  <span class="small">{{ $t('tasks.noIncidentLinked') }}</span>
                  <div class="spacer"></div>
                  <button v-if="canEdit" class="btn sm" @click="openIncidentForItem(row)">{{ $t('tasks.linkIncidentBtn') }}</button>
                  <button v-if="canEdit" class="btn sm" @click="cancelAbnormal(row)">{{ $t('tasks.cancelAbnormalBtn') }}</button>
                </template>
              </div>

              <div v-if="!isOperation && canEdit && pendingSel[row.id] === 'abnormal'" class="ci-inc">
                <span class="small">{{ $t('tasks.pendingAbnormalHint') }}</span>
                <div class="spacer"></div>
                <button class="btn sm primary" @click="openIncidentForItem(row)">{{ $t('tasks.createIncidentBtn') }}</button>
                <button class="btn sm" @click="clearPending(row)">{{ $t('tasks.discard') }}</button>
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
            :title="canComplete ? '' : isOperation ? $t('tasks.operationCompleteDisabledTitle') : $t('tasks.completeDisabledTitle')"
            @click="completeTask"
          >{{ $t('tasks.completeBtn') }}</button>
        </div>
      </div>

      <div class="card mt">
        <div class="card-head">
          <div class="card-title">
            {{ $t('tasks.projectKnowledgeTitle') }} <span class="muted xs">{{ $t('tasks.projectKnowledgeSub') }}</span>
          </div>
          <a class="btn-link xs" @click="$router.push('/knowledge')">{{ $t('tasks.kbLink') }}</a>
        </div>
        <div class="card-body tight">
          <div class="kb-ref-list">
            <div v-if="!projectKnowledge.length" class="empty">
              <div class="big">▦</div>{{ $t('tasks.noProjectKnowledge') }}
            </div>
            <template v-else>
              <div class="kb-thead">
                <span>{{ $t('tasks.colNo') }}</span>
                <span>{{ $t('tasks.colTitle') }}</span>
                <span>{{ $t('common.type') }}</span>
                <span>{{ $t('tasks.colTags') }}</span>
                <span>{{ $t('tasks.colUpdated') }}</span>
                <span>{{ $t('tasks.colAuthor') }}</span>
              </div>
              <div v-for="rec in projectKnowledge" :key="rec.article.id" class="kb-ref">
                <div class="kb-ref-head">
                  <span class="kb-no">{{ kbNo(rec.article.id) }}</span>
                  <a class="kb-ref-title kb-ref-link" @click="openKbView(rec.article)">{{ rec.article.title }}</a>
                  <span class="badge" :class="kbTypeCls(rec.article)">{{ kbTypeLabel(rec.article) }}</span>
                  <span class="kb-tags">
                    <template v-if="(rec.article.tags || []).length">
                      <span v-for="tg in rec.article.tags" :key="tg" class="tag">{{ tg }}</span>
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

      <div v-if="!isOperation" class="card mt">
        <div class="card-head">
          <div class="card-title">{{ $t('tasks.linkedIncidentsTitle') }}</div>
          <span class="muted xs">{{ $t('tasks.linkedIncidentsSub') }}</span>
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
              <div class="empty"><div class="big">✓</div>{{ $t('tasks.noLinkedIncidents') }}</div>
            </template>
            <el-table-column width="50">
              <template #default="{ row }">
                <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="$t('tasks.colIncident')" min-width="220">
              <template #default="{ row }">
                <div class="strong">{{ row.title }}</div>
                <div class="muted xs">{{ row.incident_no }} · {{ fmtTime(row.created_at) }}</div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('common.status')" width="90" align="right">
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
      :title="incidentMode === 'item' ? $t('tasks.itemToIncidentTitle') : $t('tasks.createIncidentBtn')"
      width="640px"
    >
      <div v-if="incidentMode === 'item'" class="warn-line" style="margin-bottom: 12px">
        {{ $t('tasks.itemToIncidentHint', { title: currentItem?.title }) }}
      </div>
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item :label="$t('tasks.incTitle')" required>
          <el-input v-model="incidentForm.title" :placeholder="$t('tasks.incTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('tasks.incLevel')">
          <el-radio-group v-model="incidentForm.level">
            <el-radio-button value="P1">P1</el-radio-button>
            <el-radio-button value="P2">P2</el-radio-button>
            <el-radio-button value="P3">P3</el-radio-button>
            <el-radio-button value="P4">P4</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('tasks.incCategory')" required>
          <el-select v-model="incidentForm.category" :placeholder="$t('tasks.incCategoryPlaceholder')" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
          <div class="muted xs" style="width: 100%">{{ $t('tasks.dedupeHint') }}</div>
        </el-form-item>
        <el-form-item :label="$t('tasks.formProject')">
          <el-select
            v-model="incidentForm.project_id"
            :disabled="incidentMode === 'item'"
            clearable
            :placeholder="$t('tasks.noProject')"
            style="width: 100%"
            @change="onIncidentProjectChange"
          >
            <el-option :label="$t('tasks.noProject')" value="" />
            <el-option v-for="p in meta.projects" :key="p.id" :label="$t('tasks.nameWithCode', { name: p.name, code: p.code })" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('tasks.formEnv')">
          <el-select
            v-model="incidentForm.env_code"
            :disabled="incidentMode === 'item' || !incidentEnvOptions.length"
            style="width: 100%"
          >
            <el-option v-if="!incidentEnvOptions.length" :label="$t('tasks.noProject')" value="" />
            <el-option v-for="code in incidentEnvOptions" :key="code" :label="meta.envLabel(code) || code" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('tasks.incScope')">
          <el-input v-model="incidentForm.scope" :placeholder="$t('tasks.incScopePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('tasks.incTags')">
          <el-select
            v-model="incidentForm.tags"
            multiple
            filterable
            allow-create
            default-first-option
            :reserve-keyword="false"
            :placeholder="$t('tasks.incTagsPlaceholder')"
            style="width: 100%"
          >
            <el-option v-for="tag in kbTagOptions" :key="tag" :label="tag" :value="tag" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('tasks.incDesc')">
          <el-input v-model="incidentForm.description" type="textarea" :rows="4" :placeholder="$t('tasks.incDescPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="incidentVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitIncident">
          {{ incidentMode === 'item' ? $t('tasks.createAndLinkBtn') : $t('tasks.createIncidentConfirm') }}
        </button>
      </template>
    </el-dialog>

    <el-dialog v-model="handoverVisible" :title="$t('tasks.handoverBtn')" width="560px">
      <div class="warn-line" style="margin-bottom: 12px">
        {{ $t('tasks.handoverHint') }}
      </div>
      <div style="margin-bottom: 12px; font-size: 13px">
        <span class="badge gray">{{ $t('tasks.badgeTask') }}</span>
        {{ task.title }}{{ $t('tasks.cancelMetaOpen') }}{{ task.task_date }}{{ $t('tasks.handoverOwnerMid') }}<span :class="{ nil: (task.assignee?.name || '—') === '—' }">{{ task.assignee?.name || '—' }}</span>{{ $t('tasks.cancelMetaClose') }}
      </div>
      <el-form label-width="90px">
        <el-form-item :label="$t('tasks.handoverReceiver')" required>
          <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%">
            <el-option
              v-for="u in handoverCandidates"
              :key="u.id"
              :label="`${u.name} · ${roleLabel(u.role)}`"
              :value="u.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('tasks.handoverReason')" required>
          <el-input v-model="handoverForm.reason" type="textarea" :rows="2" :placeholder="$t('tasks.handoverReasonPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="handoverVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitHandover">{{ $t('tasks.handoverConfirm') }}</button>
      </template>
    </el-dialog>

    <el-drawer
      v-model="kbViewVisible"
      :size="kbViewMax ? '92%' : '680px'"
      :close-on-press-escape="!kbViewMax"
    >
      <template #header>
        <div class="kb-dialog-head">
          <span class="kb-dialog-title">{{ kbView?.title || $t('tasks.kbDetailTitle') }}</span>
          <span class="badge" :class="kbTypeCls(kbView)">{{ kbTypeLabel(kbView) }}</span>
          <div class="spacer"></div>
          <button
            class="btn sm kb-max-btn"
            :title="kbViewMax ? $t('tasks.kbRestore') : $t('tasks.kbMaximize')"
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
          <span class="kb-dialog-title">{{ incView?.title || $t('tasks.incDetailTitle') }}</span>
          <span class="badge" :class="levelCls(incView?.level)">{{ incView?.level || '—' }}</span>
          <span class="badge" :class="incidentCls(incView?.status)">{{ incidentLabel(incView?.status) }}</span>
        </div>
      </template>
      <div v-if="incView" v-loading="incViewLoading" class="inc-drawer-body">
        <div class="info-grid mb">
          <div><div class="k">{{ $t('tasks.incNo') }}</div><div class="v">{{ incView.incident_no || '—' }}</div></div>
          <div><div class="k">{{ $t('tasks.incOwner') }}</div><div class="v">{{ incOwnerNames }}</div></div>
          <div><div class="k">{{ $t('tasks.incCategory') }}</div><div class="v">{{ meta.dictLabel('incident_category', incView.category) || '—' }}</div></div>
          <div><div class="k">{{ $t('tasks.formEnv') }}</div><div class="v">{{ meta.envLabel(incView.env_code) || incView.env_code || '—' }}</div></div>
          <div><div class="k">{{ $t('tasks.incScope') }}</div><div class="v"><span :class="{ nil: !incView.scope }">{{ incView.scope || '—' }}</span></div></div>
          <div><div class="k">{{ $t('common.createdAt') }}</div><div class="v">{{ fmtTime(incView.created_at) }}</div></div>
          <div><div class="k">{{ $t('tasks.closedTime') }}</div><div class="v"><span :class="{ nil: !incView.closed_at }">{{ fmtTime(incView.closed_at) || '—' }}</span></div></div>
        </div>
        <div v-if="(incView.tags || []).length" class="inc-tags-row">
          <span class="k" style="margin-right: 8px">{{ $t('tasks.incTags') }}</span>
          <span v-for="tg in incView.tags" :key="tg" class="tag">{{ tg }}</span>
        </div>
        <div class="inc-sec-title">{{ $t('tasks.incDesc') }}</div>
        <div class="inc-desc"><span :class="{ nil: !incView.description }">{{ incView.description || '—' }}</span></div>
        <div class="inc-sec-title">{{ $t('tasks.timelineTitle', { count: incViewTimeline.length }) }}</div>
        <div v-if="!incViewTimeline.length" class="muted xs">{{ $t('tasks.noTimeline') }}</div>
        <div v-else class="timeline">
          <div v-for="item in incViewTimeline" :key="item.id" class="tl-item" :class="{ accent: item.event_type === 'note' }">
            <div class="tl-head">
              <span class="tl-text">{{ item.event_type === 'note' ? $t('tasks.tlNote') : item.event_type === 'handover' ? $t('tasks.tlHandover') : item.event_type === 'owner_sync' ? $t('tasks.tlOwnerSync') : item.event_type }}</span>
              <span class="tl-time">{{ fmtTime(item.created_at) }}</span>
            </div>
            <div v-if="item.content" class="tl-text">{{ item.content }}</div>
            <div class="muted xs">{{ $t('tasks.tlActor', { name: item.actor_name || '—' }) }}</div>
          </div>
        </div>
      </div>
      <template #footer>
        <button class="btn" @click="incViewVisible = false">{{ $t('common.close') }}</button>
        <button class="btn primary" @click="$router.push(`/incidents/${incView?.id}`)">{{ $t('tasks.openFullIncident') }}</button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { incidentApi, taskApi, knowledgeApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { statusLabel, roleLabel, fmtTime } from '@/utils/format'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const taskId = route.params.id as string
const listReturnPath = computed(() => {
  const target = route.query.return_to
  if (typeof target !== 'string' || (target !== '/tasks' && !target.startsWith('/tasks?'))) {
    return '/tasks'
  }
  return target
})
const backToList = () => router.push(listReturnPath.value)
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
const isOperation = computed(() => task.value.category === 'operation')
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
    if (isOperation.value) return t('tasks.operationFooterCondition', { count: items.value.length })
    const extra = items.value.some((i) => i.abnormal) ? t('tasks.footerAbnormalSuffix') : ''
    return `${t('tasks.footerCondition', { count: items.value.length })}${extra}`
  }
  return task.value.status === 'cancelled' ? t('tasks.footerCancelled') : t('tasks.footerClosed')
})

// 所有检查项均已处置（标记结果）且异常项已登记故障单后，才允许关单
const canComplete = computed(() => {
  if (!canEdit.value || !items.value.length) return false
  return items.value.every((i) => i.done) && items.value.every((i) => !i.abnormal || Boolean(i.incident_id))
})

const taskLabel = computed(() => statusLabel('task', task.value.status))
const taskCls = computed(() => {
  if (task.value.status === 'cancelled') return 'gray'
  if (task.value.status === 'done') return 'green'
  return (progress.value.done || 0) > 0 ? 'blue' : 'gray'
})

const LEVEL_CLS: Record<string, string> = { P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' }
const levelCls = (level?: string) => LEVEL_CLS[level || ''] || 'gray'

// 故障状态文案走 status.incident.*（statusLabel），这里只保留颜色语义
const INCIDENT_STATUS_CLS: Record<string, string> = {
  open: 'gray',
  processing: 'blue',
  resolved: 'purple',
  closed: 'green'
}
const incidentLabel = (st?: string) => statusLabel('incident', st)
const incidentCls = (st?: string) => INCIDENT_STATUS_CLS[st || ''] || 'gray'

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

function weekdayName(date?: string) {
  if (!date) return ''
  const day = new Date(`${date}T00:00:00`).getDay()
  return t(`common.weekdays.${day}`) || ''
}

// 知识类型文案走 i18n（tasks.kbType*），未知类型回退到接口返回值
const KB_TYPES: Record<string, string> = { project: 'tasks.kbTypeProject', incident: 'tasks.kbTypeIncident', inspection: 'tasks.kbTypeInspection' }
// 与知识库页面一致的类型配色
const KB_TYPE_CLS: Record<string, string> = { project: 'purple', incident: 'red', inspection: 'blue' }
// 知识编号：KB-0001（按 ID 四位补零）
const kbNo = (id: any) => `KB-${String(id || '').padStart(4, '0')}`
function kbTypeLabel(article: any) {
  const key = KB_TYPES[article?.article_type]
  if (key) return t(key)
  return article?.type_name || article?.article_type || t('tasks.kbTypeFallback')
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
    ElMessage({ message: t('tasks.msgKbMaximized'), type: 'info', duration: 2500 })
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
  return list.join(t('tasks.separator')) || '—'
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
  if (isOperation.value) {
    linkedIncidents.value = []
    return
  }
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
  return row.abnormal ? t('tasks.itemAbnormal') : row.done ? t('tasks.itemNormal') : t('tasks.itemUnchecked')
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
async function saveOperation(row: any) {
  if (!canEdit.value || saving.value) return
  const result = String(row.result || '').trim()
  if (!result) {
    ElMessage.warning(t('tasks.msgOperationResultRequired'))
    return
  }
  saving.value = true
  try {
    await taskApi.updateItem(taskId, row.id, {
      item_id: row.id,
      abnormal: false,
      result
    })
    ElMessage.success(t('tasks.msgOperationSaved'))
    await load()
  } catch {
    // 接口错误已由请求层提示
  } finally {
    saving.value = false
  }
}

async function saveNormal(row: any) {
  if (!canEdit.value) return
  if (row.incident_id) {
    ElMessage.warning(t('tasks.msgAlreadyLinked'))
    return
  }
  try {
    await taskApi.updateItem(taskId, row.id, {
      item_id: row.id,
      abnormal: false,
      result: row.result || t('tasks.itemNormal')
    })
    ElMessage.success(t('tasks.msgSavedNormal'))
    delete pendingSel[row.id]
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function cancelAbnormal(row: any) {
  const linked = Boolean(row.incident_id)
  const ok = await ElMessageBox.confirm(
    linked ? t('tasks.cancelAbnormalLinked') : t('tasks.cancelAbnormalPlain'),
    t('tasks.cancelAbnormalTitle'),
    { type: 'warning', confirmButtonText: t('tasks.confirmCancelAbnormal'), cancelButtonText: t('tasks.thinkAgain') }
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
    ElMessage.success(linked ? t('tasks.msgAbnormalCancelled') : t('tasks.msgAbnormalFlagCancelled'))
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function resetCommit(row: any) {
  const ok = await ElMessageBox.confirm(
    isOperation.value ? t('tasks.resetOperationConfirm') : t('tasks.resetCommitConfirm'),
    t('tasks.resetCommitTitle'),
    { type: 'warning', confirmButtonText: t('tasks.confirmReset'), cancelButtonText: t('tasks.thinkAgain') }
  )
    .then(() => true)
    .catch(() => false)
  if (!ok) return
  try {
    await taskApi.resetItem(taskId, row.id)
    ElMessage.success(t('tasks.msgCommitReset'))
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function openIncidentForItem(row: any) {
  if (isOperation.value) return
  await meta.load()
  incidentMode.value = 'item'
  currentItem.value = row
  incidentForm.title = t('tasks.incidentTitleTemplate', { task: task.value.title, item: row.title })
  incidentForm.level = 'P3'
  incidentForm.category = meta.dictItems('incident_category')[0]?.code || ''
  incidentForm.project_id = task.value.project_id || ''
  incidentForm.env_code = task.value.env_code || 'prod'
  incidentForm.scope = ''
  incidentForm.tags = []
  incidentForm.description = [
    t('tasks.incDescSource', { task: task.value.title, date: task.value.task_date, assignee: task.value.assignee?.name || '—' }),
    t('tasks.incDescItem', { item: row.title }),
    t('tasks.incDescResult', { result: row.result || '—' })
  ].join('\n')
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
  if (isOperation.value) return
  if (!incidentForm.title.trim()) {
    ElMessage.warning(t('tasks.msgIncTitleRequired'))
    return
  }
  if (!incidentForm.category) {
    ElMessage.warning(t('tasks.msgIncCategoryRequired'))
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
          result: row.result || t('tasks.itemAbnormal')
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
      ElMessage.success(t('tasks.msgIncidentLinked'))
      incidentVisible.value = false
      await load()
    } else {
      const res = await incidentApi.create({ ...incidentForm })
      ElMessage.success(t('tasks.msgIncidentCreated'))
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
  const noIncident = isOperation.value ? 0 : items.value.filter((i) => i.abnormal && !i.incident_id).length
  if (missing || noIncident) {
    const extra = noIncident ? t('tasks.msgNoIncidentSuffix', { count: noIncident }) : ''
    const message = isOperation.value
      ? t('tasks.msgOperationIncomplete', { count: missing })
      : t('tasks.msgIncomplete', { missing, extra })
    await ElMessageBox.alert(
      message,
      t('tasks.completeBtn'),
      { type: 'warning', confirmButtonText: t('tasks.knownBtn') }
    ).catch(() => undefined)
    return
  }
  const ok = await ElMessageBox.confirm(
    isOperation.value ? t('tasks.msgOperationCompleteConfirm', { count: items.value.length }) : t('tasks.msgCompleteConfirm', { count: items.value.length }),
    t('tasks.completeBtn'),
    { type: 'warning', confirmButtonText: t('tasks.confirmClose'), cancelButtonText: t('tasks.thinkAgain') }
  )
    .then(() => true)
    .catch(() => false)
  if (!ok) return
  try {
    await taskApi.complete(taskId)
    ElMessage.success(t('tasks.msgTaskClosed'))
    await load()
  } catch {
    // 接口错误已由请求层提示
  }
}

async function cancelTask() {
  const res = await ElMessageBox.prompt(
    `${t('tasks.cancelTaskLine1', { title: task.value.title, date: task.value.task_date })}\n${t('tasks.cancelTaskLine2')}`,
    t('tasks.cancelTaskTitle'),
    {
      inputType: 'textarea',
      inputPlaceholder: t('tasks.cancelReasonPlaceholder'),
      inputValidator: (v) => Boolean(v && v.trim()) || t('tasks.cancelReasonRequired'),
      confirmButtonText: t('tasks.confirmCancelTask'),
      cancelButtonText: t('tasks.thinkAgain')
    }
  ).catch(() => null)
  const value = (res as any)?.value
  if (!value) return
  try {
    await taskApi.cancel(taskId, value)
    ElMessage.success(t('tasks.msgTaskCancelled'))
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
    ElMessage.warning(t('tasks.msgReceiverRequired'))
    return
  }
  if (!handoverForm.reason.trim()) {
    ElMessage.warning(t('tasks.msgHandoverReasonRequired'))
    return
  }
  saving.value = true
  try {
    await taskApi.handover(taskId, { ...handoverForm })
    ElMessage.success(t('tasks.msgTaskHandedOver'))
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
.operation-process {
  margin: 0 14px 10px;
  padding: 12px 14px;
  border: 1px solid #dbe7f5;
  border-left: 3px solid #2563eb;
  border-radius: 6px;
  background: #f8fbff;
}
.process-title {
  margin-bottom: 6px;
  color: #334155;
  font-size: 13px;
  font-weight: 600;
}
.process-text {
  color: #475569;
  font-size: 13px;
  line-height: 1.75;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.ci-operation {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  flex-wrap: wrap;
}
.ci-operation .tk-result {
  flex: 0 1 420px;
  min-width: 220px;
}
.operation-result {
  color: #334155;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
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
