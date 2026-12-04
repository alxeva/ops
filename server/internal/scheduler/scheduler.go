package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"github.com/robfig/cron/v3"

	"ops-server/internal/domain/entity"
	"ops-server/internal/domain/enum"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/service"
)

var pkgLog = logger.For("ops-server/internal/scheduler")

var jobTypes = map[string]bool{
	"duty_materialize": true,
	"task_generate":    true,
	"report_settle":    true,
	"kpi_settle":       true,
	"stat_reconcile":   true,
}

// Runner 执行按业务日期的后台任务，支持重放与补跑。
type Runner struct {
	S      *service.Services
	cron   *cron.Cron
	stop   chan struct{}
	locker *Locker
	bg     sync.WaitGroup // 跟踪后台 goroutine，供优雅停机等待
	deploy string         // 数据起点：首次迁移脚本的应用业务日期，自愈/对账不回补之前的数据
}

// 单个任务的锁租约；执行期间会自动续租。
const jobLease = 15 * time.Minute

func NewRunner(s *service.Services) *Runner {
	return &Runner{S: s, stop: make(chan struct{}), locker: NewLocker(s.Repo.DB)}
}

// TryLock 获取分布式锁，供启动准备等一次性流程使用。
func (r *Runner) TryLock(name string, ttl time.Duration) (func(), bool) {
	release, _, ok := r.locker.Acquire(name, ttl)
	return release, ok
}

// Background 以受跟踪的后台 goroutine 执行 fn，优雅停机时会等待其退出。
func (r *Runner) Background(fn func()) {
	r.bg.Add(1)
	go func() {
		defer r.bg.Done()
		fn()
	}()
}

// RunJob 执行指定类型的单个业务日期任务（手动补跑/重跑，不自动重试）。
// 已有成功执行记录的任务直接跳过；失败记录仍会重试。
// 多实例下同一任务只有持有锁的实例执行。
func (r *Runner) RunJob(jobType, date string) (int, error) {
	return r.run(jobType, date, false, true)
}

// RunJobMissing 供自愈调用：聚合检测已确认该班次缺失，跳过逐任务的成功检查以省一次数据库往返。
func (r *Runner) RunJobMissing(jobType, date string) (int, error) {
	return r.run(jobType, date, false, false)
}

// runScheduled 执行定时任务，失败时按策略自动重试。
func (r *Runner) runScheduled(jobType, date string) (int, error) {
	return r.run(jobType, date, true, true)
}

func (r *Runner) run(jobType, date string, allowRetry, checkDone bool) (int, error) {
	if !jobTypes[jobType] {
		return 0, apperr.BadRequest("不支持的任务类型")
	}

	// T+1 任务的业务日期最大为「预期业务日期」：今天的完整数据要到明天才结算，
	// 补跑今天只会产生误导性的成功记录，还会让明天的正常结算被幂等跳过
	for i := range dto.JobPlans {
		p := dto.JobPlans[i]
		if p.JobType == jobType && p.IntervalMin == 0 {
			if expected := p.Expected(time.Now()); date > expected {
				return 0, apperr.BadRequest(fmt.Sprintf(
					"%s 为 T+1 任务，业务日期最大为 %s（今天的数据尚未完整，无法结算）", jobType, expected))
			}
		}
	}

	if checkDone {
		var done entity.JobRun
		err := r.S.Repo.DB.Get(&done, r.S.Repo.DB.Rebind(
			"SELECT * FROM job_runs WHERE job_type = ? AND biz_date = ? AND status = ? LIMIT 1"),
			jobType, date, "success")
		if err == nil {
			pkgLog.Infof("[job] %s %s 已执行成功，跳过", jobType, date)
			return 0, nil
		}
		if !dbx.IsNoRows(err) {
			return 0, fmt.Errorf("查询任务执行记录: %w", err)
		}
	}

	release, lost, ok := r.locker.Acquire("job:"+jobType+":"+date, jobLease)
	if !ok {
		return 0, apperr.Conflict("任务正在其它实例执行，请稍后重试")
	}
	defer release()

	return r.runWithRetry(jobType, date, allowRetry, lost, func() (int, error) { return r.exec(jobType, date) })
}

