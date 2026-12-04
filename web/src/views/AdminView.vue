<template>
  <div class="page">
    <div class="tabs">
      <div
        v-for="t in TABS"
        :key="t.value"
        class="tab"
        :class="{ active: tab === t.value }"
        @click="switchTab(t.value)"
      >
        {{ t.label }}
      </div>
    </div>

    <template v-if="tab === 'users'">
    <div class="card">
      <div class="card-head">
        <div class="card-title">人员档案</div>
        <div class="row">
          <span class="muted xs">当前身份：<span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></span>
          <button class="btn sm primary" @click="openUser()">新增人员</button>
        </div>
      </div>
      <div class="card-body tight" v-loading="userLoading">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>姓名</th>
                <th>工号</th>
                <th>邮箱</th>
                <th>班组</th>
                <th>角色</th>
                <th>手机</th>
                <th>状态</th>
                <th class="right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in users" :key="row.id">
                <td class="strong">
                  {{ row.name }}
                  <span v-if="isSelf(row)" class="badge blue">当前</span>
                </td>
                <td class="mono muted">{{ row.emp_no }}</td>
                <td class="muted"><span :class="{ nil: (row.email || '—') === '—' }">{{ row.email || '—' }}</span></td>
                <td>{{ row.team_name || '未分班组' }}</td>
                <td><span class="badge" :class="roleBadgeCls(row.role)">{{ ROLE_LABEL[row.role] || row.role }}</span></td>
                <td class="muted"><span :class="{ nil: (row.phone || '—') === '—' }">{{ row.phone || '—' }}</span></td>
                <td>
                  <span class="badge" :class="row.status === 'active' ? 'green' : 'gray'">
                    {{ row.status === 'active' ? '在用' : '停用' }}
                  </span>
                </td>
                <td class="right nowrap">
                  <span v-if="row.role === 'admin'" class="muted xs">管理员账号受保护</span>
                  <template v-else>
                    <button class="btn sm" @click="openUser(row)">编辑</button>
                    <button v-if="!isSelf(row)" class="btn sm" @click="openHandoverFor(row)">工作交接</button>
                    <button class="btn sm" :class="{ danger: row.status === 'active' }" @click="toggleUser(row)">
                      {{ row.status === 'active' ? '停用' : '启用' }}
                    </button>
                  </template>
                </td>
              </tr>
              <tr v-if="!users.length">
                <td colspan="8"><div class="empty">暂无人员</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div class="card-foot">
        工号与邮箱均可用于登录，默认密码 123456；停用人员无法登录、不会被排班，也不能被选为顶班人。人员离职、调岗或长期休假请使用「工作交接」，一次性转移在办任务、故障、项目、排班计划与改进项。
      </div>
    </div>
    </template>

    <template v-else-if="tab === 'teams'">
    <div class="grid g-2">
      <div class="card">
        <div class="card-head">
          <div class="card-title">班组</div>
          <button class="btn sm" @click="openTeam()">新增班组</button>
        </div>
        <div class="card-body tight" v-loading="teamLoading">
          <table class="tbl">
            <thead>
              <tr>
                <th>班组</th>
                <th>说明</th>
                <th class="right num">人数</th>
                <th class="right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="team in teams" :key="team.id">
                <td class="strong">{{ team.name }}</td>
                <td class="muted"><span :class="{ nil: (team.description || '—') === '—' }">{{ team.description || '—' }}</span></td>
                <td class="right num">{{ teamCount(team) }}</td>
                <td class="right">
                  <button class="btn sm" @click="openTeam(team)">编辑</button>
                  <button class="btn sm danger" @click="removeTeam(team)">删除</button>
                </td>
              </tr>
              <tr v-if="!teams.length">
                <td colspan="4"><div class="empty">暂无班组</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="card-foot">班组用于排班分组与报表按团队归集。</div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">班次定义</div>
          <button class="btn sm" @click="openShift()">新增班次</button>
        </div>
        <div class="card-body tight" v-loading="shiftLoading">
          <table class="tbl">
            <thead>
              <tr>
                <th>班次</th>
                <th>时间</th>
                <th class="right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in shifts" :key="row.id">
                <td>
                  <span class="chip" :style="shiftChipStyle(row)">
                    {{ row.name }} {{ row.start_time }}-{{ row.end_time }}
                  </span>
                </td>
                <td class="num"><span :class="{ nil: (row.start_time || '—') === '—' }">{{ row.start_time || '—' }}</span> - <span :class="{ nil: (row.end_time || '—') === '—' }">{{ row.end_time || '—' }}</span></td>
                <td class="right"><button class="btn sm" @click="openShift(row)">编辑</button></td>
              </tr>
              <tr v-if="!shifts.length">
                <td colspan="3"><div class="empty">暂无班次</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="card-foot">班次颜色用于排班表与报表标识；修改后已生成的任务实例不受影响。</div>
      </div>
    </div>
    </template>

    <template v-else-if="tab === 'dict'">
    <div class="card" v-loading="dictLoading">
      <div class="card-head">
        <div class="card-title">数据字典配置</div>
        <span class="hint">故障归类 / 归因结论 / 部署环境 / 故障等级由管理员统一维护，保存后相关表单、展示与统计即时生效</span>
      </div>
      <div class="card-body">
        <div class="dict-split">
          <div class="dict-nav">
            <button
              v-for="panel in DICT_PANELS"
              :key="panel.type"
              class="dict-nav-item"
              :class="{ active: activeDictType === panel.type }"
              @click="activeDictType = panel.type"
            >
              <span class="strong dict-nav-title">{{ panel.title }}</span>
              <span class="badge gray">{{ dictsOf(panel.type).length }}</span>
            </button>
            <div class="dict-nav-foot muted xs">共 {{ dictItems.length }} 项字典</div>
          </div>

          <div class="dict-main">
            <div class="row dict-main-head">
              <div class="strong">
                {{ activeDictPanel.title }}
                <span class="badge gray">{{ dictsOf(activeDictType).length }}</span>
              </div>
              <div class="spacer"></div>
              <span v-if="activeDictPanel.fixed" class="muted xs">固定枚举</span>
              <button v-else class="btn sm primary" @click="openDict(activeDictType)">新增{{ activeDictPanel.title }}</button>
            </div>
            <div class="tbl-wrap">
              <table class="tbl">
                <thead>
                  <tr>
                    <th>名称</th>
                    <th>代码</th>
                    <th>说明 / 处置建议</th>
                    <th class="right">操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in dictsOf(activeDictType)" :key="row.id">
                    <td>
                      <div class="strong">
                        {{ row.name }}
                        <span v-if="row.dict_type === 'attribution' && dictOps(row)" class="badge amber">运维责任</span>
                      </div>
                    </td>
                    <td class="mono muted xs">{{ row.code }}</td>
                    <td class="muted xs"><span :class="{ nil: (row.remark || '—') === '—' }">{{ row.remark || '—' }}</span></td>
                    <td class="right nowrap">
                      <button class="btn sm" @click="openDict(row.dict_type, row)">编辑</button>
                      <button v-if="!activeDictPanel.fixed" class="btn sm danger" @click="removeDict(row)">删除</button>
                    </td>
                  </tr>
                  <tr v-if="!dictsOf(activeDictType).length">
                    <td colspan="4"><div class="empty">暂无字典项</div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
        <div class="hint mt-s">
          字典按代码关联历史数据：已被引用的项不可删除，可修改名称（历史记录同步显示新名称）；代码创建后不可修改。故障等级为固定枚举（关联响应时限与
          KPI 口径），仅支持改名与说明。部署环境用于项目、任务、故障与接入 Token 的环境归属。
        </div>
      </div>
    </div>
    </template>

    <template v-else-if="tab === 'handover'">
    <div class="card">
      <div class="card-head">
        <div class="card-title">
          工作交接记录 <span class="muted xs">人员离职 / 调岗 / 长期休假</span>
        </div>
        <span class="badge gray">共 {{ handovers.length }} 条</span>
      </div>
      <div class="card-body tight" v-loading="handoverLoading">
        <div v-if="handovers.length" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>编号</th>
                <th>变动人员 → 接收人</th>
                <th>类型</th>
                <th>生效日期</th>
                <th>交接范围</th>
                <th>经办人 / 办理时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in handovers" :key="row.id">
                <td class="mono muted">{{ row.handover_no }}</td>
                <td>
                  <div class="strong">
                    <span :class="{ nil: (row.from_user?.name || '—') === '—' }">{{ row.from_user?.name || '—' }}</span> → <span :class="{ nil: (row.to_user?.name || '—') === '—' }">{{ row.to_user?.name || '—' }}</span>
                  </div>
                  <div class="muted xs"><span :class="{ nil: (row.description || '—') === '—' }">{{ row.description || '—' }}</span></div>
                </td>
                <td>
                  <span class="badge" :class="handoverBadgeCls(row.type)">{{ handoverTypeLabel(row.type) }}</span>
                  <span v-if="row.disabled_from" class="badge gray">原账号已停用</span>
                </td>
                <td><span :class="{ nil: (row.effective_date || '—') === '—' }">{{ row.effective_date || '—' }}</span></td>
                <td class="xs">
                  任务 {{ row.stat?.tasks || 0 }} · 故障 {{ row.stat?.incidents || 0 }} · 项目 {{ row.stat?.projects || 0 }} ·
                  排班 {{ row.stat?.plans || 0 }} · 改进 {{ row.stat?.improvements || 0 }}
                </td>
                <td class="muted xs">
                  —<div>{{ fmtTime(row.created_at) }}</div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="empty">暂无交接记录，人员变动时在人员档案点击「工作交接」</div>
      </div>
      <div class="card-foot">
        交接会一次性转移在办任务、未闭合故障、项目负责人、排班计划与改进项，并写入审计日志；排班从办理当日起由接收人承接，历史排班与已完成任务保持不变。
      </div>
    </div>
    </template>

    <template v-else>
    <div class="card" v-loading="slaLoading">
      <div class="card-head">
        <div class="card-title">SLA 时限</div>
        <button class="btn sm primary" :disabled="slaSaving" @click="saveSla">保存 SLA</button>
      </div>
      <div class="card-body tight">
        <table class="tbl">
          <thead>
            <tr>
              <th style="width: 90px">级别</th>
              <th>响应时限（分钟）</th>
              <th>解决时限（分钟）</th>
              <th style="width: 90px">启用</th>
              <th style="width: 170px">更新时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in slaRows" :key="row.level">
              <td><span class="badge" :class="levelBadgeCls(row.level)">{{ row.level }}</span></td>
              <td><input v-model.number="row.response_minutes" class="input" type="number" min="1" style="width: 110px" /></td>
              <td><input v-model.number="row.resolve_minutes" class="input" type="number" min="1" style="width: 110px" /></td>
              <td><input v-model="row.enabled" type="checkbox" /></td>
              <td class="muted xs">
                <span :class="{ nil: !(row.updated_at && !String(row.updated_at).startsWith('0001')) }">
                  {{ row.updated_at && !String(row.updated_at).startsWith('0001') ? fmtTime(row.updated_at) : '—' }}
                </span>
              </td>
            </tr>
            <tr v-if="!slaRows.length">
              <td colspan="5"><div class="empty">暂无 SLA 配置</div></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="card-foot">SLA 用于故障响应倒计时与超时统计，按故障级别设置响应与解决时限（分钟），修改后点击保存生效。</div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">数据与演示</div>
      </div>
      <div class="card-body">
        <div class="hint">
          所有数据保存在服务端数据库中，刷新/重新打开页面不丢失。当前共 {{ dataStats.tasks }} 个任务实例、{{
            dataStats.incidents
          }} 张故障单、{{ dataStats.improvements }} 个改进项、{{ dataStats.audit }} 条审计日志。
        </div>
      </div>
    </div>
    </template>

    <!-- 人员弹窗 -->
    <el-dialog v-model="userVisible" :title="userForm.id ? '编辑人员 · ' + userForm.name : '新增人员'" width="620px">
      <div class="field-row">
        <div class="field">
          <label>姓名<span class="req">*</span></label>
          <el-input v-model="userForm.name" />
        </div>
        <div class="field">
          <label>工号<span class="req">*</span></label>
          <el-input v-model="userForm.emp_no" :disabled="Boolean(userForm.id)" placeholder="OPS0105" />
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>班组</label>
          <el-select v-model="userForm.team_id" clearable style="width: 100%">
            <el-option v-for="t in teams" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </div>
        <div class="field">
          <label>角色</label>
          <el-select v-model="userForm.role" style="width: 100%">
            <el-option v-for="role in ['duty', 'supervisor', 'admin']" :key="role" :label="ROLE_LABEL[role]" :value="role" />
          </el-select>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>邮箱（可登录）</label>
          <el-input v-model="userForm.email" placeholder="name@ops.local" />
        </div>
        <div class="field">
          <label>手机</label>
          <el-input v-model="userForm.phone" />
        </div>
      </div>
      <div v-if="!userForm.id" class="field">
        <label>初始密码</label>
        <el-input v-model="userForm.password" />
      </div>
      <div class="hint">
        {{ userForm.id ? '密码由本人登录后在右上角「改密」自助修改。' : '新增人员默认可立即登录（工号或邮箱 + 初始密码）。' }}
      </div>
      <template #footer>
        <button class="btn" @click="userVisible = false">取消</button>
        <button class="btn primary" :disabled="userSaving" @click="saveUser">保存</button>
      </template>
    </el-dialog>

    <!-- 班组弹窗 -->
    <el-dialog v-model="teamVisible" :title="teamForm.id ? '编辑班组 · ' + teamForm.name : '新增班组'" width="480px">
      <div class="field">
        <label>班组名称<span class="req">*</span></label>
        <el-input v-model="teamForm.name" placeholder="例如：运维三组" />
      </div>
      <div class="field">
        <label>说明</label>
        <el-input v-model="teamForm.description" placeholder="负责的系统范围" />
      </div>
      <template #footer>
        <button class="btn" @click="teamVisible = false">取消</button>
        <button class="btn primary" :disabled="teamSaving" @click="saveTeam">保存</button>
      </template>
    </el-dialog>

    <!-- 班次弹窗 -->
    <el-dialog v-model="shiftVisible" :title="shiftForm.id ? '编辑班次 · ' + shiftForm.name : '新增班次'" width="560px">
      <div class="field">
        <label>班次名称<span class="req">*</span></label>
        <el-input v-model="shiftForm.name" placeholder="例如：夜班" />
      </div>
      <div class="field-row">
        <div class="field">
          <label>开始时间<span class="req">*</span></label>
          <el-time-picker v-model="shiftForm.start_time" value-format="HH:mm" format="HH:mm" placeholder="开始时间" style="width: 100%" />
        </div>
        <div class="field">
          <label>结束时间<span class="req">*</span></label>
          <el-time-picker v-model="shiftForm.end_time" value-format="HH:mm" format="HH:mm" placeholder="结束时间" style="width: 100%" />
        </div>
        <div class="field">
          <label>颜色</label>
          <el-color-picker v-model="shiftForm.color" />
        </div>
      </div>
      <div class="hint">班次时间跨零点时，结束时间可小于开始时间（例如 22:00 - 06:00）。</div>
      <template #footer>
        <button class="btn" @click="shiftVisible = false">取消</button>
        <button class="btn primary" :disabled="shiftSaving" @click="saveShift">保存</button>
      </template>
    </el-dialog>

    <!-- 字典弹窗 -->
    <el-dialog v-model="dictVisible" :title="dictDialogTitle" width="520px">
      <div class="field">
        <label>名称<span class="req">*</span></label>
        <el-input v-model="dictForm.name" :placeholder="dictPlaceholder" />
      </div>
      <div v-if="dictForm.id" class="field">
        <label>代码</label>
        <el-input v-model="dictForm.code" readonly class="mono" />
        <div class="hint">代码用于关联历史数据，创建后不可修改。</div>
      </div>
      <div class="field">
        <label>说明 / 处置建议</label>
        <el-input v-model="dictForm.remark" :placeholder="dictRemarkPlaceholder" />
      </div>
      <label v-if="dictForm.dict_type === 'attribution'" class="check">
        <input v-model="dictForm.ops" type="checkbox" />
        计入运维责任（影响归因统计与责任提醒）
      </label>
      <div class="hint mt-s">{{ dictExplain }}新增项保存后在相关下拉框中立即可选。</div>
      <template #footer>
        <button class="btn" @click="dictVisible = false">取消</button>
        <button class="btn primary" :disabled="dictSaving" @click="saveDict">保存</button>
      </template>
    </el-dialog>

    <!-- 工作交接弹窗 -->
    <el-dialog v-model="handoverVisible" :title="`工作交接 · ${handoverFromUser?.name || ''}`" width="760px">
      <div class="warn-line mb">
        工作交接用于人员<b>离职、调岗、长期休假</b>等人事变动：一次性移交在办任务、未闭合故障、负责项目、排班计划与改进项，并生成交接记录。日常班次交接或个人临时转办不属于此流程。
      </div>
      <div v-if="handoverFromUser" class="ho-person">
        <div>
          <span class="strong">{{ handoverFromUser.name }}</span>
          <span class="badge" :class="roleBadgeCls(handoverFromUser.role)">
            {{ ROLE_LABEL[handoverFromUser.role] || handoverFromUser.role }}
          </span>
          <span class="muted xs">{{ handoverFromUser.emp_no }} · {{ handoverFromTeam }}</span>
        </div>
        <div class="muted xs mt-s">
          在办任务 {{ scopeCount('task') }} · 未闭合故障 {{ scopeCount('incident') }} · 负责项目
          {{ scopeCount('project') }} · 排班计划 {{ scopeCount('schedule') }} · 改进项 {{ scopeCount('improvement') }}
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>变动类型<span class="req">*</span></label>
          <el-select v-model="handoverForm.type" style="width: 100%">
            <el-option v-for="t in HANDOVER_TYPES" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </div>
        <div class="field">
          <label>生效日期<span class="req">*</span></label>
          <el-date-picker
            v-model="handoverForm.effective_date"
            type="date"
            value-format="YYYY-MM-DD"
            :disabled-date="disableFutureDate"
            style="width: 100%"
          />
        </div>
      </div>
      <div class="field">
        <label>接收人<span class="req">*</span></label>
        <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%" placeholder="选择接收人">
          <el-option
            v-for="u in handoverCandidates"
            :key="u.id"
            :label="`${u.name} · ${ROLE_LABEL[u.role] || u.role} · ${u.team_name || '未分班组'}`"
            :value="u.id"
          />
        </el-select>
      </div>
      <div class="field">
        <label>交接范围</label>
        <div class="ho-scope-list">
          <label v-for="(label, key) in SCOPE_LABEL" :key="key" class="ho-scope" :class="{ disabled: !scopeCount(key) }">
            <input v-model="handoverForm.scopes" type="checkbox" :value="key" :disabled="!scopeCount(key)" />
            <span class="ho-scope-label">{{ label }}</span>
            <span class="badge" :class="scopeCount(key) ? SCOPE_BADGE[key] : 'gray'">{{ scopeCount(key) }}</span>
          </label>
        </div>
      </div>
      <div class="field">
        <label>交接说明<span class="req">*</span></label>
        <el-input
          v-model="handoverForm.description"
          type="textarea"
          :rows="3"
          :placeholder="`例如：${handoverFromUser?.name || ''} 因岗位调整调往其他团队，名下巡检任务、项目负责人与改进项移交，请接收人核对后继续跟进`"
        />
      </div>
      <label v-if="handoverFromUser?.status === 'active'" class="ho-check">
        <input v-model="handoverForm.disable_from" type="checkbox" />
        同时停用该人员账号（离职后不可登录、不再被排班）
      </label>
      <div v-else class="hint">该人员账号已停用。</div>
      <div class="hint">
        办理后立即生效：任务负责人、故障处置人、项目负责人、排班计划与改进责任人同时变更，并写入审计日志。{{
          totalScope ? '' : '当前没有在办工作，本次仅记录人事变动。'
        }}
      </div>
      <template #footer>
        <button class="btn" @click="handoverVisible = false">取消</button>
        <button class="btn primary" :disabled="handoverSaving" @click="executeHandover">确认交接</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi, auditApi, improvementApi, incidentApi, taskApi } from '@/api'
