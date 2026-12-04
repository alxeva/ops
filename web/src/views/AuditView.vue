<template>
  <div class="page">
    <div class="grid g-4 mb">
      <div class="card kpi">
        <div class="kpi-k">审计记录总数</div>
        <div class="kpi-v">{{ total }}</div>
        <div class="kpi-sub">全部关键操作留痕</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">今日操作</div>
        <div class="kpi-v">{{ todayTotal }}</div>
        <div class="kpi-sub">{{ today() }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">涉及操作人</div>
        <div class="kpi-v">{{ actorOptions.length }}</div>
        <div class="kpi-sub">当前身份：<span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></div>
      </div>
      <div class="card kpi">
        <div class="kpi-k">覆盖对象类型</div>
        <div class="kpi-v">{{ targetOptions.length }}</div>
        <div class="kpi-sub">人员 / 排班 / 任务 / 故障 / 改进…</div>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">操作记录</div>
        <span class="muted xs">筛选中：{{ total }} 条</span>
      </div>
      <div class="card-body tight">
        <div class="filter-bar">
          <div class="field inline">
            <label>操作人</label>
            <el-select v-model="filters.actor" size="small" style="width: 130px">
              <el-option label="全部" value="all" />
              <el-option v-for="a in actorOptions" :key="a.value" :label="a.label" :value="a.value" />
            </el-select>
          </div>
          <div class="field inline">
            <label>对象类型</label>
            <el-select v-model="filters.target" size="small" style="width: 130px">
              <el-option label="全部" value="all" />
              <el-option v-for="t in targetOptions" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
          </div>
          <div class="field inline">
            <label>开始日期</label>
            <el-date-picker
              v-model="filters.from"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              placeholder="开始日期"
              style="width: 130px"
            />
          </div>
          <div class="field inline">
            <label>结束日期</label>
            <el-date-picker
              v-model="filters.to"
              type="date"
              value-format="YYYY-MM-DD"
              size="small"
              placeholder="结束日期"
              style="width: 130px"
            />
          </div>
          <div class="field inline grow">
            <label>关键字</label>
            <el-input v-model="filters.q" size="small" placeholder="人员 / 动作 / 详情" clearable />
          </div>
        </div>
      </div>
      <div class="card-body tight" v-loading="loading">
        <div class="card-head inner">
          <div class="muted xs">共 {{ total }} 条</div>
        </div>
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 150px">时间</th>
                <th style="width: 100px">操作人</th>
                <th style="width: 130px">动作</th>
                <th style="width: 110px">对象</th>
                <th>详情</th>
                <th style="width: 100px">关联</th>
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
                    :title="`查看${objectLabel(row.object_type)}`"
                    @click="openLink(row)"
                  >{{ refText(row) }}</a>
                  <span v-else-if="row.object_id" class="mono muted">{{ refText(row) }}</span>
                  <span v-else class="muted nil">—</span>
                </td>
              </tr>
              <tr v-if="!rows.length">
                <td colspan="6"><div class="empty">没有符合条件的审计记录</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="total" class="card-foot pager">
        <span class="pager-info">共 {{ total }} 条 · 第 {{ page }} / {{ pages }} 页</span>
        <span class="spacer"></span>
        <button class="btn sm" :disabled="page <= 1" @click="page--; load()">上一页</button>
        <button class="btn sm" :disabled="page >= pages" @click="page++; load()">下一页</button>
      </div>
    </div>
    <div class="hint mt-s">
      所有变更由 Store 层在写入时自动记录，包含操作人、时间、动作、对象与详情；审批、改派、关单等闭环动作均在此可追溯。
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { auditApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtTime, today } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()

const OBJECT_LABEL: Record<string, string> = {
  incident: '故障单',
  improvement: '改进计划',
  task: '任务',
  task_item: '任务检查项',
  leave: '请假审批',
  user: '人员',
  team: '班组',
  shift: '班次',
  dict: '数据字典',
  sla: 'SLA 配置',
  kpi_weight: 'KPI 权重',
  webhook_token: '告警 Token',
  handover: '人员交接',
  schedule_plan: '排班计划',
  duty_adjustment: '顶班改派',
  project: '项目',
  holiday: '节假日',
  inspection_template: '巡检模板',
  knowledge: '知识库',
  report_daily_stat: '统计快照'
}

const ACTION_LABEL: Record<string, string> = {
  'auth.login': '登录',
  'auth.logout': '退出登录',
  'auth.profile': '修改资料',
  'auth.password': '修改密码',
  'user.create': '新增人员',
  'user.update': '编辑人员',
  'user.status': '启停账号',
  'user.reset_password': '重置密码',
  'team.create': '新增班组',
  'team.update': '编辑班组',
  'team.delete': '删除班组',
  'shift.create': '新增班次',
  'shift.update': '编辑班次',
  'shift.delete': '删除班次',
  'dict.create': '新增字典',
  'dict.update': '编辑字典',
  'dict.delete': '删除字典',
  'sla.update': '更新 SLA',
  'kpi.weight': '调整 KPI 权重',
  'webhook.token.generate': '生成告警 Token',
  'webhook.token.revoke': '撤销告警 Token',
  'incident.create': '登记故障',
  'incident.from_task': '任务转故障',
  'incident.update': '编辑故障',
  'incident.note': '追加进展',
  'incident.close': '关闭故障',
  'incident.reopen': '重开故障',
  'incident.attribution': '调整归因',
  'incident.handover': '故障交接',
  'improvement.create': '新增改进',
  'improvement.resubmit': '重新提交改进',
  'improvement.approve': '审批通过改进',
  'improvement.reject': '驳回改进',
  'improvement.progress': '更新改进进展',
  'task.create': '生成巡检任务',
  'task.complete': '完成任务',
  'task.cancel': '取消任务',
  'task.handover': '任务交接',
  'task.item.update': '更新任务项',
  'task.item.unlink_incident': '解除任务关联故障',
  'task.sync_duty': '同步值班任务',
  'task.leave_sync': '请假同步任务',
  'task.leave_restore': '销假恢复任务',
  'leave.create': '提交请假',
  'leave.withdraw': '撤回请假',
  'leave.approve': '审批通过请假',
  'leave.reject': '驳回请假',
  'leave.revoke': '撤销请假',
  'schedule.plan.create': '新增排班计划',
  'schedule.plan.update': '编辑排班计划',
  'schedule.plan.status': '启停排班计划',
  'schedule.plan.delete': '删除排班计划',
  'holiday.create': '新增节假日',
  'holiday.update': '编辑节假日',
  'holiday.delete': '删除节假日',
  'project.save': '保存项目',
  'template.create': '新增巡检模板',
  'template.update': '编辑巡检模板',
  'template.status': '启停巡检模板',
  'template.delete': '删除巡检模板',
  'knowledge.create': '新增知识',
  'knowledge.update': '编辑知识',
  'knowledge.draft.save': '保存草稿',
  'knowledge.publish': '发布知识',
  'knowledge.restore': '恢复知识版本',
  'knowledge.delete': '删除知识',
  'handover.execute': '执行人员交接',
  'stat.recalc': '重算统计'
}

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
const targetOptions = computed(() => Object.keys(OBJECT_LABEL).map((value) => ({ value, label: objectLabel(value) })))

const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

watch([() => filters.actor, () => filters.target, () => filters.from, () => filters.to, () => filters.q], () => {
  page.value = 1
  load()
})

function actionLabel(action: string) {
  if (action && action.startsWith('schedule.adjust.')) return '顶班改派'
  return ACTION_LABEL[action] || action || '—'
}

function actionCls(action: string) {
  const label = actionLabel(action)
  if (/驳回|停用|删除|清空/.test(label)) return 'red'
  if (/通过|完成|关闭|启用|验证/.test(label)) return 'green'
  if (/新增|新建|登记/.test(label)) return 'blue'
  if (/编辑|调整|复制|变更|记录|跟进/.test(label)) return 'amber'
  return 'gray'
}

function objectLabel(type: string) {
  return OBJECT_LABEL[type] || type || '—'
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
