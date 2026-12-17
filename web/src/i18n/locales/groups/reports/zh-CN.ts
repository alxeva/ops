export default {
  // 页签与通用操作
  tabStaff: '按人员',
  tabProject: '按项目',
  tabTime: '按时间',
  tabTrend: '走势',
  printExportPdf: '打印 / 导出 PDF',
  report: '报表',

  // 筛选
  staff: '人员',
  allStaff: '全部人员',
  allStaffAvg: '全部人员（平均）',
  allStaffShort: '全员',
  project: '项目',
  allProjects: '全部项目',
  projectColon: '项目：{name}',
  scopeColon: '范围：{scope}',
  period: '周期',
  timeRange: '时间范围',
  granularity: '粒度',
  gMonth: '月',
  gQuarter: '季度',
  gYear: '年',
  periodsCount: '周期数',
  last6Periods: '近 6 期',
  last12Periods: '近 12 期',
  range7: '近 7 天',
  range30: '近 30 天',
  range90: '近 90 天',
  rangeMonth: '本月',
  rangeQuarter: '本季度',
  rangeYear: '本年',
  byMonth: '按月',
  byQuarter: '按季度',
  byYear: '按年',
  ptMonth: '月度',
  ptQuarter: '季度',
  ptYear: '年度',

  // 维度与标题
  dimStaff: '人员',
  dimProject: '项目',
  dimPeriod: '周期',
  titleStaff: '按人员报表',
  titleProject: '按项目报表',
  titleTime: '按时间报表',

  // 结算概况
  recalcBadge: '增量重算 · 每日对账',
  settledPrefix: '已结算',
  settledSuffix: '天',
  latestPrefix: '最新',
  latestSettledPrefix: '最新结算',
  caliberVersion: '口径版本',
  recalcNote: '历史数据修正后秒级重算，每日再全窗对账',

  // 区间与提示
  rangeHint: '统计区间：{from} ~ {to}（{label}）；明细表实时计算，走势与历史区间取统计结果。',
  trendRangeHint: '走势展示截至昨日的结算结果（增量重算 + 每日对账），人员与项目筛选同样生效；历史数据修正后自动重算。',
  realtimeNote: '明细实时计算；走势与历史区间读取定时统计结果',
  trendHint: '走势直接读取已结算的日统计表，不再实时聚合；任务、当班、请假、故障、改进任一项数据被修正，对应日期的统计会自动重算并更新曲线。',
  settlementNote: '结算方式：写操作在同一事务内登记受影响日期，提交后秒级增量重算，每日再以 120 天窗口全量对账兜底；任务、当班、请假、故障、改进变化都会触发对应日期重算，走势与历史报表读取结算结果，保证口径一致、可回溯。',

  // 走势卡片
  rateTrendTitle: '完成率与出勤率走势',
  incidentTrendTitle: '故障与漏检走势',
  last30Sub: '近 30 天 · 截至昨日',
  unitPercent: '单位：%',
  unitCount: '单位：单 / 项',

  // 报表表格
  noStatData: '所选区间暂无统计数据',
  total: '合计',
  dutyDetail: '出勤率 {rate} · 请假 {leave} · 顶班 {backup} · 空缺 {vacancy}',

  // 表格列头
  col: {
    missed: '检查项漏检',
    incidents: '故障数（P1/P2/P3/P4）',
    avgResponse: '平均响应',
    avgResolve: '平均处置',
    duty: '应到 / 实到（请假 · 顶班 · 空缺）',
    impRate: '改进项完成率',
    metric: '指标',
    rule: '计算口径',
    process: '当前筛选下的计算过程',
    rank: '排名',
    person: '人员',
    bonus: '贡献加分',
    totalScore: '综合得分',
    source: '取数来源与算法',
    rawData: '原始数据',
    score: '指标得分',
    weight: '权重',
    weighted: '加权分'
  },

  // 口径说明
  caliberTitle: '口径说明',
  caliberSubtitle: '每个数字怎么算出来的',
  caliberName: {
    missed: '检查项漏检数',
    incident: '故障数量与等级分布',
    avgResponse: '平均响应时长',
    avgResolve: '平均处置时长',
    duty: '实际出勤（应到 / 实到）'
  },
  rule: {
    taskRate: '已完成任务数 ÷ 应完成任务数。任务日期不晚于今天才算“应完成”，未来日期的任务不计入分母。',
    missed: '统计区间内任务日期已到期、但检查项仍未勾选的数量（跨模板汇总，含计划任务）。',
    incident: '按故障单“登记时间”落在区间内计数；等级取登记时填写的 P1-P4。登记人用于人员维度归属。',
    avgResponse: '第一条非“登记”时间线记录的时间 − 登记时间，取平均。无任何跟进记录的故障不计入平均，但计入响应达标率的分母。',
    avgResolve: '关闭时间 − 登记时间，仅统计已关闭故障。',
    duty: '应到 = 截至今天的计划班次（含管理员手工换班/取消/加派）；实到 = 实际当班记录（含顶班与加派，请假空缺不计）；出勤率 = 实到 ÷ 应到，上限 100%。请假、顶班、空缺为对照项。项目维度不适用，显示“—”。',
    impRate: '状态为“已验证”或“已关闭”的改进项 ÷ 区间内创建的改进项。'
  },
  caliberIncidentProcess: '{total} 单（P1 {p1} / P2 {p2} / P3 {p3} / P4 {p4}）',
  caliberDutyProcess: '应到 {expected} 班次 / 实到 {actual} 班次 / 请假 {leave} / 顶班 {backup} / 空缺 {vacancy}，出勤率 {rate}',

  // 指标名
  metric: {
    taskRate: '任务完成率',
    missRate: '巡检漏检',
    responseRate: '响应达标率',
    responseRateFull: '故障响应达标率',
    improvementRate: '改进完成率',
    attendanceRate: '实际出勤率',
    contributionBonus: '贡献加分'
  },

  // 单位
  unitItem: '项',
  minutes: '{v} 分钟',

  // KPI 权重配置
  weightConfigTitle: '指标权重配置',
  weightSum: '权重合计 {sum}',
  adjustWeights: '调整权重',
  managerOnly: '仅主管/管理员可调整',
  weightHint: '前 5 项指标权重（任务完成率、巡检漏检、故障响应达标率、改进完成率、实际出勤率）合计必须等于 100；贡献加分单独设置百分比系数（0-100，100 = 1.00 倍），不计入该合计。权重由具备管理权限的角色在弹窗中统一调整并保存，普通值班员只读；保存后人员 KPI 与表头权重同步生效。',
  formulaFoot: '综合得分 = Σ（指标得分 × 权重）÷ Σ 参与计算的权重 + 贡献加分 × 贡献加分系数（系数 ÷ 100）；权重只是相对系数，5 项指标权重合计必须等于 100；某指标无数据（如无排班）时该指标不参与，权重自动归一化。贡献加分系数默认 100（即 1.00 倍）：首次发布知识 +2/篇、人工新建且未取消任务 +1/条、人工或巡检转故障登记 +1/条、改进采纳 +2/项，四类每周期分别最多 +10 分。多人当班按「共担 + 加权」计：任务与故障由全部当班人共同承担，实际完成/首次跟进人的完成量 ×1.2，其他当班人 ×0.8，单人当班不乘系数；单项完成率可能高于 100% 或低于 100%，综合得分不封顶。',

  // KPI 走势
  kpiTrendTitle: 'KPI 走势',
  trendPeriodsLabel: '最近 {n} 期 · {scope}',
  pendingRanges: '后台任务待补跑 {n}',
  jobsOk: '后台任务正常',
  trendStaffHint: '按人员筛选后展示该人员各期得分与关键率；选择“全部人员”则为团队平均',
  noTrendData: '暂无走势数据',
  trendFoot: '每个周期由后台任务结算并持久化，原始数据修正后秒级重算、每日全窗对账；曲线用于观察得分与关键率的长期变化，不受页面实时重算影响。',

  // KPI 表格
  staffKpiTitle: '{period} 人员 KPI',
  scheduledStat: '定时统计',
  sortHint: '按综合得分排序 · 点击行查看计分明细',
  noKpiData: '当前周期暂无考核数据',
  weightOf: '权重 {w}',
  bonusSub: '四类分别封顶 +10',
  contributionShort: '知识 {knowledge} · 任务 {task} · 故障 {incident} · 改进 {improvement}',
  dataSourceFoot: '数据来源：任务实例与创建人（任务中心）、故障登记人及来源（故障管理）、知识首次发布版本与作者（知识库）、改进审核记录（改进计划）、首次跟进时间、实际当班记录与计划投影。历史周期读取定时结算结果，原始数据修正后对应周期自动重算。',
  sourceTitle: '指标取数来源',

  // 权重来源说明
  src: {
    taskRate: '当班共担：每人的应完成任务数 = 当日全部到期任务；完成量加权（实际完成人 ×1.2、其他当班人 ×0.8、单人 ×1.0）；完成率 = 加权完成量 ÷ 应完成数，可超 100%',
    missRate: '统计区间内到期未完成的任务计入当日全部当班人；计分 = 100 - 漏检数 × 10，下限 0',
    responseRate: '故障责任人全员计入分母；达标 = 首次跟进时间 - 登记时间 ≤ 等级阈值（P1 15min / P2 30min / P3 60min / P4 120min）；达标量加权（首次跟进人 ×1.2、其他责任人 ×0.8、单人 ×1.0），未跟进计为不达标',
    improvementRate: '状态为“已验证”或“已关闭”的改进项 ÷ 区间内创建的改进项',
    attendanceRate: '实到 ÷ 应到：应到 = 当班记录中的计划班次数（含手工调整；请假未顶班照计应到）；实到 = 当天有签到记录的班次数（登录操作自动签到，也可手动签到；含顶班与加派）。签到功能上线前的历史日期按当班记录计实到',
    bonus: '合并为贡献加分，按「贡献加分权重」系数计入综合得分：首次发布知识 +2/篇、人工新建未取消任务 +1/条、人工或巡检转故障登记 +1/条、改进采纳 +2/项；四类每周期分别最多 10 分，按作者/创建人/登记人/提交人归属。',
    bonusWeight: '贡献加分的百分比系数，默认 100（即 1.00 倍）；贡献加分 = 四类原始加分合计 × 该系数 ÷ 100，设为 0 表示不计贡献加分'
  },

  // 权重弹窗
  weightDialogTitle: '调整 KPI 指标权重',
  weightDialogHint: '5 项指标权重合计必须等于 100；贡献加分系数可自由设置（0-100），不计入合计；调整仅作用于草稿，点击「保存权重」后才生效，取消不改变当前得分。',
  normalizeHint: '5 项指标权重合计必须等于 100；无数据指标不参与，权重自动归一化；贡献加分系数独立设置（0-100），不计入合计',
  resetDefaults: '恢复默认',
  saveWeights: '保存权重',
  weightInvalid: '5 项指标权重合计必须等于 100，且各项为 0-100 的整数；贡献加分系数须为 0-100 的整数',
  weightsSaved: '权重已保存，KPI 统计与表头同步更新',

  // 计分明细
  detailTitle: 'KPI 计分明细 · {name}',
  detailScoreLine: '综合得分（{period}）：加权基础分 {base} + 贡献加分 {bonus}',
  detailFormulaHead: '综合得分 = Σ（指标得分 × 权重）÷ Σ参与权重 + 贡献加分 × 贡献加分系数（÷ 100）。参与权重合计 {used}，加权基础分 = ',
  detailFormulaTail: '÷ {used} = {base}，再加贡献加分 {bonusRaw} × {bonusWeight} = {bonus} → ',
  detailFormulaEnd: '。',
  sharedWeightHint: '多人当班共担加权：任务与故障由全部当班人共同承担，实际完成/首次跟进人完成量 ×1.2、其他当班人 ×0.8、单人当班 ×1.0；完成量加权后单项率可超 100%，综合得分不封顶。贡献加分按实际行为人归属：知识归作者、任务归创建人、故障归登记人、改进采纳归提交人，与是否由本人负责执行或推进无关。',
  checkEntryHint: '核对入口：任务中心按创建人核对人工登记、故障管理按登记人与来源核对、知识库按作者核对首次发布版本、改进计划按提交人与审核日期核对；排班与请假在排班管理核对。',
  raw: {
    taskRate: '加权完成 {done} ÷ 应完成 {due} 个到期任务（实际完成人 ×1.2 / 其他当班人 ×0.8）',
    missRate: '漏检 {n} 项，计分 100 - {n}×10',
    responseRate: '加权达标 {ok} 单 ÷ 责任故障 {n} 单（首次跟进人 ×1.2 / 其他责任人 ×0.8；P1≤15min / P2≤30min / P3≤60min / P4≤120min）',
    improvementRate: '完成 {done} ÷ 改进项 {total} 个',
    attendanceRate: '应到 {expected} 班次，实到 {actual} 班次（实到以签到记录为准）',
    contributionBonus: '知识 {knowledge} 篇 ×2 = {knowledgeScore} 分；任务登记 {task} 条 ×1 = {taskScore} 分；故障登记 {incident} 条 ×1 = {incidentScore} 分；改进采纳 {improvement} 项 ×2 = {improvementScore} 分。各类分别封顶 10 分，合计为本条贡献加分。'
  },

  // 图表
  chartIncidents: '故障数',
  chartMissed: '漏检项',
  chartAvgScore: '平均综合得分',
  chartAvgBonus: '平均贡献加分',

  // 其他
  allProjectAvg: '全项目平均',
  ungrouped: '未分组',
  periodMonth: '{year} 年 {month} 月',
  periodQuarter: '{year} 年 Q{q} 季度',
  periodYear: '{year} 年'
}
