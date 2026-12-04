<template>
  <div class="page">
    <div class="card mb">
      <div class="card-head">
        <div class="card-title">分析范围</div>
        <span class="muted xs">项目与时间窗口共同决定统计口径</span>
      </div>
      <div class="card-body">
        <div class="row" style="gap: 12px; align-items: flex-end; flex-wrap: nowrap">
          <div>
            <div class="xs muted" style="margin-bottom: 4px">项目</div>
            <el-select v-model="projectId" placeholder="全部项目" clearable filterable style="width: 220px" @change="onFilterChange">
              <el-option v-for="p in meta.projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
          </div>
          <div>
            <div class="xs muted" style="margin-bottom: 4px">时间范围</div>
            <el-select v-model="win" style="width: 132px" @change="onFilterChange">
              <el-option v-for="o in WINDOWS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>
        </div>
        <div class="hint mt-s">
          归因取自故障关单结论；同项目 + 同故障归类的故障归为一组，"反复发生"指 30 天内累计 3 次及以上。
        </div>
      </div>
    </div>

    <div class="grid g-3">
      <div class="card kpi">
        <div class="kpi-label">故障单数（{{ winLabel }}）</div>
        <div class="kpi-value">{{ data?.total || 0 }}<small>单</small></div>
        <div class="kpi-sub">其中未闭合 {{ data?.open_count || 0 }} 单</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">运维责任占比</div>
        <div class="kpi-value" :class="{ alert: (data?.ops_count || 0) > 0 }">
          {{ opsRate }}<small>%</small>
        </div>
        <div class="kpi-sub">{{ data?.ops_count || 0 }} / {{ data?.total || 0 }} 单归因为运维责任</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">重复故障组</div>
        <div class="kpi-value">{{ repeats.length }}<small>组</small></div>
        <div class="kpi-sub">30 天内 3 次及以上 {{ data?.recurring_groups || 0 }} 组</div>
      </div>
    </div>

    <div class="grid g-2 mt">
      <div class="card">
        <div class="card-head">
          <div class="card-title">归因分布</div>
          <span class="muted xs">共 {{ data?.total || 0 }} 单</span>
        </div>
        <div class="card-body tight">
          <div class="tbl-wrap">
            <table class="tbl">
              <thead>
                <tr>
                  <th>归因结论</th>
                  <th class="num">数量</th>
                  <th>占比</th>
                  <th class="num">比例</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in data?.attribution_stats || []" :key="a.code">
                  <td>
                    <div class="tbl-cell">
                      <span class="strong">{{ a.name }}</span>
                      <span v-if="a.ops" class="badge red">运维责任</span>
                    </div>
                  </td>
                  <td class="num">{{ a.count }}</td>
                  <td style="width: 45%">
                    <div class="bar"><i :style="{ width: a.percent + '%', background: a.ops ? '#dc2626' : '#94a3b8' }"></i></div>
                  </td>
                  <td class="num muted">{{ Math.round(a.percent) }}%</td>
                </tr>
                <tr v-if="!(data?.attribution_stats || []).length">
                  <td colspan="4"><div class="empty"><div class="big">◌</div>当前筛选下没有归因数据</div></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">处置建议</div>
          <a class="btn-link xs" @click="$router.push('/improvements')">改进计划 →</a>
        </div>
        <div class="card-body">
          <div class="hint" style="line-height: 1.9">
            · 运维责任类归因（变更、配置、巡检监控、容量）应在本周内形成改进项，并由管理员审批后执行；<br />
            · 同一项目、同一归类故障 30 天内出现 3 次及以上即判定为反复发生，需回看前一次改进是否验证通过；<br />
            · 归因由关单人在关闭故障时填写，管理员发现偏差可在故障详情中修订；<br />
            · 非运维责任归因（代码、厂商、硬件）需推动研发或供应商闭环，并保留证据。
          </div>
        </div>
      </div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">重复故障明细</div>
        <span class="muted xs">按发生次数排序，点击行查看该组全部故障单</span>
      </div>
      <div class="card-body tight">
        <div class="tbl-wrap" v-loading="loading">
          <table class="tbl">
            <thead>
              <tr>
                <th>故障归类</th>
                <th class="num">次数</th>
                <th>发生区间</th>
                <th>平均间隔</th>
                <th>最近归因</th>
                <th>判定</th>
                <th class="right">当前状态</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="g in pageRows" :key="g.key" class="clickable" @click="openGroup(g)">
                <td>
                  <div class="tbl-cell stack">
                    <div class="strong">{{ g.category_name || g.category }}</div>
                    <div class="muted xs">
                      {{ g.project_name || '未关联项目' }} · 最近：<span :class="{ nil: (g.recent_title || '—') === '—' }">{{ g.recent_title || '—' }}</span> · <span :class="{ nil: (g.recent_code || '—') === '—' }">{{ g.recent_code || '—' }}</span>
                    </div>
                  </div>
                </td>
                <td class="num strong" style="white-space: nowrap">{{ g.total }} 次</td>
                <td class="xs">
                  <div class="tbl-cell">{{ fmtTime(g.first_at, 'MM-DD') }} → {{ fmtTime(g.last_at, 'MM-DD') }}</div>
                </td>
                <td class="xs">
                  <div class="tbl-cell" style="white-space: nowrap">
                    <span :class="{ nil: !g.avg_gap_days }">{{ g.avg_gap_days ? g.avg_gap_days + ' 天/次' : '—' }}</span>
                  </div>
                </td>
                <td>
                  <div class="tbl-cell">
                    <span :class="{ nil: (g.latest_attr_name || '—') === '—' }">{{ g.latest_attr_name || '—' }}</span>
                    <span v-if="g.ops_responsible" class="badge red">运维</span>
                  </div>
                </td>
                <td>
                  <div class="tbl-cell">
                    <span v-if="g.recurring" class="badge amber">反复发生</span>
                    <span v-else class="badge gray">未达阈值</span>
                  </div>
                </td>
                <td class="right">
                  <div class="tbl-cell end">
                    <span v-if="g.open_count" class="badge blue">未闭合 {{ g.open_count }}</span>
                    <span v-else class="badge green">均已关闭</span>
                  </div>
                </td>
              </tr>
              <tr v-if="!repeats.length">
                <td colspan="7"><div class="empty"><div class="big">◌</div>窗口内没有重复发生的故障</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="repeats.length" class="card-foot pager">
        <span class="pager-info">共 {{ repeats.length }} 条 · 第 {{ page }} / {{ totalPages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="step(-1)">上一页</button>
        <button class="btn sm" :disabled="page >= totalPages" @click="step(1)">下一页</button>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="`${active?.category_name || ''}（${active?.total || 0} 次）`" width="860px">
      <template v-if="active">
        <div class="detail-meta mb">
          <span>{{ active.project_name || '未关联项目' }}</span>
          <span>故障归类：{{ active.category_name || active.category }}</span>
          <span>首次 {{ fmtTime(active.first_at) }}</span>
          <span>最近 {{ fmtTime(active.last_at) }}</span>
          <span>平均间隔 <span :class="{ nil: !active.avg_gap_days }">{{ active.avg_gap_days ? active.avg_gap_days + ' 天' : '—' }}</span></span>
          <span>最近归因 <span :class="{ nil: (active.latest_attr_name || '—') === '—' }">{{ active.latest_attr_name || '—' }}</span></span>
        </div>
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>编号</th>
                <th>故障标题</th>
                <th>级别</th>
                <th>发生时间</th>
                <th>归因</th>
                <th>状态</th>
                <th class="right">操作</th>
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
                  <button class="btn sm" @click="goDetail(inc.id)">详情</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">关闭</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { analyticsApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { fmtTime } from '@/utils/format'

const WINDOWS = [
  { value: '30', label: '近 30 天' },
  { value: '90', label: '近 90 天' },
  { value: '180', label: '近 180 天' },
  { value: 'all', label: '全部时间' }
]

const router = useRouter()
const meta = useMetaStore()

const win = ref('90')
const projectId = ref<number | string>('')
const data = ref<any>(null)
const loading = ref(false)
const page = ref(1)
const dialogVisible = ref(false)
const active = ref<any>(null)

const winLabel = computed(() => (win.value === 'all' ? '全部时间' : `近 ${win.value} 天`))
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

const levelBadge = (level: string) => ({ P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' } as Record<string, string>)[level] || 'gray'
const statusBadge = (status: string) => ({ open: 'gray', processing: 'blue', resolved: 'purple', closed: 'green' } as Record<string, string>)[status] || 'gray'
const statusLabel = (status: string) => ({ open: '待处理', processing: '处理中', resolved: '已解决', closed: '已关闭', reopened: '已重开' } as Record<string, string>)[status] || status

onMounted(async () => {
  // 与原型一致：默认全部项目 + 近 90 天，不沿用上次的筛选。
  win.value = '90'
  projectId.value = ''
  await load()
})
</script>
