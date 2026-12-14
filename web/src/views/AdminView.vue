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
        <div class="card-title">{{ $t('admin.users.title') }}</div>
        <div class="row">
          <span class="muted xs">{{ $t('admin.users.currentIdentity') }}<span :class="{ nil: (auth.user?.name || '—') === '—' }">{{ auth.user?.name || '—' }}</span></span>
          <button class="btn sm primary" @click="openUser()">{{ $t('admin.users.add') }}</button>
        </div>
      </div>
      <div class="card-body tight" v-loading="userLoading">
        <div class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('admin.users.name') }}</th>
                <th>{{ $t('admin.users.empNo') }}</th>
                <th>{{ $t('admin.users.email') }}</th>
                <th>{{ $t('admin.team') }}</th>
                <th>{{ $t('admin.role') }}</th>
                <th>{{ $t('admin.users.phone') }}</th>
                <th>{{ $t('common.status') }}</th>
                <th class="right">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in users" :key="row.id">
                <td class="strong">
                  {{ row.name }}
                  <span v-if="isSelf(row)" class="badge blue">{{ $t('admin.users.currentBadge') }}</span>
                </td>
                <td class="mono muted">{{ row.emp_no }}</td>
                <td class="muted"><span :class="{ nil: (row.email || '—') === '—' }">{{ row.email || '—' }}</span></td>
                <td>{{ row.team_name || $t('admin.noTeam') }}</td>
                <td><span class="badge" :class="roleBadgeCls(row.role)">{{ roleLabel(row.role) }}</span></td>
                <td class="muted"><span :class="{ nil: (row.phone || '—') === '—' }">{{ row.phone || '—' }}</span></td>
                <td>
                  <span class="badge" :class="row.status === 'active' ? 'green' : 'gray'">
                    {{ row.status === 'active' ? $t('admin.users.active') : $t('admin.users.inactive') }}
                  </span>
                </td>
                <td class="right nowrap user-actions">
                  <span v-if="row.role === 'admin'" class="muted xs">{{ $t('admin.users.adminProtected') }}</span>
                  <template v-else>
                    <button class="btn sm" @click="openUser(row)">{{ $t('common.edit') }}</button>
                    <button class="btn sm" @click="openPassword(row)">{{ $t('admin.users.changePassword') }}</button>
                    <button v-if="!isSelf(row)" class="btn sm" @click="openHandoverFor(row)">{{ $t('admin.users.handoverButton') }}</button>
                    <button class="btn sm" :class="{ danger: row.status === 'active' }" @click="toggleUser(row)">
                      {{ row.status === 'active' ? $t('common.disable') : $t('common.enable') }}
                    </button>
                  </template>
                </td>
              </tr>
              <tr v-if="!users.length">
                <td colspan="8"><div class="empty">{{ $t('admin.users.empty') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div class="card-foot">{{ $t('admin.users.foot') }}</div>
    </div>
    </template>

    <template v-else-if="tab === 'teams'">
    <div class="grid g-2">
      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('admin.teams.title') }}</div>
          <button class="btn sm" @click="openTeam()">{{ $t('admin.teams.add') }}</button>
        </div>
        <div class="card-body tight" v-loading="teamLoading">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('admin.team') }}</th>
                <th>{{ $t('common.desc') }}</th>
                <th class="right num">{{ $t('admin.teams.memberCount') }}</th>
                <th class="right">{{ $t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="team in teams" :key="team.id">
                <td class="strong">{{ team.name }}</td>
                <td class="muted"><span :class="{ nil: (team.description || '—') === '—' }">{{ team.description || '—' }}</span></td>
                <td class="right num">{{ teamCount(team) }}</td>
                <td class="right">
                  <button class="btn sm" @click="openTeam(team)">{{ $t('common.edit') }}</button>
                  <button class="btn sm danger" @click="removeTeam(team)">{{ $t('common.delete') }}</button>
                </td>
              </tr>
              <tr v-if="!teams.length">
                <td colspan="4"><div class="empty">{{ $t('admin.teams.empty') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="card-foot">{{ $t('admin.teams.foot') }}</div>
      </div>

      <div class="card">
        <div class="card-head">
          <div class="card-title">{{ $t('admin.shifts.title') }}</div>
          <button class="btn sm" @click="openShift()">{{ $t('admin.shifts.add') }}</button>
        </div>
        <div class="card-body tight" v-loading="shiftLoading">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('admin.shift') }}</th>
                <th>{{ $t('common.time') }}</th>
                <th class="right">{{ $t('common.actions') }}</th>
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
                <td class="right"><button class="btn sm" @click="openShift(row)">{{ $t('common.edit') }}</button></td>
              </tr>
              <tr v-if="!shifts.length">
                <td colspan="3"><div class="empty">{{ $t('admin.shifts.empty') }}</div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="card-foot">{{ $t('admin.shifts.foot') }}</div>
      </div>
    </div>
    </template>

    <template v-else-if="tab === 'dict'">
    <div class="card" v-loading="dictLoading">
      <div class="card-head">
        <div class="card-title">{{ $t('admin.dict.title') }}</div>
        <span class="hint">{{ $t('admin.dict.hint') }}</span>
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
            <div class="dict-nav-foot muted xs">{{ $t('admin.dict.totalItems', { total: dictItems.length }) }}</div>
          </div>

          <div class="dict-main">
            <div class="row dict-main-head">
              <div class="strong">
                {{ activeDictPanel.title }}
                <span class="badge gray">{{ dictsOf(activeDictType).length }}</span>
              </div>
              <div class="spacer"></div>
              <span v-if="activeDictPanel.fixed" class="muted xs">{{ $t('admin.dict.fixed') }}</span>
              <button v-else class="btn sm primary" @click="openDict(activeDictType)">{{ $t('admin.dict.add', { title: activeDictPanel.title }) }}</button>
            </div>
            <div class="tbl-wrap">
              <table class="tbl">
                <thead>
                  <tr>
                    <th>{{ $t('common.name') }}</th>
                    <th>{{ $t('admin.dict.code') }}</th>
                    <th>{{ $t('admin.dict.remarkCol') }}</th>
                    <th class="right">{{ $t('common.actions') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in dictsOf(activeDictType)" :key="row.id">
                    <td>
                      <div class="strong">
                        {{ row.name }}
                        <span v-if="row.dict_type === 'attribution' && dictOps(row)" class="badge amber">{{ $t('admin.dict.opsBadge') }}</span>
                      </div>
                    </td>
                    <td class="mono muted xs">{{ row.code }}</td>
                    <td class="muted xs"><span :class="{ nil: (row.remark || '—') === '—' }">{{ row.remark || '—' }}</span></td>
                    <td class="right nowrap">
                      <button class="btn sm" @click="openDict(row.dict_type, row)">{{ $t('common.edit') }}</button>
                      <button v-if="!activeDictPanel.fixed" class="btn sm danger" @click="removeDict(row)">{{ $t('common.delete') }}</button>
                    </td>
                  </tr>
                  <tr v-if="!dictsOf(activeDictType).length">
                    <td colspan="4"><div class="empty">{{ $t('admin.dict.empty') }}</div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
        <div class="hint mt-s">
          {{ $t('admin.dict.foot') }}
        </div>
      </div>
    </div>
    </template>

    <template v-else-if="tab === 'handover'">
    <div class="card">
      <div class="card-head">
        <div class="card-title">
          {{ $t('admin.handoverList.title') }} <span class="muted xs">{{ $t('admin.handoverList.subtitle') }}</span>
        </div>
        <span class="badge gray">{{ $t('common.total', { total: handovers.length }) }}</span>
      </div>
      <div class="card-body tight" v-loading="handoverLoading">
        <div v-if="handovers.length" class="tbl-wrap">
          <table class="tbl">
            <thead>
              <tr>
                <th>{{ $t('admin.handoverList.no') }}</th>
                <th>{{ $t('admin.handoverList.fromTo') }}</th>
                <th>{{ $t('common.type') }}</th>
                <th>{{ $t('admin.effectiveDate') }}</th>
                <th>{{ $t('admin.scope') }}</th>
                <th>{{ $t('admin.handoverList.operatorTime') }}</th>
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
                  <span v-if="row.disabled_from" class="badge gray">{{ $t('admin.handoverList.disabledBadge') }}</span>
                </td>
                <td><span :class="{ nil: (row.effective_date || '—') === '—' }">{{ row.effective_date || '—' }}</span></td>
                <td class="xs">
                  {{ $t('admin.handoverList.stat', { tasks: row.stat?.tasks || 0, incidents: row.stat?.incidents || 0, projects: row.stat?.projects || 0, plans: row.stat?.plans || 0, improvements: row.stat?.improvements || 0 }) }}
                </td>
                <td class="muted xs">
                  —<div>{{ fmtTime(row.created_at) }}</div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="empty">{{ $t('admin.handoverList.empty') }}</div>
      </div>
      <div class="card-foot">
        {{ $t('admin.handoverList.foot') }}
      </div>
    </div>
    </template>

    <template v-else>
    <div class="card" v-loading="slaLoading">
      <div class="card-head">
        <div class="card-title">{{ $t('admin.sla.title') }}</div>
        <button class="btn sm primary" :disabled="slaSaving" @click="saveSla">{{ $t('admin.sla.save') }}</button>
      </div>
      <div class="card-body tight">
        <table class="tbl">
          <thead>
            <tr>
              <th style="width: 90px">{{ $t('admin.sla.level') }}</th>
              <th>{{ $t('admin.sla.response') }}</th>
              <th>{{ $t('admin.sla.resolve') }}</th>
              <th style="width: 90px">{{ $t('common.enable') }}</th>
              <th style="width: 170px">{{ $t('common.updatedAt') }}</th>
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
              <td colspan="5"><div class="empty">{{ $t('admin.sla.empty') }}</div></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="card-foot">{{ $t('admin.sla.foot') }}</div>
    </div>

    <div class="card mt">
      <div class="card-head">
        <div class="card-title">{{ $t('admin.data.title') }}</div>
      </div>
      <div class="card-body">
        <div class="hint">
          {{ $t('admin.data.hint', { tasks: dataStats.tasks, incidents: dataStats.incidents, improvements: dataStats.improvements, audit: dataStats.audit }) }}
        </div>
      </div>
    </div>
    </template>

    <!-- 人员弹窗 -->
    <el-dialog v-model="userVisible" :title="userForm.id ? $t('admin.userForm.editTitle', { name: userForm.name }) : $t('admin.users.add')" width="620px">
      <div class="field-row">
        <div class="field">
          <label>{{ $t('admin.users.name') }}<span class="req">*</span></label>
          <el-input v-model="userForm.name" />
        </div>
        <div class="field">
          <label>{{ $t('admin.users.empNo') }}<span class="req">*</span></label>
          <el-input v-model="userForm.emp_no" :disabled="Boolean(userForm.id)" placeholder="OPS0105" />
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('admin.team') }}</label>
          <el-select v-model="userForm.team_id" clearable style="width: 100%">
            <el-option v-for="t in teams" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </div>
        <div class="field">
          <label>{{ $t('admin.role') }}</label>
          <el-select v-model="userForm.role" style="width: 100%">
            <el-option v-for="role in ['duty', 'supervisor', 'admin']" :key="role" :label="roleLabel(role)" :value="role" />
          </el-select>
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('admin.userForm.emailLabel') }}</label>
          <el-input v-model="userForm.email" placeholder="name@ops.local" />
        </div>
        <div class="field">
          <label>{{ $t('admin.users.phone') }}</label>
          <el-input v-model="userForm.phone" />
        </div>
      </div>
      <div v-if="!userForm.id" class="field">
        <label>{{ $t('admin.userForm.password') }}</label>
        <el-input v-model="userForm.password" />
      </div>
      <div class="hint">
        {{ userForm.id ? $t('admin.userForm.hintEdit') : $t('admin.userForm.hintNew') }}
      </div>
      <template #footer>
        <button class="btn" @click="userVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="userSaving" @click="saveUser">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="passwordVisible" :title="$t('admin.passwordForm.title', { name: passwordTarget?.name || '' })" width="460px">
      <div class="field">
        <label>{{ $t('admin.passwordForm.newPassword') }}</label>
        <el-input v-model="passwordForm.password" type="password" show-password :placeholder="$t('admin.passwordForm.passwordPlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('admin.passwordForm.confirmPassword') }}</label>
        <el-input v-model="passwordForm.confirm" type="password" show-password @keyup.enter="submitPassword" />
      </div>
      <div class="hint">{{ $t('admin.passwordForm.hint') }}</div>
      <template #footer>
        <button class="btn" :disabled="passwordSaving" @click="resetDefaultPassword">{{ $t('admin.passwordForm.resetDefault') }}</button>
        <span class="spacer"></span>
        <button class="btn" @click="passwordVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="passwordSaving" @click="submitPassword">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>

    <!-- 班组弹窗 -->
    <el-dialog v-model="teamVisible" :title="teamForm.id ? $t('admin.teamForm.editTitle', { name: teamForm.name }) : $t('admin.teams.add')" width="480px">
      <div class="field">
        <label>{{ $t('admin.teamForm.name') }}<span class="req">*</span></label>
        <el-input v-model="teamForm.name" :placeholder="$t('admin.teamForm.namePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ $t('common.desc') }}</label>
        <el-input v-model="teamForm.description" :placeholder="$t('admin.teamForm.descPlaceholder')" />
      </div>
      <template #footer>
        <button class="btn" @click="teamVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="teamSaving" @click="saveTeam">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>

    <!-- 班次弹窗 -->
    <el-dialog v-model="shiftVisible" :title="shiftForm.id ? $t('admin.shiftForm.editTitle', { name: shiftForm.name }) : $t('admin.shifts.add')" width="560px">
      <div class="field">
        <label>{{ $t('admin.shiftForm.name') }}<span class="req">*</span></label>
        <el-input v-model="shiftForm.name" :placeholder="$t('admin.shiftForm.namePlaceholder')" />
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('admin.shiftForm.startTime') }}<span class="req">*</span></label>
          <el-time-picker v-model="shiftForm.start_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('admin.shiftForm.startTime')" style="width: 100%" />
        </div>
        <div class="field">
          <label>{{ $t('admin.shiftForm.endTime') }}<span class="req">*</span></label>
          <el-time-picker v-model="shiftForm.end_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('admin.shiftForm.endTime')" style="width: 100%" />
        </div>
        <div class="field">
          <label>{{ $t('admin.shiftForm.color') }}</label>
          <el-color-picker v-model="shiftForm.color" />
        </div>
      </div>
      <div class="hint">{{ $t('admin.shiftForm.hint') }}</div>
      <template #footer>
        <button class="btn" @click="shiftVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="shiftSaving" @click="saveShift">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>

    <!-- 字典弹窗 -->
    <el-dialog v-model="dictVisible" :title="dictDialogTitle" width="520px">
      <div class="field">
        <label>{{ $t('common.name') }}<span class="req">*</span></label>
        <el-input v-model="dictForm.name" :placeholder="dictPlaceholder" />
      </div>
      <div v-if="dictForm.id" class="field">
        <label>{{ $t('admin.dict.code') }}</label>
        <el-input v-model="dictForm.code" readonly class="mono" />
        <div class="hint">{{ $t('admin.dictForm.codeHint') }}</div>
      </div>
      <div class="field">
        <label>{{ $t('admin.dict.remarkCol') }}</label>
        <el-input v-model="dictForm.remark" :placeholder="dictRemarkPlaceholder" />
      </div>
      <label v-if="dictForm.dict_type === 'attribution'" class="check">
        <input v-model="dictForm.ops" type="checkbox" />
        {{ $t('admin.dictForm.opsCheck') }}
      </label>
      <div class="hint mt-s">{{ dictExplain }}{{ $t('admin.dictForm.savedHint') }}</div>
      <template #footer>
        <button class="btn" @click="dictVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="dictSaving" @click="saveDict">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>

    <!-- 工作交接弹窗 -->
    <el-dialog v-model="handoverVisible" :title="$t('admin.handoverForm.title', { name: handoverFromUser?.name || '' })" width="760px">
      <div class="warn-line mb">
        {{ $t('admin.handoverForm.warn') }}
      </div>
      <div v-if="handoverFromUser" class="ho-person">
        <div>
          <span class="strong">{{ handoverFromUser.name }}</span>
          <span class="badge" :class="roleBadgeCls(handoverFromUser.role)">
            {{ roleLabel(handoverFromUser.role) }}
          </span>
          <span class="muted xs">{{ handoverFromUser.emp_no }} · {{ handoverFromTeam }}</span>
        </div>
        <div class="muted xs mt-s">
          {{ $t('admin.handoverForm.counts', { tasks: scopeCount('task'), incidents: scopeCount('incident'), projects: scopeCount('project'), plans: scopeCount('schedule'), improvements: scopeCount('improvement') }) }}
        </div>
      </div>
      <div class="field-row">
        <div class="field">
          <label>{{ $t('admin.handoverForm.type') }}<span class="req">*</span></label>
          <el-select v-model="handoverForm.type" style="width: 100%">
            <el-option v-for="t in HANDOVER_TYPES" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </div>
        <div class="field">
          <label>{{ $t('admin.effectiveDate') }}<span class="req">*</span></label>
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
        <label>{{ $t('admin.handoverForm.toUser') }}<span class="req">*</span></label>
        <el-select v-model="handoverForm.to_user_id" filterable style="width: 100%" :placeholder="$t('admin.handoverForm.toUserPlaceholder')">
          <el-option
            v-for="u in handoverCandidates"
            :key="u.id"
            :label="candidateLabel(u)"
            :value="u.id"
          />
        </el-select>
      </div>
      <div class="field">
        <label>{{ $t('admin.scope') }}</label>
        <div class="ho-scope-list">
          <label v-for="(label, key) in SCOPE_LABELS" :key="key" class="ho-scope" :class="{ disabled: !scopeCount(key) }">
            <input v-model="handoverForm.scopes" type="checkbox" :value="key" :disabled="!scopeCount(key)" />
            <span class="ho-scope-label">{{ label }}</span>
            <span class="badge" :class="scopeCount(key) ? SCOPE_BADGE[key] : 'gray'">{{ scopeCount(key) }}</span>
          </label>
        </div>
      </div>
      <div class="field">
        <label>{{ $t('admin.handoverForm.desc') }}<span class="req">*</span></label>
        <el-input
          v-model="handoverForm.description"
          type="textarea"
          :rows="3"
          :placeholder="handoverDescPlaceholder"
        />
      </div>
      <label v-if="handoverFromUser?.status === 'active'" class="ho-check">
        <input v-model="handoverForm.disable_from" type="checkbox" />
        {{ $t('admin.handoverForm.disableCheck') }}
      </label>
      <div v-else class="hint">{{ $t('admin.handoverForm.alreadyDisabled') }}</div>
      <div class="hint">
        {{ $t('admin.handoverForm.effectHint') }}{{ totalScope ? '' : $t('admin.handoverForm.noPendingWork') }}
      </div>
      <template #footer>
        <button class="btn" @click="handoverVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="handoverSaving" @click="executeHandover">{{ $t('admin.handoverForm.confirm') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { adminApi, auditApi, improvementApi, incidentApi, taskApi } from '@/api'
