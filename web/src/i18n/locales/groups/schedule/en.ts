export default {
  // 标签页
  tab: {
    calendar: 'Shift Calendar',
    plans: 'Shift Plans',
    holidays: 'Holiday Settings'
  },
  // 页面级提示与通用按钮
  currentWeek: 'Current week: {range}',
  readonlyHint: ' · Current role is read-only: view schedules and request your own leave',
  prevWeek: 'Previous week',
  nextWeek: 'Next week',
  newPlan: 'New Shift Plan',
  editPlan: 'Edit Shift Plan',
  requestLeave: 'Request Leave',
  changeHistory: 'Change History',
  adjustDuty: 'Adjust Duty',
  withdrawRequest: 'Withdraw Request',
  revoke: 'Revoke Leave',
  savePlan: 'Save Plan',
  submitRequest: 'Submit Request',
  confirmAdjust: 'Confirm Adjustment',
  remove: 'Remove',
  // 列与通用词条
  staffTeam: 'Staff / Team',
  staff: 'Staff',
  shift: 'Shift',
  repeat: 'Repeat',
  effectiveDate: 'Effective Dates',
  skip: 'Skip',
  planName: 'Plan Name',
  longTerm: 'Long-term',
  skipBoth: 'Holidays + weekends',
  skipHoliday: 'Holidays',
  skipWeekend: 'Weekends',
  skipNone: 'No skipping',
  manualAdjusted: 'Manual adjustment',
  leaveNoBackup: 'On leave · No cover',
  coverBy: 'Covered by {names}',
  separator: ', ',
  // 日历视图
  calendar: {
    projectionHint: 'Future days are projected from plans; today and past days show actual duty records',
    empty: 'No shifts scheduled this week. Create a shift plan first',
    legendClick: 'Click a cell: view shift details / request leave / adjust duty',
    legendCover: 'Cover: leave approved, duty tasks are carried out by the covering person',
    legendUnfilled: 'Unfilled: on leave with no cover, no tasks are generated',
    legendOff: 'Hatched: holiday or weekend without schedule'
  },
  // 排班计划
  plans: {
    syncHint: '{total} in total · Changes sync future schedules and current-day duty records; yesterday and before stay unchanged',
    readonlyBadge: 'Read-only · Only supervisors/admins can maintain plans',
    empty: 'No shift plans yet. Create one and the calendar will be generated automatically',
    ruleHint: 'Rules: future schedule = daily projection of all "enabled" plans over their effective ranges, plus manual swaps/cancellations/additions; today shows actual duty records synced with plan changes; yesterday and earlier are immutable actual records (the covering person is recorded on leave, marked unfilled when there is no cover).',
    memberCount: '{name} and others ({count} in total)'
  },
  // 节假日配置
  holidays: {
    countHint: '{total} in total · Shift plans with "Skip holidays" checked will not be scheduled on these dates',
    yearPlaceholder: 'Year',
    add: 'Add Holiday',
    empty: 'No holidays configured',
    footer: 'Saturdays and Sundays are always treated as holidays; for multi-day holidays, fill in the end date to skip the whole range.'
  },
  // 当班详情弹窗
  cell: {
    defaultTitle: 'Duty Details',
    team: 'Team',
    role: 'Role',
    approvedLeave: 'Approved leave: {range}',
    leaveReason: 'Leave reason: ',
    backupPerson: 'Cover for the day: ',
    backupPlaceholder: 'No cover assigned',
    backupAssigned: ', duty tasks have been reassigned by shift.',
    backupUnassigned: ', this shift is marked unfilled and no duty task will be generated.',
    pendingLeave: 'Leave request pending supervisor approval ({date}). The original schedule applies until approved.',
    sourcePlan: 'Source plan',
    sourceManual: 'Manual arrangement',
    sourcePlanText: 'Shift plan',
    dutyStatus: 'Duty status',
    coverNote: 'Cover note',
    coverDetailPrefix: 'Planned: {original}. Due to leave, on duty instead: ',
    coverDetailSuffix: '',
    manualDetail: 'Duty was forcibly adjusted by an admin/supervisor. See "Change History" in shift plans',
    coveredNoRecord: 'The shifts on this day were covered by someone else; no personal duty record.',
    noSchedule: 'No schedule for this day.',
    otherDateHint: 'To request leave on another date, switch to that week first and click your own schedule cell.'
  },
  // 排班计划表单
  planForm: {
    namePlaceholder: 'Auto-generated if left empty (staff + shift)',
    staff: 'Staff',
    staffPlaceholder: 'Select multiple people',
    platformTeam: 'Platform group',
    freqLabel: 'Repeat mode',
    freqWeekly: 'Fixed days weekly',
    freqDaily: 'Every day',
    weekdaysLabel: 'Weekly days',
    weekdayNames: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
    intervalLabel: 'Repeat interval',
    every: 'Every',
    unitWeek: 'week(s)',
    unitDay: 'day(s)',
    intervalHint: 'Anchored to the effective start date: schedule every 2 days, or every 2 weeks on the selected weekdays.',
    startDate: 'Effective from',
    endDate: 'Effective until',
    startDatePlaceholder: 'Start date',
    endDatePlaceholder: 'End date (optional)',
    skipLabel: 'Skip dates',
    skipHoliday: 'No shifts on public holidays',
    skipWeekend: 'No shifts on weekends',
    afterCreate: 'After creation',
    enableAfterCreate: 'Enable immediately after creation'
  },
  // 请假表单
  leaveForm: {
    title: 'Request Leave',
    applicant: 'Applicant',
    dateRange: 'Leave dates',
    mode: 'Leave type',
    fullDay: 'Full day',
    byHours: 'By hours',
    modeHint: 'Multi-day leave is full day only; hourly leave is limited to a single day.',
    timeRange: 'Leave hours',
    to: 'to',
    shift: 'Affected shift',
    reason: 'Leave reason',
    reasonPlaceholder: 'e.g. Family surgery; requesting one day off',
    alert: 'After submission it goes to the supervisor to-do list; once approved a covering person must be assigned and duty tasks are automatically reassigned to them.'
  },
  // 当班调整表单
  adjust: {
    historyHint: 'You are modifying a historical duty record. Admin-only and limited to the last 7 days; statistics and KPIs are recalculated immediately after saving.',
    currentHint: 'Changes sync the duty tasks, statistics and KPIs of the day immediately; completed tasks are not recalled.',
    actionLabel: 'Action',
    swap: 'Swap (replaced by someone else)',
    remove: 'Cancel duty',
    add: 'Temporary addition',
    emptyCellHint: 'No duty arrangement in this cell; only temporary addition is supported',
    originalShift: 'Original shift',
    addShift: 'Shift to add',
    toUser: 'New person on duty',
    reason: 'Adjustment reason',
    reasonPlaceholder: 'e.g. Temporary swap, leave without cover, priority change',
    footerHint: 'A swap replaces the original person and is kept as a "manual adjustment" record; after cancelling duty no task is generated for that shift; temporary additions fill vacancies or reinforce coverage.'
  },
  // 排班变更历史
  history: {
    title: 'Schedule Change History',
    hint: 'Keeps the latest 200 records of shift plans, holidays and duty adjustments; trace who changed which shift to what and when.',
    empty: 'No schedule change records',
    colOperator: 'Operator',
    colTarget: 'Target',
    colContent: 'Change',
    colReason: 'Reason / Note',
    type: {
      plan: 'Plan',
      duty: 'Duty adjustment',
      adjust: 'Duty adjustment',
      holiday: 'Holiday'
    }
  },
  // 节假日表单
  holidayForm: {
    editTitle: 'Edit Holiday',
    newTitle: 'Add Holiday',
    hint: 'Shift plans with "Skip holidays" checked will not be scheduled on these dates.',
    endDate: 'End date',
    endDatePlaceholder: 'End date (optional for a single day)',
    multiDayHint: 'For multi-day holidays, fill in the end date and the whole range will be skipped when scheduling.',
    name: 'Name',
    namePlaceholder: 'e.g. Spring Festival'
  },
  // 重复间隔文案
  freq: {
    daily: 'Every day',
    dailyN: 'Every {n} days',
    weekly: 'Weekly on {days}',
    weeklyN: 'Every {n} weeks on {days}'
  },
  // 确认对话框
  confirm: {
    deletePlan: 'Delete shift plan "{name}"? Historical duty records are not affected.',
    deleteHoliday: 'Delete holiday "{name}"?',
    withdraw: 'Withdraw this leave request?',
    revoke: 'After revocation, unfinished tasks will be returned to you. Continue?',
    deleteTitle: 'Confirm Deletion',
    withdrawTitle: 'Withdraw Leave',
    revokeTitle: 'Confirm Revocation'
  },
  // 消息提示
  msg: {
    fillPlanRequired: 'Please fill in staff, shift and effective start date',
    pickWeekday: 'Please select at least one weekday',
    intervalMin: 'Repeat interval must be at least 1',
    planSaved: 'Shift plan saved',
    planDisabled: 'Disabled',
    planEnabled: 'Enabled',
    pickLeaveRange: 'Please select the leave date range',
    pickLeaveShift: 'Please select the affected shift',
    multiDayFullOnly: 'Multi-day leave supports full day only',
    fillLeaveReason: 'Please fill in the leave reason',
    leaveSubmitted: 'Leave request submitted, waiting for supervisor approval',
    pickShift: 'Please select a shift',
    pickOriginalUser: 'Please select the original person on duty',
    pickTargetUser: 'Please select the replacement / added person',
    fillAdjustReason: 'Please fill in the adjustment reason',
    dutyAdjusted: 'Duty adjusted',
    fillHolidayRequired: 'Please fill in the holiday name and date',
    holidaySaved: 'Holiday saved',
    deleted: 'Deleted',
    withdrawn: 'Withdrawn',
    revoked: 'Leave revoked'
  }
}
