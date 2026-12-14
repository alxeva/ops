export default {
  // 标签页
  tabs: {
    users: '人员档案',
    teams: '班组与班次',
    dict: '数据字典',
    handover: '工作交接',
    sla: 'SLA 与数据'
  },
  // 通用词条
  team: '班组',
  shift: '班次',
  noTeam: '未分班组',
  role: '角色',
  effectiveDate: '生效日期',
  scope: '交接范围',
  // 人员档案
  users: {
    title: '人员档案',
    currentIdentity: '当前身份：',
    add: '新增人员',
    name: '姓名',
    empNo: '工号',
    email: '邮箱',
    phone: '手机',
    currentBadge: '当前',
    active: '在用',
    inactive: '停用',
    adminProtected: '管理员账号受保护',
    handoverButton: '工作交接',
    changePassword: '修改密码',
    empty: '暂无人员',
    foot: '工号与邮箱均可用于登录，默认密码 123456；停用人员无法登录、不会被排班，也不能被选为顶班人。人员离职、调岗或长期休假请使用「工作交接」，一次性转移在办任务、故障、项目、排班计划与改进项。'
  },
  // 班组
  teams: {
    title: '班组',
    add: '新增班组',
    memberCount: '人数',
    empty: '暂无班组',
    foot: '班组用于排班分组与报表按团队归集。'
  },
  // 班次定义
  shifts: {
    title: '班次定义',
    add: '新增班次',
    empty: '暂无班次',
    foot: '班次颜色用于排班表与报表标识；修改后已生成的任务实例不受影响。'
  },
  // 数据字典
  dict: {
    title: '数据字典配置',
    hint: '故障归类 / 归因结论 / 部署环境 / 故障等级由管理员统一维护，保存后相关表单、展示与统计即时生效',
    totalItems: '共 {total} 项字典',
    fixed: '固定枚举',
    add: '新增{title}',
    code: '代码',
    remarkCol: '说明 / 处置建议',
    opsBadge: '运维责任',
    empty: '暂无字典项',
    fallbackTitle: '字典',
    example: '例如：{example}',
    exampleAttribution: '变更回滚不彻底',
    exampleCategory: '存储与备份',
    exampleEnvironment: '生产',
    panel: {
      incident_category: '故障归类',
      attribution: '归因结论',
      environment: '部署环境',
      level: '故障等级'
    },
    foot: '字典按代码关联历史数据：已被引用的项不可删除，可修改名称（历史记录同步显示新名称）；代码创建后不可修改。故障等级为固定枚举（关联响应时限与 KPI 口径），仅支持改名与说明。部署环境用于项目、任务、故障与接入 Token 的环境归属。'
  },
  // 字典用途说明
  dictExplain: {
    attribution: '归因结论用于故障关单、重复故障分析与 KPI 运维责任统计。',
    incident_category: '故障归类用于故障登记、重复故障识别与知识库关联。',
    environment: '部署环境用于项目可部署环境，以及任务、故障与告警接入 Token 的环境归属。',
    level: '故障等级关联响应时限、报表与 KPI 口径，代码固定为 P1-P4，可调整展示名称。'
  },
  // 字典弹窗
  dictForm: {
    editTitle: '编辑{title}',
    addTitle: '新增{title}',
    codeHint: '代码用于关联历史数据，创建后不可修改。',
    opsCheck: '计入运维责任（影响归因统计与责任提醒）',
    savedHint: '新增项保存后在相关下拉框中立即可选。',
    remarkPlaceholderAttribution: '对应的改进方向或约束措施',
    remarkPlaceholderLevel: '响应时限与处理要求',
    remarkPlaceholderDefault: '典型场景或判断口径'
  },
  // 工作交接记录
  handoverList: {
    title: '工作交接记录',
    subtitle: '人员离职 / 调岗 / 长期休假',
    no: '编号',
    fromTo: '变动人员 → 接收人',
    operatorTime: '经办人 / 办理时间',
    disabledBadge: '原账号已停用',
    stat: '任务 {tasks} · 故障 {incidents} · 项目 {projects} · 排班 {plans} · 改进 {improvements}',
    empty: '暂无交接记录，人员变动时在人员档案点击「工作交接」',
    foot: '交接会一次性转移在办任务、未闭合故障、项目负责人、排班计划与改进项，并写入审计日志；排班从办理当日起由接收人承接，历史排班与已完成任务保持不变。'
  },
  // SLA
  sla: {
    title: 'SLA 时限',
    save: '保存 SLA',
    level: '级别',
    response: '响应时限（分钟）',
    resolve: '解决时限（分钟）',
    empty: '暂无 SLA 配置',
    foot: 'SLA 用于故障响应倒计时与超时统计，按故障级别设置响应与解决时限（分钟），修改后点击保存生效。'
  },
  // 数据与演示
  data: {
    title: '数据与演示',
    hint: '所有数据保存在服务端数据库中，刷新/重新打开页面不丢失。当前共 {tasks} 个任务实例、{incidents} 张故障单、{improvements} 个改进项、{audit} 条审计日志。'
  },
  // 人员弹窗
  userForm: {
    editTitle: '编辑人员 · {name}',
    emailLabel: '邮箱（可登录）',
    password: '初始密码',
    hintEdit: '如需修改密码，请使用列表中的「修改密码」；本人也可在右上角「改密」自助修改。',
    hintNew: '新增人员默认可立即登录（工号或邮箱 + 初始密码）。'
  },
  // 管理员修改他人密码
  passwordForm: {
    title: '修改密码 · {name}',
    newPassword: '新密码',
    confirmPassword: '确认新密码',
    passwordPlaceholder: '至少 6 位',
    hint: '修改立即生效，操作会写入审计日志；请通过安全方式将新密码告知本人。',
    required: '请输入新密码',
    minLength: '新密码至少 6 位',
    mismatch: '两次输入的新密码不一致',
    resetDefault: '恢复默认密码',
    resetTitle: '恢复默认密码',
    resetConfirm: '确定将 {name} 的密码恢复为默认密码 123456 吗？'
  },
  // 班组弹窗
  teamForm: {
    editTitle: '编辑班组 · {name}',
    name: '班组名称',
    namePlaceholder: '例如：运维三组',
    descPlaceholder: '负责的系统范围'
  },
  // 班次弹窗
  shiftForm: {
    editTitle: '编辑班次 · {name}',
    name: '班次名称',
    namePlaceholder: '例如：夜班',
    startTime: '开始时间',
    endTime: '结束时间',
    color: '颜色',
    hint: '班次时间跨零点时，结束时间可小于开始时间（例如 22:00 - 06:00）。'
  },
  // 工作交接弹窗
  handoverForm: {
    title: '工作交接 · {name}',
    warn: '工作交接用于人员离职、调岗、长期休假等人事变动：一次性移交在办任务、未闭合故障、负责项目、排班计划与改进项，并生成交接记录。日常班次交接或个人临时转办不属于此流程。',
    counts: '在办任务 {tasks} · 未闭合故障 {incidents} · 负责项目 {projects} · 排班计划 {plans} · 改进项 {improvements}',
    type: '变动类型',
    toUser: '接收人',
    toUserPlaceholder: '选择接收人',
    desc: '交接说明',
    descPlaceholder: '例如：{name} 因岗位调整调往其他团队，名下巡检任务、项目负责人与改进项移交，请接收人核对后继续跟进',
    disableCheck: '同时停用该人员账号（离职后不可登录、不再被排班）',
    alreadyDisabled: '该人员账号已停用。',
    effectHint: '办理后立即生效：任务负责人、故障处置人、项目负责人、排班计划与改进责任人同时变更，并写入审计日志。',
    noPendingWork: '当前没有在办工作，本次仅记录人事变动。',
    confirm: '确认交接',
    defaultToName: '接收人'
  },
  // 交接范围
  scopeLabel: {
    task: '在办任务',
    incident: '未闭合故障',
    project: '负责项目',
    schedule: '排班计划（今天起）',
    improvement: '改进项'
  },
  // 变动类型
  handoverType: {
    resign: '离职',
    transfer: '调岗',
    longleave: '长期休假',
    other: '其他人事变动',
    offboard: '离职'
  },
  // 消息提示
  msg: {
    empNoNameRequired: '工号与姓名不能为空',
    userSaved: '人员信息已保存',
    userDisabled: '账号已停用',
    userEnabled: '账号已启用',
    passwordChanged: '密码已修改',
    passwordResetDefault: '密码已恢复为默认密码',
    teamNameRequired: '班组名称不能为空',
    teamUpdated: '班组已更新',
    teamCreated: '班组已创建',
    deleted: '已删除',
    shiftNameRequired: '班次名称不能为空',
    shiftTimeRequired: '请选择起止时间',
    shiftSaved: '班次已保存',
    dictNameRequired: '名称不能为空',
    dictSaved: '字典已保存，相关下拉框已更新',
    slaMinutesInvalid: '响应与解决时限必须大于 0',
    slaSaved: 'SLA 配置已保存',
    noCandidate: '没有可接收工作的在职人员',
    pickToUser: '请选择接收人',
    sameUser: '交接双方不能相同',
    pickEffectiveDate: '请选择生效日期',
    fillDesc: '请填写交接说明',
    handoverDone: '交接完成：任务 {tasks}、故障 {incidents}、项目 {projects}、排班计划 {plans}、改进项 {improvements} → {name}'
  },
  // 确认对话框
  confirm: {
    disableTitle: '停用账号 · {name}',
    disableUser: '停用后该账号无法登录，其排班计划将自动截止到昨日，不再生成新任务，也不能被选为顶班人。在办任务、故障、项目与改进项不会自动转移，请先通过「工作交接」办理移交，避免工作无人负责。确认停用？',
    disableOk: '仍要停用',
    deleteTeamTitle: '删除班组',
    deleteTeam: '确定删除「{name}」吗？班组下仍有人员时无法删除。',
    deleteDictTitle: '删除{title}',
    deleteDict: '确定删除「{name}」吗？已被历史数据引用的字典项无法删除。'
  }
}