import http from '@/api/http'
import { useMetaStore } from '@/stores/meta'
import { useAuthStore } from '@/stores/auth'
import { roleLabel, fmtTime, today } from '@/utils/format'

const { t } = useI18n()

// 交接范围：key 固定，文案走 i18n
const ALL_SCOPES = ['task', 'incident', 'project', 'schedule', 'improvement']
const SCOPE_LABELS = computed<Record<string, string>>(() => ({
  task: t('admin.scopeLabel.task'),
  incident: t('admin.scopeLabel.incident'),
  project: t('admin.scopeLabel.project'),
  schedule: t('admin.scopeLabel.schedule'),
  improvement: t('admin.scopeLabel.improvement')
}))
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

const HANDOVER_TYPES = computed(() => [
  { value: 'resign', label: t('admin.handoverType.resign') },
  { value: 'transfer', label: t('admin.handoverType.transfer') },
  { value: 'longleave', label: t('admin.handoverType.longleave') },
  { value: 'other', label: t('admin.handoverType.other') }
])

const TABS = computed(() => [
  { value: 'users', label: t('admin.tabs.users') },
  { value: 'teams', label: t('admin.tabs.teams') },
  { value: 'dict', label: t('admin.tabs.dict') },
  { value: 'handover', label: t('admin.tabs.handover') },
  { value: 'sla', label: t('admin.tabs.sla') }
])
const tab = ref('users')

