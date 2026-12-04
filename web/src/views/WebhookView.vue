<template>
  <div class="page">
    <div class="warn-line mb">
      {{ $t('system.webhook.protoHint') }}
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">{{ $t('system.webhook.guide') }}</div>
        <div class="btn-row">
          <button class="btn sm" @click="pushOnce">{{ $t('system.webhook.pushOnce') }}</button>
          <button class="btn sm" @click="pushTwice">{{ $t('system.webhook.pushTwice') }}</button>
        </div>
      </div>
      <div class="card-body">
        <div class="info-grid">
          <div>
            <div class="k">{{ $t('system.webhook.endpoint') }}</div>
            <div class="v"><code>POST /api/v1/webhooks/alerts</code></div>
          </div>
          <div>
            <div class="k">{{ $t('system.webhook.authHeader') }}</div>
            <div class="v"><code>{{ $t('system.webhook.authHeaderValue') }}</code></div>
          </div>
          <div>
            <div class="k">{{ $t('system.webhook.severityMap') }}</div>
            <div class="v">{{ $t('system.webhook.severityMapValue') }}</div>
          </div>
          <div>
            <div class="k">{{ $t('system.webhook.idempotencyKey') }}</div>
            <div class="v">labels.alertname + labels.instance + startsAt</div>
          </div>
        </div>
        <div class="hint mt-s">
          {{ $t('system.webhook.guideHintA') }}<code>ops_wh_</code>{{ $t('system.webhook.guideHintB') }}
        </div>
      </div>
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">{{ $t('system.webhook.tokenTitle') }}</div>
        <span class="hint">{{ $t('system.webhook.tokenHint') }}</span>
      </div>
      <div class="card-body tight">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('system.webhook.project') }}</th>
                <th>{{ $t('system.webhook.env') }}</th>
                <th>{{ $t('system.webhook.token') }}</th>
                <th>{{ $t('system.webhook.generatedAt') }}</th>
                <th class="right">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <template v-for="g in tokenGroups" :key="g.project.id">
                <tr v-if="!g.envCodes.length">
                  <td>
                    <div class="strong">{{ g.project.name }}</div>
                    <div class="mono muted xs">{{ g.project.code || g.project.id }}</div>
                  </td>
                  <td colspan="4" class="muted">{{ $t('system.webhook.noEnvs') }}</td>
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
                      <span v-else class="muted">{{ $t('system.webhook.notGenerated') }}</span>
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
                        {{ $t('system.webhook.generateToken') }}
                      </button>
                      <button
                        v-else
                        class="btn sm"
                        :disabled="creating === `${g.project.id}|${code}`"
                        @click="generateToken(g.project, code, true)"
                      >
                        {{ $t('system.webhook.regenerate') }}
                      </button>
                    </td>
                  </tr>
                </template>
              </template>
              <tr v-if="!tokenGroups.length">
                <td colspan="5"><div class="empty">{{ $t('system.webhook.noProjects') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="hint mt-s" style="margin-left: 8px;">
          {{ $t('system.webhook.tokenOnceHint') }}
        </div>
      </div>
    </div>

    <div class="card mb">
      <div class="card-head">
        <div class="card-title">{{ $t('system.webhook.customPayload') }}</div>
        <div class="btn-row">
          <button class="btn sm primary" @click="pushCustom">{{ $t('system.webhook.pushJson') }}</button>
        </div>
      </div>
      <div class="card-body">
        <textarea v-model="customPayload" class="textarea" rows="14" spellcheck="false"></textarea>
        <div class="hint mt-s">
          {{ $t('system.webhook.payloadHint') }}
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-head">
        <div class="card-title">
          {{ $t('system.webhook.logs') }}
          <span class="muted xs" style="margin-left: 8px">{{ $t('system.webhook.recentCount', { count: logs.length }) }}</span>
        </div>
      </div>
      <div class="card-body tight" v-loading="logLoading">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width: 130px">{{ $t('system.webhook.receivedAt') }}</th>
                <th style="width: 110px">{{ $t('system.webhook.source') }}</th>
                <th>{{ $t('system.webhook.alertInstance') }}</th>
                <th style="width: 80px">{{ $t('system.webhook.env') }}</th>
                <th style="width: 100px">{{ $t('system.webhook.result') }}</th>
                <th>{{ $t('system.webhook.incident') }}</th>
                <th>{{ $t('system.webhook.note') }}</th>
                <th style="width: 80px">{{ $t('common.actions') }}</th>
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
                <td colspan="8"><div class="empty">{{ $t('system.webhook.emptyLogs') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <el-dialog
      v-model="tokenVisible"
      :title="$t('system.webhook.tokenDialogTitle', { project: tokenMeta.projectName, env: tokenMeta.envLabel })"
      width="620px"
      :close-on-click-modal="false"
      @closed="onTokenClosed"
    >
      <div class="warn-line mb">{{ $t('system.webhook.tokenWarn') }}</div>
      <div class="info-grid mb">
        <div>
          <div class="k">{{ $t('system.webhook.boundProject') }}</div>
          <div class="v">{{ tokenMeta.projectName }}</div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.boundEnv') }}</div>
          <div class="v"><span class="badge" :class="envBadgeCls(tokenMeta.envCode)">{{ tokenMeta.envLabel }}</span></div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.generatedAt') }}</div>
          <div class="v">{{ fmtTime(tokenMeta.time) }}</div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.generatedBy') }}</div>
          <div class="v"><span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></div>
        </div>
      </div>
      <div class="k mb-s">{{ $t('system.webhook.ingestionToken') }}</div>
      <div class="token-box">
        <code>{{ newToken }}</code>
        <button class="btn sm primary" @click="copyToken(newToken)">{{ $t('common.copy') }}</button>
      </div>
      <div class="hint mt-s">{{ $t('system.webhook.headerExample') }}<code>X-Ops-Token: {{ newToken }}</code></div>
      <template #footer>
        <button class="btn primary" @click="tokenVisible = false">{{ $t('system.webhook.savedClose') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="payloadVisible" :title="$t('system.webhook.logDetailTitle', { name: payloadLog?.alert_name || '' })" width="720px">
      <div class="info-grid mb">
        <div>
          <div class="k">{{ $t('system.webhook.receivedAt') }}</div>
          <div class="v">{{ fmtTime(payloadLog?.created_at, 'YYYY-MM-DD HH:mm:ss') }}</div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.result') }}</div>
          <div class="v">
            <span class="badge" :class="resultBadgeCls(payloadLog?.result)">{{ resultLabel(payloadLog?.result) }}</span>
          </div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.source') }}</div>
          <div class="v">Webhook</div>
        </div>
        <div>
          <div class="k">{{ $t('system.webhook.idempotencyKey') }}</div>
          <div class="v xs">{{ payloadLog ? `${payloadLog.alert_name || ''} + ${payloadLog.instance || ''} + ${payloadLog.starts_at || ''}` : '—' }}</div>
        </div>
      </div>
      <div class="k mb-s">{{ $t('system.webhook.requestPayload') }}</div>
      <pre class="kb-pre">{{ payloadPreview }}</pre>
      <template #footer>
        <button class="btn" @click="payloadVisible = false">{{ $t('common.close') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { fmtTime } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const meta = useMetaStore()
const auth = useAuthStore()

// 示例 Payload：示例文案走 i18n，便于各语言下展示
function buildDefaultPayload() {
  return {
    status: 'firing',
    alerts: [
      {
        status: 'firing',
        labels: {
          alertname: 'CPUUsageHigh',
          severity: 'warning',
          instance: 'order-app-01:9100',
          service: 'order-service',
          project: t('system.webhook.sampleProject'),
          env: t('system.webhook.sampleEnv')
        },
        annotations: {
          summary: t('system.webhook.sampleSummaryCpu'),
          description: t('system.webhook.sampleDescCpu')
        },
        startsAt: '2026-11-16T02:30:00.000Z'
      }
    ]
  }
}
const SAMPLE_PAYLOAD = JSON.stringify(buildDefaultPayload(), null, 2)

const customPayload = ref(SAMPLE_PAYLOAD)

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
  if (!code) return t('system.webhook.envUnspecified')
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
  if (v === 'created') return t('system.webhook.resultCreated')
  if (v === 'duplicated' || v === 'duplicate') return t('system.webhook.resultDuplicated')
  if (v === 'ignored') return t('system.webhook.resultIgnored')
  return v || '—'
}

function logMessage(result?: string) {
  if (result === 'created') return t('system.webhook.logCreated')
  if (result === 'duplicated' || result === 'duplicate') return t('system.webhook.logDuplicated')
  if (result === 'ignored') return t('system.webhook.logIgnored')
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
    ElMessage.error(t('system.webhook.parseFailed', { msg: e?.message || t('system.webhook.badFormat') }))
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
    ElMessage.warning(t('system.webhook.needToken'))
    return
  }
  try {
    const res = await adminApi.simulateWebhook({
      project_id: target.project_id,
      env_code: target.env_code,
      payload: JSON.stringify(payload)
    })
    const parts: string[] = []
    if (res?.accepted) parts.push(t('system.webhook.createdCount', { count: res.accepted }))
    if (res?.duplicated) parts.push(t('system.webhook.duplicatedCount', { count: res.duplicated }))
    if (res?.ignored) parts.push(t('system.webhook.ignoredCount', { count: res.ignored }))
    ElMessage.success(parts.join(t('system.webhook.sep')) || t('system.webhook.accepted'))
    await Promise.all([loadLogs(), loadTokens()])
  } catch (e: any) {
    ElMessage.error(e?.message || t('system.webhook.pushFailed'))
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
          project: t('system.webhook.sampleProject'),
          env: t('system.webhook.sampleEnv')
        },
        annotations: {
          summary,
          description: t('system.webhook.sampleDescGeneric')
        },
        startsAt: startsAt || new Date().toISOString()
      }
    ]
  }
}

function pushOnce() {
  simulate(samplePayload('CPUUsageHigh', 'warning', t('system.webhook.sampleSummaryCpu')))
}

async function pushTwice() {
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const startsAt =
    `${now.getUTCFullYear()}-${pad(now.getUTCMonth() + 1)}-${pad(now.getUTCDate())}T` +
    `${pad(now.getUTCHours())}:${pad(now.getUTCMinutes())}:00.000Z`
  const payload = samplePayload('RedisMemoryHigh', 'warning', t('system.webhook.sampleSummaryRedis'), startsAt)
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
        t('system.webhook.regenerateConfirm', {
          project: project.name,
          env: envLabel(envCode),
          tail: existing?.token_tail || existing?.masked?.slice(-4) || '----'
        }),
        t('system.webhook.regenerateTitle'),
        { type: 'warning', confirmButtonText: t('system.webhook.regenerate'), cancelButtonText: t('common.cancel') }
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
    ElMessage.error(e?.message || t('system.webhook.generateFailed'))
  } finally {
    creating.value = ''
  }
}

async function copyToken(text: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(t('system.webhook.copySuccess'))
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    try {
      document.execCommand('copy')
      ElMessage.success(t('system.webhook.copySuccess'))
    } catch {
      ElMessage.warning(t('system.webhook.copyFailed'))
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