import http from '@/api/http'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { ROLE_LABEL, fmtTime, today } from '@/utils/format'

const SCOPE_LABEL: Record<string, string> = {
  task: '在办任务',
  incident: '未闭合故障',
  project: '负责项目',
  schedule: '排班计划（今天起）',
  improvement: '改进项'
}
const SCOPE_COUNT_KEY: Record<string, string> = {
  task: 'tasks',
  incident: 'incidents',
  project: 'projects',
  schedule: 'plans',
  improvement: 'improvements'
}
const SCOPE_BADGE: Record<string, string> = {
  task: 'blue',
  incident: 'red',
  project: 'purple',
  schedule: 'amber',
  improvement: 'green'
}
const ALL_SCOPES = Object.keys(SCOPE_LABEL)

const HANDOVER_TYPES = [
  { value: 'resign', label: '离职' },
  { value: 'transfer', label: '调岗' },
  { value: 'longleave', label: '长期休假' },
  { value: 'other', label: '其他人事变动' }
]

const TABS = [
  { value: 'users', label: '人员档案' },
  { value: 'teams', label: '班组与班次' },
  { value: 'dict', label: '数据字典' },
  { value: 'handover', label: '工作交接' },
  { value: 'sla', label: 'SLA 与数据' }
]
const tab = ref('users')