// jobRetry 描述单次执行内的重试策略。
type jobRetry struct {
	enabled    bool
	maxRetries int // -1 表示不限次数
	interval   time.Duration
	deadline   time.Time
}

// retryPolicy 按每次触发独立重试：高频任务失败后间隔 30 秒、最多重试 3 次；
// T+1 任务每 5 分钟重试，08:00 后不再重试。重试次数不跨触发累计。
func (r *Runner) retryPolicy(jobType string) jobRetry {
	now := time.Now()
	switch jobType {
	case "duty_refresh":
		return jobRetry{enabled: true, maxRetries: 3, interval: 30 * time.Second}
	case "report_settle", "stat_reconcile", "kpi_settle":
	default:
		return jobRetry{}
	}
	deadline := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, now.Location())
	return jobRetry{enabled: true, maxRetries: -1, interval: 5 * time.Minute, deadline: deadline}
}

// runWithRetry 执行一次任务并记录尝试明细；失败时按策略重试，所有尝试归属同一条执行记录。
// lost 非空时：分布式锁续租失败（锁被接管或 DB 异常）会关闭该通道，下一次尝试前终止任务，
// 避免在无锁状态下与其它实例重复执行；当前正在执行的一次无法中断，依赖业务侧幂等。
func (r *Runner) runWithRetry(jobType, date string, allowRetry bool, lost <-chan struct{}, execFn func() (int, error)) (int, error) {
	lockLost := func() bool {
		if lost == nil {
			return false
		}
		select {
		case <-lost:
			return true
		default:
			return false
		}
	}
	policy := jobRetry{}
	if allowRetry {
		policy = r.retryPolicy(jobType)
	}
	runStart := time.Now()
	attemptStart := runStart
	// 任务开始即落库 running 记录：长任务执行中可见、进程中断也留痕，
	// 避免"执行了却无记录"的盲区（记录原本要等第一次尝试结束才写入）
	runID := r.insertRunRunning(jobType, date, runStart)
	attempt := 0
	var affected int
	var execErr error
	for {
		if lockLost() {
			r.markRunAborted(runID, attempt, affected, runStart, "分布式锁已丢失，任务中止")
			return affected, fmt.Errorf("分布式锁已丢失，终止任务 %s %s", jobType, date)
		}
		attempt++
		affected, execErr = execFn()
		// 统一以本次执行结束时刻为准，保证总耗时与各次尝试耗时口径一致
		finishedAt := time.Now()
		status, msg, stack := "success", "", ""
		if execErr != nil {
			status, msg, stack = "failed", execErr.Error(), string(debug.Stack())
		}
		if runID == 0 {
			// 启动时写入 running 记录失败，回退为结束后补写
			runID = r.insertRun(jobType, date, status, attempt, affected, runStart, finishedAt, msg, stack)
		} else {
			r.updateRun(runID, status, attempt, affected, runStart, finishedAt, msg, stack)
		}
		r.insertAttempt(runID, jobType, date, attempt, status, affected, attemptStart, finishedAt, msg, stack)
		if execErr == nil || !policy.enabled {
			break
		}
		if policy.maxRetries >= 0 && attempt > policy.maxRetries {
			break
		}
		now := time.Now()
		if !policy.deadline.IsZero() && !now.Add(policy.interval).Before(policy.deadline) {
			pkgLog.Warnf("[job] %s %s 已达重试截止时间，停止重试", jobType, date)
			break
		}
		pkgLog.Warnf("[job] %s %s 第 %d 次执行失败，%s 后重试: %v", jobType, date, attempt, policy.interval, execErr)
		select {
		case <-r.stop:
			r.markRunAborted(runID, attempt, affected, runStart, "服务停机，任务中止")
			return affected, execErr
		case <-lost:
			r.markRunAborted(runID, attempt, affected, runStart, "分布式锁已丢失，任务中止")
			return affected, fmt.Errorf("分布式锁已丢失，终止任务 %s %s", jobType, date)
		case <-time.After(policy.interval):
		}
		attemptStart = time.Now()
	}
	// 执行结果同时落日志与 job_runs：日志用于实时观察，执行记录用于页面展示与补跑判断
	cost := time.Since(runStart).Truncate(time.Millisecond)
	if execErr == nil {
		pkgLog.Infof("[job] %s %s 执行完成：影响 %d 行，%d 次尝试，耗时 %s", jobType, date, affected, attempt, cost)
	} else {
		pkgLog.Errorf("[job] %s %s 执行失败（%d 次尝试，耗时 %s）: %v", jobType, date, attempt, cost, execErr)
	}
	return affected, execErr
}