const DICT_PANELS = computed(() => [
  { type: 'incident_category', title: t('admin.dict.panel.incident_category'), fixed: false },
  { type: 'attribution', title: t('admin.dict.panel.attribution'), fixed: false },
  { type: 'environment', title: t('admin.dict.panel.environment'), fixed: false },
  { type: 'level', title: t('admin.dict.panel.level'), fixed: true }
])
const activeDictType = ref(DICT_PANELS.value[0].type)
const activeDictPanel = computed(
  () => DICT_PANELS.value.find((p) => p.type === activeDictType.value) || DICT_PANELS.value[0]
)

const meta = useMetaStore()
const auth = useAuthStore()

const users = ref<any[]>([])
const userLoading = ref(false)
const userVisible = ref(false)
const userSaving = ref(false)
const passwordVisible = ref(false)
const passwordSaving = ref(false)
const passwordTarget = ref<any>(null)
const passwordForm = reactive({ password: '', confirm: '' })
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
  return u?.team_name || t('admin.noTeam')
})
const handoverCandidates = computed(() =>
  (users.value || []).filter((u: any) => u.status === 'active' && String(u.id) !== String(handoverFromId.value))
)
const totalScope = computed(() => ALL_SCOPES.reduce((sum, key) => sum + scopeCount(key), 0))

