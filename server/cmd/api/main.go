package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"ops-server/internal/bootstrap"
	"ops-server/internal/config"
	"ops-server/internal/handler"
	"ops-server/internal/pkg/auth"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/query"
	"ops-server/internal/repository"
	"ops-server/internal/router"
	"ops-server/internal/scheduler"
	"ops-server/internal/service"
	"ops-server/internal/version"
)

var appLog = logger.For("ops-server/cmd/api")

func main() {
	fs := flag.NewFlagSet("ops", flag.ExitOnError)
	fs.String("addr", ":8080", "服务监听地址（覆盖配置文件 server.addr）")
	fs.String("web-url", "http://localhost:5173", "前端访问地址（覆盖配置文件 server.web_url）")
	fs.String("cors-origin", "*", "允许的跨域来源（覆盖配置文件 server.cors_origin）")
	fs.String("tz", "Asia/Shanghai", "时区（覆盖配置文件 server.timezone）")
	fs.Bool("debug", false, "调试模式（覆盖配置文件 server.debug）")
	fs.String("db-driver", "mysql", "数据库驱动 mysql|postgres（覆盖配置文件 database.driver）")
	fs.String("db-dsn", "ops@tcp(127.0.0.1:3306)/ops?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true", "数据库连接串（覆盖配置文件 database.dsn）")
	fs.String("db-user", "", "数据库用户名（覆盖配置文件 database.user）")
	fs.String("db-password", "", "数据库密码（覆盖配置文件 database.password）")
	fs.Bool("db-log-sql", false, "打印执行的 SQL 与参数（覆盖配置文件 database.log_sql）")
	fs.String("jwt-secret", "", "JWT 签名密钥（覆盖配置文件 auth.jwt_secret）")
	fs.String("webhook-secret", "", "告警接入 Token 签名密钥（覆盖配置文件 auth.webhook_secret，留空复用 JWT 密钥）")
	fs.Int("token-hours", 8, "登录令牌有效期小时数（覆盖配置文件 auth.token_hours）")
	fs.String("log-dir", "logs", "日志目录（覆盖配置文件 log.dir）")
	fs.String("log-level", "info", "默认日志级别 debug|info|warn|error（覆盖配置文件 log.level.root）")
	fs.Int("log-keep-days", 30, "日志保留天数（覆盖配置文件 log.keep_days）")
	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatalf("解析命令行参数失败: %v", err)
	}

	cfg, err := config.Load(fs)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	// 拒绝使用默认 JWT 密钥启动（debug 模式放行并告警），防止 token 被离线伪造
	if cfg.JWTSecret == "" || cfg.JWTSecret == config.DefaultJWTSecret {
		if cfg.Debug {
			log.Println("[warn] 正在使用默认 JWT 密钥，仅限本地调试")
		} else if cfg.File == "" {
			log.Fatalf("拒绝启动：未找到 configs/config.yaml，且环境变量 OPS_AUTH_JWT_SECRET（或命令行 --jwt-secret）未提供有效密钥")
		} else {
			log.Fatalf("拒绝启动：auth.jwt-secret 未配置或仍为默认值，请设置为强随机密钥")
		}
	}
	if loc, err := time.LoadLocation(cfg.Timezone); err == nil {
		time.Local = loc
	}

	closeLog, err := logger.Init(cfg.LogDir, cfg.LogLevels, cfg.LogKeep)
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer closeLog()
	appLog.Infof("已加载配置文件: %s", cfg.File)

	db, err := bootstrap.OpenDB(cfg)
	if err != nil {
		appLog.Fatalf("初始化数据库失败: %v", err)
	}
	// 启动时自动执行未应用的数据库迁移脚本（见 internal/version 的版本规范）
	migDir, err := bootstrap.MigrationsDir(cfg)
	if err != nil {
		appLog.Fatalf("定位迁移脚本目录失败: %v", err)
	}
	applied, dbVer, err := bootstrap.Migrate(db, migDir)
	if err != nil {
		appLog.Fatalf("数据库迁移失败: %v", err)
	}
	if len(applied) > 0 {
		appLog.Infof("[migrate] 已应用 %d 个迁移脚本，数据库结构版本 %d: %s", len(applied), dbVer, strings.Join(applied, ", "))
	} else {
		appLog.Infof("[migrate] 数据库结构已是最新（版本 %d）", dbVer)
	}
	// 一致性校验：迁移脚本版本按应用版本生成，库结构版本不应高于当前应用版本声称的结构版本
	if expect, err := version.DBVersion(version.Version); err == nil && dbVer > expect {
		appLog.Warnf("[migrate] 最新迁移脚本版本 %d 高于应用版本 %s 对应的结构版本 %d，请检查 version.go 是否漏升版本",
			dbVer, version.Version, expect)
	}
	if _, err := bootstrap.IsFresh(db); err != nil {
		appLog.Fatalf("检查初始状态失败: %v", err)
	}

	repo := repository.New(db)
	jwtMgr := auth.NewManager(cfg.JWTSecret, cfg.TokenHours)
	svc := service.NewServices(repo, jwtMgr, webhookSecret(cfg))
	runner := scheduler.NewRunner(svc)

	h := handler.New(svc, query.New(repo))
	h.Runner = runner

	engine := router.New(cfg, h, svc.Auth)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		// 写超时需覆盖报表类慢查询（DB 读超时 60s）+ 响应渲染
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		appLog.Infof("OPS 服务已启动: %s （版本 %s，数据库 %s，前端开发地址 %s）", listenURL(cfg.Addr), version.Version, cfg.DBDriver, cfg.WebURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLog.Fatalf("HTTP 服务异常: %v", err)
		}
	}()

	// 数据自愈与定时任务在后台执行，避免远端数据库回算拖慢启动
	runner.Background(func() {
		// 多实例启动时只允许一个实例执行自愈
		if release, ok := runner.TryLock("runtime_prepare", 10*time.Minute); ok {
			runner.SelfHeal()
			if _, err := svc.Analytics.ProcessDirty(); err != nil {
				appLog.Errorf("[runtime] 处理统计脏区间失败: %v", err)
			}
			release()
		} else {
			appLog.Infof("[runtime] 其它实例正在自愈，跳过")
		}
		runner.Start(time.Local)
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 先限时等待后台任务（补跑/脏区间处理）退出，再排空 HTTP 连接
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runner.Shutdown(ctx)
	srvCtx, srvCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer srvCancel()
	if err := srv.Shutdown(srvCtx); err != nil {
		appLog.Warnf("HTTP 连接未在限时内排空: %v", err)
	}
	appLog.Infof("OPS 服务已退出")
}

// webhookSecret 告警接入 Token 签名密钥：未单独配置时复用 JWT 密钥。
func webhookSecret(cfg *config.Config) string {
	if cfg.WebhookSecret != "" {
		return cfg.WebhookSecret
	}
	return cfg.JWTSecret
}

// listenURL 把监听地址转换为可直接访问的 URL，便于日志展示。
func listenURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}
