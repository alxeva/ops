<template>
  <div class="page">
    <div class="tabs">
      <div class="tab" :class="{ active: tab === 'calendar' }" @click="switchTab('calendar')">{{ $t('schedule.tab.calendar') }}</div>
      <div class="tab" :class="{ active: tab === 'plans' }" @click="switchTab('plans')">{{ $t('schedule.tab.plans') }}</div>
      <div class="tab" :class="{ active: tab === 'holidays' }" @click="switchTab('holidays')">{{ $t('schedule.tab.holidays') }}</div>
    </div>
    <div class="mb-s muted xs">
      {{ $t('schedule.currentWeek', { range: weekRange }) }}{{ auth.isManager ? '' : $t('schedule.readonlyHint') }}
    </div>

    <div v-if="tab === 'calendar'" class="card sched-lg">
      <div class="card-head">
        <div class="card-title">
          {{ $t('schedule.tab.calendar') }}
          <span class="muted xs" style="margin-left: 8px">
            {{ weekRange }} · {{ $t('schedule.calendar.projectionHint') }}
          </span>
        </div>
        <div class="btn-row">
          <button class="btn sm" @click="shiftWeek(-1)">{{ $t('schedule.prevWeek') }}</button>
          <button class="btn sm" @click="currentWeek">{{ $t('common.thisWeek') }}</button>
          <button class="btn sm" @click="shiftWeek(1)">{{ $t('schedule.nextWeek') }}</button>
          <button v-if="auth.isManager" class="btn sm primary" @click="openPlan()">{{ $t('schedule.newPlan') }}</button>
          <button class="btn sm" @click="openLeaveGlobal">{{ $t('schedule.requestLeave') }}</button>
        </div>
      </div>
      <div class="table-wrap">
        <el-table
          :data="calendarRows"
          size="small"
          class="sched sched-table"
          :border="false"
          :header-cell-class-name="headerCellClass"
          :cell-class-name="dayCellClass"
        >
          <template #empty>
            <div class="empty"><div class="big">▦</div>{{ $t('schedule.calendar.empty') }}</div>
          </template>
          <el-table-column :label="$t('schedule.staffTeam')" width="184">
            <template #default="{ row }">
              <div class="staff-person">
                <span class="staff-avatar" aria-hidden="true">{{ staffInitial(row.user.name) }}</span>
                <div class="staff-info">
                  <div class="staff-name">{{ row.user.name }}</div>
                  <div class="staff-meta"><span :class="{ nil: (row.user.team || '—') === '—' }">{{ row.user.team || '—' }}</span> · {{ roleLabel(row.user.role) }}</div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column v-for="day in calendar?.days || []" :key="day.date" min-width="158" align="center">
            <template #header>
              <div class="day-heading" :class="{ today: day.is_today, weekend: day.is_weekend }">
                <span class="day-label">{{ day.label }}</span>
                <span class="day-date">{{ day.date.slice(5) }}</span>
              </div>
            </template>
            <template #default="{ row }">
              <div
                class="cell schedule-cell"
                :class="{ filled: entriesOf(row, day.date).length, off: day.is_holiday && !entriesOf(row, day.date).length }"
                :title="day.holiday_name || ''"
                @click="openCell(row.user, day)"
              >
                <template v-if="entriesOf(row, day.date).length">
                  <div
                    v-for="(entry, shiftIndex) in entriesOf(row, day.date)"
                    :key="`${entry.shift?.id || 'shift'}-${shiftIndex}`"
                    class="shift-block"
                    :class="{ compact: entriesOf(row, day.date).length > 1 }"
                    :style="shiftBlockStyle(entry.shift)"
                  >
                    <span class="shift-dot" aria-hidden="true"></span>
                    <span class="shift-name">{{ entry.shift?.name || $t('schedule.shift') }}</span>
                    <span class="shift-time">{{ entry.shift?.start_time }}-{{ entry.shift?.end_time }}</span>
                  </div>
                  <div v-if="hasUnfilled(day.date, row)" class="schedule-flag danger">
                    <span class="flag-dot" aria-hidden="true"></span>{{ $t('schedule.leaveNoBackup') }}
                  </div>
                  <div v-else-if="backupNames(day.date, row)" class="schedule-flag success">{{ $t('schedule.coverBy', { names: backupNames(day.date, row) }) }}</div>
                  <div v-if="hasManual(day.date, row)" class="schedule-flag muted-flag">{{ $t('schedule.manualAdjusted') }}</div>
                </template>
                <div v-else class="empty-cell">
                  <span v-if="day.holiday_name" class="holiday-name">{{ day.holiday_name }}</span>
                  <span v-else class="off-mark" aria-label="—">—</span>
                </div>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-body">
        <div class="legend">
          <span>{{ $t('schedule.calendar.legendClick') }}</span>
          <span>{{ $t('schedule.calendar.legendCover') }}</span>
          <span>{{ $t('schedule.calendar.legendUnfilled') }}</span>
          <span>{{ $t('schedule.calendar.legendOff') }}</span>
        </div>
      </div>
    </div>

    <div v-else-if="tab === 'plans'" class="card">
      <div class="card-head">
        <div class="card-title">
          {{ $t('schedule.tab.plans') }}
          <span class="muted xs" style="margin-left: 8px">
            {{ $t('schedule.plans.syncHint', { total: plans.length }) }}
          </span>
        </div>
        <div class="btn-row">
          <template v-if="auth.isManager">
            <button class="btn sm" @click="openHistory">{{ $t('schedule.changeHistory') }}</button>
            <button class="btn sm primary" @click="openPlan()">{{ $t('schedule.newPlan') }}</button>
          </template>
          <span v-else class="badge gray">{{ $t('schedule.plans.readonlyBadge') }}</span>
        </div>
      </div>
      <div class="table-wrap">
        <el-table :data="plans" size="small">
          <template #empty>
            <div class="empty"><div class="big">▦</div>{{ $t('schedule.plans.empty') }}</div>
          </template>
          <el-table-column prop="name" :label="$t('schedule.planName')" min-width="170" />
          <el-table-column :label="$t('schedule.staff')" width="160">
            <template #default="{ row }">
              <span :class="{ nil: !planMemberNames(row) }" :title="planMemberNames(row)">{{ planMemberNames(row) || '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('schedule.shift')" width="170">
            <template #default="{ row }">
              <span class="chip" :style="shiftChipStyle(row.shift)">
                {{ row.shift?.name }} {{ row.shift?.start_time }}-{{ row.shift?.end_time }}
              </span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('schedule.repeat')" width="170">
            <template #default="{ row }">
              <span>{{ freqText(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('schedule.effectiveDate')" width="190">
            <template #default="{ row }">
              <span class="xs">{{ row.start_date }}<br />{{ row.end_date || $t('schedule.longTerm') }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('schedule.skip')" width="110">
            <template #default="{ row }">
              <span v-if="row.skip_holiday && row.skip_weekend" class="xs">{{ $t('schedule.skipBoth') }}</span>
              <span v-else-if="row.skip_holiday" class="xs">{{ $t('schedule.skipHoliday') }}</span>
              <span v-else-if="row.skip_weekend" class="xs">{{ $t('schedule.skipWeekend') }}</span>
              <span v-else class="xs">{{ $t('schedule.skipNone') }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('common.status')" width="88">
            <template #default="{ row }">
              <span class="badge" :class="planBadge(row)[1]">{{ planBadge(row)[0] }}</span>
            </template>
          </el-table-column>
          <el-table-column v-if="auth.isManager" :label="$t('common.actions')" width="190" align="right">
            <template #default="{ row }">
              <button class="btn sm" @click="openPlan(row)">{{ $t('common.edit') }}</button>
              <button class="btn sm" @click="togglePlan(row)">{{ row.enabled ? $t('common.disable') : $t('common.enable') }}</button>
              <button class="btn sm danger" @click="removePlan(row)">{{ $t('common.delete') }}</button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-body">
        <div class="hint">
          {{ $t('schedule.plans.ruleHint') }}
        </div>
      </div>
    </div>

    <div v-else class="card">
      <div class="card-head">
        <div class="card-title">
          {{ $t('schedule.tab.holidays') }}
          <span class="muted xs" style="margin-left: 8px">{{ $t('schedule.holidays.countHint', { total: holidays.length }) }}</span>
        </div>
        <div v-if="auth.isManager" class="btn-row">
          <el-date-picker
            v-model="holidayYear"
            type="year"
            value-format="YYYY"
            :placeholder="$t('schedule.holidays.yearPlaceholder')"
            size="small"
            style="width: 110px"
            @change="loadHolidays"
          />
          <button class="btn sm primary" @click="openHolidayForm()">{{ $t('schedule.holidays.add') }}</button>
        </div>
      </div>
      <div class="table-wrap">
        <el-table :data="holidays" size="small" v-loading="holidayLoading">
          <template #empty>
            <div class="empty"><div class="big">▦</div>{{ $t('schedule.holidays.empty') }}</div>
          </template>
          <el-table-column :label="$t('common.date')" width="240">
            <template #default="{ row }">
              {{ row.start_date }}{{ row.end_date && row.end_date !== row.start_date ? ` ~ ${row.end_date}` : '' }}
            </template>
          </el-table-column>
          <el-table-column prop="name" :label="$t('common.name')" min-width="180" />
          <el-table-column v-if="auth.isManager" :label="$t('common.actions')" width="140" align="right">
            <template #default="{ row }">
              <button class="btn sm" @click="openHolidayForm(row)">{{ $t('common.edit') }}</button>
              <button class="btn sm danger" @click="removeHoliday(row)">{{ $t('schedule.remove') }}</button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-foot">{{ $t('schedule.holidays.footer') }}</div>
    </div>

    <el-dialog v-model="cellVisible" :title="cellTitle" width="560px">
      <div v-if="cellData">
        <div class="info-grid cell-meta-grid mb">
          <div class="cell-meta-item"><span class="k">{{ $t('schedule.cell.team') }}</span><span class="v"><span :class="{ nil: (cellData.user?.team || '—') === '—' }">{{ cellData.user?.team || '—' }}</span></span></div>
          <div class="cell-meta-item"><span class="k">{{ $t('schedule.cell.role') }}</span><span class="v">{{ roleLabel(cellData.user?.role) }}</span></div>
        </div>

        <div v-if="cellLeaveBlock" class="warn-line mb">
          <div>{{ $t('schedule.cell.approvedLeave', { range: cellLeaveBlock.start_date + (cellLeaveBlock.end_date && cellLeaveBlock.end_date !== cellLeaveBlock.start_date ? ` ~ ${cellLeaveBlock.end_date}` : '') }) }}</div>
          <div>{{ $t('schedule.cell.leaveReason') }}<span :class="{ nil: (cellLeaveBlock.reason || '—') === '—' }">{{ cellLeaveBlock.reason || '—' }}</span></div>
          <div>{{ $t('schedule.cell.backupPerson') }}<span :class="{ nil: (backupNamesOfCell || '—') === '—' }">{{ backupNamesOfCell || $t('schedule.cell.backupPlaceholder') }}</span>{{ backupNamesOfCell ? $t('schedule.cell.backupAssigned') : $t('schedule.cell.backupUnassigned') }}</div>
        </div>
        <div v-else-if="cellPending" class="warn-line mb">
          {{ $t('schedule.cell.pendingLeave', { date: cellData.date }) }}
        </div>

        <template v-if="currentCellEntries.length">
          <template v-for="(e, idx) in currentCellEntries" :key="idx">
            <div class="info-line">
              <span class="k">{{ $t('schedule.shift') }}</span>
              <span class="v">
                <span class="chip" :style="shiftChipStyle(e.shift)">{{ e.shift?.name }} {{ e.shift?.start_time }}-{{ e.shift?.end_time }}</span>
              </span>
            </div>
            <div class="info-line">
              <span class="k">{{ $t('schedule.cell.sourcePlan') }}</span>
              <span class="v">{{ e.source === 'manual' ? $t('schedule.cell.sourceManual') : $t('schedule.cell.sourcePlanText') }}</span>
            </div>
            <div v-if="e.status === 'unfilled'" class="info-line">
              <span class="k">{{ $t('schedule.cell.dutyStatus') }}</span>
              <span class="v" style="color: #b91c1c; font-weight: 600">{{ $t('schedule.leaveNoBackup') }}</span>
            </div>
            <div v-if="e.source === 'leave_backup'" class="info-line">
              <span class="k">{{ $t('schedule.cell.coverNote') }}</span>
              <span class="v">{{ $t('schedule.cell.coverDetailPrefix', { original: e.planned_user?.name || '—' }) }} <span :class="{ nil: (e.user?.name || '—') === '—' }">{{ e.user?.name || '—' }}</span>{{ $t('schedule.cell.coverDetailSuffix') }}</span>
            </div>
            <div v-if="e.adjusted || e.source === 'manual'" class="info-line">
              <span class="k">{{ $t('schedule.manualAdjusted') }}</span>
              <span class="v">{{ $t('schedule.cell.manualDetail') }}</span>
            </div>
          </template>
        </template>
        <div v-else class="hint">{{ cellLeave ? $t('schedule.cell.coveredNoRecord') : $t('schedule.cell.noSchedule') }}</div>

        <div class="hint" style="margin-top: 10px">{{ $t('schedule.cell.otherDateHint') }}</div>
      </div>
      <template #footer>
        <button v-if="cellData?.can_adjust" class="btn" @click="openAdjust">{{ $t('schedule.adjustDuty') }}</button>
        <button v-if="canLeaveFromCell" class="btn primary" @click="openLeaveFromCell">{{ $t('schedule.requestLeave') }}</button>
        <button v-if="canWithdraw" class="btn" @click="withdrawLeave">{{ $t('schedule.withdrawRequest') }}</button>
        <button v-if="canRevoke" class="btn" @click="revokeLeave">{{ $t('schedule.revoke') }}</button>
        <button class="btn" @click="cellVisible = false">{{ $t('common.close') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="planVisible" :title="planForm.id ? $t('schedule.editPlan') : $t('schedule.newPlan')" width="620px">
      <el-form :model="planForm" label-width="106px">
        <el-form-item :label="$t('schedule.planName')">
          <el-input v-model="planForm.name" :placeholder="$t('schedule.planForm.namePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.staff')" required>
          <el-select
            v-model="planForm.user_ids"
            multiple
            filterable
            collapse-tags
            collapse-tags-tooltip
            :placeholder="$t('schedule.planForm.staffPlaceholder')"
            style="width: 100%"
          >
            <el-option v-for="u in schedulableUsers" :key="u.id" :label="`${u.name} (${u.emp_no}) · ${u.team || $t('schedule.planForm.platformTeam')}`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('schedule.shift')" required>
          <el-select v-model="planForm.shift_id" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name} (${s.start_time}-${s.end_time})`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.freqLabel')">
          <el-radio-group v-model="planForm.freq">
            <el-radio value="weekly">{{ $t('schedule.planForm.freqWeekly') }}</el-radio>
            <el-radio value="daily">{{ $t('schedule.planForm.freqDaily') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="planForm.freq === 'weekly'" :label="$t('schedule.planForm.weekdaysLabel')" required>
          <el-checkbox-group v-model="planForm.weekdays">
            <el-checkbox v-for="(w, i) in weekdayNames" :key="i" :value="i + 1">{{ w }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.intervalLabel')">
          <div style="display: flex; align-items: center; gap: 8px">
            <span>{{ $t('schedule.planForm.every') }}</span>
            <el-input-number v-model="planForm.interval" :min="1" :max="52" controls-position="right" style="width: 120px" />
            <span>{{ planForm.freq === 'weekly' ? $t('schedule.planForm.unitWeek') : $t('schedule.planForm.unitDay') }}</span>
          </div>
          <div class="muted xs" style="width: 100%">{{ $t('schedule.planForm.intervalHint') }}</div>
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.startDate')" required>
          <el-date-picker v-model="planForm.start_date" type="date" value-format="YYYY-MM-DD" :placeholder="$t('schedule.planForm.startDatePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.endDate')">
          <el-date-picker v-model="planForm.end_date" type="date" value-format="YYYY-MM-DD" :placeholder="$t('schedule.planForm.endDatePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.skipLabel')">
          <div>
            <el-checkbox v-model="planForm.skip_holiday">{{ $t('schedule.planForm.skipHoliday') }}</el-checkbox>
          </div>
          <div style="margin-left: 16px;">
            <el-checkbox v-model="planForm.skip_weekend">{{ $t('schedule.planForm.skipWeekend') }}</el-checkbox>
          </div>
        </el-form-item>
        <el-form-item :label="$t('schedule.planForm.afterCreate')">
          <el-checkbox v-model="planForm.enabled">{{ $t('schedule.planForm.enableAfterCreate') }}</el-checkbox>
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="planVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="savePlan">{{ $t('schedule.savePlan') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="leaveVisible" :title="$t('schedule.leaveForm.title')" width="540px">
      <el-form :model="leaveForm" label-width="96px">
        <el-form-item :label="$t('schedule.leaveForm.applicant')">
          <el-input :model-value="`${auth.user?.name} (${auth.roleLabel})`" disabled />
        </el-form-item>
        <el-form-item :label="$t('schedule.leaveForm.dateRange')" required>
          <el-date-picker v-model="leaveForm.range" type="daterange" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item :label="$t('schedule.leaveForm.mode')">
          <el-radio-group v-model="leaveForm.mode" :disabled="multiDayLeave">
            <el-radio value="full">{{ $t('schedule.leaveForm.fullDay') }}</el-radio>
            <el-radio value="hours">{{ $t('schedule.leaveForm.byHours') }}</el-radio>
          </el-radio-group>
          <div class="muted xs" style="width: 100%">{{ $t('schedule.leaveForm.modeHint') }}</div>
        </el-form-item>
        <el-form-item v-if="leaveForm.mode === 'hours'" :label="$t('schedule.leaveForm.timeRange')" required>
          <el-time-picker v-model="leaveForm.start_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('common.startTime')" />
          <span style="margin: 0 8px">{{ $t('schedule.leaveForm.to') }}</span>
          <el-time-picker v-model="leaveForm.end_time" value-format="HH:mm" format="HH:mm" :placeholder="$t('common.endTime')" />
        </el-form-item>
        <el-form-item :label="$t('schedule.leaveForm.shift')" required>
          <el-select v-model="leaveForm.shift_id" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name} (${s.start_time}-${s.end_time})`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('schedule.leaveForm.reason')" required>
          <el-input v-model="leaveForm.reason" type="textarea" :rows="3" :placeholder="$t('schedule.leaveForm.reasonPlaceholder')" />
        </el-form-item>
      </el-form>
      <el-alert type="info" :closable="false" show-icon :title="$t('schedule.leaveForm.alert')" />
      <template #footer>
        <button class="btn" @click="leaveVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitLeave">{{ $t('schedule.submitRequest') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="adjustVisible" :title="$t('schedule.adjustDuty')" width="580px">
      <div class="hint mb">
        {{ adjustForm.date < today ? $t('schedule.adjust.historyHint') : $t('schedule.adjust.currentHint') }}
      </div>
      <el-form :model="adjustForm" label-width="104px">
        <el-form-item :label="$t('schedule.adjust.actionLabel')" required>
          <el-select v-model="adjustForm.action" style="width: 100%" @change="onActionChange">
            <el-option v-if="currentCellEntries.length" :label="$t('schedule.adjust.swap')" value="swap" />
            <el-option v-if="currentCellEntries.length" :label="$t('schedule.adjust.remove')" value="remove" />
            <el-option :label="$t('schedule.adjust.add')" value="add" />
          </el-select>
          <div v-if="!currentCellEntries.length" class="muted xs" style="margin-top: 4px">{{ $t('schedule.adjust.emptyCellHint') }}</div>
        </el-form-item>
        <el-form-item v-if="adjustForm.action !== 'add'" :label="$t('schedule.adjust.originalShift')" required>
          <el-select v-model="adjustForm.shift_id" style="width: 100%" @change="onAdjustShiftChange">
            <el-option v-for="s in shiftOptionsForCell" :key="s.id" :label="`${s.name} (${s.start_time}-${s.end_time})`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="adjustForm.action === 'add'" :label="$t('schedule.adjust.addShift')" required>
          <el-select v-model="adjustForm.shift_id" filterable style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name} (${s.start_time}-${s.end_time})`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="adjustForm.action !== 'remove'" :label="$t('schedule.adjust.toUser')" required>
          <el-select v-model="adjustForm.to_user_id" filterable style="width: 100%">
            <el-option v-for="u in adjustToUsers" :key="u.id" :label="`${u.name} (${u.emp_no}) · ${u.team || '—'}`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('schedule.adjust.reason')" required>
          <el-input v-model="adjustForm.reason" type="textarea" :rows="2" :placeholder="$t('schedule.adjust.reasonPlaceholder')" />
        </el-form-item>
      </el-form>
      <div class="hint">{{ $t('schedule.adjust.footerHint') }}</div>
      <template #footer>
        <button class="btn" @click="adjustVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="submitAdjust">{{ $t('schedule.confirmAdjust') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="historyVisible" :title="$t('schedule.history.title')" width="820px">
      <div class="hint mb">{{ $t('schedule.history.hint') }}</div>
      <el-table :data="history" size="small" max-height="460">
        <template #empty>
          <div class="empty"><div class="big">▦</div>{{ $t('schedule.history.empty') }}</div>
        </template>
        <el-table-column :label="$t('common.time')" width="140">
          <template #default="{ row }"><span class="xs">{{ fmtTime(row.created_at) }}</span></template>
        </el-table-column>
        <el-table-column :label="$t('schedule.history.colOperator')" width="90">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.operator_name || '—') === '—' }">{{ row.operator_name || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column :label="$t('common.type')" width="90">
          <template #default="{ row }">
            <span class="badge" :class="historyTypeCls(row.biz_type)">{{ historyTypeLabel(row.biz_type) }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('schedule.history.colTarget')" width="170">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.target_label || row.biz_date || '—') === '—' }">{{ row.target_label || row.biz_date || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column :label="$t('schedule.history.colContent')" min-width="200">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.action || '—') === '—' }">{{ row.action || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column :label="$t('schedule.history.colReason')" min-width="180">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.note || '—') === '—' }">{{ row.note || '—' }}</span></span></template>
        </el-table-column>
      </el-table>
      <template #footer>
        <button class="btn" @click="historyVisible = false">{{ $t('common.close') }}</button>
      </template>
    </el-dialog>

    <el-dialog v-model="holidayFormVisible" :title="holidayForm.id ? $t('schedule.holidayForm.editTitle') : $t('schedule.holidayForm.newTitle')" width="440px">
      <div class="hint mb">{{ $t('schedule.holidayForm.hint') }}</div>
      <div class="field">
        <label>{{ $t('common.date') }}<span class="req">*</span></label>
        <el-date-picker
          v-model="holidayForm.start_date"
          type="date"
          value-format="YYYY-MM-DD"
          :placeholder="$t('schedule.planForm.startDatePlaceholder')"
          style="width: 100%"
        />
      </div>
      <div class="field">
        <label>{{ $t('schedule.holidayForm.endDate') }}</label>
        <el-date-picker
          v-model="holidayForm.end_date"
          type="date"
          value-format="YYYY-MM-DD"
          :placeholder="$t('schedule.holidayForm.endDatePlaceholder')"
          style="width: 100%"
        />
        <div class="hint mt-s">{{ $t('schedule.holidayForm.multiDayHint') }}</div>
      </div>
      <div class="field">
        <label>{{ $t('schedule.holidayForm.name') }}<span class="req">*</span></label>
        <input v-model="holidayForm.name" class="input" :placeholder="$t('schedule.holidayForm.namePlaceholder')" />
      </div>
      <template #footer>
        <button class="btn" @click="holidayFormVisible = false">{{ $t('common.cancel') }}</button>
        <button class="btn primary" :disabled="saving" @click="saveHoliday">{{ $t('common.save') }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { leaveApi, scheduleApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { addDays, fmtTime, roleLabel, today as todayFn, weekStart as weekStartFn } from '@/utils/format'

const auth = useAuthStore()
const meta = useMetaStore()
const { t, tm, rt } = useI18n()

const tab = ref('calendar')
const week = ref(weekStartFn())
const calendar = ref<any>(null)
const plans = ref<any[]>([])
const history = ref<any[]>([])
const holidays = ref<any[]>([])
const holidayYear = ref(String(new Date().getFullYear()))
const saving = ref(false)

const cellVisible = ref(false)
const cellData = ref<any>(null)
const myLeaves = ref<any[]>([])

const planVisible = ref(false)
const leaveVisible = ref(false)
const adjustVisible = ref(false)
const holidayFormVisible = ref(false)
const holidayLoading = ref(false)
const historyVisible = ref(false)

const planForm = reactive<any>({
  id: '',
  name: '',
  user_ids: [],
  shift_id: '',
  freq: 'weekly',
  weekdays: [1, 2, 3, 4, 5],
  interval: 1,
  start_date: todayFn(),
  end_date: '',
  skip_holiday: true,
  skip_weekend: true,
  enabled: true,
  note: '',
  version: 0
})
const leaveForm = reactive<any>({
  range: [],
  mode: 'full',
  start_time: '09:00',
  end_time: '12:00',
  shift_id: '',
  reason: ''
})
const adjustForm = reactive<any>({ date: '', shift_id: '', action: 'swap', from_user_id: '', to_user_id: '', reason: '' })
const holidayForm = reactive<any>({ id: '', name: '', start_date: '', end_date: '' })

const today = todayFn()

// 排班人员候选：排除管理员账号
const schedulableUsers = computed(() => meta.users.filter((u: any) => u.role !== 'admin'))

// 每周排班日候选（周一至周日，走 i18n 文案）
const weekdayNames = computed<string[]>(() => {
  const list = tm('schedule.planForm.weekdayNames') as unknown as string[]
  return Array.isArray(list) ? list.map((w) => String(rt(w as any))) : []
})

const weekRange = computed(() => {
  const start = calendar.value?.week_start || week.value
  const end = calendar.value?.week_end || addDays(start, 6)
  return `${start} ~ ${end}`
})

const calendarRows = computed(() => calendar.value?.rows || [])

const cellTitle = computed(() => (cellData.value ? `${cellData.value.date} · ${cellData.value.user?.name}` : t('schedule.cell.defaultTitle')))
const currentCellEntries = computed<any[]>(() => cellData.value?.entries || [])

const cellPending = computed(() => currentCellEntries.value.some((e: any) => e.pending_leave))
const cellLeave = computed(() => {
  if (!cellData.value || String(cellData.value.user?.id) !== String(auth.user?.id)) return null
  const ids = new Set(currentCellEntries.value.map((e: any) => String(e.leave_id)).filter(Boolean))
  const byId = myLeaves.value.find((l) => l.status === 'approved' && ids.has(String(l.id)))
  if (byId) return byId
  if (!currentCellEntries.value.some((e: any) => e.leave_id)) return null
  return myLeaves.value.find(
    (l) =>
      l.status === 'approved' &&
      l.start_date <= cellData.value.date &&
      l.end_date >= cellData.value.date &&
      currentCellEntries.value.some((e: any) => String(e.shift?.id) === String(l.shift_id))
  )
})
const cellMyPending = computed(() => {
  if (!cellData.value || String(cellData.value.user?.id) !== String(auth.user?.id)) return null
  return myLeaves.value.find(
    (l) =>
      l.status === 'pending' &&
      l.start_date <= cellData.value.date &&
      l.end_date >= cellData.value.date &&
      currentCellEntries.value.some((e: any) => e.pending_leave && String(e.shift?.id) === String(l.shift_id))
  )
})
const cellHasLeaveEntry = computed(() =>
  currentCellEntries.value.some((e: any) => Boolean(e.leave_id) || e.source === 'leave_unfilled' || e.status === 'unfilled')
)
const cellLeaveBlock = computed(() => {
  // 优先使用后端返回的真实请假单信息（跨天起止、事由），任何人查看都可见
  const e = currentCellEntries.value.find((x: any) => Boolean(x.leave_id) && Boolean(x.leave_start))
  if (e) return { start_date: e.leave_start, end_date: e.leave_end, reason: e.leave_reason || '—' }
  return cellLeave.value || (cellHasLeaveEntry.value ? { start_date: cellData.value?.date, end_date: cellData.value?.date, reason: '—' } : null)
})
const backupNamesOfCell = computed(() => {
  const names = new Set<string>()
  currentCellEntries.value.forEach((e: any) => {
    if (e.source === 'leave_backup' && e.user?.name) names.add(e.user.name)
  })
  return Array.from(names).join(t('schedule.separator'))
})

const canLeaveFromCell = computed(() => {
  if (!cellData.value || !auth.user) return false
  if (String(cellData.value.user?.id) !== String(auth.user.id)) return false
  if (cellData.value.date < today) return false
  return currentCellEntries.value.some((e: any) => e.status === 'normal' && !e.pending_leave && !e.leave_id)
})
const canWithdraw = computed(
  () => Boolean(cellMyPending.value && cellMyPending.value.start_date >= today)
)
const canRevoke = computed(
  () => Boolean(cellLeave.value && cellLeave.value.status === 'approved' && cellLeave.value.start_date >= today)
)

const adjustFromUsers = computed(() => {
  const selected = currentCellEntries.value.filter((e: any) => String(e.shift?.id) === String(adjustForm.shift_id))
  const map: Record<string, any> = {}
  selected.forEach((e: any) => {
    const u = e.status === 'unfilled' && e.planned_user ? e.planned_user : e.user
    if (u?.id) map[u.id] = u
  })
  return Object.values(map).length ? Object.values(map) : cellData.value?.user ? [cellData.value.user] : []
})

const shiftOptionsForCell = computed(() => {
  const seen: Record<string, any> = {}
  currentCellEntries.value.forEach((e: any) => {
    if (e.shift) seen[e.shift.id] = e.shift
  })
  return Object.values(seen)
})

// 调整后人员候选：排除管理员账号
const adjustToUsers = computed(() => meta.users.filter((u) => u.role !== 'admin'))

const multiDayLeave = computed(() => Boolean(leaveForm.range?.[0] && leaveForm.range?.[1] && leaveForm.range[0] !== leaveForm.range[1]))

function shiftChipStyle(shift: any) {
  const color = shift?.color || '#2563eb'
  return {
    background: `${color}1f`,
    borderColor: `${color}59`,
    color
  }
}

function entriesOf(row: any, date: string) {
  return row.cells?.find((c: any) => c.date === date)?.entries || []
}
function staffInitial(name: string) {
  return (name || '?').trim().slice(-1)
}
function shiftBlockStyle(shift: any) {
  const color = shift?.color || '#64748b'
  return {
    color,
    '--shift-color': color,
    '--shift-bg': `${color}0d`,
    '--shift-border': `${color}24`,
    '--shift-hover-bg': `${color}17`,
    '--shift-hover-border': `${color}45`
  } as Record<string, string>
}
function hasUnfilled(date: string, row: any) {
  return entriesOf(row, date).some((e: any) => e.status === 'unfilled')
}
function hasManual(date: string, row: any) {
  return entriesOf(row, date).some((e: any) => e.adjusted || e.source === 'manual')
}
function backupNames(date: string, row: any) {
  const names = new Set<string>()
  entriesOf(row, date).forEach((e: any) => {
    if (String(e.user?.id || '') === String(row.user?.id || '')) return
    if (e.source === 'leave_backup' && e.user?.name) names.add(e.user.name)
  })
  return Array.from(names).join(t('schedule.separator'))
}

function planBadge(row: any): [string, string] {
  if (!row.enabled) return [t('status.plan.disabled'), 'gray']
  if (today < row.start_date) return [t('status.plan.pending'), 'amber']
  if (row.end_date && today > row.end_date) return [t('status.plan.expired'), 'gray']
  return [t('status.plan.active'), 'green']
}

function freqText(row: any) {
  const n = Number(row?.interval) || 1
  if (row?.freq === 'daily') return n > 1 ? t('schedule.freq.dailyN', { n }) : t('schedule.freq.daily')
  const days = weekdayText(row?.weekdays)
  return n > 1 ? t('schedule.freq.weeklyN', { n, days }) : t('schedule.freq.weekly', { days })
}

function weekdayText(raw: string) {
  if (!raw) return ''
  return raw
    .split(',')
    .filter(Boolean)
    .map((n: string) => weekdayNames.value[Number(n) - 1])
    .filter(Boolean)
    .join(t('schedule.separator'))
}

// 变更历史的类型展示名走 i18n，未知类型回退为原始值
const HISTORY_TYPE: Record<string, string> = {
  plan: 'gray',
  duty: 'amber',
  adjust: 'amber',
  holiday: 'blue'
}
function historyTypeLabel(type: string) {
  if (!type) return '—'
  const key = `schedule.history.type.${type}`
  const text = t(key)
  return text === key ? type : text
}
function historyTypeCls(type: string) {
  return HISTORY_TYPE[type] || 'gray'
}

function headerCellClass({ columnIndex }: any) {
  if (columnIndex === 0) return 'staff-header'
  const day = (calendar.value?.days || [])[columnIndex - 1]
  if (day?.is_today) return 'sched-today'
  return day?.is_weekend ? 'sched-weekend' : ''
}
function dayCellClass({ columnIndex }: any) {
  if (columnIndex === 0) return 'name-col'
  const day = (calendar.value?.days || [])[columnIndex - 1]
  if (day?.is_today) return 'sched-today'
  return day?.is_weekend ? 'sched-weekend' : ''
}

async function loadCalendar() {
  calendar.value = await scheduleApi.calendar(week.value)
}
async function loadPlans() {
  plans.value = await scheduleApi.plans()
}
async function loadHistory() {
  history.value = await scheduleApi.history({ limit: 200 })
}
async function loadHolidays() {
  holidayLoading.value = true
  try {
    holidays.value = await scheduleApi.holidays(holidayYear.value)
  } finally {
    holidayLoading.value = false
  }
}

function switchTab(name: string) {
  tab.value = name
  if (name === 'plans') loadPlans()
  if (name === 'holidays') loadHolidays()
}

function shiftWeek(n: number) {
  week.value = addDays(week.value, n * 7)
  loadCalendar()
}
function currentWeek() {
  week.value = weekStartFn()
  loadCalendar()
}

async function openCell(user: any, day: any) {
  cellData.value = await scheduleApi.cell(day.date, user.id)
  cellVisible.value = true
  const res = await leaveApi.list({
    mine: true,
    date_from: week.value,
    date_to: addDays(week.value, 6),
    all: true
  })
  myLeaves.value = res.list || []
}

function planMemberNames(row: any) {
  const names = (row?.users || []).map((u: any) => u.name)
  if (names.length) {
    return names.length > 2
      ? t('schedule.plans.memberCount', { name: names[0], count: names.length })
      : names.join(t('schedule.separator'))
  }
  return row?.user?.name || ''
}

async function openPlan(row?: any) {
  await meta.load()
  const src = row || {}
  Object.assign(planForm, {
    id: src.id || '',
    name: src.name || '',
    user_ids: src.users?.length ? src.users.filter((u: any) => u.role !== 'admin').map((u: any) => u.id) : schedulableUsers.value[0] ? [schedulableUsers.value[0].id] : [],
    shift_id: src.shift_id || meta.shifts[0]?.id || '',
    freq: src.freq || 'weekly',
    weekdays: src.weekdays ? String(src.weekdays).split(',').map(Number) : [1, 2, 3, 4, 5],
    interval: Number(src.interval) || 1,
    start_date: src.start_date || today,
    end_date: src.end_date || '',
    skip_holiday: src.skip_holiday ?? false,
    skip_weekend: src.skip_weekend ?? false,
    enabled: src.enabled ?? true,
    note: '',
    version: src.version || 0
  })
  planVisible.value = true
}

function payloadOf(form: Record<string, any>) {
  const { id, ...rest } = form
  return id ? { id, ...rest } : rest
}

async function savePlan() {
  if (!planForm.user_ids.length || !planForm.shift_id || !planForm.start_date) {
    ElMessage.warning(t('schedule.msg.fillPlanRequired'))
    return
  }
  if (planForm.freq === 'weekly' && !planForm.weekdays.length) {
    ElMessage.warning(t('schedule.msg.pickWeekday'))
    return
  }
  if (!planForm.interval || Number(planForm.interval) < 1) {
    ElMessage.warning(t('schedule.msg.intervalMin'))
    return
  }
  saving.value = true
  try {
    const { user_ids, ...rest } = planForm
    await scheduleApi.savePlan(payloadOf({ ...rest, user_ids }))
    ElMessage.success(t('schedule.msg.planSaved'))
    planVisible.value = false
    await Promise.all([loadPlans(), loadCalendar()])
  } finally {
    saving.value = false
  }
}

async function togglePlan(row: any) {
  await scheduleApi.planStatus(row.id, !row.enabled)
  ElMessage.success(row.enabled ? t('schedule.msg.planDisabled') : t('schedule.msg.planEnabled'))
  await Promise.all([loadPlans(), loadCalendar()])
}

async function removePlan(row: any) {
  await ElMessageBox.confirm(t('schedule.confirm.deletePlan', { name: row.name }), t('schedule.confirm.deleteTitle'), { type: 'warning' })
  await scheduleApi.deletePlan(row.id)
  ElMessage.success(t('schedule.msg.deleted'))
  await Promise.all([loadPlans(), loadCalendar()])
}

async function openLeaveFromCell() {
  await meta.load()
  const entry = currentCellEntries.value.find((e: any) => e.status === 'normal' && !e.leave_id && !e.pending_leave)
  leaveForm.range = [cellData.value.date, cellData.value.date]
  leaveForm.mode = 'full'
  leaveForm.shift_id = entry?.shift?.id || meta.shifts[0]?.id || ''
  leaveForm.reason = ''
  cellVisible.value = false
  leaveVisible.value = true
}

async function openLeaveGlobal() {
  await meta.load()
  leaveForm.range = [today, today]
  leaveForm.mode = 'full'
  leaveForm.start_time = '09:00'
  leaveForm.end_time = '12:00'
  leaveForm.shift_id = meta.shifts[0]?.id || ''
  leaveForm.reason = ''
  leaveVisible.value = true
}

async function submitLeave() {
  if (!leaveForm.range || leaveForm.range.length !== 2) {
    ElMessage.warning(t('schedule.msg.pickLeaveRange'))
    return
  }
  if (!leaveForm.shift_id) {
    ElMessage.warning(t('schedule.msg.pickLeaveShift'))
    return
  }
  if (multiDayLeave.value && leaveForm.mode === 'hours') {
    ElMessage.warning(t('schedule.msg.multiDayFullOnly'))
    return
  }
  if (!leaveForm.reason?.trim()) {
    ElMessage.warning(t('schedule.msg.fillLeaveReason'))
    return
  }
  saving.value = true
  try {
    await leaveApi.create({
      start_date: leaveForm.range[0],
      end_date: leaveForm.range[1],
      shift_id: leaveForm.shift_id,
      mode: leaveForm.mode,
      start_time: leaveForm.mode === 'hours' ? leaveForm.start_time : '',
      end_time: leaveForm.mode === 'hours' ? leaveForm.end_time : '',
      reason: leaveForm.reason
    })
    ElMessage.success(t('schedule.msg.leaveSubmitted'))
    leaveVisible.value = false
    cellVisible.value = false
    await loadCalendar()
  } finally {
    saving.value = false
  }
}

async function withdrawLeave() {
  await ElMessageBox.confirm(t('schedule.confirm.withdraw'), t('schedule.confirm.withdrawTitle'), { type: 'warning' })
  await leaveApi.withdraw(cellLeave.value.id)
  ElMessage.success(t('schedule.msg.withdrawn'))
  cellVisible.value = false
  await loadCalendar()
}

async function revokeLeave() {
  await ElMessageBox.confirm(t('schedule.confirm.revoke'), t('schedule.confirm.revokeTitle'), { type: 'warning' })
  await leaveApi.revoke(cellLeave.value.id)
  ElMessage.success(t('schedule.msg.revoked'))
  cellVisible.value = false
  await loadCalendar()
}

// 单元格班次的默认选中项：优先无人顶班的空缺班次，其次第一条实际安排；无安排时取计划班次
function defaultShiftOf(entries: any[]) {
  return entries.find((e: any) => e.status === 'unfilled')?.shift?.id || entries[0]?.shift?.id || ''
}

async function openAdjust() {
  await meta.load()
  const entries = currentCellEntries.value
  adjustForm.date = cellData.value.date
  // 单元格无当班安排时仅支持临时加派，有安排默认换班
  adjustForm.action = entries.length ? 'swap' : 'add'
  adjustForm.shift_id = defaultShiftOf(entries)
  adjustForm.from_user_id = adjustFromUsers.value[0]?.id || cellData.value?.user?.id || ''
  adjustForm.to_user_id = ''
  adjustForm.reason = ''
  cellVisible.value = false
  adjustVisible.value = true
}

function onActionChange() {
  const entries = currentCellEntries.value
  // 加派班次由用户自行选择，不预选
  adjustForm.shift_id = adjustForm.action === 'add' ? '' : defaultShiftOf(entries)
  adjustForm.from_user_id = adjustFromUsers.value[0]?.id || cellData.value?.user?.id || ''
}

function onAdjustShiftChange() {
  adjustForm.from_user_id = adjustFromUsers.value[0]?.id || cellData.value?.user?.id || ''
}

async function submitAdjust() {
  if (!adjustForm.shift_id) {
    ElMessage.warning(t('schedule.msg.pickShift'))
    return
  }
  if (!adjustForm.from_user_id && adjustForm.action !== 'add') {
    adjustForm.from_user_id = cellData.value?.user?.id || ''
  }
  if (adjustForm.action !== 'add' && !adjustForm.from_user_id) {
    ElMessage.warning(t('schedule.msg.pickOriginalUser'))
    return
  }
  if (adjustForm.action !== 'remove' && !adjustForm.to_user_id) {
    ElMessage.warning(t('schedule.msg.pickTargetUser'))
    return
  }
  if (!adjustForm.reason?.trim()) {
    ElMessage.warning(t('schedule.msg.fillAdjustReason'))
    return
  }
  saving.value = true
  try {
    await scheduleApi.adjust({
      date: adjustForm.date,
      shift_id: adjustForm.shift_id,
      action: adjustForm.action,
      from_user_id: adjustForm.action === 'add' ? '' : adjustForm.from_user_id,
      to_user_id: adjustForm.action === 'remove' ? '' : adjustForm.to_user_id,
      reason: adjustForm.reason
    })
    ElMessage.success(t('schedule.msg.dutyAdjusted'))
    adjustVisible.value = false
    await loadCalendar()
    await loadHistory()
  } finally {
    saving.value = false
  }
}

async function openHistory() {
  await loadHistory()
  historyVisible.value = true
}

function openHolidayForm(row?: any) {
  Object.assign(holidayForm, {
    id: row?.id || '',
    name: row?.name || '',
    start_date: row?.start_date || today,
    end_date: row?.end_date || ''
  })
  holidayFormVisible.value = true
}

async function saveHoliday() {
  if (!holidayForm.name?.trim() || !holidayForm.start_date) {
    ElMessage.warning(t('schedule.msg.fillHolidayRequired'))
    return
  }
  saving.value = true
  try {
    await scheduleApi.saveHoliday(payloadOf({ ...holidayForm, end_date: holidayForm.end_date || holidayForm.start_date }))
    ElMessage.success(t('schedule.msg.holidaySaved'))
    holidayFormVisible.value = false
    await loadHolidays()
    await loadCalendar()
  } finally {
    saving.value = false
  }
}

async function removeHoliday(row: any) {
  await ElMessageBox.confirm(t('schedule.confirm.deleteHoliday', { name: row.name }), t('schedule.confirm.deleteTitle'), { type: 'warning' })
  await scheduleApi.deleteHoliday(row.id)
  ElMessage.success(t('schedule.msg.deleted'))
  await loadHolidays()
  await loadCalendar()
}

onMounted(async () => {
  await loadCalendar()
})
</script>

<style scoped>
.sched-lg .card-head {
  padding-bottom: 14px;
}
.sched-table {
  --el-table-border-color: #edf1f5;
  --el-table-header-bg-color: #f8fafc;
  --el-table-row-hover-bg-color: transparent;
}
.sched-table :deep(th.el-table__cell) {
  padding: 12px 8px 10px;
  background: #f8fafc;
  border-bottom: 1px solid #e8edf3;
}
.sched-table :deep(td.el-table__cell) {
  padding: 9px 8px;
  border-bottom: 1px solid #f0f3f7;
  vertical-align: middle;
}
.sched-table :deep(td.name-col) {
  padding-left: 16px;
  border-right: 1px solid #edf1f5;
}
.sched-table :deep(.el-table__header .cell) {
  display: flex;
  justify-content: center;
  padding: 0;
}
.sched-table :deep(.staff-header .cell) {
  justify-content: flex-start;
  padding-left: 16px;
  text-align: left;
}
.staff-person {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.staff-avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 32px;
  width: 32px;
  height: 32px;
  border: 1px solid #dbe7fb;
  border-radius: 9px;
  background: linear-gradient(145deg, #f5f9ff, #eaf2fe);
  color: #3568b8;
  font-size: 13px;
  font-weight: 600;
}
.staff-info {
  min-width: 0;
}
.sched-table :deep(.staff-name) {
  color: #1e293b;
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.35;
}
.sched-table :deep(.staff-meta) {
  margin-top: 3px;
  color: #94a3b8;
  font-size: 11px;
  line-height: 1.35;
  white-space: nowrap;
}
.day-heading {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: #64748b;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1;
}
.day-date {
  color: #94a3b8;
  font-size: 11.5px;
  font-weight: 400;
  font-variant-numeric: tabular-nums;
}
.day-heading.weekend:not(.today) .day-label {
  color: #94a3b8;
}
.day-heading.today {
  padding: 6px 10px;
  border: 1px solid #d8e7fb;
  border-radius: 8px;
  background: #eef5ff;
  color: #1d4ed8;
  font-weight: 600;
}
.day-heading.today .day-date {
  color: #4f76b8;
}
.sched-table :deep(.sched-weekend) {
  background: #fbfcfd;
}
.sched-table :deep(.sched-today) {
  background: #f3f8ff;
}
.sched-table :deep(.el-table__body tr:hover > td.el-table__cell) {
  background-color: transparent;
}
.sched-table :deep(.el-table__body tr:hover > td.el-table__cell.sched-weekend) {
  background-color: #fbfcfd;
}
.sched-table :deep(.el-table__body tr:hover > td.el-table__cell.sched-today) {
  background-color: #f3f8ff;
}
.sched-table :deep(.schedule-cell) {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  padding: 2px;
  border-radius: 7px;
  text-align: center;
}
.sched-table :deep(.schedule-cell.filled) {
  border-color: transparent;
}
.sched-table :deep(.schedule-cell:hover) {
  border-color: transparent;
  background: transparent;
  box-shadow: none;
}
.shift-block {
  display: grid;
  grid-template-columns: 6px minmax(0, 1fr);
  align-items: center;
  gap: 3px 6px;
  width: 100%;
  min-height: 43px;
  padding: 6px 9px;
  border: 1px solid var(--shift-border);
  border-radius: 7px;
  background: var(--shift-bg);
  text-align: left;
  transition: background-color .16s ease, border-color .16s ease, box-shadow .16s ease;
}
.shift-block:hover {
  border-color: var(--shift-hover-border);
  background: var(--shift-hover-bg);
  box-shadow: 0 2px 6px rgba(15, 23, 42, .06);
}
.shift-block.compact {
  min-height: 34px;
  padding-top: 4px;
  padding-bottom: 4px;
}
.shift-block.compact .shift-time {
  font-size: 10.5px;
}
.shift-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  opacity: .9;
}
.sched-table :deep(.schedule-cell .shift-name) {
  min-width: 0;
  justify-content: flex-start;
  overflow: hidden;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.25;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sched-table :deep(.schedule-cell .shift-time) {
  grid-column: 2;
  color: #64748b;
  font-size: 11px;
  font-weight: 400;
  line-height: 1.25;
  letter-spacing: .1px;
  opacity: 1;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.schedule-flag {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 0 4px;
  font-size: 10.5px;
  line-height: 1.45;
}
.schedule-flag.danger {
  color: #b91c1c;
  font-weight: 500;
}
.schedule-flag.success {
  color: #047857;
}
.schedule-flag.muted-flag {
  color: #94a3b8;
}
.flag-dot {
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: currentColor;
}
.empty-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 43px;
}
.off-mark {
  color: #cbd5e1;
  font-size: 14px;
  line-height: 1;
}
.holiday-name {
  max-width: 100%;
  overflow: hidden;
  color: #94a3b8;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sched-table :deep(.schedule-cell.off) {
  background: none;
}
.sched-table :deep(.el-table__body td.el-table__cell:not(.name-col)),
.sched-table :deep(.el-table__body td.el-table__cell:not(.name-col) .cell) {
  cursor: pointer;
}
.cell-meta-item {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 28px;
}
.cell-meta-item .k {
  flex: 0 0 78px;
  width: 78px;
  margin-bottom: 0;
}
.cell-meta-item .v {
  min-width: 0;
  color: #1e293b;
}
/* 单元格详情弹窗内的提示：多行显示时增加行距 */
.warn-line {
  line-height: 1.5;
}
@media (max-width: 1280px) {
  .sched-table :deep(td.el-table__cell) {
    padding-right: 5px;
    padding-left: 5px;
  }
  .shift-block {
    padding-right: 7px;
    padding-left: 7px;
  }
}
</style>