const dictDialogTitle = computed(() => {
  const base = dictForm.id
    ? t('admin.dictForm.editTitle', { title: dictPanelTitle(dictForm.dict_type) })
    : t('admin.dictForm.addTitle', { title: dictPanelTitle(dictForm.dict_type) })
  return dictForm.id && dictTitleName.value ? `${base} · ${dictTitleName.value}` : base
})
const dictPlaceholder = computed(() => {
  const map: Record<string, string> = {
    attribution: t('admin.dict.exampleAttribution'),
    incident_category: t('admin.dict.exampleCategory'),
    environment: t('admin.dict.exampleEnvironment'),
    level: 'P1'
  }
  return t('admin.dict.example', { example: map[dictForm.dict_type] || '' })
})
const dictRemarkPlaceholder = computed(() => {
  if (dictForm.dict_type === 'attribution') return t('admin.dictForm.remarkPlaceholderAttribution')
  if (dictForm.dict_type === 'level') return t('admin.dictForm.remarkPlaceholderLevel')
  return t('admin.dictForm.remarkPlaceholderDefault')
})
const dictExplain = computed(() => {
  const map: Record<string, string> = {
    attribution: t('admin.dictExplain.attribution'),
    incident_category: t('admin.dictExplain.incident_category'),
    environment: t('admin.dictExplain.environment'),
    level: t('admin.dictExplain.level')
  }
  return map[dictForm.dict_type] || ''
})