const DICT_PANELS = [
  { type: 'incident_category', title: '故障归类', fixed: false },
  { type: 'attribution', title: '归因结论', fixed: false },
  { type: 'environment', title: '部署环境', fixed: false },
  { type: 'level', title: '故障等级', fixed: true }
]
const activeDictType = ref(DICT_PANELS[0].type)
const activeDictPanel = computed(
  () => DICT_PANELS.find((p) => p.type === activeDictType.value) || DICT_PANELS[0]
)

const meta = useMetaStore()
const auth = useAuthStore()

const users = ref<any[]>([])
const userLoading = ref(false)
const userVisible = ref(false)
const userSaving = ref(false)
const userForm = reactive<any>({ id: '', emp_no: '', name: '', email: '', phone: '', role: 'duty', team_id: '', password: '123456' })

const teams = ref<any[]>([])
const teamLoading = ref(false)
const teamVisible = ref(false)
const teamSaving = ref(false)
const teamForm = reactive<any>({ id: '', name: '', description: '' })

const shifts = ref<any[]>([])
const shiftLoading = ref(false)
const shiftVisible = ref(false)
const shiftSaving = ref(false)
const shiftForm = reactive<any>({ id: '', name: '', start_time: '08:00', end_time: '16:00', color: '#0ea5e9' })

