<template>
  <div class="page">
    <div class="card mb">
      <div class="card-head">
        <div class="card-title">{{ $t('dashboard.analysisScope') }}</div>
        <span class="muted xs">{{ $t('dashboard.scopeHint') }}</span>
      </div>
      <div class="card-body">
        <div class="row" style="gap: 12px; align-items: flex-end; flex-wrap: nowrap">
          <div>
            <div class="xs muted" style="margin-bottom: 4px">{{ $t('dashboard.colProject') }}</div>
            <el-select v-model="projectId" :placeholder="$t('dashboard.allProjects')" clearable filterable style="width: 220px" @change="onFilterChange">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
          <div>
            <div class="xs muted" style="margin-bottom: 4px">{{ $t('dashboard.timeRange') }}</div>
            <el-select v-model="win" style="width: 132px" @change="onFilterChange">
              <el-option v-for="o in WINDOWS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>
        </div>
        <div class="hint mt-s">
          {{ $t('dashboard.attributionHint') }}
        </div>
      </div>
    </div>

    <div class="grid g-3">
      <div class="card kpi">
        <div class="kpi-label">{{ $t('dashboard.incidentCount', { window: winLabel }) }}</div>
        <div class="kpi-value">{{ data?.total || 0 }}<small>{{ $t('dashboard.unitTicket') }}</small></div>
        <div class="kpi-sub">{{ $t('dashboard.openCountSub', { count: data?.open_count || 0 }) }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">{{ $t('dashboard.opsRate') }}</div>
        <div class="kpi-value" :class="{ alert: (data?.ops_count || 0) > 0 }">
          {{ opsRate }}<small>%</small>
        </div>
        <div class="kpi-sub">{{ $t('dashboard.opsRateSub', { ops: data?.ops_count || 0, total: data?.total || 0 }) }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">{{ $t('dashboard.repeatedGroups') }}</div>
        <div class="kpi-value">{{ repeats.length }}<small>{{ $t('dashboard.unitGroup') }}</small></div>
        <div class="kpi-sub">{{ $t('dashboard.repeatedSub', { count: data?.recurring_groups || 0 }) }}</div>
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('dashboard.attrDistribution') }}</div>
          <span class="muted xs">{{ $t('dashboard.totalTickets', { count: data?.total || 0 }) }}</span>
        </div>
        <div class="card-body tight">
          <div class="tbl-wrap">
            <table class="tbl">
              <thead>
                <tr>
                  <th>{{ $t('dashboard.colAttrConclusion') }}</th>
                  <th class="num">{{ $t('dashboard.colCount') }}</th>
                  <th>{{ $t('dashboard.colShare') }}</th>
                  <th class="num">{{ $t('dashboard.colPercent') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in data?.attribution_stats || []" :key="a.code">
                  <td>
                    <div class="tbl-cell">
                      <span class="strong">{{ a.name }}</span>
                      <span v-if="a.ops" class="badge red">{{ $t('dashboard.opsResponsible') }}</span>
                    </div>
                  </td>
                  <td class="num">{{ a.count }}</td>
                  <td style="width: 45%">
                    <div class="bar"><i :style="{ width: a.percent + '%', background: a.ops ? '#dc2626' : '#94a3b8' }"></i></div>
                  </td>
                  <td class="num muted">{{ Math.round(a.percent) }}%</td>
                </tr>
                <tr v-if="!(data?.attribution_stats || []).length">
                  <td colspan="4"><div class="empty"><div class="big">◌</div>{{ $t('dashboard.noAttrData') }}</div></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('dashboard.suggestions') }}</div>
          <a class="btn-link xs" @click="$router.push('/improvements')">{{ $t('dashboard.improvementPlanLink') }}</a>
        </div>
        <div class="card-body">
          <div class="hint" style="line-height: 1.9">
            {{ $t('dashboard.suggestion1') }}<br />
            {{ $t('dashboard.suggestion2') }}<br />
            {{ $t('dashboard.suggestion3') }}<br />
            {{ $t('dashboard.suggestion4') }}
          </div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('dashboard.repeatDetail') }}</div>
        <span class="muted xs">{{ $t('dashboard.repeatHint') }}</span>
      </div>
      <div class="card-body tight">
        <div class="tbl-wrap" v-loading="loading">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('dashboard.colIncidentCategory') }}</th>
                <th class="num">{{ $t('dashboard.colTimes') }}</th>
                <th>{{ $t('dashboard.colRange') }}</th>
                <th>{{ $t('dashboard.colAvgGap') }}</th>
                <th>{{ $t('dashboard.colLatestAttr') }}</th>
                <th>{{ $t('dashboard.colVerdict') }}</th>
                <th class="right">{{ $t('dashboard.colCurrentStatus') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="g in pageRows" :key="g.key" class="clickable" @click="openGroup(g)">
                <td>
                  <div class="tbl-cell stack">
                    <div class="strong">{{ g.category_name || g.category }}</div>
                    <div class="muted xs">
                      {{ g.project_name || $t('dashboard.noProject') }} · {{ $t('dashboard.recentLabel') }}<span :class="{ nil: (g.recent_title || '—') === '—' }">{{ g.recent_title || '—' }}</span> · <span :class="{ nil: (g.recent_code || '—') === '—' }">{{ g.recent_code || '—' }}</span>
                    </div>
                  </div>
                </td>
                <td class="num strong" style="white-space: nowrap">{{ $t('dashboard.timesCount', { count: g.total }) }}</td>
                <td class="xs">
                  <div class="tbl-cell">{{ fmtTime(g.first_at, 'MM-DD') }} → {{ fmtTime(g.last_at, 'MM-DD') }}</div>
                </td>
                <td class="xs">
                  <div class="tbl-cell" style="white-space: nowrap">
                    <span :class="{ nil: !g.avg_gap_days }">{{ g.avg_gap_days ? $t('dashboard.daysPerOccurrence', { count: g.avg_gap_days }) : '—' }}</span>
                  </div>
                </td>
                <td>
                  <div class="tbl-cell">
                    <span :class="{ nil: (g.latest_attr_name || '—') === '—' }">{{ g.latest_attr_name || '—' }}</span>
                    <span v-if="g.ops_responsible" class="badge red">{{ $t('dashboard.opsShort') }}</span>
                  </div>
                </td>
                <td>
                  <div class="tbl-cell">
                    <span v-if="g.recurring" class="badge amber">{{ $t('dashboard.recurring') }}</span>
                    <span v-else class="badge gray">{{ $t('dashboard.belowThreshold') }}</span>
                  </div>
                </td>
                <td class="right">
                  <div class="tbl-cell end">
                    <span v-if="g.open_count" class="badge blue">{{ $t('dashboard.openCountBadge', { count: g.open_count }) }}</span>
                    <span v-else class="badge green">{{ $t('dashboard.allClosed') }}</span>
                  </div>
                </td>
              </tr>
              <tr v-if="!repeats.length">
                <td colspan="7"><div class="empty"><div class="big">◌</div>{{ $t('dashboard.noRepeats') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="repeats.length" class="card-foot pager">
        <span class="pager-info">{{ $t('dashboard.pagerInfo', { total: repeats.length, page, pages: totalPages }) }}</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="step(-1)">{{ $t('dashboard.prevPage') }}</button>
        <button class="btn sm" :disabled="page >= totalPages" @click="step(1)">{{ $t('dashboard.nextPage') }}</button>
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="$t('dashboard.groupDialogTitle', { name: active?.category_name || '', count: active?.total || 0 })"
      width="860px"
    >
      <template v-if="active">
        <div class="detail-meta mb">
          <span>{{ active.project_name || $t('dashboard.noProject') }}</span>
          <span>{{ $t('dashboard.metaCategory') }}{{ active.category_name || active.category }}</span>
          <span>{{ $t('dashboard.metaFirst', { time: fmtTime(active.first_at) }) }}</span>
          <span>{{ $t('dashboard.metaLast', { time: fmtTime(active.last_at) }) }}</span>
          <span>{{ $t('dashboard.colAvgGap') }} <span :class="{ nil: !active.avg_gap_days }">{{ active.avg_gap_days ? $t('dashboard.gapDays', { count: active.avg_gap_days }) : '—' }}</span></span>
          <span>{{ $t('dashboard.colLatestAttr') }} <span :class="{ nil: (active.latest_attr_name || '—') === '—' }">{{ active.latest_attr_name || '—' }}</span></span>
        </div>
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('dashboard.colNo') }}</th>
                <th>{{ $t('dashboard.incidentTitle') }}</th>
                <th>{{ $t('dashboard.colGrade') }}</th>
                <th>{{ $t('dashboard.colOccurredAt') }}</th>
                <th>{{ $t('dashboard.colAttribution') }}</th>
                <th>{{ $t('common.status') }}</th>
                <th class="right">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="inc in activeIncidents" :key="inc.id">
                <td class="mono xs">{{ inc.incident_no }}</td>
                <td class="xs">{{ inc.title }}</td>
                <td><span class="badge" :class="levelBadge(inc.level)">{{ inc.level }}</span></td>
                <td class="xs">{{ fmtTime(inc.created_at) }}</td>
                <td class="xs"><span :class="{ nil: (inc.attribution_name || '—') === '—' }">{{ inc.attribution_name || '—' }}</span></td>
                <td><span class="badge" :class="statusBadge(inc.status)">{{ statusLabel(inc.status) }}</span></td>
                <td class="right">
                  <button class="btn sm" @click="goDetail(inc.id)">{{ $t('common.detail') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">{{ $t('common.close') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime, statusLabel } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const meta = useMetaStore()

// 时间窗口选项文案走 i18n
const WINDOWS = computed(() => [
  { value: '30', label: t('dashboard.last30') },
  { value: '90', label: t('dashboard.last90') },
  { value: '180', label: t('dashboard.last180') },
  { value: 'all', label: t('dashboard.allTime') }
])

const win = ref('90')
const projectId = ref<number | string>('')
const data = ref<any>(null)
const loading = ref(false)
const page = ref(1)
const dialogVisible = ref(false)
const active = ref<any>(null)

const winLabel = computed(() => (win.value === 'all' ? t('dashboard.allTime') : t('dashboard.lastNDays', { days: win.value })))
const opsRate = computed(() => {
  const total = data.value?.total || 0
  if (!total) return 0
  return Math.round(((data.value?.ops_count || 0) / total) * 100)
})
const repeats = computed<any[]>(() => (data.value?.groups || []).filter((g: any) => (g.total || 0) > 1))
const totalPages = computed(() => Math.max(1, Math.ceil(repeats.value.length / 10)))
const pageRows = computed(() => repeats.value.slice((page.value - 1) * 10, page.value * 10))
const activeIncidents = computed<any[]>(() => [...(active.value?.incidents || [])].reverse())

async function load() {
  loading.value = true
  try {
    const range: any = win.value === 'all' ? 'all' : Number(win.value)
    data.value = await analyticsApi.attribution({
      range,
      project_id: projectId.value === '' || projectId.value === null ? '' : String(projectId.value)
    })
    if (page.value > totalPages.value) page.value = totalPages.value
  } finally {
    loading.value = false
  }
}

async function onFilterChange() {
  page.value = 1
  await load()
}

function step(n: number) {
  page.value = Math.min(Math.max(1, page.value + n), totalPages.value)
}

function openGroup(g: any) {
  active.value = g
  dialogVisible.value = true
}

function goDetail(id: string) {
  dialogVisible.value = false
  router.push(`/incidents/${id}`)
}

// 等级/状态 badge 只保留颜色语义，文案走 status.incident
const levelBadge = (level: string) => ({ P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' } as Record<string, string>)[level] || 'gray'
const statusBadge = (status: string) => ({ open: 'gray', processing: 'blue', resolved: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'

onMounted(async () => {
  // 与原型一致：默认全部项目 + 近 90 天，不沿用上次的筛选。
  win.value = '90'
  projectId.value = ''
  await load()
})
</script>
