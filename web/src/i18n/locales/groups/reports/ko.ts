export default {
  // 탭과 공통 작업
  tabStaff: '구성원별',
  tabProject: '프로젝트별',
  tabTime: '기간별',
  tabTrend: '추이',
  printExportPdf: '인쇄 / PDF 내보내기',
  report: '보고서',

  // 필터
  staff: '구성원',
  allStaff: '전체 구성원',
  allStaffAvg: '전체 구성원(평균)',
  allStaffShort: '전원',
  project: '프로젝트',
  allProjects: '전체 프로젝트',
  projectColon: '프로젝트: {name}',
  scopeColon: '범위: {scope}',
  period: '기간',
  timeRange: '기간 범위',
  granularity: '단위',
  gMonth: '월',
  gQuarter: '분기',
  gYear: '년',
  periodsCount: '기간 수',
  last6Periods: '최근 6개 기간',
  last12Periods: '최근 12개 기간',
  range7: '최근 7일',
  range30: '최근 30일',
  range90: '최근 90일',
  rangeMonth: '이번 달',
  rangeQuarter: '이번 분기',
  rangeYear: '올해',
  byMonth: '월별',
  byQuarter: '분기별',
  byYear: '연도별',
  ptMonth: '월별',
  ptQuarter: '분기별',
  ptYear: '연도별',

  // 축과 제목
  dimStaff: '구성원',
  dimProject: '프로젝트',
  dimPeriod: '기간',
  titleStaff: '구성원별 보고서',
  titleProject: '프로젝트별 보고서',
  titleTime: '기간별 보고서',

  // 정산 현황
  recalcBadge: '증분 재계산 · 일일 대사',
  settledPrefix: '정산 완료',
  settledSuffix: '일',
  latestPrefix: '최신',
  latestSettledPrefix: '최근 정산',
  caliberVersion: '산출 기준 버전',
  recalcNote: '과거 데이터 수정 후 초 단위로 재계산하며 매일 전 구간 대사를 수행',

  // 구간과 안내
  rangeHint: '집계 구간: {from} ~ {to}({label}); 상세는 실시간 계산, 추이와 과거 구간은 통계 결과를 사용합니다.',
  trendRangeHint: '추이는 어제까지의 정산 결과(증분 재계산 + 일일 대사)를 표시하며 구성원·프로젝트 필터도 적용됩니다. 과거 데이터 수정 시 자동으로 재계산됩니다.',
  realtimeNote: '상세는 실시간 계산; 추이와 과거 구간은 정기 통계 결과를 읽어옵니다',
  trendHint: '추이는 정산된 일별 통계 테이블을 직접 읽으며 실시간 집계를 하지 않습니다. 작업·당직·휴가·장애·개선 중 하나라도 수정되면 해당 날짜의 통계가 자동으로 재계산되어 곡선이 갱신됩니다.',
  settlementNote: '정산 방식: 쓰기 작업은 같은 트랜잭션에서 영향 날짜를 등록하고 확정 후 초 단위 증분 재계산을 수행하며, 매일 120일 창구 전수 대사로 보완합니다. 작업·당직·휴가·장애·개선 변화는 모두 해당 날짜 재계산을 트리거하고, 추이와 과거 보고서는 정산 결과를 읽어 산출 기준의 일관성과 추적 가능성을 보장합니다.',

  // 추이 카드
  rateTrendTitle: '완료율·출근율 추이',
  incidentTrendTitle: '장애·미점검 추이',
  last30Sub: '최근 30일 · 어제까지',
  unitPercent: '단위: %',
  unitCount: '단위: 건 / 항목',

  // 보고서 표
  noStatData: '선택한 구간의 통계 데이터가 없습니다',
  total: '합계',
  dutyDetail: '출근율 {rate} · 휴가 {leave} · 대직 {backup} · 결원 {vacancy}',

  // 표 헤더
  col: {
    missed: '미점검 항목',
    incidents: '장애 수(P1/P2/P3/P4)',
    avgResponse: '평균 대응',
    avgResolve: '평균 처리',
    duty: '예정 / 실제 근무(휴가 · 대직 · 결원)',
    impRate: '개선 완료율',
    metric: '지표',
    rule: '산출 기준',
    process: '현재 필터 기준 계산 과정',
    rank: '순위',
    person: '구성원',
    bonus: '기여 보너스',
    totalScore: '종합 점수',
    source: '데이터 출처와 알고리즘',
    rawData: '원본 데이터',
    score: '지표 점수',
    weight: '가중치',
    weighted: '가중 점수'
  },

  // 산출 기준 설명
  caliberTitle: '산출 기준 설명',
  caliberSubtitle: '각 숫자의 계산 방법',
  caliberName: {
    missed: '미점검 항목 수',
    incident: '장애 건수와 등급 분포',
    avgResponse: '평균 대응 시간',
    avgResolve: '평균 처리 시간',
    duty: '실제 출근(예정 / 실제)'
  },
  rule: {
    taskRate: '완료 작업 수 ÷ 완료 대상 작업 수. 작업일이 오늘까지인 것만 "완료 대상"으로 계산하고, 미래 날짜 작업은 분모에서 제외합니다.',
    missed: '집계 구간 내 작업일이 지났지만 체크되지 않은 항목 수(템플릿 전체 집계, 계획 작업 포함).',
    incident: '장애 "등록 시각"이 구간 내인 건을 계수하며 등급은 등록 시 기록한 P1~P4를 사용합니다. 등록자 기준으로 구성원 차원에 귀속합니다.',
    avgResponse: '"등록"이 아닌 첫 타임라인 기록 시각 − 등록 시각의 평균. 후속 기록이 없는 장애는 평균에서 제외되지만 대응 달성율 분모에는 포함됩니다.',
    avgResolve: '종료 시각 − 등록 시각, 종료된 장애만 계산합니다.',
    duty: '예정 = 오늘까지의 계획 근무(관리자 수동 교대·취소·추가 포함). 실제 = 실제 당직 기록(대직·추가 포함, 휴가 결원 제외). 출근율 = 실제 ÷ 예정, 상한 100%. 휴가·대직·결원은 참고용 수치입니다. 프로젝트 차원에는 적용되지 않아 "—"로 표시합니다.',
    impRate: '상태가 "검증 완료" 또는 "종료"인 개선 항목 ÷ 구간 내 생성된 개선 항목.'
  },
  caliberIncidentProcess: '{total}건(P1 {p1} / P2 {p2} / P3 {p3} / P4 {p4})',
  caliberDutyProcess: '예정 {expected}교대 / 실제 {actual}교대 / 휴가 {leave} / 대직 {backup} / 결원 {vacancy}, 출근율 {rate}',

  // 지표명
  metric: {
    taskRate: '작업 완료율',
    missRate: '점검 누락',
    responseRate: '대응 달성율',
    responseRateFull: '장애 대응 달성율',
    improvementRate: '개선 완료율',
    attendanceRate: '실제 출근율',
    contributionBonus: '기여 보너스'
  },

  // 단위
  unitItem: '건',
  minutes: '{v}분',

  // KPI 가중치 설정
  weightConfigTitle: '지표 가중치 설정',
  weightSum: '가중치 합계 {sum}',
  adjustWeights: '가중치 조정',
  managerOnly: '책임자/관리자만 조정 가능',
  weightHint: '5개 지표 가중치(임무 완료율·점검 미완료·장애 대응 달성률·개선 완료율·실출근률)의 합계는 반드시 100이어야 합니다. 기여 보너스는 별도의 백분율 계수(0-100, 100 = 1.00배)로 설정하며 이 합계에 포함되지 않습니다. 가중치는 관리 권한이 있는 역할이 대화상자에서 일괄 조정·저장하며 일반 당직자는 읽기 전용입니다. 저장 후 구성원 KPI와 표 헤더 가중치가 동시에 적용됩니다.',
  formulaFoot: '종합 점수 = Σ(지표 점수 × 가중치) ÷ Σ 계산 참여 가중치 + 기여 보너스 × 기여 보너스 계수 ÷ 100. 가중치는 상대 계수이며 5개 지표 가중치의 합계는 반드시 100이어야 합니다. 데이터가 없는 지표(예: 근무표 없음)는 제외되며 가중치는 자동 정규화됩니다. 기여 보너스 계수의 기본값은 100(1.00배): 지식 최초 게시 +2/편, 수동 생성 후 미취소 작업 +1/건, 수동 또는 점검 전환 장애 등록 +1/건, 개선 채택 +2/항목. 각 유형은 기간당 최대 +10점입니다. 다인 당직은 "공동 부담 + 가중"으로 계산: 작업과 장애는 당직자 전원이 공동 부담하며 실제 완료자/최초 대응자의 완료량 ×1.2, 기타 당직자 ×0.8, 단독 당직은 계수 미적용. 개별 항목 완료율은 100%를 넘거나 낮을 수 있으며 종합 점수에 상한이 없습니다.',

  // KPI 추이
  kpiTrendTitle: 'KPI 추이',
  trendPeriodsLabel: '최근 {n}개 기간 · {scope}',
  pendingRanges: '백그라운드 작업 미실행 구간 {n}개',
  jobsOk: '백그라운드 작업 정상',
  trendStaffHint: '구성원으로 필터링하면 해당 구성원의 기간별 점수와 핵심 지표를 표시합니다. "전체 구성원"을 선택하면 팀 평균이 표시됩니다',
  noTrendData: '추이 데이터가 없습니다',
  trendFoot: '각 기간은 백그라운드 작업이 정산·영속화하며, 원본 데이터 수정 후 초 단위로 재계산하고 매일 전 구간 대사를 수행합니다. 곡선은 점수와 핵심 지표의 장기 변화 관찰용으로 페이지 실시간 재계산의 영향을 받지 않습니다.',

  // KPI 표
  staffKpiTitle: '{period} 구성원 KPI',
  scheduledStat: '정기 통계',
  sortHint: '종합 점수순 정렬 · 행 클릭 시 채점 상세 표시',
  noKpiData: '현재 기간의 평가 데이터가 없습니다',
  weightOf: '가중치 {w}',
  bonusSub: '유형별 최대 +10',
  contributionShort: '지식 {knowledge} · 작업 {task} · 장애 {incident} · 개선 {improvement}',
  dataSourceFoot: '데이터 출처: 작업 인스턴스와 생성자(작업 센터), 장애 등록자와 출처(장애 관리), 지식 최초 게시 버전과 작성자(지식 베이스), 개선 승인 기록(개선 계획), 최초 후속 시각, 실제 당직 기록과 계획 투영. 과거 기간은 정기 정산 결과를 읽으며 원본 데이터 수정 시 해당 기간이 자동 재계산됩니다.',
  sourceTitle: '지표 데이터 출처',

  // 가중치 출처 설명
  src: {
    taskRate: '당직 공동 부담: 각 구성원의 완료 대상 작업 수 = 당일 만기 작업 전체. 완료량 가중(실제 완료자 ×1.2, 기타 당직자 ×0.8, 단독 ×1.0). 완료율 = 가중 완료량 ÷ 완료 대상 수, 100% 초과 가능',
    missRate: '구간 내 만기·미완료 작업은 당일 전체 당직자에게 계상. 점수 = 100 − 누락 수 × 10, 하한 0',
    responseRate: '장애 책임자(owner_ids) 전원이 분모. 달성 = 최초 후속 시각 − 등록 시각 ≤ 등급 임계값(P1 15분 / P2 30분 / P3 60분 / P4 120분). 달성량 가중(최초 대응자 ×1.2, 기타 책임자 ×0.8, 단독 ×1.0), 미후속은 미달성으로 계상',
    improvementRate: '상태가 "검증 완료" 또는 "종료"인 개선 항목 ÷ 구간 내 생성된 개선 항목',
    attendanceRate: '실제 ÷ 예정: 예정 = 당직 기록의 계획 교대 수(수동 조정 포함, 휴가 대직 없어도 예정에 계상). 실제 = 당일 체크인 기록이 있는 교대 수(로그인 시 자동 체크인, 수동 체크인 가능, 대직·추가 포함). 체크인 기능 도입 전 과거 날짜는 당직 기록 기준으로 실제를 계상',
    bonus: '하나의 기여 보너스로 통합하여 기여 보너스 가중치 계수로 종합 점수에 반영: 지식 최초 게시 +2/편, 수동 생성 후 미취소 작업 +1/건, 수동 또는 점검 전환 장애 등록 +1/건, 개선 채택 +2/항목. 각 유형은 기간당 최대 10점이며 작성자/생성자/등록자/제출자에게 귀속됩니다.',
    bonusWeight: '기여 보너스의 백분율 계수(기본값 100, 100 = 1.00배). 기여 보너스 = 4개 유형 원점수 합계 × 이 계수 ÷ 100. 0으로 설정하면 기여 보너스를 반영하지 않습니다'
  },

  // 가중치 대화상자
  weightDialogTitle: 'KPI 지표 가중치 조정',
  weightDialogHint: '5개 지표 가중치의 합계는 반드시 100이어야 합니다. 기여 보너스 계수는 자유롭게 설정할 수 있으며(0-100, 합계에 포함되지 않음) 조정은 드래프트에만 적용되고 "가중치 저장" 클릭 후 반영됩니다. 취소해도 현재 점수는 변경되지 않습니다.',
  normalizeHint: '5개 지표 가중치의 합계는 반드시 100이어야 합니다. 데이터 없는 지표는 제외되며 가중치는 자동 정규화됩니다. 기여 보너스 계수는 독립적으로 설정하며(0-100) 합계에 포함되지 않습니다',
  resetDefaults: '기본값 복원',
  saveWeights: '가중치 저장',
  weightInvalid: '5개 지표 가중치의 합계가 100이어야 하고 각 값은 0-100의 정수여야 합니다. 기여 보너스 계수는 0-100의 정수로 입력하세요',
  weightsSaved: '가중치가 저장되었으며 KPI 통계와 표 헤더가 함께 갱신됩니다',

  // 채점 상세
  detailTitle: 'KPI 채점 상세 · {name}',
  detailScoreLine: '종합 점수({period}): 가중 기본 점수 {base} + 기여 보너스 {bonus}',
  detailFormulaHead: '종합 점수 = Σ(지표 점수 × 가중치) ÷ Σ 참여 가중치 + 기여 보너스 × 기여 보너스 계수(÷ 100). 참여 가중치 합계 {used}, 가중 기본 점수 = ',
  detailFormulaTail: '÷ {used} = {base}, 여기에 기여 보너스 {bonusRaw} × {bonusWeight} = {bonus} 가산 → ',
  detailFormulaEnd: '.',
  sharedWeightHint: '다인 당직 공동 부담 가중: 작업과 장애는 당직자 전원이 공동 부담하며 실제 완료자/최초 대응자 완료량 ×1.2, 기타 당직자 ×0.8, 단독 당직 ×1.0. 완료량 가중 후 개별 항목 비율은 100%를 초과할 수 있고 종합 점수에 상한이 없습니다. 기여 보너스는 실제 행위자에게 귀속: 지식은 작성자, 작업은 생성자, 장애는 등록자, 개선 채택은 제출자이며 실행이나 추진 담당 여부와 무관합니다.',
  checkEntryHint: '확인 경로: 작업 센터에서 수동 등록을 생성자별로, 장애 관리에서 등록자와 출처별로, 지식 베이스에서 최초 게시 버전을 작성자별로, 개선 계획에서 제출자와 승인일별로 확인하고 근무표 관리에서 교대와 휴가를 확인합니다.',
  raw: {
    taskRate: '가중 완료 {done} ÷ 완료 대상 {due}건의 만기 작업(실제 완료자 ×1.2 / 기타 당직자 ×0.8)',
    missRate: '누락 {n}건, 점수 100 − {n}×10',
    responseRate: '가중 달성 {ok}건 ÷ 담당 장애 {n}건(최초 대응자 ×1.2 / 기타 책임자 ×0.8; P1≤15분 / P2≤30분 / P3≤60분 / P4≤120분)',
    improvementRate: '완료 {done} ÷ 개선 항목 {total}건',
    attendanceRate: '예정 {expected}교대, 실제 {actual}교대(실제는 체크인 기록 기준)',
    contributionBonus: '지식 {knowledge}편 ×2 = {knowledgeScore}점; 작업 등록 {task}건 ×1 = {taskScore}점; 장애 등록 {incident}건 ×1 = {incidentScore}점; 개선 채택 {improvement}항목 ×2 = {improvementScore}점. 각 유형은 10점 상한이며 합계가 이 기여 보너스입니다.'
  },

  // 차트
  chartIncidents: '장애 수',
  chartMissed: '미점검 항목',
  chartAvgScore: '평균 종합 점수',
  chartAvgBonus: '평균 기여 보너스',

  // 기타
  allProjectAvg: '전체 프로젝트 평균',
  ungrouped: '미분류',
  periodMonth: '{year}년 {month}월',
  periodQuarter: '{year}년 {q}분기',
  periodYear: '{year}년'
}
