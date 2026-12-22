<template>
  <div class="page">
    <div class="row wrap mb">
      <div class="hint">
        {{ $t('dashboard.headerToday', { date: todayStr, weekday: weekdayCN }) }}<span class="strong">{{ auth.user?.name }}</span>{{ $t('dashboard.headerRole', { role: auth.roleLabel }) }}
      </div>
      <div class="spacer"></div>
      <button class="btn" @click="openLeave">{{ $t('dashboard.openLeave') }}</button>
      <button class="btn" @click="openIncident">{{ $t('dashboard.reportIncident') }}</button>
      <button v-if="auth.isManager || auth.user?.role === 'duty'" class="btn primary" @click="openPlanTask">{{ auth.isManager ? $t('dashboard.newPlanTask') : $t('dashboard.newTask') }}</button>
    </div>

    <div class="grid g-4">
      <div class="card kpi">
        <div class="kpi-label">{{ $t('dashboard.kpiOnDuty') }}</div>
        <div class="kpi-value">{{ metrics.on_duty }}<small> {{ $t('dashboard.unitPersonTimes') }}</small></div>
        <div class="kpi-sub">{{ shiftNames ? `${shiftNames} · ${$t('dashboard.threeShift')}` : $t('dashboard.threeShift') }}</div>
      </div>
      <div class="card kpi">
        <div class="kpi-label">{{ $t('dashboard.kpiMyTodos') }}</div>
        <div class="kpi-value">{{ metrics.my_tasks }}<small> {{ $t('dashboard.unitItem') }}</small></div>
        <div class="kpi-sub">{{ $t('dashboard.pendingItems', { count: pendingItems }) }}</div>
      </div>
      <div class="card kpi" :class="{ alert: Boolean(metrics.has_p1) }">
        <div class="kpi-label">{{ $t('dashboard.kpiOpenIncidents') }}</div>
        <div class="kpi-value">{{ metrics.open_incidents }}<small> {{ $t('dashboard.unitTicket') }}</small></div>
        <div class="kpi-sub">{{ $t('dashboard.p12Count', { count: p12Count }) }}</div>
      </div>
      <div class="card kpi" :class="{ alert: Boolean(metrics.pending_approvals) }">
        <div class="kpi-label">{{ $t('dashboard.kpiPendingApproval') }}</div>
        <div class="kpi-value">{{ metrics.pending_approvals }}<small> {{ $t('dashboard.unitEntry') }}</small></div>
        <div class="kpi-sub">
          {{ data?.can_approve ? $t('dashboard.approvalSummary', { leaves: pendingLeaves.length, improvements: pendingImps.length }) : $t('dashboard.noApprovalPerm') }}
        </div>
      </div>
    </div>

    <div class="grid g-dash mt">
      <div class="col-stack">
        <div class="card">
          <div class="card-head">
            <div class="card-title">{{ $t('dashboard.kpiOnDuty') }} <span class="muted xs">{{ $t('dashboard.onDutyNote') }}</span></div>
          </div>
          <div class="card-body">
            <div v-if="!shiftGroups.length" class="empty">
              <div class="big">▦</div>
              {{ $t('dashboard.noScheduleToday') }}
            </div>
            <div v-for="group in shiftGroups" :key="group.shift.id" class="duty-row">
              <div class="duty-shift">
                <span class="chip" :style="shiftChipStyle(group.shift)">
                  {{ group.shift.name }} {{ group.shift.start_time }}-{{ group.shift.end_time }}
                </span>
              </div>
              <div class="tag-row">
                <template v-for="(p, idx) in group.people" :key="idx">
                  <span v-if="!p.user?.name" class="badge red">{{ $t('dashboard.vacantNoBackup') }}</span>
                  <template v-else-if="p.planned">
                    <span class="badge green">{{ $t('dashboard.backupBy', { name: p.user.name }) }}</span>
                    <span class="badge red">{{ $t('dashboard.onLeaveBy', { name: p.planned.name }) }}</span>
                  </template>
                  <span v-else class="badge blue">{{ p.user.name }} · <span :class="{ nil: (p.user.team || '—') === '—' }">{{ p.user.team || '—' }}</span></span>
                </template>
              </div>
            </div>
          </div>
          <div class="card-foot">{{ $t('dashboard.dutyFoot') }}</div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">{{ $t('dashboard.projectToday') }}</div>
            <a class="btn-link" @click="$router.push('/projects')">{{ $t('dashboard.projectManageLink') }}</a>
          </div>
          <div class="card-body tight">
            <el-table
              :data="data?.projects || []"
              size="small"
              class="clickable-table"
              @row-click="(row: any) => $router.push(`/projects/${row.id}`)"
            >
              <template #empty>
                <div class="empty"><div class="big">▦</div>{{ $t('dashboard.noProjects') }}</div>
              </template>
              <el-table-column :label="$t('dashboard.colProject')" min-width="190">
                <template #default="{ row }">
                  <div style="font-weight: 600">{{ row.name }}</div>
                  <div class="tag-row" style="margin-top: 3px">
                    <span v-for="env in row.env_codes || []" :key="env" class="badge gray">{{ envLabel(env) }}</span>
                    <span v-if="!row.env_codes?.length" class="muted xs">—</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column :label="$t('common.status')" width="88">
                <template #default="{ row }">
                  <span class="badge" :class="projectCls(row.status)">{{ projectLabel(row.status) }}</span>
                </template>
              </el-table-column>
              <el-table-column :label="$t('dashboard.colTodayTasks')" width="90" align="right">
                <template #default="{ row }">{{ row.today_done }} / {{ row.today_tasks }}</template>
              </el-table-column>
              <el-table-column :label="$t('dashboard.kpiOpenIncidents')" width="102" align="right">
                <template #default="{ row }">
                  <span v-if="row.open_incidents" class="badge red">{{ row.open_incidents }}</span>
                  <span v-else class="muted">0</span>
                </template>
              </el-table-column>
              <el-table-column :label="$t('dashboard.colOngoingImprovements')" width="100" align="right">
                <template #default="{ row }">{{ row.ongoing_improvements || 0 }}</template>
              </el-table-column>
              <el-table-column :label="$t('dashboard.colOwner')" width="90">
                <template #default="{ row }"><span :class="{ nil: (row.owner?.name || '—') === '—' }">{{ row.owner?.name || '—' }}</span></template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </div>

      <div class="col-stack">
        <div v-if="reminders.length" class="card reminder-card">
          <div class="card-head">
            <div class="card-title">{{ $t('dashboard.keyReminders') }} <span class="badge red">{{ reminders.length }}</span></div>
            <a class="btn-link" @click="$router.push('/attribution')">{{ $t('dashboard.viewAnalysisLink') }}</a>
          </div>
          <div class="card-body">
            <div v-for="g in reminders.slice(0, 2)" :key="g.key" class="reminder-item">
              <div class="strong" style="font-size: 13px">
                {{ g.project_name || $t('dashboard.noProject') }} · {{ g.category_name || g.category }}
                <span class="badge red">{{ $t('dashboard.timesCount', { count: g.count_30d }) }}</span>
              </div>
              <div class="muted xs" style="margin-top: 2px">
                {{ $t('dashboard.reminderMeta', { attr: g.ops_responsible ? $t('dashboard.opsResponsible') : $t('dashboard.toConfirm'), time: fmtTime(g.last_at) }) }}
              </div>
            </div>
            <div v-if="reminders.length > 2" class="muted xs" style="padding: 6px 0 2px">
              {{ $t('dashboard.moreGroups', { count: reminders.length - 2 }) }}
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">{{ $t('dashboard.pendingApprovalLeave') }}</div>
            <a class="btn-link" @click="$router.push('/approvals')">{{ $t('dashboard.viewAllLink') }}</a>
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
              <el-table-column :label="$t('dashboard.colPendingApproval')" min-width="190">
                <template #default="{ row }">
                  <div style="font-weight: 600">{{ row.title }}</div>
                  <div class="muted xs">{{ row.sub }}</div>
                </template>
              </el-table-column>
              <el-table-column :label="$t('common.status')" width="92" align="right">
                <template #default="{ row }">
                  <span class="badge amber">{{ row.tag }}</span>
                </template>
              </el-table-column>
            </el-table>
            <div v-else class="empty"><div class="big">✓</div>{{ $t('dashboard.noPendingApprovals') }}</div>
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
                  {{ $t('dashboard.backupBy', { name: backupNames(lv) }) }}
                </div>
              </div>
            </div>
          </div>
          <div v-if="auth.isManager" class="card-foot">
            {{ $t('dashboard.approvalFoot') }}
          </div>
        </div>

        <div class="card">
          <div class="card-head">
            <div class="card-title">{{ $t('dashboard.kpiOpenIncidents') }}</div>
            <a class="btn-link" @click="$router.push('/incidents')">{{ $t('dashboard.viewAllLink') }}</a>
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
                <div class="empty"><div class="big">✓</div>{{ $t('dashboard.allIncidentsClosed') }}</div>
              </template>
              <el-table-column :label="$t('dashboard.colLevel')" width="62">
                <template #default="{ row }">
                  <span class="badge" :class="levelCls(row.level)">{{ row.level }}</span>
                </template>
              </el-table-column>
              <el-table-column :label="$t('dashboard.colIncident')" min-width="170">
                <template #default="{ row }">
                  <div style="font-weight: 600; font-size: 12.5px">{{ row.title }}</div>
                  <div class="muted xs">
                    {{ row.incident_no }} · {{ fmtTime(row.created_at) }} · {{ row.scope || $t('dashboard.scopeNotSet') }}
                  </div>
                </template>
              </el-table-column>
              <el-table-column :label="$t('common.status')" width="78" align="right">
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
        <div class="card-title">{{ $t('dashboard.myTodayTasks') }} <span class="muted xs">{{ $t('dashboard.myTodayTasksNote') }}</span></div>
        <a class="btn-link" @click="$router.push('/tasks')">{{ $t('dashboard.taskCenterLink') }}</a>
      </div>
      <div class="card-body tight">
        <el-table
          :data="data?.my_tasks || []"
          size="small"
          class="clickable-table"
          @row-click="(row: any) => $router.push(`/tasks/${row.id}`)"
        >
          <template #empty>
            <div class="empty"><div class="big">✓</div>{{ $t('dashboard.noTasksToday') }}</div>
          </template>
          <el-table-column :label="$t('dashboard.colTask')" min-width="220">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.title }}</div>
              <div v-if="row.description" class="muted xs">{{ row.description }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="$t('dashboard.colSource')" width="90">
            <template #default="{ row }">
              <span class="badge" :class="row.category === 'operation' ? 'blue' : row.kind === 'plan' ? 'purple' : 'gray'">
                {{ row.category === 'operation' ? $t('tasks.categoryOperation') : row.kind === 'plan' ? $t('dashboard.kindPlan') : $t('dashboard.kindInspection') }}
              </span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('dashboard.colProject')" min-width="150">
            <template #default="{ row }">
              <div>{{ row.project_name || $t('dashboard.noProject') }}</div>
              <div class="muted xs" style="margin-top: 2px">{{ envLabel(row.env_code) }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="$t('dashboard.colShiftTime')" width="140">
            <template #default="{ row }">
              <span v-if="row.shift_name">{{ row.shift_name }}</span>
              <span v-else class="muted"><span :class="{ nil: (row.task_time || '—') === '—' }">{{ row.task_time || '—' }}</span></span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('dashboard.colChecklistProgress')" width="120">
            <template #default="{ row }">
              <template v-if="row.category === 'operation'">
                <span v-if="row.status === 'done'" class="badge green">{{ $t('tasks.itemExecuted') }}</span>
                <span v-else class="muted xs">—</span>
              </template>
              <template v-else>
                {{ row.progress?.done || 0 }} / {{ row.progress?.total || 0 }}
                <span class="muted xs">{{ progressPct(row) }}%</span>
              </template>
            </template>
          </el-table-column>
          <el-table-column :label="$t('common.status')" width="90">
            <template #default="{ row }">
              <span class="badge" :class="taskCls(row)">{{ taskLabel(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('common.actions')" width="80" align="right">
            <template #default="{ row }">
              <a class="btn-link xs" @click.stop="goTask(row.id)">{{ row.status === 'done' ? $t('common.view') : $t('dashboard.execute') }}</a>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="leaveVisible" :title="$t('dashboard.leaveDialogTitle')" width="560px">
      <el-form :model="leaveForm" label-width="96px">
        <el-form-item :label="$t('dashboard.leavePerson')">
          <el-input :model-value="`${auth.user?.name}${$t('dashboard.userWithRole', { role: auth.roleLabel })}`" disabled />
        </el-form-item>
        <el-form-item :label="$t('dashboard.startDate')" required>
          <el-date-picker v-model="leaveForm.start_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="$t('dashboard.endDate')" required>
          <el-date-picker v-model="leaveForm.end_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="$t('dashboard.leaveMode')">
          <el-radio-group v-model="leaveForm.mode" :disabled="multiDayLeave">
            <el-radio value="full">{{ $t('dashboard.fullDay') }}</el-radio>
            <el-radio value="hours">{{ $t('dashboard.byHours') }}</el-radio>
          </el-radio-group>
          <div class="muted xs" style="width: 100%">{{ $t('dashboard.leaveModeHint') }}</div>
        </el-form-item>
        <el-form-item v-if="leaveForm.mode === 'hours'" :label="$t('dashboard.leaveTimeRange')" required>
          <el-time-picker v-model="leaveForm.start_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('common.startTime')" />
          <span style="margin: 0 8px">{{ $t('dashboard.to') }}</span>
          <el-time-picker v-model="leaveForm.end_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('common.endTime')" />
        </el-form-item>
        <el-form-item :label="$t('dashboard.leaveShift')" required>
          <el-select v-model="leaveForm.shift_id" :placeholder="$t('dashboard.leaveShiftPlaceholder')" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('dashboard.leaveReason')" required>
          <el-input v-model="leaveForm.reason" type="textarea" :rows="3" :placeholder="$t('dashboard.leaveReasonPlaceholder')" />
        </el-form-item>
      </el-form>
      <el-alert
        type="info"
        :closable="false"
        show-icon
        :title="$t('dashboard.leaveAlert')"
      />
      <template #footer>
        <el-button @click="leaveVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="submitting" @click="submitLeave">{{ $t('dashboard.submitLeaveBtn') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="incidentVisible" :title="$t('dashboard.incidentDialogTitle')" width="640px">
      <el-form :model="incidentForm" label-width="96px">
        <el-form-item :label="$t('dashboard.incidentTitle')" required>
          <el-input v-model="incidentForm.title" maxlength="120" show-word-limit :placeholder="$t('dashboard.incidentTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('dashboard.incidentLevel')" required>
          <el-radio-group v-model="incidentForm.level">
            <el-radio-button value="P1">P1</el-radio-button>
            <el-radio-button value="P2">P2</el-radio-button>
            <el-radio-button value="P3">P3</el-radio-button>
            <el-radio-button value="P4">P4</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('dashboard.incidentCategory')" required>
          <el-select v-model="incidentForm.category" style="width: 100%">
            <el-option v-for="d in meta.dictItems('incident_category')" :key="d.code" :label="d.name" :value="d.code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('dashboard.belongProject')">
          <el-select v-model="incidentForm.project_id" clearable style="width: 100%">
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('dashboard.deployEnv')" required>
          <el-select v-model="incidentForm.env_code" clearable style="width: 100%">
            <el-option v-for="code in envOptions" :key="code" :label="envLabel(code)" :value="code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('dashboard.incidentScope')"><el-input v-model="incidentForm.scope" :placeholder="$t('dashboard.incidentScopePlaceholder')" /></el-form-item>
        <el-form-item :label="$t('dashboard.incidentDesc')"><el-input v-model="incidentForm.description" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="incidentVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="submitting" @click="submitIncident">{{ $t('dashboard.createIncidentBtn') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="planVisible" :title="$t('dashboard.newPlanTask')" width="640px">
      <el-form :model="planForm" label-width="96px">
        <el-form-item :label="$t('dashboard.planTitle')" required>
          <el-input v-model="planForm.title" :placeholder="$t('dashboard.planTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('tasks.formCategory')" required>
          <el-radio-group v-model="planForm.category">
            <el-radio value="operation">{{ $t('tasks.categoryOperation') }}</el-radio>
            <el-radio value="inspection">{{ $t('tasks.categoryInspection') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('dashboard.belongProject')">
          <el-select v-model="planForm.project_id" clearable :placeholder="$t('dashboard.noProjectOption')" style="width: 100%" @change="onPlanProjectChange">
            <el-option v-for="p in meta.projects" :key="p.id" :label="`${p.name}（${p.code}）`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('dashboard.deployEnv')" required>
          <el-select v-model="planForm.env_code" :disabled="!planEnvOptions.length" style="width: 100%">
            <el-option v-if="!planEnvOptions.length" :label="$t('dashboard.noProjectOption')" value="" />
            <el-option v-for="code in planEnvOptions" :key="code" :label="envLabel(code)" :value="code" />
          </el-select>
        </el-form-item>
        <template v-if="!tplMode">
          <el-form-item :label="$t('dashboard.colOwner')" required>
            <el-select v-model="planForm.assignee_id" filterable :disabled="!auth.isManager" :placeholder="$t('tasks.selectOwners')" style="width: 100%">
              <el-option v-for="u in meta.users" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
            </el-select>
            <div v-if="!auth.isManager" class="muted xs" style="margin-top: 4px">{{ $t('dashboard.planAssigneeHint') }}</div>
          </el-form-item>
          <el-form-item :label="$t('dashboard.planDate')" required>
            <el-date-picker v-model="planForm.task_date" type="date" value-format="YYYY-MM-DD" style="width: 180px" />
            <el-time-picker
              v-model="planForm.task_time"
              value-format="HH:mm"
              format="HH:mm"
              :placeholder="$t('dashboard.planTimePlaceholder')"
              style="width: 150px; margin-left: 8px"
            />
          </el-form-item>
        </template>
        <PlanRepeatFields
          v-if="auth.isManager"
          v-model:repeat="planForm.repeat"
          v-model:interval-val="planForm.interval_val"
          v-model:weekdays="planForm.weekdays"
          v-model:month-days="planForm.month_days"
          v-model:end-date="planForm.end_date"
          v-model:owner-mode="planForm.owner_mode"
        />
        <el-form-item v-if="tplMode && planForm.owner_mode === 'fixed'" :label="$t('tasks.assignOwners')" required>
          <el-select v-model="planForm.owner_ids" multiple collapse-tags collapse-tags-tooltip filterable :placeholder="$t('tasks.selectOwners')" style="width: 100%">
            <el-option v-for="u in ownerCandidates" :key="u.id" :label="`${u.name}（${u.emp_no}）`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-else-if="tplMode" :label="$t('dashboard.colOwner')" required>
          <span class="muted small">{{ $t('tasks.ownerModeOndutyShort') }}</span>
        </el-form-item>
        <el-form-item v-if="tplMode" :label="$t('tasks.formTime')">
          <el-time-picker
            v-model="planForm.task_time"
            value-format="HH:mm"
            format="HH:mm"
            :placeholder="$t('dashboard.planTimePlaceholder')"
            style="width: 150px"
          />
        </el-form-item>
        <el-form-item v-if="planForm.category === 'operation'" :label="$t('tasks.operationProcess')">
          <el-input v-model="planForm.operation_process" type="textarea" :rows="4" :placeholder="$t('tasks.operationProcessPlaceholder')" />
          <div class="muted xs" style="margin-top: 4px">{{ $t('tasks.operationProcessHint') }}</div>
        </el-form-item>
        <el-form-item v-if="planForm.category !== 'operation'" :label="$t('dashboard.planItems')" required>
          <el-input
            v-model="planForm.items_text"
            type="textarea"
            :rows="4"
            :placeholder="$t('dashboard.planItemsPlaceholder')"
          />
        </el-form-item>
        <el-form-item :label="$t('common.remark')">
          <el-input v-model="planForm.description" :placeholder="$t('dashboard.planRemarkPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="planVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="submitting" @click="submitPlanTask">{{ $t('dashboard.createTaskBtn') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { dashboardApi, incidentApi, leaveApi, taskApi } from '@/api'
import PlanRepeatFields from '@/components/PlanRepeatFields.vue'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { fmtTime, statusLabel, today as todayFn, nowTime as nowTimeFn } from '@/utils/format'

const { t } = useI18n()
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
    sub: t('dashboard.leaveSub', { reason: l.reason || '—' }),
    tag: data.value?.can_approve ? t('dashboard.pendingMyApproval') : t('dashboard.pendingSupervisorApproval')
  })),
  ...pendingImps.value.map((m: any) => ({
    kind: 'improvement',
    id: m.id,
    title: m.title,
    sub: t('dashboard.improvementSub', { name: m.submitter?.name || '—', project: m.project_name || t('dashboard.noProject') }),
    tag: data.value?.can_approve ? t('dashboard.pendingMyApproval') : t('dashboard.pendingSupervisorApproval')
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
  category: 'operation',
  operation_process: '',
  description: '',
  project_id: '',
  env_code: '',
  task_date: todayFn(),
  task_time: nowTimeFn(),
  assignee_id: '',
  items_text: '',
  repeat: 'none',
  interval_val: 1,
  weekdays: [] as number[],
  month_days: [] as number[],
  end_date: '',
  owner_mode: 'onduty',
  owner_ids: [] as string[]
})

const tplMode = computed(() => planForm.repeat !== 'none')
// 固定负责人候选：排除停用与管理员账号
const ownerCandidates = computed(() => meta.users.filter((u: any) => u.role !== 'admin' && u.status !== 'disabled'))

const planEnvOptions = computed(() => {
  const p: any = planForm.project_id ? meta.project(planForm.project_id) : null
  const list: string[] = p?.env_codes || []
  if (planForm.env_code && !list.includes(planForm.env_code)) return [...list, planForm.env_code]
  return list
})

// 星期几走 common.weekdays 公共数组
const weekdayCN = computed(() => t(`common.weekdays[${new Date().getDay()}]`))

const envLabel = (code: string) => meta.envLabel(code) || t('dashboard.envUnspecified')

function shiftChipStyle(shift: any) {
  const color = shift?.color || '#2563eb'
  return {
    background: `${color}1f`,
    borderColor: `${color}59`,
    color
  }
}

// 项目状态只保留颜色语义，文案走 dashboard.projectStatus
const PROJECT_STATUS: Record<string, string> = {
  planning: 'gray',
  active: 'blue',
  paused: 'amber',
  done: 'green'
}
const projectLabel = (st?: string) => {
  if (!st) return '—'
  const key = `dashboard.projectStatus.${st}`
  const text = t(key)
  return text === key ? st : text
}
const projectCls = (st?: string) => PROJECT_STATUS[st || ''] || 'gray'

const LEVEL_CLS: Record<string, string> = { P1: 'red', P2: 'amber', P3: 'blue', P4: 'gray' }
const levelCls = (level?: string) => LEVEL_CLS[level || ''] || 'gray'

// 故障状态只保留颜色语义，文案走 status.incident
const INCIDENT_STATUS: Record<string, string> = {
  open: 'gray',
  processing: 'blue',
  resolved: 'purple',
  closed: 'green'
}
const incidentLabel = (st?: string) => statusLabel('incident', st || '')
const incidentCls = (st?: string) => INCIDENT_STATUS[st || ''] || 'gray'

// 请假状态只保留颜色语义，文案走 status.leave
const LEAVE_STATUS: Record<string, string> = {
  pending: 'amber',
  approved: 'green',
  rejected: 'red',
  withdrawn: 'gray',
  revoked: 'gray'
}
const leaveLabel = (st?: string) => statusLabel('leave', st || '')
const leaveCls = (st?: string) => LEAVE_STATUS[st || ''] || 'gray'

function taskLabel(row: any) {
  if (row.status === 'done') return t('status.task.done')
  if (row.status === 'cancelled') return t('status.task.cancelled')
  return (row.progress?.done || 0) > 0 ? t('status.task.doing') : t('status.task.todo')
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
  return names.length ? Array.from(new Set(names)).join(t('dashboard.joiner')) : t('dashboard.backupNotSet')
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
    category: 'operation',
    operation_process: '',
    description: '',
    project_id: project?.id || '',
    env_code: project?.env_codes?.[0] || '',
    task_date: todayFn(),
    task_time: nowTimeFn(),
    // 主管/管理员主动选择负责人；值班员按权限规则固定为本人。
    assignee_id: !auth.isManager && auth.user?.id ? auth.user.id : '',
    items_text: '',
    repeat: 'none',
    interval_val: 1,
    weekdays: [],
    month_days: [],
    end_date: '',
    owner_mode: 'onduty',
    owner_ids: []
  })
  planVisible.value = true
}

async function submitLeave() {
  if (!leaveForm.start_date || !leaveForm.end_date) {
    ElMessage.warning(t('dashboard.warnLeaveDate'))
    return
  }
  if (leaveForm.end_date < leaveForm.start_date) {
    ElMessage.warning(t('dashboard.warnEndDate'))
    return
  }
  if (!leaveForm.shift_id) {
    ElMessage.warning(t('dashboard.warnLeaveShift'))
    return
  }
  if (multiDayLeave.value && leaveForm.mode === 'hours') {
    ElMessage.warning(t('dashboard.warnMultiDayFull'))
    return
  }
  if (!leaveForm.reason.trim()) {
    ElMessage.warning(t('dashboard.warnLeaveReason'))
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
    ElMessage.success(t('dashboard.leaveSubmitted'))
    leaveVisible.value = false
    await load()
  } finally {
    submitting.value = false
  }
}

async function submitIncident() {
  if (!incidentForm.title.trim()) {
    ElMessage.warning(t('dashboard.warnIncidentTitle'))
    return
  }
  submitting.value = true
  try {
    const res = await incidentApi.create(incidentForm)
    ElMessage.success(t('dashboard.incidentCreated'))
    incidentVisible.value = false
    await load()
    router.push(`/incidents/${res.id}`)
  } finally {
    submitting.value = false
  }
}

async function submitPlanTask() {
  if (!planForm.title.trim()) {
    ElMessage.warning(t('dashboard.warnTaskTitle'))
    return
  }
  const items = planForm.category === 'operation'
    ? []
    : String(planForm.items_text || '')
      .split('\n')
      .map((v: string) => v.trim())
      .filter(Boolean)
  if (planEnvOptions.value.length && !planForm.env_code) {
    ElMessage.warning(t('dashboard.warnDeployEnv'))
    return
  }
  // 主管/管理员选择重复规则时创建周期任务模板
  if (auth.isManager && tplMode.value) {
    if (!planForm.task_time) {
      ElMessage.warning(t('tasks.msgTimeRequired'))
      return
    }
    if (planForm.repeat === 'week' && !planForm.weekdays.length) {
      ElMessage.warning(t('tasks.msgWeekdaysRequired'))
      return
    }
    if (planForm.repeat === 'month' && !planForm.month_days.length) {
      ElMessage.warning(t('tasks.msgMonthDaysRequired'))
      return
    }
    if (planForm.owner_mode === 'fixed' && !planForm.owner_ids.length) {
      ElMessage.warning(t('tasks.msgOwnersRequired'))
      return
    }
    if (planForm.category !== 'operation' && !items.length) {
      ElMessage.warning(t('dashboard.warnPlanItems'))
      return
    }
    submitting.value = true
    try {
      await taskApi.savePlanTemplate({
        title: planForm.title.trim(),
        category: planForm.category,
        operation_process: planForm.category === 'operation' ? planForm.operation_process : '',
        description: planForm.description,
        project_id: planForm.project_id,
        env_code: planForm.env_code,
        freq: planForm.repeat,
        interval_val: planForm.interval_val || 1,
        weekdays: (planForm.weekdays || []).map(Number),
        month_days: (planForm.month_days || []).map(Number),
        task_time: planForm.task_time || nowTimeFn(),
        owner_mode: planForm.owner_mode,
        owner_ids: planForm.owner_mode === 'fixed' ? planForm.owner_ids || [] : [],
        end_date: planForm.end_date || '',
        items
      })
      ElMessage.success(t('tasks.msgPlanTemplateSaved'))
      planVisible.value = false
      await load()
    } finally {
      submitting.value = false
    }
    return
  }
  if (!auth.isManager) planForm.assignee_id = auth.user?.id || ''
  if (!planForm.assignee_id) {
    ElMessage.warning(t('tasks.msgAssigneeRequired'))
    return
  }
  if (!planForm.task_date) {
    ElMessage.warning(t('dashboard.warnPlanDate'))
    return
  }
  if (planForm.category !== 'operation' && !items.length) {
    ElMessage.warning(t('dashboard.warnPlanItems'))
    return
  }
  submitting.value = true
  try {
    const res = await taskApi.createPlan({
      title: planForm.title.trim(),
      category: planForm.category,
      operation_process: planForm.category === 'operation' ? planForm.operation_process : '',
      description: planForm.description,
      project_id: planForm.project_id,
      env_code: planForm.env_code,
      task_date: planForm.task_date,
      task_time: planForm.task_time || nowTimeFn(),
      assignee_id: planForm.assignee_id,
      items
    })
    ElMessage.success(t('dashboard.planCreated'))
    planVisible.value = false
    await load()
    if (res?.id) router.push(`/tasks/${res.id}`)
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  // meta 是惰性加载的（仅下拉框交互时拉取），值班台直接用字典显示环境名称，需主动加载
  await Promise.all([load(), meta.load()])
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
