package scheduler

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// Locker 基于数据库行实现的分布式锁：多实例竞争同一 lock_name，
// 只有持有者能执行任务，租约到期后其它实例可接管。
type Locker struct {
	db    *sqlx.DB
	owner string
	mu    sync.Mutex
	held  map[string]func()
}

func NewLocker(db *sqlx.DB) *Locker {
	host, _ := os.Hostname()
	return &Locker{
		db:    db,
		owner: fmt.Sprintf("%s-%d-%d", host, os.Getpid(), time.Now().UnixNano()),
		held:  make(map[string]func()),
	}
}

// Holder 返回锁当前的持有者与到期时间，用于区分“其它实例在跑”和“上次进程异常退出遗留”。
func (l *Locker) Holder(name string) (string, time.Time, bool) {
	var lock entity.JobLock
	err := l.db.Get(&lock, l.db.Rebind("SELECT lock_name, owner, expires_at, updated_at FROM job_lock WHERE lock_name = ?"), name)
	if err != nil {
		return "", time.Time{}, false
	}
	return lock.Owner, lock.ExpiresAt, true
}

// ReleaseAll 释放本实例持有的全部锁，用于进程正常退出时避免留下未到期的锁。
func (l *Locker) ReleaseAll() {
	l.mu.Lock()
	releases := make([]func(), 0, len(l.held))
	for _, fn := range l.held {
		releases = append(releases, fn)
	}
	l.mu.Unlock()
	for _, fn := range releases {
		fn()
	}
}

// Acquire 尝试获取锁。成功返回释放函数与 lost 信号；失败返回 ok=false。
// 持锁期间按 ttl/3 周期续租，避免长任务执行中锁过期；
// 续租失败（DB 异常或锁被其它实例接管）时关闭 lost，调用方应据此终止任务，
// 否则任务会在无锁状态下继续执行，存在双实例重复执行的风险。
func (l *Locker) Acquire(name string, ttl time.Duration) (release func(), lost <-chan struct{}, ok bool) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	now := time.Now()
	expires := now.Add(ttl)

	// 抢占已过期的锁
	res, err := l.db.Exec(l.db.Rebind(
		"UPDATE job_lock SET owner = ?, expires_at = ?, updated_at = ? WHERE lock_name = ? AND expires_at < ?"),
		l.owner, expires, now, name, now)
	if err != nil {
		pkgLog.Errorf("[lock] 获取 %s 失败: %v", name, err)
		return nil, nil, false
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 不存在锁记录时插入；已存在且未过期则唯一键冲突，视为抢占失败
		if _, err := l.db.Exec(l.db.Rebind(
			"INSERT INTO job_lock (lock_name, owner, expires_at, updated_at) VALUES (?, ?, ?, ?)"),
			name, l.owner, expires, now); err != nil {
			if !dbx.IsDuplicate(err) {
				pkgLog.Errorf("[lock] 获取 %s 失败: %v", name, err)
			}
			return nil, nil, false
		}
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	lostCh := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(ttl / 3)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				hb, err := l.db.Exec(l.db.Rebind(
					"UPDATE job_lock SET expires_at = ?, updated_at = ? WHERE lock_name = ? AND owner = ?"),
					time.Now().Add(ttl), time.Now(), name, l.owner)
				if err != nil {
					pkgLog.Errorf("[lock] %s 续租失败: %v", name, err)
					close(lostCh)
					return
				}
				if n, _ := hb.RowsAffected(); n == 0 {
					pkgLog.Warnf("[lock] %s 续租失败：锁已被其它实例接管", name)
					close(lostCh)
					return
				}
			}
		}
	}()

	var once sync.Once
	release = func() {
		once.Do(func() {
			close(stop)
			<-done
			l.mu.Lock()
			delete(l.held, name)
			l.mu.Unlock()
			if _, err := l.db.Exec(l.db.Rebind("DELETE FROM job_lock WHERE lock_name = ? AND owner = ?"), name, l.owner); err != nil {
				pkgLog.Warnf("[lock] 释放 %s 失败: %v", name, err)
			}
		})
	}
	l.mu.Lock()
	l.held[name] = release
	l.mu.Unlock()
	return release, lostCh, true
}