func (r *Runner) exec(jobType, date string) (int, error) {
	switch jobType {
	case "duty_materialize":
		n, err := r.S.Sched.MaterializeDay(date)
		if err != nil {
			return n, err
		}
		moved, _ := r.S.Tasks.SyncDutyDate(date)
		if date < dateutil.Today() {
			// 补跑历史日期可能增删值班任务，需重算当天统计
			_ = r.S.Repo.InsertDirtyRange(date, date, "duty_materialize", "job_run", nil, time.Now())
		}
		return n + moved, nil
	case "task_generate":
		return r.S.Tasks.GenerateForDate(date)
	case "report_settle":
		return 1, r.S.Analytics.SettleDay(date)
	case "kpi_settle":
		// T+1：每日结算当前月与上一月，跨月后历史周期已提前算好，页面只读取
		month := date[:7]
		prev := dateutil.Parse(month+"-01").AddDate(0, -1, 0).Format("2006-01")
		return 1, r.S.Analytics.SettleKPIPeriods("month", []string{prev, month})
	case "stat_reconcile":
		end := dateutil.Parse(date)
		start := end.AddDate(0, 0, -119).Format(dateutil.DateLayout)
		// 对账不回补数据起点之前的内容（刚部署的系统没有历史数据可对）
		if dep := r.deployDate(); dep != "" && dep > start {
			start = dep
		}
		if start > date {
			return 0, nil // 对账区间整体早于数据起点，无需执行
		}
		if err := r.S.Analytics.SettleRange(start, date); err != nil {
			return 0, err
		}
		return 120, nil
	}
	return 0, apperr.BadRequest("不支持的任务类型")
}

// insertRunRunning 在任务开始时创建 running 状态的执行记录（finished_at 为空）。
func (r *Runner) insertRunRunning(jobType, date string, startedAt time.Time) uint64 {
	db := r.S.Repo.DB
	id, err := dbx.InsertID(db, `INSERT INTO job_runs
		(job_type, biz_date, status, attempt, affected_rows, started_at, finished_at, error_msg, error_stack, trace_id, created_at, updated_at)
		VALUES (?, ?, 'running', 0, 0, ?, NULL, '', '', '', ?, ?)`,
		jobType, date, startedAt, startedAt, startedAt)
	if err != nil {
		pkgLog.Errorf("[job] 写入执行中记录失败: %v", err)
		return 0
	}
	return id
}

// markRunAborted 任务在尝试间隙被中止（锁丢失/停机）时，把 running 记录落为失败终态。
func (r *Runner) markRunAborted(runID uint64, attempt, affected int, startedAt time.Time, msg string) {
	if runID == 0 {
		return
	}
	r.updateRun(runID, "failed", attempt, affected, startedAt, time.Now(), msg, "")
}

