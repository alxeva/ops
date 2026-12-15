package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/config"
	"ops-server/internal/pkg/logger"
)

var migLog = logger.For("ops-server/bootstrap/migrate")

// migrationFile 单个迁移脚本：V<整数>__<描述>.sql，整数版本由应用版本号生成（见 internal/version）。
type migrationFile struct {
	version int64
	name    string
	path    string
}

var migrationNameRe = regexp.MustCompile(`^V(\d+)__(.+)\.sql$`)

// MigrationsDir 解析迁移脚本目录：优先工作目录，其次可执行文件同级，按数据库驱动取子目录 migrations/<driver>。
func MigrationsDir(cfg *config.Config) (string, error) {
	driver := cfg.DBDriver
	if driver == "postgresql" {
		driver = "postgres"
	}
	rel := filepath.Join("migrations", driver)
	candidates := []string{rel}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), rel))
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			abs, err := filepath.Abs(p)
			if err != nil {
				return p, nil
			}
			return abs, nil
		}
	}
	return "", fmt.Errorf("未找到迁移脚本目录 %s（应在工作目录或可执行文件同级）", rel)
}

// Migrate 启动时自动执行未应用的迁移脚本，返回本次应用的脚本名列表与当前库结构版本。
//
// 已应用记录写入 schema_migrations；历史 schema_version 表（单行整数，由基线脚本创建）
// 作为基线识别：其中的版本号 N 表示 N 及以下的脚本已执行过，无需重复应用。
// 多实例并发启动通过数据库 advisory lock 串行化；MySQL 整文件执行依赖 DSN 的 multiStatements=true。
// 注意：MySQL DDL 逐条自动提交，脚本中途失败会留下半执行状态，需人工核对后处理。
func Migrate(db *sqlx.DB, dir string) ([]string, int64, error) {
	driver := db.DriverName()
	files, err := listMigrations(dir)
	if err != nil {
		return nil, 0, err
	}
	if len(files) == 0 {
		return nil, 0, fmt.Errorf("迁移目录 %s 中没有任何 V<整数>__<描述>.sql 脚本", dir)
	}

	if err := ensureMigrationTable(db, driver); err != nil {
		return nil, 0, err
	}
	if err := acquireMigrateLock(db, driver); err != nil {
		return nil, 0, err
	}
	defer releaseMigrateLock(db, driver)

	// 已应用集合（schema_migrations）+ 历史基线（schema_version，可能不存在）。
	appliedSet, err := appliedVersions(db)
	if err != nil {
		return nil, 0, err
	}
	// 版本号必须唯一对应一个脚本。历史上删除过增量脚本，但库中的执行记录仍保留；
	// 若复用同一版本号，启动时会静默跳过新脚本，因此这里必须显式失败。
	for _, f := range files {
		if appliedName, ok := appliedSet[f.version]; ok && appliedName != f.name {
			return nil, 0, fmt.Errorf("迁移版本 %d 已由 %s 执行，不能复用为 %s；请使用新的版本号",
				f.version, appliedName, f.name)
		}
	}
	legacy, err := legacyVersion(db)
	if err != nil {
		return nil, 0, err
	}
	// schema_version 只用于补记 V1 基线。历史版本号可能已达到 1004000，
	// 不能据此把之后新增的迁移也标记为已执行。
	for _, f := range files {
		if f.version == 1 && legacy >= 1 {
			if _, exists := appliedSet[f.version]; exists {
				continue
			}
			if err := markApplied(db, driver, f); err != nil {
				return nil, 0, err
			}
			appliedSet[f.version] = f.name
			migLog.Infof("[migrate] 基线补记 %s（由 schema_version=%d 识别）", f.name, legacy)
		}
	}

	var applied []string
	var latest int64
	for _, f := range files {
		if _, alreadyApplied := appliedSet[f.version]; alreadyApplied {
			if f.version > latest {
				latest = f.version
			}
			continue
		}
		content, err := os.ReadFile(f.path)
		if err != nil {
			return applied, 0, fmt.Errorf("读取迁移脚本 %s: %w", f.name, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			return applied, 0, fmt.Errorf("执行迁移 %s 失败（MySQL 请确认 DSN 已开启 multiStatements=true）: %w", f.name, err)
		}
		// 迁移记录由脚本末尾的 INSERT INTO schema_migrations 行自行写入（见 internal/version 的脚本模板）
		appliedSet[f.version] = f.name
		applied = append(applied, f.name)
		latest = f.version
		migLog.Infof("[migrate] 已应用 %s（版本 %d）", f.name, f.version)
	}
	return applied, latest, nil
}

// listMigrations 扫描目录中的迁移脚本并按版本号升序排列。
func listMigrations(dir string) ([]migrationFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取迁移目录 %s: %w", dir, err)
	}
	var files []migrationFile
	seen := map[int64]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := migrationNameRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		v, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("迁移脚本 %s 版本号非法: %w", e.Name(), err)
		}
		if prev, dup := seen[v]; dup {
			return nil, fmt.Errorf("迁移脚本版本号冲突：%s 与 %s", prev, e.Name())
		}
		seen[v] = e.Name()
		files = append(files, migrationFile{version: v, name: e.Name(), path: filepath.Join(dir, e.Name())})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].version < files[j].version })
	return files, nil
}

