export default {
  // タブと共通操作
  tabStaff: 'メンバー別',
  tabProject: 'プロジェクト別',
  tabTime: '期間別',
  tabTrend: '推移',
  printExportPdf: '印刷 / PDF 出力',
  report: 'レポート',

  // フィルター
  staff: 'メンバー',
  allStaff: '全メンバー',
  allStaffAvg: '全メンバー（平均）',
  allStaffShort: '全員',
  project: 'プロジェクト',
  allProjects: '全プロジェクト',
  projectColon: 'プロジェクト：{name}',
  scopeColon: '範囲：{scope}',
  period: '期間',
  timeRange: '期間範囲',
  granularity: '粒度',
  gMonth: '月',
  gQuarter: '四半期',
  gYear: '年',
  periodsCount: '期間数',
  last6Periods: '直近 6 期',
  last12Periods: '直近 12 期',
  range7: '直近 7 日',
  range30: '直近 30 日',
  range90: '直近 90 日',
  rangeMonth: '今月',
  rangeQuarter: '今四半期',
  rangeYear: '今年',
  byMonth: '月別',
  byQuarter: '四半期別',
  byYear: '年別',
  ptMonth: '月次',
  ptQuarter: '四半期',
  ptYear: '年度',

  // 軸とタイトル
  dimStaff: 'メンバー',
  dimProject: 'プロジェクト',
  dimPeriod: '期間',
  titleStaff: 'メンバー別レポート',
  titleProject: 'プロジェクト別レポート',
  titleTime: '期間別レポート',

  // 確定状況
  recalcBadge: '増分再計算 · 日次照合',
  settledPrefix: '確定済み',
  settledSuffix: '日',
  latestPrefix: '最新',
  latestSettledPrefix: '最新確定',
  caliberVersion: '集計基準バージョン',
  recalcNote: '履歴データ修正後は秒単位で再計算し、毎日全期間の照合を実施',

  // 期間とヒント
  rangeHint: '集計期間：{from} 〜 {to}（{label}）。明細はリアルタイム計算、推移と履歴期間は定期集計結果を使用します。',
  trendRangeHint: '推移は昨日までの確定結果（増分再計算＋日次照合）を表示し、メンバー・プロジェクトの絞り込みも有効です。履歴データ修正後は自動で再計算されます。',
  realtimeNote: '明細はリアルタイム計算。推移と履歴期間は定期集計結果を参照',
  trendHint: '推移は確定済みの日次集計表を直接参照し、リアルタイム集計は行いません。タスク・当番・休暇・障害・改善のいずれかのデータが修正されると、該当日の統計が自動で再計算され、曲線が更新されます。',
  settlementNote: '確定方式：書き込み操作は同一トランザクション内で対象日を登録し、確定後に秒単位の増分再計算を実行。毎日 120 日ウィンドウの全量照合を保険として実施します。タスク・当番・休暇・障害・改善の変化はいずれも該当日の再計算をトリガーし、推移と履歴レポートは確定結果を参照するため、集計基準の一貫性と追跡可能性が保証されます。',

  // 推移カード
  rateTrendTitle: '完了率・出勤率の推移',
  incidentTrendTitle: '障害・漏れの推移',
  last30Sub: '直近 30 日 · 昨日まで',
  unitPercent: '単位：%',
  unitCount: '単位：件 / 項目',

  // レポート表
  noStatData: '選択した期間の統計データはありません',
  total: '合計',
  dutyDetail: '出勤率 {rate} · 休暇 {leave} · 代勤 {backup} · 欠勤 {vacancy}',

  // 表ヘッダー
  col: {
    missed: '未実施項目',
    incidents: '障害数（P1/P2/P3/P4）',
    avgResponse: '平均初動',
    avgResolve: '平均処理',
    duty: '勤務予定 / 実績（休暇 · 代勤 · 欠勤）',
    impRate: '改善完了率',
    metric: '指標',
    rule: '集計基準',
    process: '現在の絞り込みでの計算過程',
    rank: '順位',
    person: 'メンバー',
    bonus: '貢献ボーナス',
    totalScore: '総合スコア',
    source: '取得元と計算方法',
    rawData: '元データ',
    score: '指標スコア',
    weight: '重み',
    weighted: '加重スコア'
  },

  // 集計基準の説明
  caliberTitle: '集計基準の説明',
  caliberSubtitle: '各数値の算出方法',
  caliberName: {
    missed: '未実施項目数',
    incident: '障害件数と重要度分布',
    avgResponse: '平均初動時間',
    avgResolve: '平均処理時間',
    duty: '実出勤（予定 / 実績）'
  },
  rule: {
    taskRate: '完了タスク数 ÷ 完了予定タスク数。タスク日は今日までのもののみ「完了予定」として数え、未来の日付のタスクは分母に含めません。',
    missed: '集計期間内でタスク日が到来済みだがチェックが未完了の項目数（テンプレート横断で集計、計画タスクを含む）。',
    incident: '障害の「登録時刻」が期間内のものをカウントし、重要度は登録時に記録された P1〜P4 を使用。登録者によりメンバー軸へ帰属させます。',
    avgResponse: '「登録」以外の最初のタイムライン記録の時刻 − 登録時刻の平均。フォローアップ記録のない障害は平均から除外しますが、初動達成率の分母には含めます。',
    avgResolve: 'クローズ時刻 − 登録時刻。クローズ済みの障害のみ対象。',
    duty: '予定 = 今日までの計画シフト（管理者の手動交代・取消・追加を含む）。実績 = 実際の当番記録（代勤・追加を含み、休暇による欠勤は含めない）。出勤率 = 実績 ÷ 予定、上限 100%。休暇・代勤・欠勤は比較用の数値です。プロジェクト軸では対象外のため「—」を表示します。',
    impRate: 'ステータスが「検証済み」または「クローズ」の改善項目 ÷ 期間内に作成された改善項目。'
  },
  caliberIncidentProcess: '{total} 件（P1 {p1} / P2 {p2} / P3 {p3} / P4 {p4}）',
  caliberDutyProcess: '予定 {expected} シフト / 実績 {actual} シフト / 休暇 {leave} / 代勤 {backup} / 欠勤 {vacancy}、出勤率 {rate}',

  // 指標名
  metric: {
    taskRate: 'タスク完了率',
    missRate: '点検漏れ',
    responseRate: '対応達成率',
    responseRateFull: '障害対応達成率',
    improvementRate: '改善完了率',
    attendanceRate: '実出勤率',
    contributionBonus: '貢献ボーナス'
  },

  // 単位
  unitItem: '件',
  minutes: '{v} 分',

  // KPI ウェイト設定
  weightConfigTitle: '指標ウェイト設定',
  weightSum: 'ウェイト合計 {sum}',
  adjustWeights: 'ウェイト調整',
  managerOnly: '主管・管理者のみ調整可能',
  weightHint: '5 つの指標ウェイト（タスク完了率・点検漏れ・障害初動対応達成率・改善完了率・実出勤率）の合計は必ず 100 にする必要があります。貢献ボーナスは別途パーセント係数（0-100、100 = 1.00 倍）で設定し、この合計には含まれません。ウェイトは管理権限を持つロールがダイアログで一括調整・保存し、一般の当番者は閲覧のみ可能です。保存後、メンバー KPI と表ヘッダーのウェイトが同期して反映されます。',
  formulaFoot: '総合スコア = Σ（指標スコア × ウェイト）÷ Σ 計算対象のウェイト + 貢献ボーナス × 貢献ボーナス係数 ÷ 100。ウェイトは相対係数であり、合計が 100 を超えても構いません。データのない指標（シフトなし等）は計算対象外となり、ウェイトは自動で正規化されます。貢献ボーナス係数の既定値は 100（1.00 倍）：知識の初回公開 +2/件、手動作成かつ未取消のタスク +1/件、手動または点検からの障害登録 +1/件、改善採用 +2/件。各区分の上限は1期間あたり +10 点です。複数人当番は「共同負担 + 加重」で計算：タスクと障害は当番者全員で共同負担し、実際の完了者・初動対応者の完了量 ×1.2、その他の当番者 ×0.8、単独当番は係数なし。単項目の完了率は100%を超える場合も下回る場合もあり、総合スコアに上限はありません。',

  // KPI 推移
  kpiTrendTitle: 'KPI 推移',
  trendPeriodsLabel: '直近 {n} 期 · {scope}',
  pendingRanges: 'バックグラウンドタスクの未実行期間 {n} 件',
  jobsOk: 'バックグラウンドタスク正常',
  trendStaffHint: 'メンバーで絞り込むと、そのメンバーの各期スコアと主要率を表示します。「全メンバー」を選択するとチーム平均を表示します',
  noTrendData: '推移データはありません',
  trendFoot: '各期間はバックグラウンドタスクにより確定・永続化され、元データ修正後は秒単位で再計算、日次で全期間照合します。曲線はスコアと主要率の長期変化の観察用で、ページ上のリアルタイム再計算の影響を受けません。',

  // KPI 表
  staffKpiTitle: '{period} メンバー KPI',
  scheduledStat: '定期集計',
  sortHint: '総合スコア順 · 行をクリックで採点明細を表示',
  noKpiData: '現在の期間の評価データはありません',
  weightOf: 'ウェイト {w}',
  bonusSub: '各区分の上限 +10',
  contributionShort: '知識 {knowledge} · タスク {task} · 障害 {incident} · 改善 {improvement}',
  dataSourceFoot: 'データソース：タスクインスタンスと作成者（タスクセンター）、障害の登録者と発生元（障害管理）、知識の初回公開版と作者（ナレッジベース）、改善の承認記録（改善計画）、初回フォローアップ時刻、実当番記録と計画投影。履歴期間は定期確定結果を参照し、元データ修正後は該当期間が自動で再計算されます。',
  sourceTitle: '指標の取得元',

  // ウェイトの出典説明
  src: {
    taskRate: '当番共同負担：各メンバーの完了予定タスク数 = 当日の全期限到来タスク。完了量は加重（実際の完了者 ×1.2、その他の当番者 ×0.8、単独 ×1.0）。完了率 = 加重完了量 ÷ 完了予定数、100% を超える場合あり',
    missRate: '期間内で期限到来・未完了のタスクは当日の全当番者に計上。スコア = 100 − 漏れ数 × 10、下限 0',
    responseRate: '障害責任者（owner_ids）全員が分母。達成 = 初回フォローアップ時刻 − 登録時刻 ≤ 重要度しきい値（P1 15分 / P2 30分 / P3 60分 / P4 120分）。達成量は加重（初動対応者 ×1.2、その他の責任者 ×0.8、単独 ×1.0）、未フォローアップは未達成として計上',
    improvementRate: 'ステータスが「検証済み」または「クローズ」の改善項目 ÷ 期間内に作成された改善項目',
    attendanceRate: '実績 ÷ 予定：予定 = 当番記録の計画シフト数（手動調整を含む。休暇で代勤なしでも予定に計上）。実績 = 当日に打刻記録のあるシフト数（ログイン操作で自動打刻、手動打刻も可能。代勤・追加を含む）。打刻機能導入前の履歴日は当番記録を実績として計上',
    bonus: '1 つの貢献ボーナスに統合し、貢献ボーナス係数で総合スコアに算入：知識の初回公開 +2/件、手動作成かつ未取消のタスク +1/件、手動または点検からの障害登録 +1/件、改善採用 +2/件。各区分の上限は1期間10点で、作者/作成者/登録者/提出者に帰属します。',
    bonusWeight: '貢献ボーナスのパーセント係数（既定値 100、100 = 1.00 倍）。貢献ボーナス = 4 区分の元スコア合計 × この係数 ÷ 100。0 にすると貢献ボーナスを加算しません'
  },

  // ウェイトダイアログ
  weightDialogTitle: 'KPI 指標ウェイトの調整',
  weightDialogHint: '5 つの指標ウェイトの合計は必ず 100 にする必要があります。貢献ボーナス係数は自由に設定できます（0-100、合計に含まれません）。調整はドラフトにのみ適用され、「ウェイトを保存」をクリックして初めて反映されます。キャンセルしても現在のスコアは変わりません。',
  normalizeHint: '5 つの指標ウェイトの合計は必ず 100 にする必要があります。データのない指標は対象外となり、ウェイトは自動で正規化されます。貢献ボーナス係数は独立して設定し（0-100）、合計には含まれません',
  resetDefaults: 'デフォルトに戻す',
  saveWeights: 'ウェイトを保存',
  weightInvalid: '5 つの指標ウェイトの合計が 100 であること、および各値が 0-100 の整数である必要があります。貢献ボーナス係数は 0-100 の整数で入力してください',
  weightsSaved: 'ウェイトを保存しました。KPI 集計と表ヘッダーが同期更新されます',

  // 採点明細
  detailTitle: 'KPI 採点明細 · {name}',
  detailScoreLine: '総合スコア（{period}）：加重基本スコア {base} + 貢献ボーナス {bonus}',
  detailFormulaHead: '総合スコア = Σ（指標スコア × ウェイト）÷ Σ 加重対象ウェイト + 貢献ボーナス × 貢献ボーナス係数（÷ 100）。加重対象ウェイト合計 {used}、加重基本スコア = ',
  detailFormulaTail: '÷ {used} = {base}、さらに貢献ボーナス {bonusRaw} × {bonusWeight} = {bonus} を加算 → ',
  detailFormulaEnd: '。',
  sharedWeightHint: '複数人当番の共同負担加重：タスクと障害は当番者全員で共同負担し、実際の完了者・初動対応者の完了量 ×1.2、その他の当番者 ×0.8、単独当番 ×1.0。完了量の加重後、単項目率は100%を超える場合があり、総合スコアに上限はありません。貢献ボーナスは実際の行為者に帰属：知識は作者、タスクは作成者、障害は登録者、改善採用は提出者であり、実行・推進の担当者かどうかは問いません。',
  checkEntryHint: '確認入口：タスクセンターで手動登録を作成者別、障害管理で登録者と発生元別、ナレッジベースで初回公開版を作者別、改善計画で提出者と承認日別に確認。シフトと休暇はシフト管理で確認します。',
  raw: {
    taskRate: '加重完了 {done} ÷ 完了予定 {due} 件の期限到来タスク（実際の完了者 ×1.2 / その他の当番者 ×0.8）',
    missRate: '漏れ {n} 件、スコア 100 − {n}×10',
    responseRate: '加重達成 {ok} 件 ÷ 担当障害 {n} 件（初動対応者 ×1.2 / その他の責任者 ×0.8。P1≤15分 / P2≤30分 / P3≤60分 / P4≤120分）',
    improvementRate: '完了 {done} ÷ 改善項目 {total} 件',
    attendanceRate: '予定 {expected} シフト、実績 {actual} シフト（実績は打刻記録ベース）',
    contributionBonus: '知識 {knowledge} 件 ×2 = {knowledgeScore} 点；タスク登録 {task} 件 ×1 = {taskScore} 点；障害登録 {incident} 件 ×1 = {incidentScore} 点；改善採用 {improvement} 件 ×2 = {improvementScore} 点。各区分は10点上限で、合計が本貢献ボーナスです。'
  },

  // チャート
  chartIncidents: '障害数',
  chartMissed: '漏れ項目',
  chartAvgScore: '平均総合スコア',
  chartAvgBonus: '平均貢献ボーナス',

  // その他
  allProjectAvg: '全プロジェクト平均',
  ungrouped: '未所属',
  periodMonth: '{year}年{month}月',
  periodQuarter: '{year}年 第{q}四半期',
  periodYear: '{year}年'
}