const dictItems = ref<any[]>([])
const dictLoading = ref(false)
const dictVisible = ref(false)
const dictSaving = ref(false)
const dictTitleName = ref('')
const dictForm = reactive<any>({ id: '', dict_type: '', code: '', name: '', remark: '', extra: '', ops: false })

const slaRows = ref<any[]>([])
const slaLoading = ref(false)
const slaSaving = ref(false)

const dataStats = reactive({ tasks: 0, incidents: 0, improvements: 0, audit: 0 })

const handovers = ref<any[]>([])
const handoverLoading = ref(false)
const handoverSaving = ref(false)
const handoverVisible = ref(false)
const handoverFromId = ref<any>('')
const scopeCounts = ref<any>({})
const handoverForm = reactive<any>({
  from_user_id: '',
  to_user_id: '',
  type: 'resign',
  effective_date: today(),
  scopes: [...ALL_SCOPES],
  description: '',
  disable_from: true
})

const handoverFromUser = computed(() =>
  (users.value || []).find((u: any) => String(u.id) === String(handoverFromId.value))
)
const handoverFromTeam = computed(() => {
  const u: any = handoverFromUser.value
  return u?.team_name || '未分班组'
})
const handoverCandidates = computed(() =>
  (users.value || []).filter((u: any) => u.status === 'active' && String(u.id) !== String(handoverFromId.value))
)
const totalScope = computed(() => ALL_SCOPES.reduce((sum, key) => sum + scopeCount(key), 0))