// insertRun 为一次执行创建记录，返回执行 ID（INSERT + 取主键合并为一次往返）。
func (r *Runner) insertRun(jobType, date, status string, attempt, affected int, startedAt, finishedAt time.Time, errMsg, errStack string) uint64 {
	db := r.S.Repo.DB
	id, err := dbx.InsertID(db, `INSERT INTO job_runs
		(job_type, biz_date, status, attempt, affected_rows, started_at, finished_at, error_msg, error_stack, trace_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		jobType, date, status, attempt, affected, startedAt, finishedAt, errMsg, errStack, "", finishedAt, finishedAt)
	if err != nil {
		pkgLog.Errorf("[job] 写入执行记录失败: %v", err)
		return 0
	}
	return id
}

func (r *Runner) updateRun(id uint64, status string, attempt, affected int, startedAt, finishedAt time.Time, errMsg, errStack string) {
	set, args := dbx.BuildSet(map[string]interface{}{
		"status": status, "attempt": attempt, "affected_rows": affected,
		"started_at": startedAt, "finished_at": finishedAt, "error_msg": errMsg, "error_stack": errStack,
	})
	args = append(args, id)
	if _, err := r.S.Repo.DB.Exec(r.S.Repo.DB.Rebind("UPDATE job_runs SET "+set+" WHERE id = ?"), args...); err != nil {
		pkgLog.Errorf("[job] 更新执行记录失败: %v", err)
	}
}

func (r *Runner) insertAttempt(runID uint64, jobType, date string, attempt int, status string, affected int, startedAt, finishedAt time.Time, errMsg, errStack string) {
	_, err := r.S.Repo.DB.Exec(r.S.Repo.DB.Rebind(`INSERT INTO job_run_attempts
		(run_id, job_type, biz_date, attempt, status, affected_rows, started_at, finished_at, error_msg, error_stack, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		runID, jobType, date, attempt, status, affected, startedAt, finishedAt, errMsg, errStack, finishedAt)
	if err != nil {
		pkgLog.Errorf("[job] 写入尝试明细失败: %v", err)
	}
}

// Replay 按业务日期升序重放任务，用于补跑。
func (r *Runner) Replay(jobType, from, to string) (int, error) {
	if !jobTypes[jobType] {
		return 0, apperr.BadRequest("不支持的任务类型")
	}
	if from == "" {
		from = dateutil.Today()
	}
	if to == "" {
		to = from
	}
	if to < from {
		return 0, apperr.BadRequest("结束日期不得早于开始日期")
	}
	count := 0
	cur := dateutil.Parse(from)
	end := dateutil.Parse(to)
	for !cur.After(end) {
		date := cur.Format(dateutil.DateLayout)
		if _, err := r.RunJob(jobType, date); err != nil {
			return count, fmt.Errorf("%s %s: %w", jobType, date, err)
		}
		count++
		cur = cur.AddDate(0, 0, 1)
	}
	return count, nil
}

// Start 启动定时任务与脏区间处理循环。
func (r *Runner) Start(loc *time.Location) {
	r.cron = cron.New(cron.WithLocation(loc))
	_, _ = r.cron.AddFunc("5 0 * * *", func() {
		_, _ = r.runScheduled("duty_materialize", dateutil.Today())
	})
	// 当班物化高频刷新：按整 5 分钟对齐执行，保证页面展示的下次执行时间与漏跑判断一致。
	_, _ = r.cron.AddFunc("*/5 * * * *", r.refreshDuty)
	_, _ = r.cron.AddFunc("10 1 * * *", func() {
		_, _ = r.runScheduled("task_generate", dateutil.Today())
	})
	_, _ = r.cron.AddFunc("0 3 * * *", func() {
		yesterday := dateutil.AddDays(dateutil.Today(), -1)
		_, _ = r.runScheduled("report_settle", yesterday)
		_, _ = r.runScheduled("stat_reconcile", yesterday)
	})
	_, _ = r.cron.AddFunc("0 4 * * *", r.cleanup)
	_, _ = r.cron.AddFunc("0 5 * * *", func() {
		r.SelfHeal()
	})
	r.cron.Start()
	pkgLog.Infof("[scheduler] 定时任务已启动：当班物化、任务生成、报表结算、统计对账、清理与自愈")
	// 启动后立即刷新一次当天当班，避免等待首个 5 分钟周期
	r.Background(r.refreshDuty)
	r.Background(r.dirtyLoop)
}

// refreshDuty 周期性重算当日当班记录；多实例下用短锁避免重复执行。
func (r *Runner) refreshDuty() {
	release, _, ok := r.locker.Acquire("duty_refresh", 4*time.Minute)
	if !ok {
		pkgLog.Debugf("[duty] 其它实例正在刷新当班，本轮跳过")
		return
	}
	defer release()
	_, _ = r.runWithRetry("duty_refresh", dateutil.Today(), true, nil, func() (int, error) {
		return r.S.Sched.RefreshToday()
	})
}

// CatchUp 启动补跑：最近若干天的当班记录、任务与报表。
// selfHealWindow 各任务自愈的回看窗口（天）：距最近一次成功最多补多少天。
// stat_reconcile/kpi_settle 每次运行覆盖整段周期（120 天窗口/当月+上月），仅需补最近一班。
func selfHealWindow(jobType string) int {
	switch jobType {
	case enum.JobDutyMaterialize, enum.JobTaskGenerate:
		return 7
	case enum.JobReportSettle:
		return 30
	default:
		return 1
	}
}

// deployDate 数据起点：首次迁移脚本的应用业务日期。部署之前不存在任何业务数据，
// 自愈与统计对账不回补该日期之前的内容。
func (r *Runner) deployDate() string {
	if r.deploy != "" {
		return r.deploy
	}
	// parseTime=True 时 DATE() 返回 time.Time；用 NullString 接收会被 sql 包隐式格式化为 RFC3339，
	// 导致对账区间解析失败并回算全量历史（见 settleRange 的日期校验），必须用 NullTime 再显式格式化。
	var d sql.NullTime
	if err := r.S.Repo.DB.Get(&d, "SELECT DATE(MIN(applied_at)) FROM schema_migrations"); err == nil && d.Valid {
		r.deploy = d.Time.Format(dateutil.DateLayout)
		pkgLog.Infof("[selfheal] 数据起点（首次迁移日期）：%s", r.deploy)
	}
	return r.deploy
}

// SelfHeal 启动/定时自愈：检测每类任务缺失的最小日期范围并补跑。
// 单条聚合查询拿到各任务最近一次成功的业务日期，与「期望业务日期」比对：
//   - 已到位：零补跑，直接结束（健康库的自愈只花一条查询的时间）
//   - 有缺口：仅补「最近成功日期 + 1 ~ 期望日期」的最小区间，且不早于数据起点
func (r *Runner) SelfHeal() {
	now := time.Now()
	deploy := r.deployDate()

	// 一条聚合查询获取每类任务最近一次成功的业务日期
	latest := map[string]string{}
	var rows []struct {
		JobType   string `db:"job_type"`
		LatestBiz string `db:"latest_biz"`
	}
	if err := r.S.Repo.DB.Select(&rows, r.S.Repo.DB.Rebind(
		"SELECT job_type, MAX(biz_date) AS latest_biz FROM job_runs WHERE status = 'success' GROUP BY job_type")); err == nil {
		for _, row := range rows {
			latest[row.JobType] = row.LatestBiz
		}
	} else {
		pkgLog.Warnf("[selfheal] 读取任务成功记录失败，按完整窗口自愈: %v", err)
	}

	for _, p := range dto.JobPlans {
		if p.IntervalMin > 0 {
			continue // 高频任务（当班刷新）由 cron 周期自身保证，无需补跑
		}
		expected := p.Expected(now)
		last := latest[p.JobType]
		if last >= expected {
			continue // 已自愈到位
		}
		// 补跑起点：max(最近成功日期 + 1, 期望日期 - 回看窗口 + 1, 数据起点)；
		// 若起点晚于期望日期（如刚部署、期望班次早于部署时间），只补期望日期这一班以消除漏跑标记
		start := dateutil.Parse(expected).AddDate(0, 0, -(selfHealWindow(p.JobType) - 1)).Format(dateutil.DateLayout)
		if next := dateutil.Parse(last).AddDate(0, 0, 1).Format(dateutil.DateLayout); last != "" && next > start {
			start = next
		}
		if deploy > start {
			start = deploy
		}
		if start > expected {
			start = expected
		}
		pkgLog.Infof("[selfheal] %s 缺口 %s ~ %s，开始补跑", p.JobType, start, expected)
		for d := dateutil.Parse(start); !d.After(dateutil.Parse(expected)); d = d.AddDate(0, 0, 1) {
			date := d.Format(dateutil.DateLayout)
			if _, err := r.RunJobMissing(p.JobType, date); err != nil {
				pkgLog.Warnf("[selfheal] %s %s 补跑失败: %v", p.JobType, date, err)
			}
		}
	}
}

func (r *Runner) dirtyLoop() {
	// 空闲时低频轮询，且先做存在性检查再抢锁，避免无脏数据时仍每 3 秒产生多条 SQL
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
			if !r.S.Analytics.HasPendingDirty() {
				continue
			}
			release, _, ok := r.locker.Acquire("stat_dirty", 2*time.Minute)
			if !ok {
				continue
			}
			if _, err := r.S.Analytics.ProcessDirty(); err != nil {
				pkgLog.Errorf("[dirty] 处理统计脏区间失败: %v", err)
			}
			release()
		}
	}
}

