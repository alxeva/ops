export default {
  // 标签页
  tabs: {
    users: 'User Profiles',
    teams: 'Teams & Shifts',
    dict: 'Data Dictionary',
    handover: 'Handover',
    sla: 'SLA & Data'
  },
  // 通用词条
  team: 'Team',
  shift: 'Shift',
  noTeam: 'No Team',
  role: 'Role',
  effectiveDate: 'Effective Date',
  scope: 'Handover Scope',
  // 人员档案
  users: {
    title: 'User Profiles',
    currentIdentity: 'Current identity: ',
    add: 'Add User',
    name: 'Name',
    empNo: 'Employee No.',
    email: 'Email',
    phone: 'Phone',
    currentBadge: 'You',
    active: 'Active',
    inactive: 'Disabled',
    adminProtected: 'Admin account is protected',
    handoverButton: 'Handover',
    changePassword: 'Change Password',
    empty: 'No users yet',
    foot: 'Both employee No. and email can be used to log in; the default password is 123456. Disabled users cannot log in, will not be scheduled, and cannot be selected as cover. For resignation, transfer or long leave, use "Handover" to transfer ongoing tasks, incidents, projects, schedule plans and improvements in one go.'
  },
  // 班组
  teams: {
    title: 'Teams',
    add: 'Add Team',
    memberCount: 'Members',
    empty: 'No teams yet',
    foot: 'Teams are used for scheduling groups and per-team report aggregation.'
  },
  // 班次定义
  shifts: {
    title: 'Shift Definitions',
    add: 'Add Shift',
    empty: 'No shifts yet',
    foot: 'Shift colors identify entries on the schedule and in reports; existing task instances are not affected after modification.'
  },
  // 数据字典
  dict: {
    title: 'Data Dictionary Configuration',
    hint: 'Incident category / attribution / deployment environment / incident level are maintained by administrators; related forms, display and statistics take effect immediately after saving',
    totalItems: '{total} dictionary items in total',
    fixed: 'Fixed enum',
    add: 'Add {title}',
    code: 'Code',
    remarkCol: 'Description / Suggestion',
    opsBadge: 'Ops Responsibility',
    empty: 'No dictionary items',
    fallbackTitle: 'Dictionary',
    example: 'e.g. {example}',
    exampleAttribution: 'Incomplete change rollback',
    exampleCategory: 'Storage & backup',
    exampleEnvironment: 'Production',
    panel: {
      incident_category: 'Incident Category',
      attribution: 'Attribution',
      environment: 'Deployment Environment',
      level: 'Incident Level'
    },
    foot: 'Dictionary items are linked to historical data by code: referenced items cannot be deleted; names can be changed (historical records will show the new name); codes cannot be modified after creation. Incident level is a fixed enum (linked to response time limits and KPI definitions) and only supports renaming and description. Deployment environment defines the environment ownership of projects, tasks, incidents and access tokens.'
  },
  // 字典用途说明
  dictExplain: {
    attribution: 'Attribution conclusions are used for incident closure, repeat incident analysis and KPI ops-responsibility statistics.',
    incident_category: 'Incident categories are used for incident registration, repeat incident identification and knowledge base linking.',
    environment: 'Deployment environments are used for deployable environments of projects, and for the environment ownership of tasks, incidents and alert access tokens.',
    level: 'Incident levels are linked to response time limits, reports and KPI definitions; codes are fixed as P1-P4 while display names can be adjusted.'
  },
  // 字典弹窗
  dictForm: {
    editTitle: 'Edit {title}',
    addTitle: 'Add {title}',
    codeHint: 'Codes link to historical data and cannot be modified after creation.',
    opsCheck: 'Count as ops responsibility (affects attribution statistics and responsibility reminders)',
    savedHint: 'New items become available in related dropdowns immediately after saving.',
    remarkPlaceholderAttribution: 'Corresponding improvement direction or constraints',
    remarkPlaceholderLevel: 'Response time limit and handling requirements',
    remarkPlaceholderDefault: 'Typical scenario or criteria'
  },
  // 工作交接记录
  handoverList: {
    title: 'Handover Records',
    subtitle: 'Resignation / transfer / long leave',
    no: 'No.',
    fromTo: 'From → To',
    operatorTime: 'Operator / Processed at',
    disabledBadge: 'Original account disabled',
    stat: 'Tasks {tasks} · Incidents {incidents} · Projects {projects} · Plans {plans} · Improvements {improvements}',
    empty: 'No handover records yet; click "Handover" in User Profiles when personnel changes',
    foot: 'A handover transfers ongoing tasks, unclosed incidents, project owners, schedule plans and improvements in one go and writes audit logs; scheduling is taken over by the receiver from the processing date, while historical schedules and completed tasks remain unchanged.'
  },
  // SLA
  sla: {
    title: 'SLA Time Limits',
    save: 'Save SLA',
    level: 'Level',
    response: 'Response limit (minutes)',
    resolve: 'Resolve limit (minutes)',
    empty: 'No SLA configuration',
    foot: 'SLA is used for incident response countdown and timeout statistics. Set response and resolve limits (minutes) by incident level, then click save to take effect.'
  },
  // 数据与演示
  data: {
    title: 'Data & Demo',
    hint: 'All data is stored in the server database and will not be lost after refreshing or reopening the page. Currently {tasks} task instances, {incidents} incidents, {improvements} improvements and {audit} audit logs in total.'
  },
  // 人员弹窗
  userForm: {
    editTitle: 'Edit User · {name}',
    emailLabel: 'Email (for login)',
    password: 'Initial Password',
    hintEdit: 'To change the password, use "Change Password" in the list; users can also change it via the top-right menu.',
    hintNew: 'New users can log in immediately (employee No. or email + initial password).'
  },
  passwordForm: {
    title: 'Change Password · {name}',
    newPassword: 'New Password',
    confirmPassword: 'Confirm New Password',
    passwordPlaceholder: 'At least 6 characters',
    hint: 'The change takes effect immediately and is recorded in the audit log. Share the new password securely.',
    required: 'Please enter a new password',
    minLength: 'Password must be at least 6 characters',
    mismatch: 'The two passwords do not match',
    resetDefault: 'Reset to Default',
    resetTitle: 'Reset to Default Password',
    resetConfirm: 'Restore the password for {name} to the default 123456?'
  },
  // 班组弹窗
  teamForm: {
    editTitle: 'Edit Team · {name}',
    name: 'Team Name',
    namePlaceholder: 'e.g. Ops Team 3',
    descPlaceholder: 'Scope of systems in charge'
  },
  // 班次弹窗
  shiftForm: {
    editTitle: 'Edit Shift · {name}',
    name: 'Shift Name',
    namePlaceholder: 'e.g. Night Shift',
    startTime: 'Start Time',
    endTime: 'End Time',
    color: 'Color',
    hint: 'For shifts crossing midnight, the end time can be earlier than the start time (e.g. 22:00 - 06:00).'
  },
  // 工作交接弹窗
  handoverForm: {
    title: 'Handover · {name}',
    warn: 'Handover is used for personnel changes such as resignation, transfer or long leave: it transfers ongoing tasks, unclosed incidents, owned projects, schedule plans and improvements in one go and generates a handover record. Daily shift handover or temporary personal reassignment does not apply to this process.',
    counts: 'Ongoing tasks {tasks} · Unclosed incidents {incidents} · Owned projects {projects} · Schedule plans {plans} · Improvements {improvements}',
    type: 'Change Type',
    toUser: 'Receiver',
    toUserPlaceholder: 'Select receiver',
    desc: 'Handover Notes',
    descPlaceholder: 'e.g. {name} is transferred to another team due to a role adjustment; inspection tasks, project ownership and improvements are handed over. Please verify and continue to follow up after receiving',
    disableCheck: 'Also disable this account (cannot log in or be scheduled after resignation)',
    alreadyDisabled: 'This account is already disabled.',
    effectHint: 'Takes effect immediately: task owners, incident handlers, project owners, schedule plans and improvement owners are all changed, and audit logs are written.',
    noPendingWork: 'No ongoing work at the moment; this will only record the personnel change.',
    confirm: 'Confirm Handover',
    defaultToName: 'Receiver'
  },
  // 交接范围
  scopeLabel: {
    task: 'Ongoing Tasks',
    incident: 'Unclosed Incidents',
    project: 'Owned Projects',
    schedule: 'Schedule Plans (from today)',
    improvement: 'Improvements'
  },
  // 变动类型
  handoverType: {
    resign: 'Resignation',
    transfer: 'Transfer',
    longleave: 'Long Leave',
    other: 'Other Personnel Change',
    offboard: 'Resignation'
  },
  // 消息提示
  msg: {
    empNoNameRequired: 'Employee No. and name are required',
    userSaved: 'User information saved',
    userDisabled: 'Account disabled',
    userEnabled: 'Account enabled',
    passwordChanged: 'Password changed',
    passwordResetDefault: 'Password restored to the default',
    teamNameRequired: 'Team name is required',
    teamUpdated: 'Team updated',
    teamCreated: 'Team created',
    deleted: 'Deleted',
    shiftNameRequired: 'Shift name is required',
    shiftTimeRequired: 'Please select start and end time',
    shiftSaved: 'Shift saved',
    dictNameRequired: 'Name is required',
    dictSaved: 'Dictionary saved; related dropdowns updated',
    slaMinutesInvalid: 'Response and resolve limits must be greater than 0',
    slaSaved: 'SLA configuration saved',
    noCandidate: 'No active user available to receive the work',
    pickToUser: 'Please select a receiver',
    sameUser: 'Sender and receiver cannot be the same',
    pickEffectiveDate: 'Please select the effective date',
    fillDesc: 'Please fill in the handover notes',
    handoverDone: 'Handover completed: tasks {tasks}, incidents {incidents}, projects {projects}, schedule plans {plans}, improvements {improvements} → {name}'
  },
  // 确认对话框
  confirm: {
    disableTitle: 'Disable Account · {name}',
    disableUser: 'After being disabled, this account cannot log in; its schedule plans will automatically end yesterday, no new tasks will be generated, and it cannot be selected as cover. Ongoing tasks, incidents, projects and improvements will not be transferred automatically — please complete a "Handover" first to avoid unattended work. Confirm disabling?',
    disableOk: 'Disable Anyway',
    deleteTeamTitle: 'Delete Team',
    deleteTeam: 'Delete team "{name}"? Teams with members cannot be deleted.',
    deleteDictTitle: 'Delete {title}',
    deleteDict: 'Delete "{name}"? Dictionary items referenced by historical data cannot be deleted.'
  }
}