const handoverDescPlaceholder = computed(() =>
  t('admin.handoverForm.descPlaceholder', { name: handoverFromUser.value?.name || '' })
)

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
  const panel = DICT_PANELS.value.find((p) => p.type === type)
  if (panel) return panel.title
  return type || t('admin.dict.fallbackTitle')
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
  if (type === 'offboard') return t('admin.handoverType.offboard')
  const found = HANDOVER_TYPES.value.find((item) => item.value === type)
  return found?.label || type || '—'
}

function handoverBadgeCls(type: string) {
  return { resign: 'red', offboard: 'red', transfer: 'amber', longleave: 'blue' }[type] || 'gray'
}

// 接收人下拉的展示文案：姓名 · 角色 · 班组（未分班组时走 i18n 兜底）
function candidateLabel(u: any) {
  return `${u.name} · ${roleLabel(u.role)} · ${u.team_name || t('admin.noTeam')}`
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
    ElMessage.warning(t('admin.msg.empNoNameRequired'))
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
    ElMessage.success(t('admin.msg.userSaved'))
    userVisible.value = false
    await Promise.all([loadUsers(), loadTeams(), meta.load(true)])
  } finally {
    userSaving.value = false
  }
}

function openPassword(row: any) {
  passwordTarget.value = row
  passwordForm.password = ''
  passwordForm.confirm = ''
  passwordVisible.value = true
}

