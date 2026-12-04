<template>
  <div class="page">
    <div class="warn-line mb">
      本原型为纯前端演示：真实环境需要一个后端接收地址完成验签、限流与幂等落库；这里用“模拟推送”等价复现接收逻辑。
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">接入说明</div>
        <div class="btn-row">
          <button class="btn sm" @click="pushOnce">模拟推送 P2 告警</button>
          <button class="btn sm" @click="pushTwice">连续推送两次（验证幂等）</button>
        </div>
      </div>
      <div class="card-body">
        <div class="info-grid">
          <div>
            <div class="k">接收地址（示例）</div>
            <div class="v"><code>POST /api/v1/webhooks/alerts</code></div>
          </div>
          <div>
            <div class="k">鉴权头（示例）</div>
            <div class="v"><code>X-Ops-Token: ops_wh_&lt;JWT签名串&gt;</code></div>
          </div>
          <div>
            <div class="k">等级映射</div>
            <div class="v">critical → P1，warning → P2，info → P3</div>
          </div>
          <div>
            <div class="k">幂等键</div>
            <div class="v">labels.alertname + labels.instance + startsAt</div>
          </div>
        </div>
        <div class="hint mt-s">
          status=resolved 的恢复通知只记录日志，不新建故障单；同一幂等键重复推送不会重复建单。
          Token 为服务端 HS256 签名的 JWT（<code>ops_wh_</code> 前缀），伪造的 Token 无法通过验签；告警归属 Token 绑定的项目，每个项目每个环境生成独立 Token，页面撤回后立即失效。
        </div>
      </div>
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">接入 Token</div>
        <span class="hint">Token 与项目 + 环境绑定，每个项目的每个环境最多 1 个；重新生成后旧 Token 立即失效</span>
      </div>
      <div class="card-body tight">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>项目</th>
                <th>环境</th>
                <th>Token</th>
                <th>生成时间</th>
                <th class="right">操作</th>
              </tr>
            </thead>
            <tbody>
              <template v-for="g in tokenGroups" :key="g.project.id">
                <tr v-if="!g.envCodes.length">
                  <td>
                    <div class="strong">{{ g.project.name }}</div>
                    <div class="mono muted xs">{{ g.project.code || g.project.id }}</div>
                  </td>
                  <td colspan="4" class="muted">项目未配置部署环境</td>
                </tr>
                <template v-else>
                  <tr v-for="(code, i) in g.envCodes" :key="`${g.project.id}|${code}`">
                    <td v-if="i === 0" :rowspan="g.envCodes.length">
                      <div class="strong">{{ g.project.name }}</div>
                      <div class="mono muted xs">{{ g.project.code || g.project.id }}</div>
                    </td>
                    <td>
                      <span class="badge" :class="envBadgeCls(code)">{{ envLabel(code) }}</span>
                    </td>
                    <td>
                      <code v-if="tokenOf(g.project.id, code)">{{ tokenOf(g.project.id, code)?.masked }}</code>
                      <span v-else class="muted">未生成</span>
                    </td>
                    <td class="xs muted">
                      <template v-if="tokenOf(g.project.id, code)">
                        {{ fmtTime(tokenOf(g.project.id, code)?.created_at) }}
                        <div class="xs"><span :class="{ nil: (tokenOf(g.project.id, code)?.created_by_name || '—') === '—' }">{{ tokenOf(g.project.id, code)?.created_by_name || '—' }}</span></div>
                      </template>
                      <template v-else>—</template>
                    </td>
                    <td class="right nowrap">
                      <button
                        v-if="!tokenOf(g.project.id, code)"
                        class="btn sm primary"
                        :disabled="creating === `${g.project.id}|${code}`"
                        @click="generateToken(g.project, code, false)"
                      >
                        生成 Token
                      </button>
                      <button
                        v-else
                        class="btn sm"
                        :disabled="creating === `${g.project.id}|${code}`"
                        @click="generateToken(g.project, code, true)"
                      >
                        重新生成
                      </button>
                    </td>
                  </tr>
                </template>
              </template>
              <tr v-if="!tokenGroups.length">
                <td colspan="5"><div class="empty">暂无项目</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="hint mt-s" style="margin-left: 8px;">
          完整 Token 仅在生成弹窗中展示一次，关闭后无法再次查看；如遗失请重新生成。
        </div>
      </div>
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">自定义 Payload</div>
        <div class="btn-row">
          <button class="btn sm primary" @click="pushCustom">按此 JSON 推送</button>
        </div>
      </div>
      <div class="card-body">
        <textarea v-model="customPayload" class="textarea" rows="14" spellcheck="false"></textarea>
        <div class="hint mt-s">
          支持 alerts 数组，可一次推送多条；labels.project 可填写项目名称或编号用于自动关联，labels.env
          可填写环境名称或代码（如 生产 / prod），未填写时取项目首个环境。
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">
          接收记录
          <span class="muted xs" style="margin-left: 8px">最近 {{ logs.length }} 条</span>
        </div>
      </div>
      <div class="card-body tight" v-loading="logLoading">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 130px">接收时间</th>
                <th style="width: 110px">来源</th>
                <th>告警 / 实例</th>
                <th style="width: 80px">环境</th>
                <th style="width: 100px">结果</th>
                <th>故障单</th>
                <th>说明</th>
                <th style="width: 80px">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in logs" :key="row.id">
                <td class="xs">{{ fmtTime(row.created_at) }}</td>
                <td class="xs">Webhook</td>
                <td>
                  <div class="xs"><span :class="{ nil: (row.alert_name || '—') === '—' }">{{ row.alert_name || '—' }}</span></div>
                  <div class="xs muted">{{ row.instance || '' }}</div>
                </td>
                <td>
                  <span class="badge" :class="envBadgeCls(row.env_code)">{{ envLabel(row.env_code) }}</span>
                </td>
                <td>
                  <span class="badge" :class="resultBadgeCls(row.result)">{{ resultLabel(row.result) }}</span>
                </td>
                <td class="xs">
                  <a v-if="row.incident_id" class="link" @click="goIncident(row)">#{{ row.incident_id }}</a>
                  <span v-else class="muted">—</span>
                </td>
                <td class="xs">{{ logMessage(row.result) }}</td>
                <td><button class="btn-link xs" @click="openPayload(row)">Payload</button></td>
              </tr>
              <tr v-if="!logs.length">
                <td colspan="8"><div class="empty">还没有接收记录，点击上方模拟推送试试</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <el-dialog
      v-model="tokenVisible"
      :title="`Token 已生成 · ${tokenMeta.projectName} / ${tokenMeta.envLabel}`"
      width="620px"
      :close-on-click-modal="false"
      @closed="onTokenClosed"
    >
      <div class="warn-line mb">请立即复制并妥善保存。关闭此弹窗后将无法再次查看完整 Token；如遗失只能重新生成（旧 Token 会立即失效）。</div>
      <div class="info-grid mb">
        <div>
          <div class="k">绑定项目</div>
          <div class="v">{{ tokenMeta.projectName }}</div>
        </div>
        <div>
          <div class="k">绑定环境</div>
          <div class="v"><span class="badge" :class="envBadgeCls(tokenMeta.envCode)">{{ tokenMeta.envLabel }}</span></div>
        </div>
        <div>
          <div class="k">生成时间</div>
          <div class="v">{{ fmtTime(tokenMeta.time) }}</div>
        </div>
        <div>
          <div class="k">生成人</div>
          <div class="v"><span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></div>
        </div>
      </div>
      <div class="k mb-s">接入 Token</div>
      <div class="token-box">
        <code>{{ newToken }}</code>
        <button class="btn sm primary" @click="copyToken(newToken)">复制</button>
      </div>
      <div class="hint mt-s">请求头示例：<code>X-Ops-Token: {{ newToken }}</code></div>
      <template #footer>
        <button class="btn primary" @click="tokenVisible = false">我已保存，关闭</button>
      </template>
    </el-dialog>

    <el-dialog v-model="payloadVisible" :title="`接收记录详情 · ${payloadLog?.alert_name || ''}`" width="720px">
      <div class="info-grid mb">
        <div>
          <div class="k">接收时间</div>
          <div class="v">{{ fmtTime(payloadLog?.created_at, 'YYYY-MM-DD HH:mm:ss') }}</div>
        </div>
        <div>
          <div class="k">结果</div>
          <div class="v">
            <span class="badge" :class="resultBadgeCls(payloadLog?.result)">{{ resultLabel(payloadLog?.result) }}</span>
          </div>
        </div>
        <div>
          <div class="k">来源</div>
          <div class="v">Webhook</div>
        </div>
        <div>
          <div class="k">幂等键</div>
          <div class="v xs">{{ payloadLog ? `${payloadLog.alert_name || ''} + ${payloadLog.instance || ''} + ${payloadLog.starts_at || ''}` : '—' }}</div>
        </div>
      </div>
      <div class="k mb-s">请求 Payload</div>
      <pre class="kb-pre">{{ payloadPreview }}</pre>
      <template #footer>
        <button class="btn" @click="payloadVisible = false">关闭</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { fmtTime } from '@/utils/format'

