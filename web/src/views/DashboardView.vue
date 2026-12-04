<template>
  <div class="page">
    <div class="row wrap mb">
      <div class="hint">
        今日 {{ todayStr }} {{ weekdayCN }}，当前登录：<span class="strong">{{ auth.user?.name }}</span>（{{ auth.roleLabel }}）。
      </div>
      <div class="spacer"></div>
      <button class="btn" @click="openLeave">发起请假</button>
      <button class="btn" @click="openIncident">登记故障</button>
      <button v-if="auth.isManager || auth.user?.role === 'duty'" class="btn primary" @click="openPlanTask">{{ auth.isManager ? '新建计划任务' : '新建任务' }}</button>
    </div>

    <div class="grid g-4">
      <div class="card kpi">
        <div class="kpi-label">今日当班</div>
        <div class="kpi-value">{{ metrics.on_duty }}<small> 人次</small></div>
        <div class="kpi-sub">{{ shiftNames ? `${shiftNames} · 三班倒` : '三班倒' }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">我的待办任务</div>
        <div class="kpi-value">{{ metrics.my_tasks }}<small> 个</small></div>
        <div class="kpi-sub">今日未完成检查项 {{ pendingItems }} 项</div>
      </div>
      <div class="card kpi" :class="{ alert: Boolean(metrics.has_p1) }">
        <div class="kpi-label">未闭合故障</div>
        <div class="kpi-value">{{ metrics.open_incidents }}<small> 单</small></div>
        <div class="kpi-sub">P1/P2 {{ p12Count }} 单</div>
      </div>
      <div class="card kpi" :class="{ alert: Boolean(metrics.pending_approvals) }">
        <div class="kpi-label">待我审批</div>
        <div class="kpi-value">{{ metrics.pending_approvals }}<small> 条</small></div>
        <div class="kpi-sub">
          {{ data?.can_approve ? `请假 ${pendingLeaves.length} · 改进项 ${pendingImps.length}` : '值班员无审批权限' }}
        </div>
      </div>
    </div>

    <div class="grid g-dash mt">
      <div class="col-stack">
        <div class="card">
          <div class="card-head">
            <div class="card-title">今日当班 <span class="muted xs">（请假显示顶班人）</span></div>
          </div>
          <div class="card-body">
            <div v-if="!shiftGroups.length" class="empty">
              <div class="big">▦</div>
              今日暂无排班
            </div>
            <div v-for="group in shiftGroups" :key="group.shift.id" class="duty-row">
              <div class="duty-shift">
                <span class="chip" :style="shiftChipStyle(group.shift)">
                  {{ group.shift.name }} {{ group.shift.start_time }}-{{ group.shift.end_time }}
                </span>
              </div>
              <div class="tag-row">
                <template v-for="(p, idx) in group.people" :key="idx">
                  <span v-if="!p.user?.name" class="badge red">空缺 · 无人顶班</span>
                  <template v-else-if="p.planned">
                    <span class="badge green">顶班 {{ p.user.name }}</span>
                    <span class="badge red">{{ p.planned.name }} 请假</span>
                  </template>
                  <span v-else class="badge blue">{{ p.user.name }} · <span :class="{ nil: (p.user.team || '—') === '—' }">{{ p.user.team || '—' }}</span></span>
                </template>
              </div>
            </div>
          </div>
          <div class="card-foot">值班员可在排班表对当天发起请假；主管审批通过后自动生成顶班与任务改派。</div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">项目今日概览</div>
            <a class="btn-link" @click="$router.push('/projects')">项目管理 →</a>
          </div>
          <div class="card-body tight">
            <el-table
              :data="data?.projects || []"
              size="small"
              class="clickable-table"
              @row-click="(row: any) => $router.push(`/projects/${row.id}`)"
            >
              <template #empty>
                <div class="empty"><div class="big">▦</div>暂无项目</div>
              </template>
              <el-table-column label="项目" min-width="190">
                <template #default="{ row }">
                  <div style="font-weight: 600">{{ row.name }}</div>
                  <div class="mono muted" style="font-size: 11px">{{ row.code }}</div>
                  <div class="tag-row" style="margin-top: 3px">
                    <span v-for="env in row.env_codes || []" :key="env" class="badge gray">{{ envLabel(env) }}</span>
                    <span v-if="!row.env_codes?.length" class="muted xs">—</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="88">
                <template #default="{ row }">
                  <span class="badge" :class="projectCls(row.status)">{{ projectLabel(row.status) }}</span>
                </template>
              </el-table-column>
              <el-table-column label="今日任务" width="90" align="right">
                <template #default="{ row }">{{ row.today_done }} / {{ row.today_tasks }}</template>
              </el-table-column>
              <el-table-column label="未闭合故障" width="102" align="right">
                <template #default="{ row }">
                  <span v-if="row.open_incidents" class="badge red">{{ row.open_incidents }}</span>
                  <span v-else class="muted">0</span>
                </template>
              </el-table-column>
              <el-table-column label="进行中改进" width="100" align="right">
                <template #default="{ row }">{{ row.ongoing_improvements || 0 }}</template>
              </el-table-column>
              <el-table-column label="负责人" width="90">
                <template #default="{ row }"><span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </div>

      <div class="col-stack">
        <div v-if="reminders.length" class="card reminder-card">
          <div class="card-head">
            <div class="card-title">⚠ 重点提醒 <span class="badge red">{{ reminders.length }}</span></div>
            <a class="btn-link" @click="$router.push('/attribution')">查看分析 →</a>
          </div>
          <div class="card-body">
            <div v-for="g in reminders.slice(0, 2)" :key="g.key" class="reminder-item">
              <div class="strong" style="font-size: 13px">
                {{ g.project_name || '未关联项目' }} · {{ g.category_name || g.category }}
                <span class="badge red">{{ g.count_30d }} 次</span>
              </div>
              <div class="muted xs" style="margin-top: 2px">
                归因：{{ g.ops_responsible ? '运维责任' : '待确认' }} · 最近 {{ fmtTime(g.last_at) }}
              </div>
            </div>
            <div v-if="reminders.length > 2" class="muted xs" style="padding: 6px 0 2px">
              另有 {{ reminders.length - 2 }} 组，详见归因分析
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">待办审批与请假</div>
            <a class="btn-link" @click="$router.push('/approvals')">全部 →</a>
          </div>
          <div class="card-body tight">
            <el-table
              v-if="pendingRows.length"
              :data="pendingRows"
              size="small"
              class="clickable-table"
              :show-header="false"
              @row-click="onPendingRow"
            >
              <el-table-column label="待审批" min-width="190">
                <template #default="{ row }">
                  <div style="font-weight: 600">{{ row.title }}</div>
                  <div class="muted xs">{{ row.sub }}</div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="92" align="right">
                <template #default="{ row }">
                  <span class="badge amber">{{ row.tag }}</span>
                </template>
              </el-table-column>
            </el-table>
            <div v-else class="empty"><div class="big">✓</div>没有待审批的申请</div>
          </div>

          <div v-if="recentLeaves.length" class="card-body" style="border-top: 1px solid #f1f4f7">
            <div
              v-for="lv in recentLeaves"
              :key="lv.id"
              class="leave-line"
              :class="{ link: auth.isManager }"
              @click="auth.isManager && $router.push('/approvals')"
            >
              <div>
                <div style="font-weight: 600; font-size: 13px">{{ leaveDateText(lv) }} · {{ lv.user?.name }}</div>
                <div class="muted xs">{{ lv.reason }}</div>
              </div>
              <div style="text-align: right">
                <span class="badge" :class="leaveCls(lv.status)">{{ leaveLabel(lv.status) }}</span>
                <div v-if="lv.status === 'approved'" class="muted xs" style="margin-top: 4px">
                  顶班 {{ backupNames(lv) }}
                </div>
              </div>
            </div>
          </div>
          <div v-if="auth.isManager" class="card-foot">
            请假通过时必须指定顶班人并自动改派任务；改进项通过时须指派责任人，随后进入执行。
          </div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">未闭合故障</div>
            <a class="btn-link" @click="$router.push('/incidents')">全部 →</a>
          </div>
          <div class="card-body tight">
            <el-table
              :data="(data?.open_incidents || []).slice(0, 6)"
              size="small"
              class="clickable-table"
              :show-header="false"
              @row-click="(row: any) => $router.push(`/incidents/${row.id}`)"
            >
              <template #empty>
                <div class="empty"><div class="big">✓</div>所有故障均已关闭</div>
              </template>
              <el-table-column label="等级" width="62">
                <template #default="{ row }">
                  <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
                </template>
              </el-table-column>
              <el-table-column label="故障" min-width="170">
                <template #default="{ row }">
                  <div style="font-weight: 600; font-size: 12.5px">{{ row.title }}</div>
                  <div class="muted xs">
                    {{ row.incident_no }} · {{ fmtTime(row.created_at) }} · {{ row.scope || '未填影响范围' }}
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="78" align="right">
                <template #default="{ row }">
                  <span class="badge" :class="incidentCls(row.status)">{{ incidentLabel(row.status) }}</span>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </div>
    </div>

    <div class="card" style="margin-top: 16px">
      <div class="card-head">
        <div class="card-title">我的今日任务 <span class="muted xs">（含计划任务与巡检实例）</span></div>
        <a class="btn-link" @click="$router.push('/tasks')">任务中心 →</a>
      </div>
      <div class="card-body tight">
        <el-table
          :data="data?.my_tasks || []"
          size="small"
          class="clickable-table"
          @row-click="(row: any) => $router.push(`/tasks/${row.id}`)"
        >
          <template #empty>
            <div class="empty"><div class="big">✓</div>今天没有分配给您的任务</div>
          </template>
          <el-table-column label="任务" min-width="220">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.title }}</div>
              <div v-if="row.description" class="muted xs">{{ row.description }}</div>
            </template>
          </el-table-column>
          <el-table-column label="来源 / 项目" min-width="150">
            <template #default="{ row }">
              <span class="badge" :class="row.kind === 'plan' ? 'purple' : 'gray'">
                {{ row.kind === 'plan' ? '计划任务' : '巡检实例' }}
              </span>
              <div class="muted xs" style="margin-top: 4px">
                {{ row.project_name || '未关联项目' }} · {{ envLabel(row.env_code) }}
              </div>
            </template>
          </el-table-column>
          <el-table-column label="班次 / 时间" width="140">
            <template #default="{ row }">
              <span v-if="row.shift_name">{{ row.shift_name }}</span>
              <span v-else class="muted"><span :class="{ nil: (row.task_time || '—') === '—' }">{{ row.task_time || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column label="检查项进度" width="120">
            <template #default="{ row }">
              {{ row.progress?.done || 0 }} / {{ row.progress?.total || 0 }}
              <span class="muted xs">{{ progressPct(row) }}%</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <span class="badge" :class="taskCls(row)">{{ taskLabel(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" align="right">
            <template #default="{ row }">
              <a class="btn-link xs" @click.stop="goTask(row.id)">{{ row.status === 'done' ? '查看' : '执行' }}</a>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="leaveVisible" title="发起请假申请" width="560px">
      <el-form :model="leaveForm" label-width="96px">
        <el-form-item label="请假人">
          <el-input :model-value="`${auth.user?.name}（${auth.roleLabel}）`" disabled />
        </el-form-item>
        <el-form-item label="开始日期" required>
          <el-date-picker v-model="leaveForm.start_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="结束日期" required>
          <el-date-picker v-model="leaveForm.end_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="请假方式">
          <el-radio-group v-model="leaveForm.mode" :disabled="multiDayLeave">
            <el-radio value="full">全天</el-radio>
            <el-radio value="hours">按小时</el-radio>
          </el-radio-group>
          <div class="muted xs" style="width: 100%">跨天请假仅支持全天；按小时请假仅限单日。</div>
        </el-form-item>
        <el-form-item v-if="leaveForm.mode === 'hours'" label="请假时段" required>
          <el-time-picker v-model="leaveForm.start_time" value-format="HH:mm" format="HH:mm" placeholder="开始" />
          <span style="margin: 0 8px">至</span>
          <el-time-picker v-model="leaveForm.end_time" value-format="HH:mm" format="HH:mm" placeholder="结束" />
        </el-form-item>
        <el-form-item label="涉及班次" required>
          <el-select v-model="leaveForm.shift_id" placeholder="请选择需要请假的班次" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="请假事由" required>
          <el-input v-model="leaveForm.reason" type="textarea" :rows="3" placeholder="例如：家属手术需要陪护，申请调休一天" />
        </el-form-item>
      </el-form>
      <el-alert
        type="info"
        :closable="false"
        show-icon
        title="提交后进入主管待办；主管审批通过时必须指定顶班人，系统会自动把当班任务改派给顶班人。"
      />
      <template #footer>
        <el-button @click="leaveVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitLeave">提交申请</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="incidentVisible" title="登记故障单" width="640px">
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item label="故障标题" required>
          <el-input v-model="incidentForm.title" maxlength="120" show-word-limit placeholder="简要描述现象" />
        </el-form-item>
        <el-form-item label="故障等级" required>
          <el-radio-group v-model="incidentForm.level">
            <el-radio-button value="P1">P1</el-radio-button>
            <el-radio-button value="P2">P2</el-radio-button>
            <el-radio-button value="P3">P3</el-radio-button>
            <el-radio-button value="P4">P4</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="故障归类" required>
          <el-select v-model="incidentForm.category" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="所属项目">
          <el-select v-model="incidentForm.project_id" clearable style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="部署环境" required>
          <el-select v-model="incidentForm.env_code" clearable style="width: 100%">
            <el-option v-for="code in envOptions" :key="code" :label="envLabel(code)" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item label="影响范围"><el-input v-model="incidentForm.scope" placeholder="如：核心交易 / 支付链路" /></el-form-item>
        <el-form-item label="现象描述"><el-input v-model="incidentForm.description" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="incidentVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitIncident">创建故障单</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="planVisible" title="新建计划任务" width="640px">
      <el-form :model="planForm" label-width="96px">
        <el-form-item label="任务标题" required>
          <el-input v-model="planForm.title" placeholder="例如：核心交易库索引优化实施" />
        </el-form-item>
        <el-form-item label="所属项目">
          <el-select v-model="planForm.project_id" clearable placeholder="不关联项目" style="width: 100%" @change="onPlanProjectChange">
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="部署环境" required>
          <el-select v-model="planForm.env_code" :disabled="!planEnvOptions.length" style="width: 100%">
            <el-option v-if="!planEnvOptions.length" label="不关联项目" value="" />
            <el-option v-for="code in planEnvOptions" :key="code" :label="envLabel(code)" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item label="负责人" required>
          <el-select v-model="planForm.assignee_id" filterable :disabled="!auth.isManager" style="width: 100%">
            <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
          <div v-if="!auth.isManager" class="muted xs" style="margin-top: 4px">值班期间新建任务，责任人固定为本人</div>
        </el-form-item>
        <el-form-item label="计划日期" required>
          <el-date-picker v-model="planForm.task_date" type="date" value-format="YYYY-MM-DD" style="width: 180px" />
          <el-time-picker
            v-model="planForm.task_time"
            value-format="HH:mm"
            format="HH:mm"
            placeholder="计划时间"
            style="width: 150px; margin-left: 8px"
          />
        </el-form-item>
        <el-form-item label="执行项" required>
          <el-input
            v-model="planForm.items_text"
            type="textarea"
            :rows="4"
            placeholder="每行一条"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="planForm.description" placeholder="变更单号、协作方等" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="planVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitPlanTask">创建任务</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { dashboardApi, incidentApi, leaveApi, taskApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { fmtTime, today as todayFn } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
const data = ref<any>(null)
const todayStr = todayFn()
const submitting = ref(false)
const leaveVisible = ref(false)
const incidentVisible = ref(false)
const planVisible = ref(false)

const envOptions = computed(() => meta.envItems.map((d) => d.code))

const metrics = computed(
  () => data.value?.metrics || { on_duty: 0, my_tasks: 0, open_incidents: 0, pending_approvals: 0, has_p1: false }
)
const shiftGroups = computed(() => (data.value?.shifts || []).filter((g: any) => g.people?.length))
const shiftNames = computed(() => (data.value?.shifts || []).map((g: any) => g.shift?.name).filter(Boolean).join(' / '))
const reminders = computed(() => data.value?.reminders || [])
const myTasks = computed(() => data.value?.my_tasks || [])
const pendingLeaves = computed(() => data.value?.pending_leaves || [])
const pendingImps = computed(() => data.value?.pending_improvements || [])
const recentLeaves = computed(() => data.value?.recent_leaves || [])

const pendingItems = computed(() =>
  myTasks.value.reduce((sum: number, t: any) => sum + Math.max(0, (t.progress?.total || 0) - (t.progress?.done || 0)), 0)
)
const p12Count = computed(() =>
  (data.value?.open_incidents || []).filter((i: any) => i.level === 'P1' || i.level === 'P2').length
)

const pendingRows = computed(() => [
  ...pendingLeaves.value.map((l: any) => ({
    kind: 'leave',
    id: l.id,
    title: `${l.user?.name || '—'} · ${leaveDateText(l)}`,
    sub: `请假 · ${l.reason || '—'}`,
    tag: data.value?.can_approve ? '待我审批' : '待主管审批'
  })),
  ...pendingImps.value.map((m: any) => ({
    kind: 'improvement',
    id: m.id,
    title: m.title,
    sub: `改进项 · 提交人 ${m.submitter?.name || '—'} · ${m.project_name || '未关联项目'}`,
    tag: data.value?.can_approve ? '待我审批' : '待主管审批'
  }))
])

const leaveForm = reactive({
  start_date: todayFn(),
  end_date: todayFn(),
  shift_id: '',
  mode: 'full',
  start_time: '09:00',
  end_time: '12:00',
  reason: ''
})

const multiDayLeave = computed(() => Boolean(leaveForm.start_date && leaveForm.end_date && leaveForm.start_date !== leaveForm.end_date))

const incidentForm = reactive({
  title: '',
  level: 'P3',
  category: '',
  project_id: '',
  env_code: 'prod',
  scope: '',
  description: ''
})

const planForm = reactive<any>({
  title: '',
  description: '',
  project_id: '',
  env_code: '',
  task_date: todayFn(),
  task_time: '10:00',
  assignee_id: '',
  items_text: ''
})

const planEnvOptions = computed(() => {
  const p: any = planForm.project_id ? meta.project(planForm.project_id) : null
  const list: string[] = p?.env_codes || []
  if (planForm.env_code && !list.includes(planForm.env_code)) return [...list, planForm.env_code]
  return list
})

const weekdayCN = computed(() => `周${['日', '一', '二', '三', '四', '五', '六'][new Date().getDay()]}`)

const envLabel = (code: string) => meta.envLabel(code) || '未指定'

function shiftChipStyle(shift: any) {
  const color = shift?.color || '#2563eb'
  return {
    background: `${color}1f`,
    borderColor: `${color}59`,
    color
  }
}

const PROJECT_STATUS: Record<string, [string, string]> = {
  planning: ['筹备中', 'gray'],
  active: ['进行中', 'blue'],
  paused: ['已暂停', 'amber'],
  done: ['已结项', 'green']
}
const projectLabel = (st: string) => PROJECT_STATUS[st]?.[0] || st || '—'
const projectCls = (st: string) => PROJECT_STATUS[st]?.[1] || 'gray'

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

const LEAVE_STATUS: Record<string, [string, string]> = {
  pending: ['待审批', 'amber'],
  approved: ['已通过', 'green'],
  rejected: ['已驳回', 'red'],
  withdrawn: ['已撤销', 'gray'],
  revoked: ['已销假', 'gray']
}
const leaveLabel = (st?: string) => LEAVE_STATUS[st || '']?.[0] || st || '—'
const leaveCls = (st?: string) => LEAVE_STATUS[st || '']?.[1] || 'gray'

function taskLabel(row: any) {
  if (row.status === 'done') return '已完成'
  if (row.status === 'cancelled') return '已取消'
  return (row.progress?.done || 0) > 0 ? '执行中' : '待执行'
}
function taskCls(row: any) {
  if (row.status === 'done') return 'green'
  if (row.status === 'cancelled') return 'gray'
  return (row.progress?.done || 0) > 0 ? 'blue' : 'gray'
}

function progressPct(row: any) {
  const total = row.progress?.total || 0
  const done = row.progress?.done || 0
  return total ? Math.round((done / total) * 100) : 0
}

function leaveDateText(lv: any) {
  if (!lv) return '—'
  return `${lv.start_date} ~ ${lv.end_date}`
}

function backupNames(lv: any) {
  const names = (lv.backups || []).map((b: any) => b.backup_user?.name).filter(Boolean)
  return names.length ? Array.from(new Set(names)).join('、') : '待指定'
}

async function load() {
  data.value = await dashboardApi.get()
}

function goTask(id: any) {
  router.push(`/tasks/${id}`)
}

function onPendingRow(row: any) {
  if (row.kind === 'leave') router.push('/approvals')
  else router.push(`/improvements/${row.id}`)
}

async function openLeave() {
  await meta.load()
  Object.assign(leaveForm, {
    start_date: todayFn(),
    end_date: todayFn(),
    shift_id: meta.shifts[0]?.id || '',
    mode: 'full',
    start_time: '09:00',
    end_time: '12:00',
    reason: ''
  })
  leaveVisible.value = true
}

async function openIncident() {
  await meta.load()
  Object.assign(incidentForm, {
    title: '',
    level: 'P3',
    category: meta.dictItems('incident_category')[0]?.code || '',
    project_id: meta.projects[0]?.id || '',
    env_code: 'prod',
    scope: '',
    description: ''
  })
  incidentVisible.value = true
}

function onPlanProjectChange() {
  const p: any = planForm.project_id ? meta.project(planForm.project_id) : null
  planForm.env_code = (p?.env_codes || [])[0] || ''
}

async function openPlanTask() {
  await meta.load()
  const project: any = meta.projects[0]
  Object.assign(planForm, {
    title: '',
    description: '',
    project_id: project?.id || '',
    env_code: project?.env_codes?.[0] || '',
    task_date: todayFn(),
    task_time: '10:00',
    // 值班员固定为本人；主管默认取第一个可选人员
    assignee_id: !auth.isManager && auth.user?.id ? auth.user.id : meta.users[0]?.id || '',
    items_text: ''
  })
  planVisible.value = true
}

async function submitLeave() {
  if (!leaveForm.start_date || !leaveForm.end_date) {
    ElMessage.warning('请选择请假日期')
    return
  }
  if (leaveForm.end_date < leaveForm.start_date) {
    ElMessage.warning('结束日期不能早于开始日期')
    return
  }
  if (!leaveForm.shift_id) {
    ElMessage.warning('请选择请假的班次')
    return
  }
  if (multiDayLeave.value && leaveForm.mode === 'hours') {
    ElMessage.warning('跨天请假仅支持全天')
    return
  }
  if (!leaveForm.reason.trim()) {
    ElMessage.warning('请填写请假事由')
    return
  }
  submitting.value = true
  try {
    await leaveApi.create({
      start_date: leaveForm.start_date,
      end_date: leaveForm.end_date,
      shift_id: leaveForm.shift_id,
      mode: leaveForm.mode,
      start_time: leaveForm.mode === 'hours' ? leaveForm.start_time : '',
      end_time: leaveForm.mode === 'hours' ? leaveForm.end_time : '',
      reason: leaveForm.reason
    })
    ElMessage.success('请假申请已提交，等待主管审批')
    leaveVisible.value = false
    await load()
  } finally {
    submitting.value = false
  }
}

async function submitIncident() {
  if (!incidentForm.title.trim()) {
    ElMessage.warning('请填写故障标题')
    return
  }
  submitting.value = true
  try {
    const res = await incidentApi.create(incidentForm)
    ElMessage.success('故障单已创建')
    incidentVisible.value = false
    await load()
    router.push(`/incidents/${res.id}`)
  } finally {
    submitting.value = false
  }
}

async function submitPlanTask() {
  if (!auth.isManager) planForm.assignee_id = auth.user?.id || ''
  if (!planForm.title.trim()) {
    ElMessage.warning('请填写任务标题')
    return
  }
  if (!planForm.task_date) {
    ElMessage.warning('请选择计划日期')
    return
  }
  if (planEnvOptions.value.length && !planForm.env_code) {
    ElMessage.warning('请选择部署环境')
    return
  }
  const items = String(planForm.items_text || '')
    .split('\n')
    .map((v: string) => v.trim())
    .filter(Boolean)
  if (!items.length) {
    ElMessage.warning('请至少填写一个执行项')
    return
  }
  submitting.value = true
  try {
    const res = await taskApi.createPlan({
      title: planForm.title.trim(),
      description: planForm.description,
      project_id: planForm.project_id,
      env_code: planForm.env_code,
      task_date: planForm.task_date,
      task_time: planForm.task_time || '10:00',
      assignee_id: planForm.assignee_id,
      items
    })
    ElMessage.success('计划任务已创建')
    planVisible.value = false
    await load()
    if (res?.id) router.push(`/tasks/${res.id}`)
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await load()
})
</script>

<style scoped>
.col-stack {
  display: flex;
  flex-direction: column;
  gap: 0;
}
.col-stack > .card {
  margin: 0;
}
.col-stack > .card + .card {
  margin-top: 14px;
}
.tag-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.duty-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 7px 0;
  border-bottom: 1px dashed var(--ops-border);
}
.duty-row:last-of-type {
  border-bottom: none;
}
.duty-shift {
  width: 132px;
  flex-shrink: 0;
}
.reminder-card {
  border-left: 3px solid #f59e0b;
}
.reminder-item {
  padding: 7px 0;
  border-bottom: 1px dashed var(--ops-border);
}
.reminder-item:last-of-type {
  border-bottom: none;
}
.leave-line {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 0;
  border-bottom: 1px dashed var(--ops-border);
}
.leave-line:last-of-type {
  border-bottom: none;
}
.leave-line.link {
  cursor: pointer;
}
.leave-line.link:hover {
  background: #f7faff;
}
:deep(.clickable-table tbody tr) {
  cursor: pointer;
}
</style>