async function submitPassword() {
  if (!passwordForm.password) {
    ElMessage.warning(t('admin.passwordForm.required'))
    return
  }
  if (passwordForm.password.length < 6) {
    ElMessage.warning(t('admin.passwordForm.minLength'))
    return
  }
  if (passwordForm.password !== passwordForm.confirm) {
    ElMessage.warning(t('admin.passwordForm.mismatch'))
    return
  }
  passwordSaving.value = true
  try {
    await adminApi.resetPassword(passwordTarget.value.id, {
      password: passwordForm.password,
      confirm: passwordForm.confirm
    })
    ElMessage.success(t('admin.msg.passwordChanged'))
    passwordVisible.value = false
  } finally {
    passwordSaving.value = false
  }
}

async function resetDefaultPassword() {
  await ElMessageBox.confirm(
    t('admin.passwordForm.resetConfirm', { name: passwordTarget.value?.name || '' }),
    t('admin.passwordForm.resetTitle'),
    { type: 'warning', confirmButtonText: t('admin.passwordForm.resetDefault'), cancelButtonText: t('common.cancel') }
  )
  passwordSaving.value = true
  try {
    await adminApi.resetPassword(passwordTarget.value.id)
    ElMessage.success(t('admin.msg.passwordResetDefault'))
    passwordVisible.value = false
  } finally {
    passwordSaving.value = false
  }
}