func (r *Runner) cleanup() {
	release, _, ok := r.locker.Acquire("maintenance", 10*time.Minute)
	if !ok {
		pkgLog.Debugf("[cleanup] 其它实例正在清理，本轮跳过")
		return
	}
	defer release()

	db := r.S.Repo.DB
	del := func(sql string, before time.Time) int64 {
		res, err := db.Exec(db.Rebind(sql), before)
		if err != nil {
			pkgLog.Errorf("[cleanup] 清理失败: %v | SQL: %s", err, dbx.CompactSQL(sql))
			return 0
		}
		n, _ := res.RowsAffected()
		return n
	}
	runs := del("DELETE FROM job_runs WHERE created_at < ?", time.Now().AddDate(0, 0, -90))
	attempts := del("DELETE FROM job_run_attempts WHERE created_at < ?", time.Now().AddDate(0, 0, -90))
	dirty := del("DELETE FROM stat_dirty_ranges WHERE processed_at IS NOT NULL AND processed_at < ?", time.Now().AddDate(0, 0, -30))
	locks := del("DELETE FROM job_lock WHERE expires_at < ?", time.Now().Add(-24*time.Hour))
	// 僵尸执行记录：进程异常退出未收尾的 running，超过 1 天仍未结束的标记为失败
	var zombies int64
	if res, err := db.Exec(db.Rebind(
		"UPDATE job_runs SET status = 'failed', error_msg = ?, finished_at = updated_at WHERE status = 'running' AND updated_at < ?"),
		"执行中断（进程异常退出，未正常收尾）", time.Now().AddDate(0, 0, -1)); err == nil {
		zombies, _ = res.RowsAffected()
	} else {
		pkgLog.Errorf("[cleanup] 标记僵尸执行记录失败: %v", err)
	}
	pkgLog.Infof("[cleanup] 已清理 job_runs=%d job_run_attempts=%d stat_dirty_ranges=%d job_lock=%d 僵尸执行=%d", runs, attempts, dirty, locks, zombies)
}

// Shutdown 停止定时任务并等待后台任务退出（受 ctx 限时），随后释放本实例持有的锁。
func (r *Runner) Shutdown(ctx context.Context) {
	close(r.stop)
	if r.cron != nil {
		<-r.cron.Stop().Done()
	}
	// 等待后台任务（补跑/脏区间处理等）退出，避免锁先释放而任务仍在写库
	done := make(chan struct{})
	go func() {
		r.bg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		pkgLog.Warnf("[scheduler] 后台任务未在限时内退出，直接释放锁退出")
	}
	// 进程正常退出时主动释放本实例持有的锁，避免下次启动误判为“其它实例正在执行”
	r.locker.ReleaseAll()
}
