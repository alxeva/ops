<template>
  <div class="page">
    <div class="tabs">
      <div class="tab" :class="{ active: tab === 'calendar' }" @click="switchTab('calendar')">排班日历</div>
      <div class="tab" :class="{ active: tab === 'plans' }" @click="switchTab('plans')">排班计划</div>
      <div class="tab" :class="{ active: tab === 'holidays' }" @click="switchTab('holidays')">节假日配置</div>
    </div>
    <div class="mb-s muted xs">
      当前周：{{ weekRange }}{{ auth.isManager ? '' : ' · 当前角色为只读，可查看排班并发起本人请假' }}
    </div>

    <div v-if="tab === 'calendar'" class="card sched-lg">
      <div class="card-head">
        <div class="card-title">
          排班日历
          <span class="muted xs" style="margin-left: 8px">
            {{ weekRange }} · 未来按计划投影，今天及历史为实际当班记录
          </span>
        </div>
        <div class="btn-row">
          <button class="btn sm" @click="shiftWeek(-1)">上一周</button>
          <button class="btn sm" @click="currentWeek">本周</button>
          <button class="btn sm" @click="shiftWeek(1)">下一周</button>
          <button v-if="auth.isManager" class="btn sm primary" @click="openPlan()">新建排班计划</button>
          <button class="btn sm" @click="openLeaveGlobal">发起请假</button>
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
            <div class="empty"><div class="big">▦</div>本周没有排班，请先新建排班计划</div>
          </template>
          <el-table-column label="人员 / 班组" width="168">
            <template #default="{ row }">
              <div class="staff-name">{{ row.user.name }}</div>
              <div class="staff-meta"><span :class="{ nil: (row.user.team || '—') === '—' }">{{ row.user.team || '—' }}</span> · {{ roleLabel(row.user.role) }}</div>
            </template>
          </el-table-column>
          <el-table-column v-for="day in calendar?.days || []" :key="day.date" min-width="158" align="center">
            <template #header>
              <div :style="{ textAlign: 'center', fontWeight: day.is_today ? 600 : 400 }">
                {{ day.label }}
                <div class="xs muted" style="font-weight: 400">{{ day.date.slice(5) }}</div>
              </div>
            </template>
            <template #default="{ row }">
              <div
                class="cell"
                :class="{ filled: entriesOf(row, day.date).length, off: day.is_holiday && !entriesOf(row, day.date).length }"
                :title="day.holiday_name || ''"
                @click="openCell(row.user, day)"
              >
                <template v-if="entriesOf(row, day.date).length">
                  <div class="shift-name" :style="{ color: shiftColorOf(row, day.date) }">
                    {{ shiftNamesOf(row, day.date) }}
                  </div>
                  <div class="shift-time">{{ shiftTimesOf(row, day.date) }}</div>
                  <div v-if="hasUnfilled(day.date, row)" class="leave-flag" style="color: #b91c1c; font-weight: 600">
                    请假 · 无人顶班
                  </div>
                  <div v-else-if="backupNames(day.date, row)" class="backup-flag">顶班 {{ backupNames(day.date, row) }}</div>
                  <div v-if="hasManual(day.date, row)" class="backup-flag">手工调整</div>
                </template>
                <div v-else class="empty-plus"><span :class="{ nil: (day.holiday_name || '—') === '—' }">{{ day.holiday_name || '—' }}</span></div>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-body">
        <div class="legend">
          <span>点击单元格：查看班次详情 / 发起请假 / 调整当班</span>
          <span>顶班：请假已批准，当班任务由顶班人执行</span>
          <span>空缺：请假且无人顶班，任务不生成</span>
          <span>斜纹：节假日或周末且无排班</span>
        </div>
      </div>
    </div>

    <div v-else-if="tab === 'plans'" class="card">
      <div class="card-head">
        <div class="card-title">
          排班计划
          <span class="muted xs" style="margin-left: 8px">
            共 {{ plans.length }} 条 · 变更后同步未来排班与今天当班记录，昨天及以前不变
          </span>
        </div>
        <div class="btn-row">
          <template v-if="auth.isManager">
            <button class="btn sm" @click="openHistory">变更历史</button>
            <button class="btn sm primary" @click="openPlan()">新建排班计划</button>
          </template>
          <span v-else class="badge gray">只读 · 仅主管/管理员可维护计划</span>
        </div>
      </div>
      <div class="table-wrap">
        <el-table :data="plans" size="small">
          <template #empty>
            <div class="empty"><div class="big">▦</div>还没有排班计划，新建一条后日历会自动生成</div>
          </template>
          <el-table-column prop="name" label="计划名称" min-width="170" />
          <el-table-column label="人员" width="160">
            <template #default="{ row }">
              <span :class="{ nil: !planMemberNames(row) }" :title="planMemberNames(row)">{{ planMemberNames(row) || '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="班次" width="170">
            <template #default="{ row }">
              <span class="chip" :style="shiftChipStyle(row.shift)">
                {{ row.shift?.name }} {{ row.shift?.start_time }}-{{ row.shift?.end_time }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="重复" width="170">
            <template #default="{ row }">
              <span>{{ freqText(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="生效日期" width="190">
            <template #default="{ row }">
              <span class="xs">{{ row.start_date }}<br />{{ row.end_date || '长期' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="跳过" width="110">
            <template #default="{ row }">
              <span v-if="row.skip_holiday && row.skip_weekend" class="xs">节假日 + 周末</span>
              <span v-else-if="row.skip_holiday" class="xs">节假日</span>
              <span v-else-if="row.skip_weekend" class="xs">周末</span>
              <span v-else class="xs">不跳过</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="88">
            <template #default="{ row }">
              <span class="badge" :class="planBadge(row)[1]">{{ planBadge(row)[0] }}</span>
            </template>
          </el-table-column>
          <el-table-column v-if="auth.isManager" label="操作" width="190" align="right">
            <template #default="{ row }">
              <button class="btn sm" @click="openPlan(row)">编辑</button>
              <button class="btn sm" @click="togglePlan(row)">{{ row.enabled ? '停用' : '启用' }}</button>
              <button class="btn sm danger" @click="removePlan(row)">删除</button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-body">
        <div class="hint">
          规则说明：未来排班 = 所有“启用中”计划按生效区间逐日投影，再叠加手工换班/取消/加派；今天展示实际当班记录并随计划变更同步，昨天及以前为不可变的历史实际记录（请假时记录顶班人，无人顶班记为空缺）。
        </div>
      </div>
    </div>

    <div v-else class="card">
      <div class="card-head">
        <div class="card-title">
          节假日配置
          <span class="muted xs" style="margin-left: 8px">共 {{ holidays.length }} 条 · 勾选“节假日跳过”的排班计划不会排在这些日期</span>
        </div>
        <div v-if="auth.isManager" class="btn-row">
          <el-date-picker
            v-model="holidayYear"
            type="year"
            value-format="YYYY"
            placeholder="年份"
            size="small"
            style="width: 110px"
            @change="loadHolidays"
          />
          <button class="btn sm primary" @click="openHolidayForm()">新增节假日</button>
        </div>
      </div>
      <div class="table-wrap">
        <el-table :data="holidays" size="small" v-loading="holidayLoading">
          <template #empty>
            <div class="empty"><div class="big">▦</div>尚未配置节假日</div>
          </template>
          <el-table-column label="日期" width="240">
            <template #default="{ row }">
              {{ row.start_date }}{{ row.end_date && row.end_date !== row.start_date ? ` ~ ${row.end_date}` : '' }}
            </template>
          </el-table-column>
          <el-table-column prop="name" label="名称" min-width="180" />
          <el-table-column v-if="auth.isManager" label="操作" width="140" align="right">
            <template #default="{ row }">
              <button class="btn sm" @click="openHolidayForm(row)">编辑</button>
              <button class="btn sm danger" @click="removeHoliday(row)">移除</button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card-foot">周六周日始终视为节假日；多日假期可填写结束日期，按区间整体跳过。</div>
    </div>

    <el-dialog v-model="cellVisible" :title="cellTitle" width="560px">
      <div v-if="cellData">
        <div class="info-grid mb">
          <div><div class="k">班组</div><div class="v"><span :class="{ nil: (cellData.user?.team || '—') === '—' }">{{ cellData.user?.team || '—' }}</span></div></div>
          <div><div class="k">角色</div><div class="v">{{ roleLabel(cellData.user?.role) }}</div></div>
        </div>

        <div v-if="cellLeaveBlock" class="warn-line mb">
          <div>已批准请假：{{ cellLeaveBlock.start_date }}{{ cellLeaveBlock.end_date && cellLeaveBlock.end_date !== cellLeaveBlock.start_date ? ` ~ ${cellLeaveBlock.end_date}` : '' }}</div>
          <div>请假事由：<span :class="{ nil: (cellLeaveBlock.reason || '—') === '—' }">{{ cellLeaveBlock.reason || '—' }}</span></div>
          <div>当日顶班人：<span :class="{ nil: (backupNamesOfCell || '—') === '—' }">{{ backupNamesOfCell || '未指派顶班人' }}</span>{{ backupNamesOfCell ? '，当班任务已按班次改派。' : '，该班次记为空缺且不生成当班任务。' }}</div>
        </div>
        <div v-else-if="cellPending" class="warn-line mb">
          请假申请待主管审批中（{{ cellData.date }}）。审批前仍按原排班执行。
        </div>

        <template v-if="currentCellEntries.length">
          <template v-for="(e, idx) in currentCellEntries" :key="idx">
            <div class="info-line">
              <span class="k">班次</span>
              <span class="v">
                <span class="chip" :style="shiftChipStyle(e.shift)">{{ e.shift?.name }} {{ e.shift?.start_time }}-{{ e.shift?.end_time }}</span>
              </span>
            </div>
            <div class="info-line">
              <span class="k">来源计划</span>
              <span class="v">{{ e.source === 'manual' ? '手工安排' : '排班计划' }}</span>
            </div>
            <div v-if="e.status === 'unfilled'" class="info-line">
              <span class="k">当班状态</span>
              <span class="v" style="color: #b91c1c; font-weight: 600">请假 · 无人顶班</span>
            </div>
            <div v-if="e.source === 'leave_backup'" class="info-line">
              <span class="k">顶班说明</span>
              <span class="v">原计划 <span :class="{ nil: (e.planned_user?.name || '—') === '—' }">{{ e.planned_user?.name || '—' }}</span> 当班，因请假由 <span :class="{ nil: (e.user?.name || '—') === '—' }">{{ e.user?.name || '—' }}</span> 顶班</span>
            </div>
            <div v-if="e.adjusted || e.source === 'manual'" class="info-line">
              <span class="k">手工调整</span>
              <span class="v">管理员/主管已强行调整当班，详见排班计划「变更历史」</span>
            </div>
          </template>
        </template>
        <div v-else class="hint">{{ cellLeave ? '当日班次已由顶班人执行，无本人实际当班记录。' : '当天没有排班。' }}</div>

        <div class="hint" style="margin-top: 10px">想在别的日期请假？先切换到对应周，再点击自己的排班单元格。</div>
      </div>
      <template #footer>
        <button v-if="cellData?.can_adjust" class="btn" @click="openAdjust">调整当班</button>
        <button v-if="canLeaveFromCell" class="btn primary" @click="openLeaveFromCell">发起请假</button>
        <button v-if="canWithdraw" class="btn" @click="withdrawLeave">撤回申请</button>
        <button v-if="canRevoke" class="btn" @click="revokeLeave">销假</button>
        <button class="btn" @click="cellVisible = false">关闭</button>
      </template>
    </el-dialog>

    <el-dialog v-model="planVisible" :title="planForm.id ? '编辑排班计划' : '新建排班计划'" width="620px">
      <el-form :model="planForm" label-width="106px">
        <el-form-item label="计划名称">
          <el-input v-model="planForm.name" placeholder="留空自动生成（人员 + 班次）" />
        </el-form-item>
        <el-form-item label="排班人员" required>
          <el-select
            v-model="planForm.user_ids"
            multiple
            filterable
            collapse-tags
            collapse-tags-tooltip
            placeholder="可多选人员"
            style="width: 100%"
          >
            <el-option v-for="u in schedulableUsers" :key="u.id" :label="`${u.name}（${u.emp_no}）· ${u.team || '平台组'}`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="班次" required>
          <el-select v-model="planForm.shift_id" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="重复方式">
          <el-radio-group v-model="planForm.freq">
            <el-radio value="weekly">每周固定几天</el-radio>
            <el-radio value="daily">每天</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="planForm.freq === 'weekly'" label="每周排班日" required>
          <el-checkbox-group v-model="planForm.weekdays">
            <el-checkbox v-for="(w, i) in ['一', '二', '三', '四', '五', '六', '日']" :key="i" :value="i + 1">周{{ w }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="重复间隔">
          <div style="display: flex; align-items: center; gap: 8px">
            <span>每</span>
            <el-input-number v-model="planForm.interval" :min="1" :max="52" controls-position="right" style="width: 120px" />
            <span>{{ planForm.freq === 'weekly' ? '周' : '天' }}</span>
          </div>
          <div class="muted xs" style="width: 100%">以生效开始日期为锚点：每 2 天排一次，或每 2 周在选中的星期排一次。</div>
        </el-form-item>
        <el-form-item label="生效开始" required>
          <el-date-picker v-model="planForm.start_date" type="date" value-format="YYYY-MM-DD" placeholder="开始日期" />
        </el-form-item>
        <el-form-item label="生效结束">
          <el-date-picker v-model="planForm.end_date" type="date" value-format="YYYY-MM-DD" placeholder="结束日期（可空）" />
        </el-form-item>
        <el-form-item label="跳过日期">
          <div>
            <el-checkbox v-model="planForm.skip_holiday">法定节假日不排班</el-checkbox>
          </div>
          <div style="margin-left: 16px;">
            <el-checkbox v-model="planForm.skip_weekend">周末不排班</el-checkbox>
          </div>
        </el-form-item>
        <el-form-item label="创建后">
          <el-checkbox v-model="planForm.enabled">创建后立即启用</el-checkbox>
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn" @click="planVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="savePlan">保存计划</button>
      </template>
    </el-dialog>

    <el-dialog v-model="leaveVisible" title="发起请假申请" width="540px">
      <el-form :model="leaveForm" label-width="96px">
        <el-form-item label="请假人">
          <el-input :model-value="`${auth.user?.name}（${auth.roleLabel}）`" disabled />
        </el-form-item>
        <el-form-item label="请假日期" required>
          <el-date-picker v-model="leaveForm.range" type="daterange" value-format="YYYY-MM-DD" style="width: 100%" />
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
          <el-select v-model="leaveForm.shift_id" style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="请假事由" required>
          <el-input v-model="leaveForm.reason" type="textarea" :rows="3" placeholder="例如：家属手术需要陪护，申请调休一天" />
        </el-form-item>
      </el-form>
      <el-alert type="info" :closable="false" show-icon title="提交后进入主管待办；审批通过后必须指定顶班人，当班任务自动改派给顶班人。" />
      <template #footer>
        <button class="btn" @click="leaveVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitLeave">提交申请</button>
      </template>
    </el-dialog>

    <el-dialog v-model="adjustVisible" title="调整当班" width="580px">
      <div class="hint mb">
        {{ adjustForm.date < today ? '正在修改历史当班记录，仅管理员可操作且限近 7 天；保存后统计与 KPI 立即按新记录重算。' : '调整后立即同步当天当班任务、统计与 KPI；已完成任务不回收。' }}
      </div>
      <el-form :model="adjustForm" label-width="104px">
        <el-form-item label="调整方式" required>
          <el-select v-model="adjustForm.action" style="width: 100%" @change="onActionChange">
            <el-option v-if="currentCellEntries.length" label="换班（由他人接替）" value="swap" />
            <el-option v-if="currentCellEntries.length" label="取消当班" value="remove" />
            <el-option label="临时加派" value="add" />
          </el-select>
          <div v-if="!currentCellEntries.length" class="muted xs" style="margin-top: 4px">该单元格暂无当班安排，仅支持临时加派</div>
        </el-form-item>
        <el-form-item v-if="adjustForm.action !== 'add'" label="原当班班次" required>
          <el-select v-model="adjustForm.shift_id" style="width: 100%" @change="onAdjustShiftChange">
            <el-option v-for="s in shiftOptionsForCell" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="adjustForm.action === 'add'" label="加派班次" required>
          <el-select v-model="adjustForm.shift_id" filterable style="width: 100%">
            <el-option v-for="s in meta.shifts" :key="s.id" :label="`${s.name}（${s.start_time}-${s.end_time}）`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="adjustForm.action !== 'remove'" label="调整后人员" required>
          <el-select v-model="adjustForm.to_user_id" filterable style="width: 100%">
            <el-option v-for="u in adjustToUsers" :key="u.id" :label="`${u.name}（${u.emp_no}）· ${u.team || '—'}`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="调整原因" required>
          <el-input v-model="adjustForm.reason" type="textarea" :rows="2" placeholder="如：临时换班、请假未安排顶班、保障重点变更" />
        </el-form-item>
      </el-form>
      <div class="hint">换班会替换原当班人并保留为“手工调整”记录；取消当班后该班次不再生成任务；临时加派用于补充空缺或加强值守。</div>
      <template #footer>
        <button class="btn" @click="adjustVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="submitAdjust">确认调整</button>
      </template>
    </el-dialog>

    <el-dialog v-model="historyVisible" title="排班变更历史" width="820px">
      <div class="hint mb">记录最近 200 条排班计划、节假日与当班调整；用于回溯“谁在什么时候把哪个班次改成了什么”。</div>
      <el-table :data="history" size="small" max-height="460">
        <template #empty>
          <div class="empty"><div class="big">▦</div>暂无排班变更记录</div>
        </template>
        <el-table-column label="时间" width="140">
          <template #default="{ row }"><span class="xs">{{ fmtTime(row.created_at) }}</span></template>
        </el-table-column>
        <el-table-column label="操作人" width="90">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.operator_name || '—') === '—' }">{{ row.operator_name || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column label="类型" width="90">
          <template #default="{ row }">
            <span class="badge" :class="historyTypeCls(row.biz_type)">{{ historyTypeLabel(row.biz_type) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="对象" width="170">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.target_label || row.biz_date || '—') === '—' }">{{ row.target_label || row.biz_date || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column label="变更内容" min-width="200">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.action || '—') === '—' }">{{ row.action || '—' }}</span></span></template>
        </el-table-column>
        <el-table-column label="原因 / 说明" min-width="180">
          <template #default="{ row }"><span class="xs"><span :class="{ nil: (row.note || '—') === '—' }">{{ row.note || '—' }}</span></span></template>
        </el-table-column>
      </el-table>
      <template #footer>
        <button class="btn" @click="historyVisible = false">关闭</button>
      </template>
    </el-dialog>

    <el-dialog v-model="holidayFormVisible" :title="holidayForm.id ? '编辑节假日' : '新增节假日'" width="440px">
      <div class="hint mb">勾选“节假日跳过”的排班计划不会排在这些日期。</div>
      <div class="field">
        <label>日期<span class="req">*</span></label>
        <el-date-picker
          v-model="holidayForm.start_date"
          type="date"
          value-format="YYYY-MM-DD"
          placeholder="开始日期"
          style="width: 100%"
        />
      </div>
      <div class="field">
        <label>结束日期</label>
        <el-date-picker
          v-model="holidayForm.end_date"
          type="date"
          value-format="YYYY-MM-DD"
          placeholder="结束日期（单日可不填）"
          style="width: 100%"
        />
        <div class="hint mt-s">多日假期填写结束日期，排班时按整个区间跳过。</div>
      </div>
      <div class="field">
        <label>名称<span class="req">*</span></label>
        <input v-model="holidayForm.name" class="input" placeholder="如：春节" />
      </div>
      <template #footer>
        <button class="btn" @click="holidayFormVisible = false">取消</button>
        <button class="btn primary" :disabled="saving" @click="saveHoliday">保存</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { leaveApi, scheduleApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useMetaStore } from '@/stores/meta'
import { ROLE_LABEL, addDays, fmtTime, today as todayFn, weekStart as weekStartFn } from '@/utils/format'

const auth = useAuthStore()
const meta = useMetaStore()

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

const roleLabel = (role?: string) => (role ? ROLE_LABEL[role] || role : '—')
const today = todayFn()

// 排班人员候选：排除管理员账号
const schedulableUsers = computed(() => meta.users.filter((u: any) => u.role !== 'admin'))

const weekRange = computed(() => {
  const start = calendar.value?.week_start || week.value
  const end = calendar.value?.week_end || addDays(start, 6)
  return `${start} ~ ${end}`
})

const calendarRows = computed(() => calendar.value?.rows || [])

const cellTitle = computed(() => (cellData.value ? `${cellData.value.date} · ${cellData.value.user?.name}` : '当班详情'))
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
  return Array.from(names).join('、')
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
function shiftNamesOf(row: any, date: string) {
  const names = entriesOf(row, date).map((e: any) => e.shift?.name).filter(Boolean)
  return names.length ? names.join(' / ') : '班次'
}
function shiftTimesOf(row: any, date: string) {
  const times = entriesOf(row, date).map((e: any) => `${e.shift?.start_time}-${e.shift?.end_time}`)
  return times.join(' / ')
}
function shiftColorOf(row: any, date: string) {
  return entriesOf(row, date)[0]?.shift?.color || '#64748b'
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
  return Array.from(names).join('、')
}

function planBadge(row: any): [string, string] {
  if (!row.enabled) return ['已停用', 'gray']
  if (today < row.start_date) return ['未生效', 'amber']
  if (row.end_date && today > row.end_date) return ['已过期', 'gray']
  return ['生效中', 'green']
}

function freqText(row: any) {
  const n = Number(row?.interval) || 1
  if (row?.freq === 'daily') return n > 1 ? `每 ${n} 天` : '每天'
  return `${n > 1 ? `每 ${n} 周` : '每周'} ${weekdayText(row?.weekdays)}`
}

function weekdayText(raw: string) {
  if (!raw) return ''
  return raw
    .split(',')
    .filter(Boolean)
    .map((n: string) => `周${['', '一', '二', '三', '四', '五', '六', '日'][Number(n)]}`)
    .join('、')
}

const HISTORY_TYPE: Record<string, [string, string]> = {
  plan: ['计划', 'gray'],
  duty: ['当班调整', 'amber'],
  adjust: ['当班调整', 'amber'],
  holiday: ['节假日', 'blue']
}
function historyTypeLabel(type: string) {
  return HISTORY_TYPE[type]?.[0] || type || '—'
}
function historyTypeCls(type: string) {
  return HISTORY_TYPE[type]?.[1] || 'gray'
}

function headerCellClass({ columnIndex }: any) {
  if (columnIndex === 0) return ''
  const day = (calendar.value?.days || [])[columnIndex - 1]
  return day?.is_today ? 'sched-today' : ''
}
function dayCellClass({ columnIndex }: any) {
  if (columnIndex === 0) return 'name-col'
  const day = (calendar.value?.days || [])[columnIndex - 1]
  return day?.is_today ? 'sched-today' : ''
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
  if (names.length) return names.length > 2 ? `${names[0]} 等 ${names.length} 人` : names.join('、')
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
    ElMessage.warning('请填写排班人员、班次与生效开始日期')
    return
  }
  if (planForm.freq === 'weekly' && !planForm.weekdays.length) {
    ElMessage.warning('请至少选择一个排班星期')
    return
  }
  if (!planForm.interval || Number(planForm.interval) < 1) {
    ElMessage.warning('重复间隔至少为 1')
    return
  }
  saving.value = true
  try {
    const { user_ids, ...rest } = planForm
    await scheduleApi.savePlan(payloadOf({ ...rest, user_ids }))
    ElMessage.success('排班计划已保存')
    planVisible.value = false
    await Promise.all([loadPlans(), loadCalendar()])
  } finally {
    saving.value = false
  }
}

async function togglePlan(row: any) {
  await scheduleApi.planStatus(row.id, !row.enabled)
  ElMessage.success(row.enabled ? '已停用' : '已启用')
  await Promise.all([loadPlans(), loadCalendar()])
}

async function removePlan(row: any) {
  await ElMessageBox.confirm(`确认删除排班计划「${row.name}」？历史当班记录不受影响。`, '删除确认', { type: 'warning' })
  await scheduleApi.deletePlan(row.id)
  ElMessage.success('已删除')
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
    ElMessage.warning('请选择请假日期区间')
    return
  }
  if (!leaveForm.shift_id) {
    ElMessage.warning('请选择涉及班次')
    return
  }
  if (multiDayLeave.value && leaveForm.mode === 'hours') {
    ElMessage.warning('跨天请假仅支持全天')
    return
  }
  if (!leaveForm.reason?.trim()) {
    ElMessage.warning('请填写请假事由')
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
    ElMessage.success('请假已提交，等待主管审批')
    leaveVisible.value = false
    cellVisible.value = false
    await loadCalendar()
  } finally {
    saving.value = false
  }
}

async function withdrawLeave() {
  await ElMessageBox.confirm('确认撤回该请假申请？', '撤回请假', { type: 'warning' })
  await leaveApi.withdraw(cellLeave.value.id)
  ElMessage.success('已撤回')
  cellVisible.value = false
  await loadCalendar()
}

async function revokeLeave() {
  await ElMessageBox.confirm('销假后未完成任务将退回本人，确认继续？', '销假确认', { type: 'warning' })
  await leaveApi.revoke(cellLeave.value.id)
  ElMessage.success('已销假')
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
    ElMessage.warning('请选择班次')
    return
  }
  if (!adjustForm.from_user_id && adjustForm.action !== 'add') {
    adjustForm.from_user_id = cellData.value?.user?.id || ''
  }
  if (adjustForm.action !== 'add' && !adjustForm.from_user_id) {
    ElMessage.warning('请选择原值班人')
    return
  }
  if (adjustForm.action !== 'remove' && !adjustForm.to_user_id) {
    ElMessage.warning('请选择接替 / 加派人员')
    return
  }
  if (!adjustForm.reason?.trim()) {
    ElMessage.warning('请填写调整原因')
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
    ElMessage.success('当班已调整')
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
    ElMessage.warning('请填写节假日名称与日期')
    return
  }
  saving.value = true
  try {
    await scheduleApi.saveHoliday(payloadOf({ ...holidayForm, end_date: holidayForm.end_date || holidayForm.start_date }))
    ElMessage.success('节假日已保存')
    holidayFormVisible.value = false
    await loadHolidays()
    await loadCalendar()
  } finally {
    saving.value = false
  }
}

async function removeHoliday(row: any) {
  await ElMessageBox.confirm(`确认删除节假日「${row.name}」？`, '删除确认', { type: 'warning' })
  await scheduleApi.deleteHoliday(row.id)
  ElMessage.success('已删除')
  await loadHolidays()
  await loadCalendar()
}

onMounted(async () => {
  await loadCalendar()
})
</script>

<style scoped>
.sched-table :deep(td) {
  padding: 5px 4px;
}
.sched-table :deep(.name-col) {
  text-align: left;
}
.sched-table :deep(.cell) {
  align-items: center;
  text-align: center;
}
.sched-table :deep(.cell .shift-name) {
  justify-content: center;
}
.sched-table :deep(.sched-today) {
  background: #eff6ff;
}
.sched-table :deep(.sched-today .cell-header) {
  color: #1d4ed8;
}
/* 去除行 hover 高亮，只保留单元格 hover；今天列保持原有底色 */
.sched-table :deep(.el-table__body tr:hover > td.el-table__cell) {
  background-color: transparent;
}
.sched-table :deep(.el-table__body tr:hover > td.el-table__cell.sched-today) {
  background-color: #eff6ff;
}
/* 日期列光标统一为箭头指针（覆盖 .cell 的 hand 与 Element Plus 的 default） */
.sched-table :deep(.el-table__body td.el-table__cell:not(.name-col)) {
  cursor: default;
}
.sched-table :deep(.el-table__body td.el-table__cell:not(.name-col) .cell) {
  cursor: default;
}
/* 单元格 hover：加深底色并显示边框 */
.sched-table :deep(.cell:hover) {
  background: #e8eef6;
  border-color: #94a3b8;
}
.sched-table :deep(.cell.off:hover) {
  border-color: #94a3b8;
}
/* 单元格详情弹窗内的提示：多行显示时增加行距 */
.warn-line {
  line-height: 1.5;
}
</style>