const router = useRouter()
const meta = useMetaStore()
const auth = useAuthStore()

const DEFAULT_PAYLOAD = {
  status: 'firing',
  alerts: [
    {
      status: 'firing',
      labels: {
        alertname: 'CPUUsageHigh',
        severity: 'warning',
        instance: 'order-app-01:9100',
        service: 'order-service',
        project: '核心交易系统稳定性提升',
        env: '生产'
      },
      annotations: {
        summary: '订单应用 CPU 使用率过高',
        description: 'order-app-01 CPU 使用率 92%，持续 5 分钟，超过阈值 85%。'
      },
      startsAt: '2026-11-16T02:30:00.000Z'
    }
  ]
}
const SAMPLE_PAYLOAD = JSON.stringify(DEFAULT_PAYLOAD, null, 2)

const customPayload = ref(SAMPLE_PAYLOAD)

const RESULT_LABEL: Record<string, string> = {
  created: '已建单',
  duplicated: '幂等忽略',
  duplicate: '幂等忽略',
  ignored: '忽略（恢复通知）'
}

const tokens = ref<any[]>([])
const creating = ref('')

const tokenVisible = ref(false)
const newToken = ref('')
const tokenMeta = reactive<any>({ projectName: '', envLabel: '', envCode: '', time: '' })

