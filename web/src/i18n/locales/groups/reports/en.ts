export default {
  // Tabs & common actions
  tabStaff: 'By Person',
  tabProject: 'By Project',
  tabTime: 'By Time',
  tabTrend: 'Trend',
  printExportPdf: 'Print / Export PDF',
  report: 'Report',

  // Filters
  staff: 'Person',
  allStaff: 'All staff',
  allStaffAvg: 'All staff (average)',
  allStaffShort: 'Everyone',
  project: 'Project',
  allProjects: 'All projects',
  projectColon: 'Project: {name}',
  scopeColon: 'Scope: {scope}',
  period: 'Period',
  timeRange: 'Time range',
  granularity: 'Granularity',
  gMonth: 'Month',
  gQuarter: 'Quarter',
  gYear: 'Year',
  periodsCount: 'Periods',
  last6Periods: 'Last 6 periods',
  last12Periods: 'Last 12 periods',
  range7: 'Last 7 days',
  range30: 'Last 30 days',
  range90: 'Last 90 days',
  rangeMonth: 'This month',
  rangeQuarter: 'This quarter',
  rangeYear: 'This year',
  byMonth: 'By month',
  byQuarter: 'By quarter',
  byYear: 'By year',
  ptMonth: 'Monthly',
  ptQuarter: 'Quarterly',
  ptYear: 'Yearly',

  // Dimensions & titles
  dimStaff: 'Person',
  dimProject: 'Project',
  dimPeriod: 'Period',
  titleStaff: 'Report by Person',
  titleProject: 'Report by Project',
  titleTime: 'Report by Time',

  // Settlement overview
  recalcBadge: 'Incremental recalc · Daily reconciliation',
  settledPrefix: 'Settled',
  settledSuffix: 'days',
  latestPrefix: 'Latest',
  latestSettledPrefix: 'Last settled',
  caliberVersion: 'Caliber version',
  recalcNote: 'Recalculated within seconds after historical corrections, with a full-window reconciliation every day',

  // Range & hints
  rangeHint: 'Statistics range: {from} ~ {to} ({label}); the detail table is computed in real time, while trends and historical ranges use scheduled results.',
  trendRangeHint: 'The trend shows settled results up to yesterday (incremental recalculation + daily reconciliation); person and project filters also apply; historical corrections are recalculated automatically.',
  realtimeNote: 'Details computed in real time; trends and historical ranges read scheduled statistics',
  trendHint: 'The trend reads the settled daily statistics table directly without real-time aggregation; once any task, duty, leave, incident or improvement data is corrected, the statistics for the affected dates are recalculated automatically and the curves updated.',
  settlementNote: 'Settlement: write operations register the affected dates within the same transaction and trigger second-level incremental recalculation after commit, backed by a daily full reconciliation over a 120-day window. Any change to tasks, duty, leave, incidents or improvements triggers recalculation of the affected dates; trends and historical reports read settled results to keep the caliber consistent and traceable.',

  // Trend cards
  rateTrendTitle: 'Completion & Attendance Trend',
  incidentTrendTitle: 'Incidents & Missed Items Trend',
  last30Sub: 'Last 30 days · through yesterday',
  unitPercent: 'Unit: %',
  unitCount: 'Unit: tickets / items',

  // Report table
  noStatData: 'No statistics for the selected range',
  total: 'Total',
  dutyDetail: 'Attendance {rate} · Leave {leave} · Backup {backup} · Vacancy {vacancy}',

  // Column headers
  col: {
    missed: 'Missed Items',
    incidents: 'Incidents (P1/P2/P3/P4)',
    avgResponse: 'Avg. Response',
    avgResolve: 'Avg. Resolution',
    duty: 'Expected / Actual Duty (Leave · Backup · Vacancy)',
    impRate: 'Improvement Completion',
    metric: 'Metric',
    rule: 'Caliber',
    process: 'Calculation with Current Filters',
    rank: 'Rank',
    person: 'Person',
    bonus: 'Contribution Bonus',
    totalScore: 'Overall Score',
    source: 'Source & Algorithm',
    rawData: 'Raw Data',
    score: 'Metric Score',
    weight: 'Weight',
    weighted: 'Weighted Score'
  },

  // Caliber notes
  caliberTitle: 'Caliber Notes',
  caliberSubtitle: 'How each number is calculated',
  caliberName: {
    missed: 'Missed inspection items',
    incident: 'Incidents by severity',
    avgResponse: 'Avg. response time',
    avgResolve: 'Avg. resolution time',
    duty: 'Actual attendance (expected / actual)'
  },
  rule: {
    taskRate: 'Completed tasks ÷ tasks due. Only tasks dated no later than today count as "due"; future tasks are excluded from the denominator.',
    missed: 'Number of checklist items whose task date has passed but remain unchecked within the range (aggregated across templates, including planned tasks).',
    incident: 'Counted by incident "registration time" falling within the range; severity uses P1-P4 recorded at registration. The registrant maps the incident to the person dimension.',
    avgResponse: 'First timeline entry other than the registration minus the registration time, averaged. Incidents without any follow-up are excluded from the average but still count in the response-attainment denominator.',
    avgResolve: 'Close time minus registration time, closed incidents only.',
    duty: 'Expected = planned shifts up to today (including manual swaps/cancellations/additions by admins); actual = actual duty records (including backup and added shifts, excluding leave vacancies); attendance rate = actual ÷ expected, capped at 100%. Leave, backup and vacancy are shown for reference. Not applicable by project, shown as "—".',
    impRate: 'Improvements in "Verified" or "Closed" status ÷ improvements created within the range.'
  },
  caliberIncidentProcess: '{total} tickets (P1 {p1} / P2 {p2} / P3 {p3} / P4 {p4})',
  caliberDutyProcess: 'Expected {expected} shifts / Actual {actual} shifts / Leave {leave} / Backup {backup} / Vacancy {vacancy}, attendance rate {rate}',

  // Metric names
  metric: {
    taskRate: 'Task Completion',
    missRate: 'Missed Inspections',
    responseRate: 'Response Rate',
    responseRateFull: 'Incident Response Rate',
    improvementRate: 'Improvement Completion',
    attendanceRate: 'Attendance Rate',
    contributionBonus: 'Contribution Bonus'
  },

  // Units
  unitItem: 'items',
  minutes: '{v} min',

  // KPI weight settings
  weightConfigTitle: 'Metric Weight Settings',
  weightSum: 'Total weight {sum}',
  adjustWeights: 'Adjust Weights',
  managerOnly: 'Supervisor/Admin only',
  weightHint: 'The five metric weights (task completion, inspection misses, incident response SLA, improvement completion, attendance) must sum to exactly 100; the contribution bonus has its own percentage coefficient (0-100, 100 = 1.00×) that is not included in that total. Weights are adjusted and saved in the dialog by roles with admin rights and are read-only for regular duty officers; once saved, staff KPI and header weights take effect together.',
  formulaFoot: 'Overall score = Σ(metric score × weight) ÷ Σ weights in calculation + contribution bonus × bonus coefficient ÷ 100; weights are relative coefficients and the five metric weights must sum to exactly 100; a metric without data (e.g. no shifts) is excluded and weights are normalized automatically. The bonus coefficient defaults to 100 (1.00×): first publication of knowledge +2/article, manually created non-cancelled tasks +1/task, manual or task-to-incident registrations +1/incident, adopted improvements +2/item; each category is capped at +10 per period. Shared duty is counted as "shared + weighted": tasks and incidents are borne by everyone on duty, with ×1.2 for the actual completer/first responder and ×0.8 for other on-duty staff, and no factor when on duty alone; an individual rate may end up above or below 100%, and the overall score is not capped.',

  // KPI trend
  kpiTrendTitle: 'KPI Trend',
  trendPeriodsLabel: 'Last {n} periods · {scope}',
  pendingRanges: '{n} ranges pending backfill',
  jobsOk: 'Background jobs healthy',
  trendStaffHint: 'Filtering by person shows the scores and key rates of that person per period; choose "All staff" for the team average',
  noTrendData: 'No trend data',
  trendFoot: 'Each period is settled and persisted by background jobs; raw-data corrections recalculate within seconds and a full-window reconciliation runs daily. The curves track long-term changes in scores and key rates and are unaffected by on-page real-time recomputation.',

  // KPI table
  staffKpiTitle: 'Staff KPI · {period}',
  scheduledStat: 'Scheduled statistics',
  sortHint: 'Sorted by overall score · click a row for score details',
  noKpiData: 'No KPI data for the current period',
  weightOf: 'Weight {w}',
  bonusSub: 'Each category capped at +10',
  contributionShort: 'Knowledge {knowledge} · Tasks {task} · Incidents {incident} · Improvements {improvement}',
  dataSourceFoot: 'Data sources: task instances and creators (Task Center), incident registrants and sources (Incident Management), first published knowledge versions and authors (Knowledge Base), improvement review records (Improvement Plans), first follow-up times, actual duty records and plan projections. Historical periods read scheduled settlement results, and correcting raw data recalculates affected periods automatically.',
  sourceTitle: 'Metric Data Sources',

  // Weight source notes
  src: {
    taskRate: 'Shared duty: the tasks due for each person equal all tasks expiring that day; completions are weighted (×1.2 for the actual completer, ×0.8 for other on-duty staff, ×1.0 when alone); completion rate = weighted completions ÷ tasks due, may exceed 100%',
    missRate: 'Tasks that expired unfinished within the range are charged to everyone on duty that day; score = 100 - missed × 10, floor 0',
    responseRate: 'All incident owners (owner_ids) form the denominator; attained = first follow-up - registration ≤ severity threshold (P1 15min / P2 30min / P3 60min / P4 120min); attained volume is weighted (first responder ×1.2, other owners ×0.8, single owner ×1.0), no follow-up counts as not attained',
    improvementRate: 'Improvements in "Verified" or "Closed" status ÷ improvements created within the range',
    attendanceRate: 'Actual ÷ expected: expected = planned shifts in duty records (manual adjustments included; leave without backup still counts as expected); actual = shifts with a check-in record that day (logging in checks in automatically, manual check-in also available; backup and added shifts included). Historical dates before check-in launch compute actual from duty records',
    bonus: 'One combined contribution bonus, included in the overall score via the contribution bonus weight: first published knowledge +2/article, manually created non-cancelled tasks +1/task, manual or task-to-incident registrations +1/incident, adopted improvements +2/item; each category is capped at 10 points per period and attributed to author/creator/registrant/submitter.',
    bonusWeight: 'Percentage coefficient of the contribution bonus, default 100 (1.00×); contribution bonus = raw points of the four categories × this coefficient ÷ 100; set to 0 to exclude the bonus'
  },

  // Weight dialog
  weightDialogTitle: 'Adjust KPI Metric Weights',
  weightDialogHint: 'The five metric weights must sum to exactly 100; the contribution bonus coefficient can be set freely (0-100) and is not included in the total; changes only apply to a draft and take effect after clicking "Save Weights"; cancelling does not change current scores.',
  normalizeHint: 'The five metric weights must sum to exactly 100; metrics without data are excluded and weights normalized automatically; the contribution bonus coefficient is set independently (0-100) and is not included in the total',
  resetDefaults: 'Restore Defaults',
  saveWeights: 'Save Weights',
  weightInvalid: 'The five metric weights must sum to exactly 100 and each be an integer 0-100; the contribution bonus coefficient must be an integer 0-100',
  weightsSaved: 'Weights saved; KPI statistics and headers updated together',

  // Score details
  detailTitle: 'KPI Score Details · {name}',
  detailScoreLine: 'Overall score ({period}): weighted base score {base} + contribution bonus {bonus}',
  detailFormulaHead: 'Overall score = Σ(metric score × weight) ÷ Σ weights used + contribution bonus × bonus coefficient (÷ 100). Weights used total {used}; weighted base score = ',
  detailFormulaTail: '÷ {used} = {base}, plus contribution bonus {bonusRaw} × {bonusWeight} = {bonus} → ',
  detailFormulaEnd: '.',
  sharedWeightHint: 'Shared duty weighting: tasks and incidents are borne by everyone on duty, ×1.2 for the actual completer/first responder, ×0.8 for other on-duty staff, ×1.0 when on duty alone; with weighted volumes an individual rate can exceed 100%, and the overall score is not capped. Contribution bonus follows the actual contributor: knowledge to the author, tasks to the creator, incidents to the registrant, and adopted improvements to the submitter, regardless of who executes or drives them.',
  checkEntryHint: 'Verification: check manual task registrations by creator in Task Center, incidents by registrant and source in Incident Management, first published versions by author in Knowledge Base, and improvements by submitter and review date in Improvement Plans; verify shifts and leave in Scheduling.',
  raw: {
    taskRate: 'Weighted completions {done} ÷ {due} tasks due (×1.2 for the actual completer / ×0.8 for other on-duty staff)',
    missRate: '{n} missed, score 100 - {n}×10',
    responseRate: 'Weighted attained {ok} ÷ {n} owned incidents (first responder ×1.2 / other owners ×0.8; P1≤15min / P2≤30min / P3≤60min / P4≤120min)',
    improvementRate: 'Completed {done} ÷ {total} improvements',
    attendanceRate: 'Expected {expected} shifts, actual {actual} shifts (actual per check-in records)',
    contributionBonus: 'Knowledge {knowledge} ×2 = {knowledgeScore}; task registrations {task} ×1 = {taskScore}; incident registrations {incident} ×1 = {incidentScore}; adopted improvements {improvement} ×2 = {improvementScore}. Each category is capped at 10 points; their sum is this contribution bonus.'
  },

  // Charts
  chartIncidents: 'Incidents',
  chartMissed: 'Missed items',
  chartAvgScore: 'Avg. Overall Score',
  chartAvgBonus: 'Avg. Contribution Bonus',

  // Misc
  allProjectAvg: 'All-project average',
  ungrouped: 'Ungrouped',
  periodMonth: '{month}/{year}',
  periodQuarter: '{year} Q{q}',
  periodYear: '{year}'
}
