<template>
  <div class="page">
    <div class="grid g-4 mb">
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.audit.totalRecords') }}</div>
        <div class="kpi-v">{{ total }}</div>
        <div class="kpi-sub">{{ $t('system.audit.totalRecordsSub') }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.audit.todayActions') }}</div>
        <div class="kpi-v">{{ todayTotal }}</div>
        <div class="kpi-sub">{{ today() }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.audit.operatorsInvolved') }}</div>
        <div class="kpi-v">{{ actorOptions.length }}</div>
        <div class="kpi-sub">{{ $t('system.audit.currentIdentity') }}<span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">{{ $t('system.audit.objectTypes') }}</div>
        <div class="kpi-v">{{ targetOptions.length }}</div>
        <div class="kpi-sub">{{ $t('system.audit.objectTypesSub') }}</div>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">{{ $t('system.audit.records') }}</div>
        <span class="muted xs">{{ $t('system.audit.filtered', { total }) }}</span>
      </div>
      <div class="card-body tight">
        <div class="filter-bar">
          <div class="field inline">
            <label>{{ $t('system.audit.operator') }}</label>
            <el-select v-model="filters.actor" size="small" style="width: 130px">
              <el-option :label="$t('common.all')" value="all" />
              <el-option v-for="a in actorOptions" :key="a.value" :label="a.label" :value="a.value" />
            </el-select>
          </div>
          <div class="field inline">
            <label>{{ $t('system.audit.objectType') }}</label>
            <el-select v-model="filters.target" size="small" style="width: 130px">
              <el-option :label="$t('common.all')" value="all" />
              <el-option v-for="t in targetOptions" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
          </div>
          <div class="field inline">
            <label>{{ $t('system.audit.startDate') }}</label>
            <el-date-picker
              v-model="filters.from"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              :placeholder="$t('system.audit.startDate')"
              style="width: 130px"
            />
          </div>
          <div class="field inline">
            <label>{{ $t('system.audit.endDate') }}</label>
            <el-date-picker
              v-model="filters.to"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              :placeholder="$t('system.audit.endDate')"
              style="width: 130px"
            />
          </div>
          <div class="field inline grow">
            <label>{{ $t('common.keyword') }}</label>
            <el-input v-model="filters.q" size="small" :placeholder="$t('system.audit.keywordPlaceholder')" clearable />
          </div>
        </div>
      </div>
      <div class="card-body tight" v-loading="loading">
        <div class="card-head inner">
          <div class="muted xs">{{ $t('common.total', { total }) }}</div>
        </div>
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 150px">{{ $t('common.time') }}</th>
                <th style="width: 100px">{{ $t('system.audit.operator') }}</th>
                <th style="width: 130px">{{ $t('system.audit.action') }}</th>
                <th style="width: 110px">{{ $t('system.audit.target') }}</th>
                <th>{{ $t('common.detail') }}</th>
                <th style="width: 100px">{{ $t('system.audit.link') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.id">
                <td class="nowrap muted xs">{{ fmtTime(row.created_at, 'YYYY-MM-DD HH:mm:ss') }}</td>
                <td class="strong nowrap"><span :class="{ nil: (row.operator_name || '—') === '—' }">{{ row.operator_name || '—' }}</span></td>
                <td><span class="badge" :class="actionCls(row.action)">{{ actionLabel(row.action) }}</span></td>
                <td class="muted nowrap">{{ objectLabel(row.object_type) }}</td>
                <td>{{ detailText(row.detail) }}</td>
                <td class="nowrap">
                  <a
                    v-if="linkOf(row)"
                    class="link mono"
                    :title="$t('system.audit.viewTarget', { target: objectLabel(row.object_type) })"
                    @click="openLink(row)"
                  >{{ refText(row) }}</a>
                  <span v-else-if="row.object_id" class="mono muted">{{ refText(row) }}</span>
                  <span v-else class="muted nil">—</span>
                </td>
              </tr>
              <tr v-if="!rows.length">
                <td colspan="6"><div class="empty">{{ $t('system.audit.empty') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="total" class="card-foot pager">
        <span class="pager-info">{{ $t('system.pager', { total, page, pages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="page--; load()">{{ $t('system.prevPage') }}</button>
        <button class="btn sm" :disabled="page >= pages" @click="page++; load()">{{ $t('system.nextPage') }}</button>
      </div>
    </div>
    <div class="hint mt-s">
      {{ $t('system.audit.hint') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { auditApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtTime, today } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()

// 对象类型清单：展示文案统一走 system.audit.objects.* 文案
const OBJECT_TYPES = [
  'incident',
  'improvement',
  'task',
  'task_item',
  'leave',
  'user',
  'team',
  'shift',
  'dict',
  'sla',
  'kpi_weight',
  'webhook_token',
  'handover',
  'schedule_plan',
  'duty_adjustment',
  'project',
  'holiday',
  'inspection_template',
  'knowledge',
  'report_daily_stat'
]

const rows = ref<any[]>([])
const total = ref(0)
const todayTotal = ref(0)
const loading = ref(false)

const filters = reactive({ actor: 'all', target: 'all', from: '', to: '', q: '' })
const page = ref(1)
const PAGE_SIZE = 10

// 操作人选项从当前返回页累积，避免为下拉单独拉取全量数据。
const actorSeen = reactive<Record<string, string>>({})

function collectActors(list: any[]) {
  list.forEach((row) => {
    const name = row.operator_name || ''
    if (name) actorSeen[name] = name
  })
}

const actorOptions = computed(() => Object.entries(actorSeen).map(([value, label]) => ({ value, label })))
const targetOptions = computed(() => OBJECT_TYPES.map((value) => ({ value, label: objectLabel(value) })))

const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

watch([() => filters.actor, () => filters.target, () => filters.from, () => filters.to, () => filters.q], () => {
  page.value = 1
  load()
})

// 徽标颜色按动作代码静态映射，与界面语言解耦（原先按中文关键词正则判断）
const ACTION_CLS: Record<string, string> = {
  'user.create': 'blue',
  'team.create': 'blue',
  'shift.create': 'blue',
  'dict.create': 'blue',
  'incident.create': 'blue',
  'improvement.create': 'blue',
  'schedule.plan.create': 'blue',
  'holiday.create': 'blue',
  'template.create': 'blue',
  'knowledge.create': 'blue',
  'user.update': 'amber',
  'team.update': 'amber',
  'shift.update': 'amber',
  'dict.update': 'amber',
  'kpi.weight': 'amber',
  'incident.update': 'amber',
  'incident.attribution': 'amber',
  'schedule.plan.update': 'amber',
  'holiday.update': 'amber',
  'template.update': 'amber',
  'knowledge.update': 'amber',
  'incident.close': 'green',
  'improvement.approve': 'green',
  'task.complete': 'green',
  'leave.approve': 'green',
  'user.status': 'red',
  'team.delete': 'red',
  'shift.delete': 'red',
  'dict.delete': 'red',
  'improvement.reject': 'red',
  'leave.reject': 'red',
  'schedule.plan.status': 'red',
  'schedule.plan.delete': 'red',
  'holiday.delete': 'red',
  'template.status': 'red',
  'template.delete': 'red',
  'knowledge.delete': 'red'
}

// 动作名中的点号转下划线后取 system.audit.actionNames.* 文案，未收录的动作回退为原始代码
function actionLabel(action: string) {
  if (action && action.startsWith('schedule.adjust.')) return t('system.audit.actionNames.schedule_adjust')
  if (!action) return '—'
  const key = `system.audit.actionNames.${action.replace(/\./g, '_')}`
  const text = t(key)
  return text === key ? action : text
}

function actionCls(action: string) {
  return ACTION_CLS[action] || 'gray'
}

function objectLabel(type: string) {
  if (!type) return '—'
  const key = `system.audit.objects.${type}`
  const text = t(key)
  return text === key ? type : text
}

function detailText(raw: string) {
  if (!raw) return '—'
  try {
    const obj = JSON.parse(raw)
    if (obj && typeof obj === 'object') {
      return Object.entries(obj)
        .map(([k, v]) => `${k}: ${typeof v === 'object' ? JSON.stringify(v) : String(v)}`)
        .join(' · ')
    }
  } catch {
    // 非 JSON 详情按原文展示
  }
  return raw
}

function linkOf(row: any) {
  if (!row.object_id) return null
  if (row.object_type === 'incident') return { path: `/incidents/${row.object_id}` }
  if (row.object_type === 'improvement') return { path: `/improvements/${row.object_id}` }
  if (row.object_type === 'task') return { path: `/tasks/${row.object_id}` }
  return null
}

// 关联列统一格式：数值型 ID 显示 #ID；统计重算的 object_id 为日期区间（如 2025-11-01~2025-11-30），原样展示
function refText(row: any) {
  if (row.object_type === 'report_daily_stat') return row.object_id
  return '#' + row.object_id
}

function openLink(row: any) {
  const link = linkOf(row)
  if (link) router.push(link.path)
}

async function load() {
  loading.value = true
  try {
    const res = await auditApi.list({
      page: page.value,
      size: PAGE_SIZE,
      operator_name: filters.actor === 'all' ? '' : filters.actor,
      object_type: filters.target === 'all' ? '' : filters.target,
      date_from: filters.from,
      date_to: filters.to,
      keyword: filters.q
    })
    rows.value = res.list || []
    total.value = Number(res.total || 0)
    todayTotal.value = Number(res.today_total || 0)
    collectActors(rows.value)
  } catch {
    rows.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.tbl td {
  height: 44px;
}
</style>
