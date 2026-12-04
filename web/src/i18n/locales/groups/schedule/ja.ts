export default {
  // 标签页
  tab: {
    calendar: 'シフトカレンダー',
    plans: 'シフトプラン',
    holidays: '休日設定'
  },
  // 页面级提示与通用按钮
  currentWeek: '現在の週：{range}',
  readonlyHint: ' · 現在のロールは閲覧のみです。シフトの閲覧と自身の休暇申請が可能です',
  prevWeek: '前の週',
  nextWeek: '次の週',
  newPlan: 'シフトプランを新規作成',
  editPlan: 'シフトプランを編集',
  requestLeave: '休暇を申請',
  changeHistory: '変更履歴',
  adjustDuty: '当番調整',
  withdrawRequest: '申請を取り下げ',
  revoke: '休暇取消',
  savePlan: 'プランを保存',
  submitRequest: '申請を提出',
  confirmAdjust: '調整を確定',
  remove: '削除',
  // 列与通用词条
  staffTeam: 'メンバー / 班',
  staff: 'メンバー',
  shift: 'シフト',
  repeat: '繰り返し',
  effectiveDate: '適用期間',
  skip: 'スキップ',
  planName: 'プラン名',
  longTerm: '長期',
  skipBoth: '休日 + 週末',
  skipHoliday: '休日',
  skipWeekend: '週末',
  skipNone: 'スキップなし',
  manualAdjusted: '手動調整',
  leaveNoBackup: '休暇 · 代勤なし',
  coverBy: '代勤 {names}',
  separator: '、',
  // 日历视图
  calendar: {
    projectionHint: '未来はプランに基づいて投影され、今日以前は実際の当番記録です',
    empty: '今週のシフトはありません。先にシフトプランを作成してください',
    legendClick: 'セルをクリック：シフト詳細の表示 / 休暇申請 / 当番調整',
    legendCover: '代勤：休暇が承認され、当番タスクは代勤者が実行します',
    legendUnfilled: '欠員：休暇中かつ代勤者なし。タスクは生成されません',
    legendOff: '斜線：休日または週末でシフトなし'
  },
  // 排班计划
  plans: {
    syncHint: '合計 {total} 件 · 変更後は未来のシフトと今日の当番記録に同期し、昨日以前は変わりません',
    readonlyBadge: '閲覧のみ · プランの管理はスーパーバイザー/管理者のみです',
    empty: 'シフトプランがまだありません。作成するとカレンダーが自動生成されます',
    ruleHint: 'ルール説明：未来のシフト = 「有効」のプランを適用期間に沿って日ごとに投影し、手動の交代/取消/追加を上書き；今日は実際の当番記録を表示しプラン変更に同期し、昨日以前は変更不可の実際の記録です（休暇時は代勤者を記録、代勤なしは欠員）。',
    memberCount: '{name} ほか {count} 名'
  },
  // 节假日配置
  holidays: {
    countHint: '合計 {total} 件 · 「休日スキップ」をチェックしたシフトプランはこれらの日に配置されません',
    yearPlaceholder: '年',
    add: '休日を追加',
    empty: '休日が未設定です',
    footer: '土日は常に休日として扱われます。複数日の休暇は終了日を入力すると、期間全体がスキップされます。'
  },
  // 当班详情弹窗
  cell: {
    defaultTitle: '当番詳細',
    team: '班',
    role: 'ロール',
    approvedLeave: '承認済み休暇：{range}',
    leaveReason: '休暇事由：',
    backupPerson: '当日の代勤者：',
    backupPlaceholder: '代勤者未指定',
    backupAssigned: '、当番タスクはシフトに応じて再割当済みです。',
    backupUnassigned: '、このシフトは欠員として記録され、当番タスクは生成されません。',
    pendingLeave: '休暇申請はスーパーバイザーの承認待ちです（{date}）。承認までは元のシフトで実施されます。',
    sourcePlan: 'ソースプラン',
    sourceManual: '手動設定',
    sourcePlanText: 'シフトプラン',
    dutyStatus: '当番状態',
    coverNote: '代勤説明',
    coverDetailPrefix: '元の予定では {original} が当番でしたが、休暇のため',
    coverDetailSuffix: 'が代勤',
    manualDetail: '管理者/スーパーバイザーが当番を強制調整しました。シフトプランの「変更履歴」を参照してください',
    coveredNoRecord: '当日のシフトは代勤者が実行したため、本人の実際の当番記録はありません。',
    noSchedule: 'この日にシフトはありません。',
    otherDateHint: '別の日に休暇を申請する場合は、まず該当週に切り替えてから自分のシフトセルをクリックしてください。'
  },
  // 排班计划表单
  planForm: {
    namePlaceholder: '空欄で自動生成（メンバー + シフト）',
    staff: '対象メンバー',
    staffPlaceholder: '複数選択できます',
    platformTeam: 'プラットフォーム班',
    freqLabel: '繰り返し方法',
    freqWeekly: '毎週固定の曜日',
    freqDaily: '毎日',
    weekdaysLabel: '毎週のシフト曜日',
    weekdayNames: ['月', '火', '水', '木', '金', '土', '日'],
    intervalLabel: '繰り返し間隔',
    every: '毎',
    unitWeek: '週',
    unitDay: '日',
    intervalHint: '適用開始日を基準にします：2 日ごとに 1 回、または 2 週ごとに選択した曜日に配置します。',
    startDate: '適用開始',
    endDate: '適用終了',
    startDatePlaceholder: '開始日',
    endDatePlaceholder: '終了日（空欄可）',
    skipLabel: 'スキップする日',
    skipHoliday: '祝日はシフトに入れない',
    skipWeekend: '週末はシフトに入れない',
    afterCreate: '作成後',
    enableAfterCreate: '作成後すぐに有効化'
  },
  // 请假表单
  leaveForm: {
    title: '休暇申請',
    applicant: '申請者',
    dateRange: '休暇期間',
    mode: '休暇方法',
    fullDay: '終日',
    byHours: '時間指定',
    modeHint: '複数日の休暇は終日のみです。時間指定は単日に限ります。',
    timeRange: '休暇時間帯',
    to: '〜',
    shift: '対象シフト',
    reason: '休暇事由',
    reasonPlaceholder: '例：家族の手術の付き添いのため、1 日休暇を申請します',
    alert: '提出後はスーパーバイザーのタスクに入ります。承認後は代勤者の指定が必須で、当番タスクは自動的に代勤者に再割当されます。'
  },
  // 当班调整表单
  adjust: {
    historyHint: '過去の当番記録を修正しています。管理者のみ操作可能で、直近 7 日に限ります。保存後、統計と KPI はすぐに新記録で再計算されます。',
    currentHint: '調整後、その日の当番タスク・統計・KPI にすぐ同期されます。完了済みタスクは取り消されません。',
    actionLabel: '調整方法',
    swap: '交代（他の人が交代）',
    remove: '当番取消',
    add: '臨時追加',
    emptyCellHint: 'このセルには当番の予定がありません。臨時追加のみ対応できます',
    originalShift: '元のシフト',
    addShift: '追加するシフト',
    toUser: '調整後のメンバー',
    reason: '調整理由',
    reasonPlaceholder: '例：臨時交代、休暇の代勤未手配、重点対応の変更',
    footerHint: '交代は元の当番者を置き換え、「手動調整」として記録に残ります。当番取消後はそのシフトのタスクは生成されません。臨時追加は欠員の補充や体制強化に使用します。'
  },
  // 排班变更历史
  history: {
    title: 'シフト変更履歴',
    hint: '直近 200 件のシフトプラン・休日・当番調整を記録します。誰がいつどのシフトをどう変更したかを遡れます。',
    empty: 'シフト変更記録はありません',
    colOperator: '操作者',
    colTarget: '対象',
    colContent: '変更内容',
    colReason: '理由 / 備考',
    type: {
      plan: 'プラン',
      duty: '当番調整',
      adjust: '当番調整',
      holiday: '休日'
    }
  },
  // 节假日表单
  holidayForm: {
    editTitle: '休日を編集',
    newTitle: '休日を追加',
    hint: '「休日スキップ」をチェックしたシフトプランはこれらの日に配置されません。',
    endDate: '終了日',
    endDatePlaceholder: '終了日（単日は空欄可）',
    multiDayHint: '複数日の休暇は終了日を入力すると、配置時に期間全体がスキップされます。',
    name: '名称',
    namePlaceholder: '例：春節'
  },
  // 重复间隔文案
  freq: {
    daily: '毎日',
    dailyN: '{n} 日ごと',
    weekly: '毎週 {days}',
    weeklyN: '{n} 週ごとに {days}'
  },
  // 确认对话框
  confirm: {
    deletePlan: 'シフトプラン「{name}」を削除しますか？過去の当番記録には影響しません。',
    deleteHoliday: '休日「{name}」を削除しますか？',
    withdraw: 'この休暇申請を取り下げますか？',
    revoke: '休暇取消後、未完了のタスクは本人に戻されます。続行しますか？',
    deleteTitle: '削除確認',
    withdrawTitle: '休暇取り下げ',
    revokeTitle: '休暇取消確認'
  },
  // 消息提示
  msg: {
    fillPlanRequired: '対象メンバー・シフト・適用開始日を入力してください',
    pickWeekday: '少なくとも 1 つの曜日を選択してください',
    intervalMin: '繰り返し間隔は 1 以上にしてください',
    planSaved: 'シフトプランを保存しました',
    planDisabled: '無効にしました',
    planEnabled: '有効にしました',
    pickLeaveRange: '休暇期間を選択してください',
    pickLeaveShift: '対象シフトを選択してください',
    multiDayFullOnly: '複数日の休暇は終日のみ対応です',
    fillLeaveReason: '休暇事由を入力してください',
    leaveSubmitted: '休暇を申請しました。スーパーバイザーの承認待ちです',
    pickShift: 'シフトを選択してください',
    pickOriginalUser: '元の当番者を選択してください',
    pickTargetUser: '交代 / 追加するメンバーを選択してください',
    fillAdjustReason: '調整理由を入力してください',
    dutyAdjusted: '当番を調整しました',
    fillHolidayRequired: '休日名と日付を入力してください',
    holidaySaved: '休日を保存しました',
    deleted: '削除しました',
    withdrawn: '取り下げました',
    revoked: '休暇を取り消しました'
  }
}