// appliedVersions 读取 schema_migrations 中已应用的版本与脚本名（表不存在视为空）。
func appliedVersions(db *sqlx.DB) (map[int64]string, error) {
	set := map[int64]string{}
	var rows []struct {
		Version int64  `db:"version"`
		Name    string `db:"name"`
	}
	if err := db.Select(&rows, "SELECT version, name FROM schema_migrations"); err != nil {
		// 首次运行时表可能不存在，忽略查询错误
		return set, nil
	}
	for _, row := range rows {
		set[row.Version] = row.Name
	}
	return set, nil
}

// legacyVersion 读取历史单行版本表 schema_version 的最大版本号（表不存在返回 0，不报错）。
// 该表为自动迁移上线前的旧机制，仅用于「旧库首次升级」时识别基线；新库不再创建。
func legacyVersion(db *sqlx.DB) (int64, error) {
	driver := db.DriverName()
	var exists int64
	if driver == "postgres" {
		if err := db.Get(&exists, "SELECT COUNT(*) FROM pg_class WHERE relname = 'schema_version'"); err != nil || exists == 0 {
			return 0, nil
		}
	} else {
		if err := db.Get(&exists, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'schema_version'"); err != nil || exists == 0 {
			return 0, nil
		}
	}
	var v int64
	if err := db.Get(&v, "SELECT COALESCE(MAX(version), 0) FROM schema_version"); err != nil {
		return 0, nil
	}
	return v, nil
}

// ensureMigrationTable 创建迁移记录表（幂等）。
func ensureMigrationTable(db *sqlx.DB, driver string) error {
	ddl := "CREATE TABLE IF NOT EXISTS schema_migrations (" +
		"version bigint NOT NULL, name varchar(128) NOT NULL, applied_at datetime NOT NULL, PRIMARY KEY (version))"
	if driver == "postgres" {
		ddl = "CREATE TABLE IF NOT EXISTS schema_migrations (" +
			"version bigint NOT NULL, name varchar(128) NOT NULL, applied_at timestamp NOT NULL, PRIMARY KEY (version))"
	}
	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("创建 schema_migrations 表: %w", err)
	}
	return nil
}

// markApplied 记录脚本已应用（幂等）。
func markApplied(db *sqlx.DB, driver string, f migrationFile) error {
	q := "INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)"
	if driver == "postgres" {
		q = "INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?) ON CONFLICT (version) DO NOTHING"
	} else {
		q = "INSERT IGNORE INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)"
	}
	if _, err := db.Exec(q, f.version, f.name, time.Now()); err != nil {
		return fmt.Errorf("记录迁移 %s: %w", f.name, err)
	}
	return nil
}

// acquireMigrateLock 获取数据库 advisory lock，串行化多实例并发迁移。
func acquireMigrateLock(db *sqlx.DB, driver string) error {
	if driver == "postgres" {
		var ok bool
		if err := db.Get(&ok, "SELECT pg_try_advisory_lock(910231)"); err != nil || !ok {
			return fmt.Errorf("获取迁移 advisory lock 失败（其它实例可能正在迁移）")
		}
		return nil
	}
	var ok *int64
	if err := db.Get(&ok, "SELECT GET_LOCK('ops_db_migrate', 30)"); err != nil || ok == nil || *ok != 1 {
		return fmt.Errorf("获取迁移 GET_LOCK 失败（其它实例可能正在迁移）")
	}
	return nil
}

// releaseMigrateLock 释放 advisory lock。
func releaseMigrateLock(db *sqlx.DB, driver string) {
	if driver == "postgres" {
		_, _ = db.Exec("SELECT pg_advisory_unlock(910231)")
		return
	}
	_, _ = db.Exec("SELECT RELEASE_LOCK('ops_db_migrate')")
}

// IsFresh 无任何任务执行记录视为首次启动（基础数据由基线脚本写入），没有历史数据可补。
func IsFresh(db *sqlx.DB) (bool, error) {
	var cnt int64
	if err := db.Get(&cnt, "SELECT COUNT(*) FROM job_runs"); err != nil {
		return false, fmt.Errorf("统计任务执行记录: %w", err)
	}
	return cnt == 0, nil
}