const logs = ref<any[]>([])
const logLoading = ref(false)

const payloadVisible = ref(false)
const payloadLog = ref<any>(null)

const envOptions = computed(() => {
  const map = new Map<string, string>()
  ;(meta.dicts || [])
    .filter((d: any) => d.dict_type === 'environment' && d.enabled !== false)
    .forEach((d: any) => map.set(d.code, d.name))
  tokens.value.forEach((t: any) => {
    if (t.env_code && !map.has(t.env_code)) map.set(t.env_code, t.env_code)
  })
  return Array.from(map, ([code, label]) => ({ code, label }))
})

function envLabel(code?: string) {
  if (!code) return '未指定'
  return envOptions.value.find((e) => e.code === code)?.label || code
}

function envBadgeCls(code?: string) {
  return { prod: 'red', staging: 'amber', test: 'blue', dr: 'purple' }[code || ''] || 'gray'
}

const tokenGroups = computed(() =>
  (meta.projects || []).map((p: any) => ({
    project: p,
    envCodes: Array.isArray(p.env_codes) ? p.env_codes : []
  }))
)

function tokenOf(projectId: any, envCode: string) {
  return tokens.value.find((t: any) => String(t.project_id) === String(projectId) && t.env_code === envCode)
}

function resultLabel(v?: string) {
  return RESULT_LABEL[v || ''] || v || '—'
}

function logMessage(result?: string) {
  if (result === 'created') return '已创建故障单'
  if (result === 'duplicated' || result === 'duplicate') return '幂等键重复，已忽略'
  if (result === 'ignored') return '恢复通知，仅记录日志'
  return '—'
}

function resultBadgeCls(v?: string) {
  if (v === 'created') return 'green'
  if (v === 'duplicated' || v === 'duplicate') return 'amber'
  return 'gray'
}

const payloadPreview = computed(() => {
  const row = payloadLog.value
  if (!row) return '—'
  return JSON.stringify(
    {
      status: row.result === 'ignored' ? 'resolved' : 'firing',
      alerts: [
        {
          status: row.result === 'ignored' ? 'resolved' : 'firing',
          labels: {
            alertname: row.alert_name,
            severity: row.severity,
            instance: row.instance,
            env: envLabel(row.env_code)
          },
          startsAt: row.starts_at
        }
      ]
    },
    null,
    2
  )
})

async function loadTokens() {
  tokens.value = (await adminApi.tokens()) || []
}

async function loadLogs() {
  logLoading.value = true
  try {
    const res = await adminApi.logs({ page: 1, size: 40 })
    logs.value = res.list || []
  } finally {
    logLoading.value = false
  }
}

function parsePayload(raw: string) {
  try {
    return JSON.parse(raw)
  } catch (e: any) {
    ElMessage.error('JSON 解析失败：' + (e?.message || '格式不正确'))
    return null
  }
}

