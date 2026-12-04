<template>
  <div class="page">
    <div class="row wrap mb">
      <span class="hint">项目关联任务、故障单与改进项；本页展示全部项目，不再提供项目筛选。</span>
      <span class="spacer"></span>
      <button v-if="auth.isManager" class="btn primary" @click="openCreate">新建项目</button>
      <span v-else class="badge gray">只读 · 仅主管/管理员可新建项目</span>
    </div>

    <div v-loading="loading" class="grid g-2">
      <div v-for="row in rows" :key="row.id" class="card" style="cursor: pointer" @click="goDetail(row)">
        <div class="card-head">
          <div class="card-title">{{ row.name }}</div>
          <span class="badge" :class="statusBadge(row.status)">{{ statusLabel(row.status) }}</span>
        </div>
        <div class="card-body">
          <div class="row wrap muted xs" style="gap: 10px; margin-bottom: 10px">
            <span class="mono">{{ row.code }}</span>
            <span>{{ periodText(row) }}</span>
            <span>负责人：<span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></span>
          </div>

          <div class="row wrap" style="gap: 6px; margin-bottom: 10px">
            <span class="muted xs">环境：</span>
            <template v-if="row.env_codes?.length">
              <span v-for="env in row.env_codes" :key="env" class="badge" :class="envBadge(env)" :title="env">
                {{ envLabel(env) }}
              </span>
            </template>
            <span v-else class="muted xs">—</span>
          </div>

          <div class="hint" style="margin-bottom: 12px"><span :class="{ nil: (row.description || '—') === '—' }">{{ row.description || '—' }}</span></div>

          <div class="grid g-3" style="gap: 8px">
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">今日任务</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px">{{ row.today_done || 0 }} / {{ row.today_tasks || 0 }}</div>
            </div>
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">未闭合故障</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px" :style="row.open_incidents ? 'color:#b91c1c' : ''">{{ row.open_incidents || 0 }}</div>
            </div>
            <div class="kpi" style="border: 1px solid #eef1f4; border-radius: 6px; padding: 8px 10px">
              <div class="kpi-label xs">进行中改进</div>
              <div class="strong" style="font-size: 16px; margin-top: 2px">{{ row.ongoing_improvements || 0 }}</div>
            </div>
          </div>

          <div class="row wrap mt" style="gap: 6px">
            <span class="muted xs">成员：</span>
            <span class="badge gray"><span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></span>
            <span class="badge gray">成员 {{ row.member_count || 0 }} 人</span>
          </div>
        </div>
      </div>

      <div v-if="!rows.length && !loading" class="card">
        <div class="card-body"><div class="empty"><div class="big">◌</div>暂无项目，点击右上角新建项目</div></div>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" title="新建项目" width="720px">
      <div class="field-row">
        <div class="field">
          <label>项目名称<span class="req">*</span></label>
          <el-input v-model="form.name" placeholder="如：订单系统稳定性专项" />
        </div>
        <div class="field">
          <label>项目编号<span class="req">*</span></label>
          <el-input v-model="form.code" placeholder="OPS-2026-004" />
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>负责人<span class="req">*</span></label>
          <el-select v-model="form.owner_id" filterable style="width: 100%">
            <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </div>
        <div class="field">
          <label>状态</label>
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-for="(v, k) in PROJECT_STATUS" :key="k" :label="v.label" :value="k" />
          </el-select>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>开始时间<span class="req">*</span></label>
          <el-date-picker v-model="form.start_date" type="date" value-format="YYYY-MM-DD" placeholder="选择开始日期" style="width: 100%" />
        </div>
        <div class="field">
          <label>结束时间</label>
          <el-date-picker v-model="form.end_date" type="date" value-format="YYYY-MM-DD" placeholder="留空表示长期" style="width: 100%" />
          <div class="hint">留空表示长期项目，不设截止日期。</div>
        </div>
      </div>
      <div class="field">
        <label>部署环境<span class="req">*</span></label>
        <el-checkbox-group v-model="form.env_codes">
          <el-checkbox v-for="env in envList" :key="env" :value="env">{{ envLabel(env) }}<span class="muted xs">（{{ env }}）</span></el-checkbox>
        </el-checkbox-group>
        <div class="hint">可多选：项目的任务、故障与告警接入 Token 均需归属到具体环境。</div>
      </div>
      <div class="field">
        <label>参与人</label>
        <el-select v-model="form.member_ids" multiple filterable style="width: 100%">
          <el-option v-for="u in memberCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
        </el-select>
        <div class="hint">管理员账号不可作为参与人</div>
      </div>
      <div class="field">
        <label>项目说明</label>
        <el-input v-model="form.description" type="textarea" :rows="3" />
      </div>
      <template #footer>
        <button class="btn" @click="dialogVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submit">保存项目</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { projectApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { today } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()
const meta = useMetaStore()
const rows = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)

const envList = computed(() => meta.envItems.map((d) => d.code))
// 参与人候选：排除管理员账号
const memberCandidates = computed(() => meta.users.filter((u) => u.role !== 'admin'))
const PROJECT_STATUS: Record<string, { label: string; badge: string }> = {
  planning: { label: '筹备中', badge: 'gray' },
  active: { label: '进行中', badge: 'blue' },
  paused: { label: '已暂停', badge: 'amber' },
  done: { label: '已结项', badge: 'green' }
}

const form = reactive<any>({
  code: '',
  name: '',
  status: 'planning',
  owner_id: '',
  start_date: '',
  end_date: '',
  env_codes: ['prod'],
  member_ids: [],
  description: ''
})

const envLabel = (code: string) => meta.envLabel(code)
const envBadge = (code: string) => ({ prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' } as Record<string, string>)[code] || 'gray'
const statusLabel = (status: string) => PROJECT_STATUS[status]?.label || status || '—'
const statusBadge = (status: string) => PROJECT_STATUS[status]?.badge || 'gray'
const periodText = (p: any) => `${p.start_date || '—'}${p.end_date ? ` ~ ${p.end_date}` : ' 起 · 长期'}`

async function load() {
  loading.value = true
  try {
    const res = await projectApi.list()
    rows.value = res || []
  } finally {
    loading.value = false
  }
}

function goDetail(row: any) {
  router.push(`/projects/${row.id}`)
}

async function openCreate() {
  await meta.load()
  Object.assign(form, {
    code: '',
    name: '',
    status: 'planning',
    owner_id: auth.user?.role !== 'admin' && auth.user?.id ? auth.user.id : memberCandidates.value[0]?.id || '',
    start_date: today(),
    end_date: '',
    env_codes: ['prod'],
    member_ids: [],
    description: ''
  })
  dialogVisible.value = true
}

async function submit() {
  if (!form.code.trim() || !form.name.trim()) {
    ElMessage.warning('请填写项目名称与编号')
    return
  }
  if (!form.owner_id) {
    ElMessage.warning('请选择负责人')
    return
  }
  if (!form.start_date) {
    ElMessage.warning('请选择开始时间')
    return
  }
  if (!form.env_codes.length) {
    ElMessage.warning('请至少选择一个部署环境')
    return
  }
  saving.value = true
  try {
    await projectApi.save({
      code: form.code,
      name: form.name,
      status: form.status,
      owner_id: form.owner_id,
      start_date: form.start_date,
      end_date: form.end_date,
      description: form.description,
      env_codes: form.env_codes,
      member_ids: form.member_ids
    })
    ElMessage.success('项目已创建')
    dialogVisible.value = false
    // 立即刷新全局下拉数据，避免改进项/故障等页面选不到新项目
    await Promise.all([load(), meta.load(true)])
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
})
</script>