const dictDialogTitle = computed(
  () => `${dictForm.id ? '编辑' : '新增'}${dictPanelTitle(dictForm.dict_type)}${dictForm.id && dictTitleName.value ? ' · ' + dictTitleName.value : ''}`
)
const dictPlaceholder = computed(() => {
  const map: Record<string, string> = {
    attribution: '变更回滚不彻底',
    incident_category: '存储与备份',
    environment: '生产',
    level: 'P1'
  }
  return `例如：${map[dictForm.dict_type] || ''}`
})
const dictRemarkPlaceholder = computed(() => {
  if (dictForm.dict_type === 'attribution') return '对应的改进方向或约束措施'
  if (dictForm.dict_type === 'level') return '响应时限与处理要求'
  return '典型场景或判断口径'
})
const dictExplain = computed(() => {
  const map: Record<string, string> = {
    attribution: '归因结论用于故障关单、重复故障分析与 KPI 运维责任统计。',
    incident_category: '故障归类用于故障登记、重复故障识别与知识库关联。',
    environment: '部署环境用于项目可部署环境，以及任务、故障与告警接入 Token 的环境归属。',
    level: '故障等级关联响应时限、报表与 KPI 口径，代码固定为 P1-P4，可调整展示名称。'
  }
  return map[dictForm.dict_type] || ''
})

watch(
  () => handoverForm.type,
  (v) => {
    handoverForm.disable_from = v === 'resign'
  }
)

function isSelf(row: any) {
  return String(row.id) === String(auth.user?.id)
}

function roleBadgeCls(role: string) {
  return { admin: 'red', supervisor: 'amber' }[role] || 'blue'
}

