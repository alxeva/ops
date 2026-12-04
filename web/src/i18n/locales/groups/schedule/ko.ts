export default {
  // 标签页
  tab: {
    calendar: '교대 캘린더',
    plans: '교대 계획',
    holidays: '휴일 설정'
  },
  // 页面级提示与通用按钮
  currentWeek: '현재 주: {range}',
  readonlyHint: ' · 현재 역할은 읽기 전용이며, 교대 조회와 본인 휴가 신청만 가능합니다',
  prevWeek: '이전 주',
  nextWeek: '다음 주',
  newPlan: '교대 계획 새로 만들기',
  editPlan: '교대 계획 편집',
  requestLeave: '휴가 신청',
  changeHistory: '변경 이력',
  adjustDuty: '당번 조정',
  withdrawRequest: '신청 철회',
  revoke: '휴가 종료',
  savePlan: '계획 저장',
  submitRequest: '신청 제출',
  confirmAdjust: '조정 확인',
  remove: '제거',
  // 列与通用词条
  staffTeam: '인원 / 팀',
  staff: '인원',
  shift: '교대',
  repeat: '반복',
  effectiveDate: '적용 기간',
  skip: '제외',
  planName: '계획 이름',
  longTerm: '장기',
  skipBoth: '휴일 + 주말',
  skipHoliday: '휴일',
  skipWeekend: '주말',
  skipNone: '제외 없음',
  manualAdjusted: '수동 조정',
  leaveNoBackup: '휴가 · 대근 없음',
  coverBy: '대근 {names}',
  separator: ', ',
  // 日历视图
  calendar: {
    projectionHint: '미래는 계획에 따라 투영되며, 오늘과 과거는 실제 당번 기록입니다',
    empty: '이번 주에 교대가 없습니다. 먼저 교대 계획을 만들어 주세요',
    legendClick: '셀 클릭: 교대 상세 보기 / 휴가 신청 / 당번 조정',
    legendCover: '대근: 휴가 승인됨, 당번 업무는 대근자가 수행합니다',
    legendUnfilled: '결원: 휴가 중이며 대근자 없음, 업무가 생성되지 않습니다',
    legendOff: '빗금: 휴일 또는 주말이며 교대 없음'
  },
  // 排班计划
  plans: {
    syncHint: '총 {total}건 · 변경 후 미래 교대와 오늘의 당번 기록에 동기화되며, 어제까지는 변경되지 않습니다',
    readonlyBadge: '읽기 전용 · 계획 관리는 슈퍼바이저/관리자만 가능합니다',
    empty: '교대 계획이 아직 없습니다. 하나를 만들면 캘린더가 자동 생성됩니다',
    ruleHint: '규칙 설명: 미래 교대 = "활성" 상태의 모든 계획을 적용 구간별로 일 단위로 투영하고 수동 교대/취소/추가를 덧붙임; 오늘은 실제 당번 기록을 표시하며 계획 변경에 동기화되고, 어제 이전은 변경 불가한 실제 기록입니다(휴가 시 대근자를 기록, 대근이 없으면 결원).',
    memberCount: '{name} 외 {count}명'
  },
  // 节假日配置
  holidays: {
    countHint: '총 {total}건 · "휴일 제외"를 체크한 교대 계획은 해당 날짜에 배정되지 않습니다',
    yearPlaceholder: '연도',
    add: '휴일 추가',
    empty: '휴일이 설정되지 않았습니다',
    footer: '토요일과 일요일은 항상 휴일로 처리됩니다. 여러 날 휴가는 종료일을 입력하면 구간 전체가 제외됩니다.'
  },
  // 当班详情弹窗
  cell: {
    defaultTitle: '당번 상세',
    team: '팀',
    role: '역할',
    approvedLeave: '승인된 휴가: {range}',
    leaveReason: '휴가 사유: ',
    backupPerson: '당일 대근자: ',
    backupPlaceholder: '대근자 미지정',
    backupAssigned: ', 당번 업무는 교대별로 재배정되었습니다.',
    backupUnassigned: ', 해당 교대는 결원으로 기록되며 당번 업무가 생성되지 않습니다.',
    pendingLeave: '휴가 신청이 슈퍼바이저 승인 대기 중입니다({date}). 승인 전까지는 기존 교대대로 진행됩니다.',
    sourcePlan: '출처 계획',
    sourceManual: '수동 배정',
    sourcePlanText: '교대 계획',
    dutyStatus: '당번 상태',
    coverNote: '대근 설명',
    coverDetailPrefix: '원래 계획: {original} → 휴가로 인해 대근: ',
    coverDetailSuffix: '',
    manualDetail: '관리자/슈퍼바이저가 당번을 강제 조정했습니다. 교대 계획의 "변경 이력"을 참조하세요',
    coveredNoRecord: '당일 교대는 대근자가 수행했으므로 본인의 실제 당번 기록이 없습니다.',
    noSchedule: '당일 교대가 없습니다.',
    otherDateHint: '다른 날짜에 휴가를 신청하려면 먼저 해당 주로 이동한 뒤 본인의 교대 셀을 클릭하세요.'
  },
  // 排班计划表单
  planForm: {
    namePlaceholder: '비워 두면 자동 생성(인원 + 교대)',
    staff: '대상 인원',
    staffPlaceholder: '여러 명 선택 가능',
    platformTeam: '플랫폼팀',
    freqLabel: '반복 방식',
    freqWeekly: '매주 고정 요일',
    freqDaily: '매일',
    weekdaysLabel: '매주 교대 요일',
    weekdayNames: ['월', '화', '수', '목', '금', '토', '일'],
    intervalLabel: '반복 간격',
    every: '매',
    unitWeek: '주',
    unitDay: '일',
    intervalHint: '적용 시작일을 기준으로 합니다: 2일마다 한 번, 또는 2주마다 선택한 요일에 배정됩니다.',
    startDate: '적용 시작',
    endDate: '적용 종료',
    startDatePlaceholder: '시작일',
    endDatePlaceholder: '종료일(비워 두면 가능)',
    skipLabel: '제외 날짜',
    skipHoliday: '공휴일 교대 제외',
    skipWeekend: '주말 교대 제외',
    afterCreate: '생성 후',
    enableAfterCreate: '생성 후 바로 활성화'
  },
  // 请假表单
  leaveForm: {
    title: '휴가 신청',
    applicant: '신청자',
    dateRange: '휴가 기간',
    mode: '휴가 방식',
    fullDay: '종일',
    byHours: '시간 단위',
    modeHint: '여러 날 휴가는 종일만 가능하며, 시간 단위 휴가는 하루에 한합니다.',
    timeRange: '휴가 시간대',
    to: '~',
    shift: '대상 교대',
    reason: '휴가 사유',
    reasonPlaceholder: '예: 가족 수술 동행으로 하루 휴가 신청',
    alert: '제출하면 슈퍼바이저의 할 일에 들어가며, 승인 후에는 대근자를 반드시 지정해야 하고 당번 업무는 자동으로 대근자에게 재배정됩니다.'
  },
  // 当班调整表单
  adjust: {
    historyHint: '과거 당번 기록을 수정하는 중입니다. 관리자만 가능하며 최근 7일로 제한됩니다. 저장 후 통계와 KPI가 즉시 새 기록으로 재계산됩니다.',
    currentHint: '조정 후 당일 당번 업무, 통계, KPI에 즉시 동기화됩니다. 완료된 업무는 회수되지 않습니다.',
    actionLabel: '조정 방식',
    swap: '교대(다른 사람으로 교체)',
    remove: '당번 취소',
    add: '임시 추가',
    emptyCellHint: '이 셀에는 당번 배정이 없으며 임시 추가만 지원합니다',
    originalShift: '원래 교대',
    addShift: '추가할 교대',
    toUser: '조정 후 인원',
    reason: '조정 사유',
    reasonPlaceholder: '예: 임시 교대, 휴가 대근 미지정, 중점 업무 변경',
    footerHint: '교대는 원래 당번자를 교체하고 "수동 조정" 기록으로 남습니다. 당번 취소 후 해당 교대의 업무는 생성되지 않습니다. 임시 추가는 결원 보충이나 근무 강화에 사용됩니다.'
  },
  // 排班变更历史
  history: {
    title: '교대 변경 이력',
    hint: '최근 200건의 교대 계획, 휴일, 당번 조정을 기록합니다. 누가 언제 어떤 교대를 무엇으로 바꿨는지 추적할 수 있습니다.',
    empty: '교대 변경 기록이 없습니다',
    colOperator: '작업자',
    colTarget: '대상',
    colContent: '변경 내용',
    colReason: '사유 / 비고',
    type: {
      plan: '계획',
      duty: '당번 조정',
      adjust: '당번 조정',
      holiday: '휴일'
    }
  },
  // 节假日表单
  holidayForm: {
    editTitle: '휴일 편집',
    newTitle: '휴일 추가',
    hint: '"휴일 제외"를 체크한 교대 계획은 해당 날짜에 배정되지 않습니다.',
    endDate: '종료일',
    endDatePlaceholder: '종료일(하루인 경우 생략 가능)',
    multiDayHint: '여러 날 휴가는 종료일을 입력하면 배정 시 구간 전체가 제외됩니다.',
    name: '이름',
    namePlaceholder: '예: 설날'
  },
  // 重复间隔文案
  freq: {
    daily: '매일',
    dailyN: '{n}일마다',
    weekly: '매주 {days}',
    weeklyN: '{n}주마다 {days}'
  },
  // 确认对话框
  confirm: {
    deletePlan: '교대 계획 "{name}"을(를) 삭제하시겠습니까? 과거 당번 기록은 영향을 받지 않습니다.',
    deleteHoliday: '휴일 "{name}"을(를) 삭제하시겠습니까?',
    withdraw: '이 휴가 신청을 철회하시겠습니까?',
    revoke: '휴가 종료 후 미완료 업무는 본인에게 반환됩니다. 계속하시겠습니까?',
    deleteTitle: '삭제 확인',
    withdrawTitle: '휴가 철회',
    revokeTitle: '휴가 종료 확인'
  },
  // 消息提示
  msg: {
    fillPlanRequired: '대상 인원, 교대, 적용 시작일을 입력해 주세요',
    pickWeekday: '요일을 1개 이상 선택해 주세요',
    intervalMin: '반복 간격은 1 이상이어야 합니다',
    planSaved: '교대 계획이 저장되었습니다',
    planDisabled: '비활성화되었습니다',
    planEnabled: '활성화되었습니다',
    pickLeaveRange: '휴가 기간을 선택해 주세요',
    pickLeaveShift: '대상 교대를 선택해 주세요',
    multiDayFullOnly: '여러 날 휴가는 종일만 가능합니다',
    fillLeaveReason: '휴가 사유를 입력해 주세요',
    leaveSubmitted: '휴가가 신청되었습니다. 슈퍼바이저 승인 대기 중입니다',
    pickShift: '교대를 선택해 주세요',
    pickOriginalUser: '원래 당번자를 선택해 주세요',
    pickTargetUser: '교체 / 추가할 인원을 선택해 주세요',
    fillAdjustReason: '조정 사유를 입력해 주세요',
    dutyAdjusted: '당번이 조정되었습니다',
    fillHolidayRequired: '휴일 이름과 날짜를 입력해 주세요',
    holidaySaved: '휴일이 저장되었습니다',
    deleted: '삭제되었습니다',
    withdrawn: '철회되었습니다',
    revoked: '휴가가 종료되었습니다'
  }
}
