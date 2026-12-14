export default {
  // 标签页
  tabs: {
    users: 'ユーザープロフィール',
    teams: 'チームとシフト定義',
    dict: 'データ辞書',
    handover: '業務引き継ぎ',
    sla: 'SLA とデータ'
  },
  // 通用词条
  team: 'チーム',
  shift: 'シフト',
  noTeam: '未割り当て',
  role: 'ロール',
  effectiveDate: '発効日',
  scope: '引き継ぎ範囲',
  // 人员档案
  users: {
    title: 'ユーザープロフィール',
    currentIdentity: '現在のロール：',
    add: 'ユーザー追加',
    name: '氏名',
    empNo: '社員番号',
    email: 'メールアドレス',
    phone: '電話番号',
    currentBadge: '本人',
    active: '有効',
    inactive: '無効',
    adminProtected: '管理者アカウントは保護されています',
    handoverButton: '業務引き継ぎ',
    changePassword: 'パスワード変更',
    empty: 'ユーザーがいません',
    foot: '社員番号とメールアドレスのどちらでもログインでき、初期パスワードは 123456 です。無効化されたユーザーはログインできず、シフトに割り当てられず、代役としても選択できません。退職・異動・長期休暇の場合は「業務引き継ぎ」を使い、進行中のタスク・障害・プロジェクト・シフト計画・改善項目を一括で引き継いでください。'
  },
  // 班组
  teams: {
    title: 'チーム',
    add: 'チーム追加',
    memberCount: '人数',
    empty: 'チームがありません',
    foot: 'チームはシフトのグループ分けとレポートのチーム別集計に使用されます。'
  },
  // 班次定义
  shifts: {
    title: 'シフト定義',
    add: 'シフト追加',
    empty: 'シフトがありません',
    foot: 'シフトの色はシフト表やレポートの識別に使用されます。変更しても既に生成されたタスクインスタンスには影響しません。'
  },
  // 数据字典
  dict: {
    title: 'データ辞書設定',
    hint: '障害分類 / 帰属結論 / デプロイ環境 / 障害レベルは管理者が一元管理し、保存後は関連するフォーム・表示・統計に即時反映されます',
    totalItems: '辞書項目：全 {total} 件',
    fixed: '固定列挙',
    add: '{title}を追加',
    code: 'コード',
    remarkCol: '説明 / 対処提案',
    opsBadge: '運用責任',
    empty: '辞書項目がありません',
    fallbackTitle: '辞書',
    example: '例：{example}',
    exampleAttribution: '変更ロールバックの不徹底',
    exampleCategory: 'ストレージとバックアップ',
    exampleEnvironment: '本番',
    panel: {
      incident_category: '障害分類',
      attribution: '帰属結論',
      environment: 'デプロイ環境',
      level: '障害レベル'
    },
    foot: '辞書はコードで履歴データと紐付きます：参照済みの項目は削除できず、名称は変更できます（履歴にも新しい名称が表示されます）；コードは作成後に変更できません。障害レベルは固定列挙（対応時間制限と KPI 計算に関連）で、名称と説明のみ変更できます。デプロイ環境はプロジェクト・タスク・障害・接続トークンの環境帰属に使用されます。'
  },
  // 字典用途说明
  dictExplain: {
    attribution: '帰属結論は障害クローズ、再発障害分析、KPI の運用責任集計に使用されます。',
    incident_category: '障害分類は障害登録、再発障害の識別、ナレッジベースとの紐付けに使用されます。',
    environment: 'デプロイ環境はプロジェクトのデプロイ可能環境、およびタスク・障害・アラート接続トークンの環境帰属に使用されます。',
    level: '障害レベルは対応時間制限、レポート、KPI 計算に関連し、コードは P1-P4 で固定、表示名のみ変更できます。'
  },
  // 字典弹窗
  dictForm: {
    editTitle: '{title}を編集',
    addTitle: '{title}を追加',
    codeHint: 'コードは履歴データと紐付くため、作成後は変更できません。',
    opsCheck: '運用責任として計上（帰属統計と責任リマインダーに影響）',
    savedHint: '追加項目は保存後、関連ドロップダウンですぐに選択できます。',
    remarkPlaceholderAttribution: '対応する改善方向または制約措置',
    remarkPlaceholderLevel: '対応時間制限と処理要件',
    remarkPlaceholderDefault: '典型的なシナリオまたは判断基準'
  },
  // 工作交接记录
  handoverList: {
    title: '業務引き継ぎ記録',
    subtitle: '退職 / 異動 / 長期休暇',
    no: '番号',
    fromTo: '異動者 → 引き受け人',
    operatorTime: '担当者 / 処理時刻',
    disabledBadge: '元アカウントは無効化済み',
    stat: 'タスク {tasks} · 障害 {incidents} · プロジェクト {projects} · シフト {plans} · 改善 {improvements}',
    empty: '引き継ぎ記録はまだありません。人事異動の際はユーザープロフィールで「業務引き継ぎ」をクリックしてください',
    foot: '引き継ぎでは進行中のタスク・未クローズの障害・プロジェクト責任者・シフト計画・改善項目を一括で移管し、監査ログに記録されます。シフトは処理日から引き受け人が担当し、過去のシフトと完了済みタスクは変わりません。'
  },
  // SLA
  sla: {
    title: 'SLA 制限時間',
    save: 'SLA を保存',
    level: 'レベル',
    response: '対応制限（分）',
    resolve: '解決制限（分）',
    empty: 'SLA 設定がありません',
    foot: 'SLA は障害対応のカウントダウンとタイムアウト集計に使用されます。障害レベルごとに対応・解決の制限時間（分）を設定し、保存をクリックすると反映されます。'
  },
  // 数据与演示
  data: {
    title: 'データとデモ',
    hint: 'すべてのデータはサーバーのデータベースに保存され、ページを更新・再表示しても失われません。現在、タスクインスタンス {tasks} 件、障害チケット {incidents} 件、改善項目 {improvements} 件、監査ログ {audit} 件です。'
  },
  // 人员弹窗
  userForm: {
    editTitle: 'ユーザー編集 · {name}',
    emailLabel: 'メールアドレス（ログイン可）',
    password: '初期パスワード',
    hintEdit: 'パスワードは一覧の「パスワード変更」から設定できます。本人も右上のメニューから変更可能です。',
    hintNew: '新規ユーザーはすぐにログインできます（社員番号またはメールアドレス + 初期パスワード）。'
  },
  passwordForm: {
    title: 'パスワード変更 · {name}',
    newPassword: '新しいパスワード',
    confirmPassword: '新しいパスワード（確認）',
    passwordPlaceholder: '6文字以上',
    hint: '変更はすぐに有効になり、監査ログに記録されます。新しいパスワードは安全な方法で本人に伝えてください。',
    required: '新しいパスワードを入力してください',
    minLength: 'パスワードは6文字以上で入力してください',
    mismatch: '入力したパスワードが一致しません',
    resetDefault: '初期パスワードに戻す',
    resetTitle: '初期パスワードに戻す',
    resetConfirm: '{name} のパスワードを初期値 123456 に戻しますか？'
  },
  // 班组弹窗
  teamForm: {
    editTitle: 'チーム編集 · {name}',
    name: 'チーム名',
    namePlaceholder: '例：運用三班',
    descPlaceholder: '担当するシステムの範囲'
  },
  // 班次弹窗
  shiftForm: {
    editTitle: 'シフト編集 · {name}',
    name: 'シフト名',
    namePlaceholder: '例：夜勤',
    startTime: '開始時刻',
    endTime: '終了時刻',
    color: '色',
    hint: 'シフトが日をまたぐ場合、終了時刻は開始時刻より前でもかまいません（例：22:00 - 06:00）。'
  },
  // 工作交接弹窗
  handoverForm: {
    title: '業務引き継ぎ · {name}',
    warn: '業務引き継ぎは退職・異動・長期休暇などの人事異動に使用します：進行中のタスク・未クローズの障害・担当プロジェクト・シフト計画・改善項目を一括で引き継ぎ、引き継ぎ記録を生成します。日々のシフト交代や個人の一時的な転送はこのフローの対象外です。',
    counts: '進行中タスク {tasks} · 未クローズ障害 {incidents} · 担当プロジェクト {projects} · シフト計画 {plans} · 改善項目 {improvements}',
    type: '異動タイプ',
    toUser: '引き受け人',
    toUserPlaceholder: '引き受け人を選択',
    desc: '引き継ぎ説明',
    descPlaceholder: '例：{name} は職務変更により別チームへ異動するため、担当の点検タスク・プロジェクト責任者・改善項目を引き継ぎします。受け取った後、確認のうえ引き続きフォローしてください',
    disableCheck: '同時にこのアカウントを無効化する（退職後はログイン不可、シフト割り当てなし）',
    alreadyDisabled: 'このアカウントは既に無効化されています。',
    effectHint: '処理後すぐに反映されます：タスク責任者・障害処理担当・プロジェクト責任者・シフト計画・改善責任者が同時に変更され、監査ログに記録されます。',
    noPendingWork: '現在進行中の業務はありません。今回は人事異動の記録のみ行います。',
    confirm: '引き継ぎを実行',
    defaultToName: '引き受け人'
  },
  // 交接范围
  scopeLabel: {
    task: '進行中タスク',
    incident: '未クローズ障害',
    project: '担当プロジェクト',
    schedule: 'シフト計画（今日から）',
    improvement: '改善項目'
  },
  // 变动类型
  handoverType: {
    resign: '退職',
    transfer: '異動',
    longleave: '長期休暇',
    other: 'その他の人事異動',
    offboard: '退職'
  },
  // 消息提示
  msg: {
    empNoNameRequired: '社員番号と氏名は必須です',
    userSaved: 'ユーザー情報を保存しました',
    userDisabled: 'アカウントを無効化しました',
    userEnabled: 'アカウントを有効化しました',
    passwordChanged: 'パスワードを変更しました',
    passwordResetDefault: 'パスワードを初期値に戻しました',
    teamNameRequired: 'チーム名は必須です',
    teamUpdated: 'チームを更新しました',
    teamCreated: 'チームを作成しました',
    deleted: '削除しました',
    shiftNameRequired: 'シフト名は必須です',
    shiftTimeRequired: '開始・終了時刻を選択してください',
    shiftSaved: 'シフトを保存しました',
    dictNameRequired: '名称は必須です',
    dictSaved: '辞書を保存し、関連ドロップダウンを更新しました',
    slaMinutesInvalid: '対応・解決の制限時間は 0 より大きくなければなりません',
    slaSaved: 'SLA 設定を保存しました',
    noCandidate: '業務を引き受けられる在職者がいません',
    pickToUser: '引き受け人を選択してください',
    sameUser: '引き継ぎ元と引き受け人は同一にできません',
    pickEffectiveDate: '発効日を選択してください',
    fillDesc: '引き継ぎ説明を入力してください',
    handoverDone: '引き継ぎ完了：タスク {tasks}、障害 {incidents}、プロジェクト {projects}、シフト計画 {plans}、改善項目 {improvements} → {name}'
  },
  // 确认对话框
  confirm: {
    disableTitle: 'アカウント無効化 · {name}',
    disableUser: '無効化するとこのアカウントはログインできなくなり、シフト計画は自動的に昨日までで終了し、新しいタスクは生成されず、代役としても選択されません。進行中のタスク・障害・プロジェクト・改善項目は自動では引き継がれないため、担当不在を避けるために先に「業務引き継ぎ」で移管してください。無効化しますか？',
    disableOk: 'それでも無効化',
    deleteTeamTitle: 'チーム削除',
    deleteTeam: '「{name}」を削除しますか？メンバーがいるチームは削除できません。',
    deleteDictTitle: '{title}を削除',
    deleteDict: '「{name}」を削除しますか？履歴データから参照されている辞書項目は削除できません。'
  }
}