function levelBadgeCls(level: string) {
  return { P1: 'red', P2: 'amber', P3: 'blue' }[level] || 'gray'
}

function disableFutureDate(d: Date) {
  return d.getTime() > Date.now()
}

function teamCount(row: any) {
  return users.value.filter((u: any) => String(u.team_id) === String(row.id) && u.status === 'active').length
}

function hexToRgba(hex: string, alpha: number) {
  const m = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex || '')
  if (!m) return `rgba(47, 107, 255, ${alpha})`
  return `rgba(${parseInt(m[1], 16)}, ${parseInt(m[2], 16)}, ${parseInt(m[3], 16)}, ${alpha})`
}

function shiftChipStyle(row: any) {
  const color = row.color || '#2f6bff'
  return {
    background: hexToRgba(color, 0.12),
    borderColor: hexToRgba(color, 0.35),
    color
  }
}

function dictPanelTitle(type: string) {
  return DICT_PANELS.find((p) => p.type === type)?.title || type || '字典'
}

function dictsOf(type: string) {
  return dictItems.value.filter((d: any) => d.dict_type === type)
}

function dictOps(row: any) {
  try {
    return !!JSON.parse(row.extra || '{}').ops_responsible
  } catch {
    return false
  }
}

function handoverTypeLabel(type: string) {
  if (type === 'offboard') return '离职'
  return HANDOVER_TYPES.find((t) => t.value === type)?.label || type || '—'
}

function handoverBadgeCls(type: string) {
  return { resign: 'red', offboard: 'red', transfer: 'amber', longleave: 'blue' }[type] || 'gray'
}

function scopeCount(key: string) {
  return Number(scopeCounts.value[SCOPE_COUNT_KEY[key]] || 0)
}

async function loadUsers() {
  userLoading.value = true
  try {
    users.value = await adminApi.users()
  } finally {
    userLoading.value = false
  }
}

function openUser(row?: any) {
  Object.assign(userForm, {
    id: row?.id || '',
    emp_no: row?.emp_no || '',
    name: row?.name || '',
    email: row?.email || '',
    phone: row?.phone || '',
    role: row?.role || 'duty',
    team_id: row?.team_id || teams.value[0]?.id || '',
    password: '123456'
  })
  userVisible.value = true
}

async function saveUser() {
  if (!userForm.emp_no.trim() || !userForm.name.trim()) {
    ElMessage.warning('工号与姓名不能为空')
    return
  }
  userSaving.value = true
  try {
    const payload: any = {
      emp_no: userForm.emp_no.trim(),
      name: userForm.name.trim(),
      email: userForm.email || '',
      phone: userForm.phone || '',
      role: userForm.role,
      team_id: userForm.team_id || ''
    }
    if (userForm.id) {
      await adminApi.updateUser(userForm.id, payload)
    } else {
      payload.password = userForm.password || ''
      await adminApi.createUser(payload)
    }
    ElMessage.success('人员信息已保存')
    userVisible.value = false
    await Promise.all([loadUsers(), loadTeams(), meta.load(true)])
  } finally {
    userSaving.value = false
  }
}

async function toggleUser(row: any) {
  if (row.status === 'active') {
    await ElMessageBox.confirm(
      '停用后该账号无法登录，其排班计划将自动截止到昨日，不再生成新任务，也不能被选为顶班人。在办任务、故障、项目与改进项不会自动转移，请先通过「工作交接」办理移交，避免工作无人负责。确认停用？',
      `停用账号 · ${row.name}`,
      { type: 'warning', confirmButtonText: '仍要停用', cancelButtonText: '取消' }
    )
    await adminApi.userStatus(row.id, 'disabled')
    ElMessage.success('账号已停用')
  } else {
    await adminApi.userStatus(row.id, 'active')
    ElMessage.success('账号已启用')
  }
  await Promise.all([loadUsers(), meta.load(true)])
}

async function loadTeams() {
  teamLoading.value = true
  try {
    teams.value = await adminApi.teams()
  } finally {
    teamLoading.value = false
  }
}

function openTeam(row?: any) {
  Object.assign(teamForm, { id: row?.id || '', name: row?.name || '', description: row?.description || '' })
  teamVisible.value = true
}

async function saveTeam() {
  if (!teamForm.name.trim()) {
    ElMessage.warning('班组名称不能为空')
    return
  }
  teamSaving.value = true
  try {
    await adminApi.saveTeam({ id: teamForm.id || undefined, name: teamForm.name.trim(), description: teamForm.description || '' })
    ElMessage.success(teamForm.id ? '班组已更新' : '班组已创建')
    teamVisible.value = false
    await Promise.all([loadTeams(), meta.load(true)])
  } finally {
    teamSaving.value = false
  }
}