function resolveTarget(payload: any) {
  const labels = payload?.alerts?.[0]?.labels || {}
  const project =
    (meta.projects || []).find((p: any) => p.name === labels.project || p.code === labels.project) || null
  let envCode = ''
  if (labels.env) {
    const hit = envOptions.value.find((e) => e.code === labels.env || e.label === labels.env)
    envCode = hit?.code || labels.env
  }
  if (project) {
    if (!envCode) envCode = (project as any).env_codes?.[0] || ''
    return { project_id: project.id, env_code: envCode }
  }
  const fallback = tokens.value.find((t: any) => t.enabled !== false)
  if (fallback) return { project_id: fallback.project_id, env_code: fallback.env_code }
  return null
}

async function simulate(payload: any) {
  const target = resolveTarget(payload)
  if (!target || !target.env_code) {
    ElMessage.warning('请先为项目环境生成接入 Token')
    return
  }
  try {
    const res = await adminApi.simulateWebhook({
      project_id: target.project_id,
      env_code: target.env_code,
      payload: JSON.stringify(payload)
    })
    const parts: string[] = []
    if (res?.accepted) parts.push('新建故障单 ' + res.accepted + ' 张')
    if (res?.duplicated) parts.push('重复告警 ' + res.duplicated + ' 条（已幂等忽略）')
    if (res?.ignored) parts.push('恢复通知 ' + res.ignored + ' 条')
    ElMessage.success(parts.join('，') || '已接收')
    await Promise.all([loadLogs(), loadTokens()])
  } catch (e: any) {
    ElMessage.error(e?.message || '模拟推送失败')
  }
}

function samplePayload(alertName: string, severity: string, summary: string, startsAt?: string) {
  return {
    status: 'firing',
    alerts: [
      {
        status: 'firing',
        labels: {
          alertname: alertName,
          severity,
          instance: 'order-app-01:9100',
          service: 'order-service',
          project: '核心交易系统稳定性提升',
          env: '生产'
        },
        annotations: {
          summary,
          description: '监控指标持续 3 分钟超过阈值，请值班人员确认。'
        },
        startsAt: startsAt || new Date().toISOString()
      }
    ]
  }
}

function pushOnce() {
  simulate(samplePayload('CPUUsageHigh', 'warning', '订单应用 CPU 使用率过高'))
}

async function pushTwice() {
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const startsAt =
    `${now.getUTCFullYear()}-${pad(now.getUTCMonth() + 1)}-${pad(now.getUTCDate())}T` +
    `${pad(now.getUTCHours())}:${pad(now.getUTCMinutes())}:00.000Z`
  const payload = samplePayload('RedisMemoryHigh', 'warning', 'Redis 内存使用率过高', startsAt)
  await simulate(payload)
  await simulate(payload)
}

function pushCustom() {
  const payload = parsePayload(customPayload.value)
  if (!payload) return
  simulate(payload)
}

async function generateToken(project: any, envCode: string, regenerate: boolean) {
  const existing = tokenOf(project.id, envCode)
  if (regenerate) {
    try {
      await ElMessageBox.confirm(
        `「${project.name} / ${envLabel(envCode)}」已有 Token（尾号 ${
          existing?.token_tail || existing?.masked?.slice(-4) || '----'
        }）。重新生成后旧 Token 立即失效，请同步更新接入方配置。`,
        '重新生成接入 Token',
        { type: 'warning', confirmButtonText: '重新生成', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
  }
  const key = `${project.id}|${envCode}`
  creating.value = key
  try {
    const res = await adminApi.createToken({ project_id: project.id, env_code: envCode })
    newToken.value = res.token
    Object.assign(tokenMeta, {
      projectName: project.name,
      envLabel: envLabel(envCode),
      envCode,
      time: new Date().toISOString()
    })
    tokenVisible.value = true
    await loadTokens()
  } catch (e: any) {
    ElMessage.error(e?.message || '生成 Token 失败')
  } finally {
    creating.value = ''
  }
}

async function copyToken(text: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('Token 已复制到剪贴板')
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    try {
      document.execCommand('copy')
      ElMessage.success('Token 已复制到剪贴板')
    } catch {
      ElMessage.warning('复制失败，请手动选择并复制')
    }
    document.body.removeChild(ta)
  }
}

function onTokenClosed() {
  newToken.value = ''
}

function openPayload(row: any) {
  payloadLog.value = row
  payloadVisible.value = true
}

function goIncident(row: any) {
  if (row.incident_id) router.push(`/incidents/${row.incident_id}`)
}

onMounted(async () => {
  // 项目列表来自 meta store，进入页面必须确保已加载，否则显示「暂无项目」
  await Promise.all([loadTokens(), loadLogs(), meta.load(true)])
})
</script>

<style scoped>
.tbl td {
  height: 44px;
}
</style>