async function toggleUser(row: any) {
  if (row.status === 'active') {
    await ElMessageBox.confirm(
      t('admin.confirm.disableUser'),
      t('admin.confirm.disableTitle', { name: row.name }),
      { type: 'warning', confirmButtonText: t('admin.confirm.disableOk'), cancelButtonText: t('common.cancel') }
    )
    await adminApi.userStatus(row.id, 'disabled')
    ElMessage.success(t('admin.msg.userDisabled'))
  } else {
    await adminApi.userStatus(row.id, 'active')
    ElMessage.success(t('admin.msg.userEnabled'))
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
    ElMessage.warning(t('admin.msg.teamNameRequired'))
    return
  }
  teamSaving.value = true
  try {
    await adminApi.saveTeam({ id: teamForm.id || undefined, name: teamForm.name.trim(), description: teamForm.description || '' })
    ElMessage.success(teamForm.id ? t('admin.msg.teamUpdated') : t('admin.msg.teamCreated'))
    teamVisible.value = false
    await Promise.all([loadTeams(), meta.load(true)])
  } finally {
    teamSaving.value = false
  }
}

async function removeTeam(row: any) {
  await ElMessageBox.confirm(
    t('admin.confirm.deleteTeam', { name: row.name }),
    t('admin.confirm.deleteTeamTitle'),
    { type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel') }
  )
  await adminApi.deleteTeam(row.id)
  ElMessage.success(t('admin.msg.deleted'))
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
    ElMessage.warning(t('admin.msg.shiftNameRequired'))
    return
  }
  if (!shiftForm.start_time || !shiftForm.end_time) {
    ElMessage.warning(t('admin.msg.shiftTimeRequired'))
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
    ElMessage.success(t('admin.msg.shiftSaved'))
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
    ElMessage.warning(t('admin.msg.dictNameRequired'))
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
    ElMessage.success(t('admin.msg.dictSaved'))
    dictVisible.value = false
    await Promise.all([loadDicts(), meta.load(true)])
  } finally {
    dictSaving.value = false
  }
}

async function removeDict(row: any) {
  await ElMessageBox.confirm(
    t('admin.confirm.deleteDict', { name: row.name }),
    t('admin.confirm.deleteDictTitle', { title: dictPanelTitle(row.dict_type) }),
    { type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel') }
  )
  await adminApi.deleteDict(row.id)
  ElMessage.success(t('admin.msg.deleted'))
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
    ElMessage.warning(t('admin.msg.slaMinutesInvalid'))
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
    ElMessage.success(t('admin.msg.slaSaved'))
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
    ElMessage.warning(t('admin.msg.noCandidate'))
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
    ElMessage.warning(t('admin.msg.pickToUser'))
    return
  }
  if (String(handoverForm.from_user_id) === String(handoverForm.to_user_id)) {
    ElMessage.warning(t('admin.msg.sameUser'))
    return
  }
  if (!handoverForm.effective_date) {
    ElMessage.warning(t('admin.msg.pickEffectiveDate'))
    return
  }
  if (!handoverForm.description.trim()) {
    ElMessage.warning(t('admin.msg.fillDesc'))
    return
  }
  handoverSaving.value = true
  try {
    const toName = users.value.find((u: any) => String(u.id) === String(handoverForm.to_user_id))?.name || t('admin.handoverForm.defaultToName')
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
      t('admin.msg.handoverDone', {
        tasks: stat.tasks || 0,
        incidents: stat.incidents || 0,
        projects: stat.projects || 0,
        plans: stat.plans || 0,
        improvements: stat.improvements || 0,
        name: toName
      })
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
.user-actions {
  min-width: 270px;
  white-space: nowrap;
}
.user-actions :deep(.btn + .btn) {
  margin-left: 4px;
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