async function removeTeam(row: any) {
  await ElMessageBox.confirm(
    `确定删除「${row.name}」吗？班组下仍有人员时无法删除。`,
    '删除班组',
    { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
  )
  await adminApi.deleteTeam(row.id)
  ElMessage.success('已删除')
  await Promise.all([loadTeams(), meta.load(true)])
}

async function loadShifts() {
  shiftLoading.value = true
  try {
    shifts.value = await adminApi.shifts()
  } finally {
    shiftLoading.value = false
  }
}

function openShift(row?: any) {
  Object.assign(shiftForm, {
    id: row?.id || '',
    name: row?.name || '',
    start_time: row?.start_time || '08:00',
    end_time: row?.end_time || '16:00',
    color: row?.color || '#0ea5e9'
  })
  shiftVisible.value = true
}

async function saveShift() {
  if (!shiftForm.name.trim()) {
    ElMessage.warning('班次名称不能为空')
    return
  }
  if (!shiftForm.start_time || !shiftForm.end_time) {
    ElMessage.warning('请选择起止时间')
    return
  }
  shiftSaving.value = true
  try {
    const payload: any = {
      name: shiftForm.name.trim(),
      start_time: shiftForm.start_time,
      end_time: shiftForm.end_time,
      color: shiftForm.color || '#2f6bff'
    }
    if (shiftForm.id) payload.id = shiftForm.id
    await adminApi.saveShift(payload)
    ElMessage.success('班次已保存')
    shiftVisible.value = false
    await Promise.all([loadShifts(), meta.load(true)])
  } finally {
    shiftSaving.value = false
  }
}

async function loadDicts() {
  dictLoading.value = true
  try {
    const res = await adminApi.dicts()
    dictItems.value = res.items || []
  } finally {
    dictLoading.value = false
  }
}

function openDict(type: string, row?: any) {
  dictTitleName.value = row?.name || ''
  Object.assign(dictForm, {
    id: row?.id || '',
    dict_type: row?.dict_type || type,
    code: row?.code || '',
    name: row?.name || '',
    remark: row?.remark || '',
    extra: row?.extra || '',
    ops: row ? dictOps(row) : false
  })
  dictVisible.value = true
}

async function saveDict() {
  if (!dictForm.dict_type || !dictForm.name.trim()) {
    ElMessage.warning('名称不能为空')
    return
  }
  if (!dictForm.id && !dictForm.code) {
    dictForm.code = `${dictForm.dict_type}_${Date.now().toString(36).slice(-5)}`
  }
  let extra = dictForm.extra || ''
  if (dictForm.dict_type === 'attribution') {
    let obj: any = {}
    try {
      obj = JSON.parse(extra || '{}')
    } catch {
      obj = {}
    }
    obj.ops_responsible = !!dictForm.ops
    extra = JSON.stringify(obj)
  }
  const existing = dictItems.value.find((d: any) => String(d.id) === String(dictForm.id))
  const sameType = dictItems.value.filter((d: any) => d.dict_type === dictForm.dict_type)
  const sort_no = existing?.sort_no ?? sameType.reduce((m: number, d: any) => Math.max(m, Number(d.sort_no || 0)), 0) + 1
  dictSaving.value = true
  try {
    const payload: any = {
      dict_type: dictForm.dict_type,
      code: dictForm.code.trim(),
      name: dictForm.name.trim(),
      remark: dictForm.remark || '',
      extra,
      sort_no,
      enabled: existing ? existing.enabled !== false : true
    }
    if (dictForm.id) payload.id = dictForm.id
    await adminApi.saveDict(payload)
    ElMessage.success('字典已保存，相关下拉框已更新')
    dictVisible.value = false
    await Promise.all([loadDicts(), meta.load(true)])
  } finally {
    dictSaving.value = false
  }
}

async function removeDict(row: any) {
  await ElMessageBox.confirm(
    `确定删除「${row.name}」吗？已被历史数据引用的字典项无法删除。`,
    `删除${dictPanelTitle(row.dict_type)}`,
    { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
  )
  await adminApi.deleteDict(row.id)
  ElMessage.success('已删除')
  await Promise.all([loadDicts(), meta.load(true)])
}

async function loadSla() {
  slaLoading.value = true
  try {
    slaRows.value = (await adminApi.sla()) || []
  } finally {
    slaLoading.value = false
  }
}

async function saveSla() {
  if (slaRows.value.some((r) => Number(r.response_minutes) <= 0 || Number(r.resolve_minutes) <= 0)) {
    ElMessage.warning('响应与解决时限必须大于 0')
    return
  }
  slaSaving.value = true
  try {
    await adminApi.updateSla(
      slaRows.value.map((r) => ({
        level: r.level,
        response_minutes: Number(r.response_minutes),
        resolve_minutes: Number(r.resolve_minutes),
        enabled: r.enabled
      }))
    )
    ElMessage.success('SLA 配置已保存')
    await loadSla()
  } finally {
    slaSaving.value = false
  }
}

async function loadStats() {
  try {
    const [tasks, incidents, improvements, audit] = await Promise.all([
      taskApi.list({ page: 1, size: 1 }),
      incidentApi.list({ page: 1, size: 1 }),
      improvementApi.list({ page: 1, size: 1 }),
      auditApi.list({ page: 1, size: 1 })
    ])
    dataStats.tasks = Number(tasks?.total || 0)
    dataStats.incidents = Number(incidents?.total || 0)
    dataStats.improvements = Number(improvements?.total || 0)
    dataStats.audit = Number(audit?.total || 0)
  } catch {
    // 统计数字为演示信息，失败时保持 0，不影响配置操作
  }
}

async function loadHandovers() {
  handoverLoading.value = true
  try {
    handovers.value = await adminApi.handoverList()
  } finally {
    handoverLoading.value = false
  }
}

// 后端按重复的 scope 参数解析；axios 默认会序列化成 scope[]，这里显式指定序列化方式。
function previewHandover(from: any, scopes: string[]) {
  return http.get('/admin/handover/preview', {
    params: { staff_id: from, scope: scopes },
    paramsSerializer: {
      serialize: (params: any) => {
        const sp = new URLSearchParams()
        sp.append('staff_id', String(params.staff_id))
        ;(params.scope || []).forEach((s: string) => sp.append('scope', s))
        return sp.toString()
      }
    }
  }) as any
}

async function refreshScopeCounts() {
  const from = handoverForm.from_user_id
  if (!from) {
    scopeCounts.value = {}
    return
  }
  try {
    const data = await previewHandover(from, ALL_SCOPES)
    if (String(handoverForm.from_user_id) === String(from)) {
      scopeCounts.value = data || {}
      handoverForm.scopes = ALL_SCOPES.filter((key) => scopeCount(key) > 0)
    }
  } catch {
    if (String(handoverForm.from_user_id) === String(from)) scopeCounts.value = {}
  }
}

function openHandoverFor(row: any) {
  handoverFromId.value = row.id
  if (!handoverCandidates.value.length) {
    ElMessage.warning('没有可接收工作的在职人员')
    return
  }
  Object.assign(handoverForm, {
    from_user_id: row.id,
    to_user_id: '',
    type: 'resign',
    effective_date: today(),
    scopes: [...ALL_SCOPES],
    description: '',
    disable_from: true
  })
  scopeCounts.value = {}
  handoverVisible.value = true
  refreshScopeCounts()
}

async function executeHandover() {
  if (!handoverForm.from_user_id || !handoverForm.to_user_id) {
    ElMessage.warning('请选择接收人')
    return
  }
  if (String(handoverForm.from_user_id) === String(handoverForm.to_user_id)) {
    ElMessage.warning('交接双方不能相同')
    return
  }
  if (!handoverForm.effective_date) {
    ElMessage.warning('请选择生效日期')
    return
  }
  if (!handoverForm.description.trim()) {
    ElMessage.warning('请填写交接说明')
    return
  }
  handoverSaving.value = true
  try {
    const toName = users.value.find((u: any) => String(u.id) === String(handoverForm.to_user_id))?.name || '接收人'
    const result = await adminApi.handoverExecute({
      from_user_id: handoverForm.from_user_id,
      to_user_id: handoverForm.to_user_id,
      type: handoverForm.type,
      effective_date: handoverForm.effective_date || today(),
      scopes: handoverForm.scopes,
      description: handoverForm.description.trim(),
      disable_from: handoverForm.disable_from
    })
    const stat = result?.stat || {}
    ElMessage.success(
      `交接完成：任务 ${stat.tasks || 0}、故障 ${stat.incidents || 0}、项目 ${stat.projects || 0}、排班计划 ${stat.plans || 0}、改进项 ${stat.improvements || 0} → ${toName}`
    )
    handoverVisible.value = false
    handoverFromId.value = ''
    Object.assign(handoverForm, {
      from_user_id: '',
      to_user_id: '',
      type: 'resign',
      effective_date: today(),
      scopes: [...ALL_SCOPES],
      description: '',
      disable_from: true
    })
    scopeCounts.value = {}
    await Promise.all([loadHandovers(), meta.load(true), loadUsers()])
  } finally {
    handoverSaving.value = false
  }
}

// 各 tab 所需的请求；切换 tab 时按需加载，每次进入都重新读取数据。
const TAB_LOADERS: Record<string, () => Promise<unknown>[]> = {
  users: () => [loadUsers(), loadTeams()],
  teams: () => [loadTeams(), loadShifts(), loadUsers()],
  dict: () => [loadDicts()],
  handover: () => [loadHandovers(), loadUsers()],
  sla: () => [loadSla(), loadStats()]
}

async function loadTab(value: string) {
  const loader = TAB_LOADERS[value]
  if (!loader) return
  try {
    await Promise.all(loader())
  } catch {
    // 加载失败不阻塞页面，下次切换该 tab 会再次读取
  }
}

async function switchTab(value: string) {
  tab.value = value
  await loadTab(value)
}

onMounted(() => loadTab(tab.value))
</script>

<style scoped>
.tbl td {
  height: 44px;
}
.dict-split {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}
.dict-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding-right: 12px;
  border-right: 1px solid #eef2f7;
}
.dict-nav-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  text-align: left;
  cursor: pointer;
}
.dict-nav-item:hover {
  background: #f8fafc;
}
.dict-nav-item.active {
  background: #eff6ff;
  border-color: #bfdbfe;
}
.dict-nav-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dict-nav-foot {
  padding: 8px 10px 0;
}
.dict-main {
  min-width: 0;
}
.dict-main-head {
  align-items: center;
  margin-bottom: 8px;
}
@media (max-width: 900px) {
  .dict-split {
    grid-template-columns: 1fr;
  }
  .dict-nav {
    flex-direction: row;
    flex-wrap: wrap;
    padding: 0 0 10px;
    border-right: none;
    border-bottom: 1px solid #eef2f7;
  }
  .dict-nav-item {
    width: auto;
  }
  .dict-nav-foot {
    display: none;
  }
}
</style>
