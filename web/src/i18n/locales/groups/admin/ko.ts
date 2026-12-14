export default {
  // 标签页
  tabs: {
    users: '사용자 프로필',
    teams: '팀과 시프트 정의',
    dict: '데이터 사전',
    handover: '업무 인수인계',
    sla: 'SLA 및 데이터'
  },
  // 通用词条
  team: '팀',
  shift: '시프트',
  noTeam: '미배정',
  role: '역할',
  effectiveDate: '발효일',
  scope: '인수인계 범위',
  // 人员档案
  users: {
    title: '사용자 프로필',
    currentIdentity: '현재 신원: ',
    add: '사용자 추가',
    name: '이름',
    empNo: '사번',
    email: '이메일',
    phone: '휴대폰',
    currentBadge: '본인',
    active: '사용 중',
    inactive: '중지',
    adminProtected: '관리자 계정은 보호됩니다',
    handoverButton: '업무 인수인계',
    changePassword: '비밀번호 변경',
    empty: '사용자가 없습니다',
    foot: '사번과 이메일 모두 로그인에 사용할 수 있으며 기본 비밀번호는 123456입니다. 중지된 사용자는 로그인할 수 없고, 스케줄에 배정되지 않으며, 대근자로 선택될 수도 없습니다. 퇴사·이동·장기 휴가 시 "업무 인수인계"를 사용하여 진행 중인 작업·장애·프로젝트·스케줄 계획·개선 항목을 한 번에 이전하세요.'
  },
  // 班组
  teams: {
    title: '팀',
    add: '팀 추가',
    memberCount: '인원',
    empty: '팀이 없습니다',
    foot: '팀은 스케줄 그룹핑과 보고서의 팀별 집계에 사용됩니다.'
  },
  // 班次定义
  shifts: {
    title: '시프트 정의',
    add: '시프트 추가',
    empty: '시프트가 없습니다',
    foot: '시프트 색상은 스케줄표와 보고서 식별에 사용되며, 수정 후 이미 생성된 작업 인스턴스에는 영향을 주지 않습니다.'
  },
  // 数据字典
  dict: {
    title: '데이터 사전 설정',
    hint: '장애 분류 / 원인 결론 / 배포 환경 / 장애 등급은 관리자가 통일 관리하며, 저장 후 관련 폼·표시·통계에 즉시 반영됩니다',
    totalItems: '총 {total}개 사전 항목',
    fixed: '고정 열거',
    add: '{title} 추가',
    code: '코드',
    remarkCol: '설명 / 처리 제안',
    opsBadge: '운영 책임',
    empty: '사전 항목이 없습니다',
    fallbackTitle: '사전',
    example: '예: {example}',
    exampleAttribution: '변경 롤백 미완료',
    exampleCategory: '스토리지와 백업',
    exampleEnvironment: '운영',
    panel: {
      incident_category: '장애 분류',
      attribution: '원인 결론',
      environment: '배포 환경',
      level: '장애 등급'
    },
    foot: '사전은 코드로 이력 데이터와 연결됩니다: 이미 참조된 항목은 삭제할 수 없고, 이름은 변경할 수 있으며(이력에도 새 이름이 표시됨), 코드는 생성 후 변경할 수 없습니다. 장애 등급은 고정 열거(대응 시간 제한 및 KPI 기준과 연결)이며 이름과 설명만 변경할 수 있습니다. 배포 환경은 프로젝트·작업·장애·연동 토큰의 환경 소속에 사용됩니다.'
  },
  // 字典用途说明
  dictExplain: {
    attribution: '원인 결론은 장애 종료, 반복 장애 분석, KPI 운영 책임 통계에 사용됩니다.',
    incident_category: '장애 분류는 장애 등록, 반복 장애 식별, 지식 베이스 연결에 사용됩니다.',
    environment: '배포 환경은 프로젝트의 배포 가능 환경과 작업·장애·알림 연동 토큰의 환경 소속에 사용됩니다.',
    level: '장애 등급은 대응 시간 제한, 보고서, KPI 기준과 연결되며 코드는 P1-P4로 고정되고 표시 이름만 조정할 수 있습니다.'
  },
  // 字典弹窗
  dictForm: {
    editTitle: '{title} 편집',
    addTitle: '{title} 추가',
    codeHint: '코드는 이력 데이터와 연결되므로 생성 후 변경할 수 없습니다.',
    opsCheck: '운영 책임으로 계산(원인 통계와 책임 알림에 영향)',
    savedHint: '추가 항목은 저장 후 관련 드롭다운에서 바로 선택할 수 있습니다.',
    remarkPlaceholderAttribution: '해당되는 개선 방향 또는 제약 조치',
    remarkPlaceholderLevel: '대응 시간 제한과 처리 요건',
    remarkPlaceholderDefault: '전형적인 시나리오 또는 판단 기준'
  },
  // 工作交接记录
  handoverList: {
    title: '업무 인수인계 기록',
    subtitle: '퇴사 / 이동 / 장기 휴가',
    no: '번호',
    fromTo: '변동자 → 인수자',
    operatorTime: '담당자 / 처리 시각',
    disabledBadge: '원계정 중지됨',
    stat: '작업 {tasks} · 장애 {incidents} · 프로젝트 {projects} · 스케줄 {plans} · 개선 {improvements}',
    empty: '인수인계 기록이 아직 없습니다. 인사 변동 시 사용자 프로필에서 "업무 인수인계"를 클릭하세요',
    foot: '인수인계는 진행 중인 작업·미종결 장애·프로젝트 담당자·스케줄 계획·개선 항목을 한 번에 이전하고 감사 로그에 기록합니다. 스케줄은 처리일부터 인수자가 맡으며, 이력 스케줄과 완료된 작업은 변경되지 않습니다.'
  },
  // SLA
  sla: {
    title: 'SLA 제한 시간',
    save: 'SLA 저장',
    level: '등급',
    response: '대응 제한(분)',
    resolve: '해결 제한(분)',
    empty: 'SLA 설정이 없습니다',
    foot: 'SLA는 장애 대응 카운트다운과 초과 통계에 사용됩니다. 장애 등급별로 대응·해결 제한 시간(분)을 설정한 후 저장을 클릭하면 적용됩니다.'
  },
  // 数据与演示
  data: {
    title: '데이터 및 데모',
    hint: '모든 데이터는 서버 데이터베이스에 저장되어 페이지를 새로고침하거나 다시 열어도 사라지지 않습니다. 현재 작업 인스턴스 {tasks}개, 장애 티켓 {incidents}건, 개선 항목 {improvements}개, 감사 로그 {audit}건입니다.'
  },
  // 人员弹窗
  userForm: {
    editTitle: '사용자 편집 · {name}',
    emailLabel: '이메일(로그인 가능)',
    password: '초기 비밀번호',
    hintEdit: '비밀번호는 목록의 "비밀번호 변경"으로 설정할 수 있으며, 본인도 오른쪽 위 메뉴에서 변경할 수 있습니다.',
    hintNew: '새 사용자는 즉시 로그인할 수 있습니다(사번 또는 이메일 + 초기 비밀번호).'
  },
  passwordForm: {
    title: '비밀번호 변경 · {name}',
    newPassword: '새 비밀번호',
    confirmPassword: '새 비밀번호 확인',
    passwordPlaceholder: '최소 6자',
    hint: '변경 즉시 적용되며 감사 로그에 기록됩니다. 새 비밀번호는 안전한 방식으로 본인에게 전달하세요.',
    required: '새 비밀번호를 입력하세요',
    minLength: '비밀번호는 최소 6자 이상이어야 합니다',
    mismatch: '입력한 두 비밀번호가 일치하지 않습니다',
    resetDefault: '기본 비밀번호로 복원',
    resetTitle: '기본 비밀번호로 복원',
    resetConfirm: '{name}의 비밀번호를 기본값 123456으로 복원하시겠습니까?'
  },
  // 班组弹窗
  teamForm: {
    editTitle: '팀 편집 · {name}',
    name: '팀 이름',
    namePlaceholder: '예: 운영 3팀',
    descPlaceholder: '담당 시스템 범위'
  },
  // 班次弹窗
  shiftForm: {
    editTitle: '시프트 편집 · {name}',
    name: '시프트 이름',
    namePlaceholder: '예: 야간 근무',
    startTime: '시작 시간',
    endTime: '종료 시간',
    color: '색상',
    hint: '시프트가 자정을 넘을 경우 종료 시간이 시작 시간보다 이를 수 있습니다(예: 22:00 - 06:00).'
  },
  // 工作交接弹窗
  handoverForm: {
    title: '업무 인수인계 · {name}',
    warn: '업무 인수인계는 퇴사·이동·장기 휴가 등 인사 변동에 사용됩니다: 진행 중인 작업·미종결 장애·담당 프로젝트·스케줄 계획·개선 항목을 한 번에 이전하고 인수인계 기록을 생성합니다. 일상적인 시프트 교대나 개인 임시 재지정은 이 절차의 대상이 아닙니다.',
    counts: '진행 중 작업 {tasks} · 미종결 장애 {incidents} · 담당 프로젝트 {projects} · 스케줄 계획 {plans} · 개선 항목 {improvements}',
    type: '변동 유형',
    toUser: '인수자',
    toUserPlaceholder: '인수자 선택',
    desc: '인수인계 설명',
    descPlaceholder: '예: {name} 님이 직무 조정으로 다른 팀으로 이동하여 담당하던 점검 작업·프로젝트 담당자·개선 항목을 인계합니다. 인수 후 확인하고 계속 진행해 주세요',
    disableCheck: '이 계정도 함께 중지(퇴사 후 로그인 불가, 스케줄 미배정)',
    alreadyDisabled: '이 계정은 이미 중지되었습니다.',
    effectHint: '처리 후 즉시 적용됩니다: 작업 담당자·장애 처리자·프로젝트 담당자·스케줄 계획·개선 책임자가 동시에 변경되고 감사 로그에 기록됩니다.',
    noPendingWork: '현재 진행 중인 업무가 없어 이번에는 인사 변동만 기록합니다.',
    confirm: '인수인계 확인',
    defaultToName: '인수자'
  },
  // 交接范围
  scopeLabel: {
    task: '진행 중 작업',
    incident: '미종결 장애',
    project: '담당 프로젝트',
    schedule: '스케줄 계획(오늘부터)',
    improvement: '개선 항목'
  },
  // 变动类型
  handoverType: {
    resign: '퇴사',
    transfer: '이동',
    longleave: '장기 휴가',
    other: '기타 인사 변동',
    offboard: '퇴사'
  },
  // 消息提示
  msg: {
    empNoNameRequired: '사번과 이름은 필수입니다',
    userSaved: '사용자 정보가 저장되었습니다',
    userDisabled: '계정이 중지되었습니다',
    userEnabled: '계정이 활성화되었습니다',
    passwordChanged: '비밀번호가 변경되었습니다',
    passwordResetDefault: '비밀번호가 기본값으로 복원되었습니다',
    teamNameRequired: '팀 이름은 필수입니다',
    teamUpdated: '팀이 수정되었습니다',
    teamCreated: '팀이 생성되었습니다',
    deleted: '삭제되었습니다',
    shiftNameRequired: '시프트 이름은 필수입니다',
    shiftTimeRequired: '시작·종료 시간을 선택하세요',
    shiftSaved: '시프트가 저장되었습니다',
    dictNameRequired: '이름은 필수입니다',
    dictSaved: '사전이 저장되었으며 관련 드롭다운이 업데이트되었습니다',
    slaMinutesInvalid: '대응·해결 제한 시간은 0보다 커야 합니다',
    slaSaved: 'SLA 설정이 저장되었습니다',
    noCandidate: '업무를 인수할 수 있는 재직자가 없습니다',
    pickToUser: '인수자를 선택하세요',
    sameUser: '인도자와 인수자는 동일할 수 없습니다',
    pickEffectiveDate: '발효일을 선택하세요',
    fillDesc: '인수인계 설명을 입력하세요',
    handoverDone: '인수인계 완료: 작업 {tasks}, 장애 {incidents}, 프로젝트 {projects}, 스케줄 계획 {plans}, 개선 항목 {improvements} → {name}'
  },
  // 确认对话框
  confirm: {
    disableTitle: '계정 중지 · {name}',
    disableUser: '중지하면 이 계정은 로그인할 수 없고, 스케줄 계획은 자동으로 어제까지 종료되어 새 작업이 생성되지 않으며 대근자로도 선택되지 않습니다. 진행 중인 작업·장애·프로젝트·개선 항목은 자동으로 이전되지 않으므로 담당 공백을 피하려면 먼저 "업무 인수인계"로 이전하세요. 중지하시겠습니까?',
    disableOk: '그래도 중지',
    deleteTeamTitle: '팀 삭제',
    deleteTeam: '"{name}" 팀을 삭제하시겠습니까? 멤버가 있는 팀은 삭제할 수 없습니다.',
    deleteDictTitle: '{title} 삭제',
    deleteDict: '"{name}"을(를) 삭제하시겠습니까? 이력 데이터에서 참조 중인 사전 항목은 삭제할 수 없습니다.'
  }
}
