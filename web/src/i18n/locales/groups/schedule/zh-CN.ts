export default {
  // 标签页
  tab: {
    calendar: '排班日历',
    plans: '排班计划',
    holidays: '节假日配置'
  },
  // 页面级提示与通用按钮
  currentWeek: '当前周：{range}',
  readonlyHint: ' · 当前角色为只读，可查看排班并发起本人请假',
  prevWeek: '上一周',
  nextWeek: '下一周',
  newPlan: '新建排班计划',
  editPlan: '编辑排班计划',
  requestLeave: '发起请假',
  changeHistory: '变更历史',
  adjustDuty: '调整当班',
  withdrawRequest: '撤回申请',
  revoke: '销假',
  savePlan: '保存计划',
  submitRequest: '提交申请',
  confirmAdjust: '确认调整',
  remove: '移除',
  // 列与通用词条
  staffTeam: '人员 / 班组',
  staff: '人员',
  shift: '班次',
  repeat: '重复',
  effectiveDate: '生效日期',
  skip: '跳过',
  planName: '计划名称',
  longTerm: '长期',
  skipBoth: '节假日 + 周末',
  skipHoliday: '节假日',
  skipWeekend: '周末',
  skipNone: '不跳过',
  manualAdjusted: '手工调整',
  leaveNoBackup: '请假 · 无人顶班',
  coverBy: '顶班 {names}',
  separator: '、',
  // 日历视图
  calendar: {
    projectionHint: '未来按计划投影，今天及历史为实际当班记录',
    empty: '本周没有排班，请先新建排班计划',
    legendClick: '点击单元格：查看班次详情 / 发起请假 / 调整当班',
    legendCover: '顶班：请假已批准，当班任务由顶班人执行',
    legendUnfilled: '空缺：请假且无人顶班，任务不生成',
    legendOff: '斜纹：节假日或周末且无排班'
  },
  // 排班计划
  plans: {
    syncHint: '共 {total} 条 · 变更后同步未来排班与今天当班记录，昨天及以前不变',
    readonlyBadge: '只读 · 仅主管/管理员可维护计划',
    empty: '还没有排班计划，新建一条后日历会自动生成',
    ruleHint: '规则说明：未来排班 = 所有“启用中”计划按生效区间逐日投影，再叠加手工换班/取消/加派；今天展示实际当班记录并随计划变更同步，昨天及以前为不可变的历史实际记录（请假时记录顶班人，无人顶班记为空缺）。',
    memberCount: '{name} 等 {count} 人'
  },
  // 节假日配置
  holidays: {
    countHint: '共 {total} 条 · 勾选“节假日跳过”的排班计划不会排在这些日期',
    yearPlaceholder: '年份',
    add: '新增节假日',
    empty: '尚未配置节假日',
    footer: '周六周日始终视为节假日；多日假期可填写结束日期，按区间整体跳过。'
  },
  // 当班详情弹窗
  cell: {
    defaultTitle: '当班详情',
    team: '班组',
    role: '角色',
    approvedLeave: '已批准请假：{range}',
    leaveReason: '请假事由：',
    backupPerson: '当日顶班人：',
    backupPlaceholder: '未指派顶班人',
    backupAssigned: '，当班任务已按班次改派。',
    backupUnassigned: '，该班次记为空缺且不生成当班任务。',
    pendingLeave: '请假申请待主管审批中（{date}）。审批前仍按原排班执行。',
    sourcePlan: '来源计划',
    sourceManual: '手工安排',
    sourcePlanText: '排班计划',
    dutyStatus: '当班状态',
    coverNote: '顶班说明',
    coverDetailPrefix: '原计划 {original} 当班，因请假由',
    coverDetailSuffix: '顶班',
    manualDetail: '管理员/主管已强行调整当班，详见排班计划「变更历史」',
    coveredNoRecord: '当日班次已由顶班人执行，无本人实际当班记录。',
    noSchedule: '当天没有排班。',
    otherDateHint: '想在别的日期请假？先切换到对应周，再点击自己的排班单元格。'
  },
  // 排班计划表单
  planForm: {
    namePlaceholder: '留空自动生成（人员 + 班次）',
    staff: '排班人员',
    staffPlaceholder: '可多选人员',
    platformTeam: '平台组',
    freqLabel: '重复方式',
    freqWeekly: '每周固定几天',
    freqDaily: '每天',
    weekdaysLabel: '每周排班日',
    weekdayNames: ['周一', '周二', '周三', '周四', '周五', '周六', '周日'],
    intervalLabel: '重复间隔',
    every: '每',
    unitWeek: '周',
    unitDay: '天',
    intervalHint: '以生效开始日期为锚点：每 2 天排一次，或每 2 周在选中的星期排一次。',
    startDate: '生效开始',
    endDate: '生效结束',
    startDatePlaceholder: '开始日期',
    endDatePlaceholder: '结束日期（可空）',
    skipLabel: '跳过日期',
    skipHoliday: '法定节假日不排班',
    skipWeekend: '周末不排班',
    afterCreate: '创建后',
    enableAfterCreate: '创建后立即启用'
  },
  // 请假表单
  leaveForm: {
    title: '发起请假申请',
    applicant: '请假人',
    dateRange: '请假日期',
    mode: '请假方式',
    fullDay: '全天',
    byHours: '按小时',
    modeHint: '跨天请假仅支持全天；按小时请假仅限单日。',
    timeRange: '请假时段',
    to: '至',
    shift: '涉及班次',
    reason: '请假事由',
    reasonPlaceholder: '例如：家属手术需要陪护，申请调休一天',
    alert: '提交后进入主管待办；审批通过后必须指定顶班人，当班任务自动改派给顶班人。'
  },
  // 当班调整表单
  adjust: {
    historyHint: '正在修改历史当班记录，仅管理员可操作且限近 7 天；保存后统计与 KPI 立即按新记录重算。',
    currentHint: '调整后立即同步当天当班任务、统计与 KPI；已完成任务不回收。',
    actionLabel: '调整方式',
    swap: '换班（由他人接替）',
    remove: '取消当班',
    add: '临时加派',
    emptyCellHint: '该单元格暂无当班安排，仅支持临时加派',
    originalShift: '原当班班次',
    addShift: '加派班次',
    toUser: '调整后人员',
    reason: '调整原因',
    reasonPlaceholder: '如：临时换班、请假未安排顶班、保障重点变更',
    footerHint: '换班会替换原当班人并保留为“手工调整”记录；取消当班后该班次不再生成任务；临时加派用于补充空缺或加强值守。'
  },
  // 排班变更历史
  history: {
    title: '排班变更历史',
    hint: '记录最近 200 条排班计划、节假日与当班调整；用于回溯“谁在什么时候把哪个班次改成了什么”。',
    empty: '暂无排班变更记录',
    colOperator: '操作人',
    colTarget: '对象',
    colContent: '变更内容',
    colReason: '原因 / 说明',
    type: {
      plan: '计划',
      duty: '当班调整',
      adjust: '当班调整',
      holiday: '节假日'
    }
  },
  // 节假日表单
  holidayForm: {
    editTitle: '编辑节假日',
    newTitle: '新增节假日',
    hint: '勾选“节假日跳过”的排班计划不会排在这些日期。',
    endDate: '结束日期',
    endDatePlaceholder: '结束日期（单日可不填）',
    multiDayHint: '多日假期填写结束日期，排班时按整个区间跳过。',
    name: '名称',
    namePlaceholder: '如：春节'
  },
  // 重复间隔文案
  freq: {
    daily: '每天',
    dailyN: '每 {n} 天',
    weekly: '每周 {days}',
    weeklyN: '每 {n} 周 {days}'
  },
  // 确认对话框
  confirm: {
    deletePlan: '确认删除排班计划「{name}」？历史当班记录不受影响。',
    deleteHoliday: '确认删除节假日「{name}」？',
    withdraw: '确认撤回该请假申请？',
    revoke: '销假后未完成任务将退回本人，确认继续？',
    deleteTitle: '删除确认',
    withdrawTitle: '撤回请假',
    revokeTitle: '销假确认'
  },
  // 消息提示
  msg: {
    fillPlanRequired: '请填写排班人员、班次与生效开始日期',
    pickWeekday: '请至少选择一个排班星期',
    intervalMin: '重复间隔至少为 1',
    planSaved: '排班计划已保存',
    planDisabled: '已停用',
    planEnabled: '已启用',
    pickLeaveRange: '请选择请假日期区间',
    pickLeaveShift: '请选择涉及班次',
    multiDayFullOnly: '跨天请假仅支持全天',
    fillLeaveReason: '请填写请假事由',
    leaveSubmitted: '请假已提交，等待主管审批',
    pickShift: '请选择班次',
    pickOriginalUser: '请选择原值班人',
    pickTargetUser: '请选择接替 / 加派人员',
    fillAdjustReason: '请填写调整原因',
    dutyAdjusted: '当班已调整',
    fillHolidayRequired: '请填写节假日名称与日期',
    holidaySaved: '节假日已保存',
    deleted: '已删除',
    withdrawn: '已撤回',
    revoked: '已销假'
  }
}
