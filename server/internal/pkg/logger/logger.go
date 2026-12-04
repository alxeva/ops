package logger

import (
	"fmt"
	"io"
	stdlog "log"
	"os"
	"path/filepath"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

// Logger 是带包名前缀的日志入口，按包路径阈值过滤，行为类似 Java 的分包日志级别。
// threshold 在输出时动态查询：包级 Logger 通常在包初始化阶段创建，
// 所需配置（logs.level）要到 Init 之后才可用，提前固定会导致包级级别覆盖失效。
type Logger struct {
	name   string
	fields logrus.Fields
}

// Fields 是结构化日志字段，避免调用方直接依赖 logrus 类型。
type Fields map[string]interface{}

var (
	levels = map[string]logrus.Level{}
	root   = logrus.InfoLevel
)

// Init 初始化全局日志：同时输出到标准输出与按日切割的文件。
// levels 为“包路径前缀 → 级别”的映射，root 为默认级别；
// 文件按 ops-YYYY-MM-DD.log 命名，本地时间每日零点切换，保留 keepDays 天。
func Init(dir string, levelMap map[string]string, keepDays int) (func(), error) {
	parsed := make(map[string]logrus.Level, len(levelMap))
	for name, raw := range levelMap {
		lvl, err := logrus.ParseLevel(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("无效的日志级别 %s=%s: %w", name, raw, err)
		}
		if name == "root" || name == "" {
			root = lvl
			continue
		}
		parsed[name] = lvl
	}
	levels = parsed

	// 全局级别取最详细者，具体包是否输出由 Logger 自身阈值决定
	global := root
	for _, lvl := range levels {
		if lvl > global {
			global = lvl
		}
	}
	logrus.SetLevel(global)

	if keepDays <= 0 {
		keepDays = 30
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建日志目录 %s: %w", dir, err)
	}

	writer, err := rotatelogs.New(
		filepath.Join(dir, "ops-%Y-%m-%d.log"),
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithMaxAge(time.Duration(keepDays)*24*time.Hour),
		rotatelogs.WithClock(rotatelogs.Local),
	)
	if err != nil {
		return nil, fmt.Errorf("初始化日志切割: %w", err)
	}

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
		DisableColors:   true,
	})
	logrus.SetOutput(io.MultiWriter(os.Stdout, writer))

	// 标准库 log 的输出同样进入统一日志文件，按 root 级别
	stdlog.SetOutput(logrus.StandardLogger().Writer())
	stdlog.SetFlags(0)

	For("ops-server/cmd/api").Infof("日志已初始化：目录 %s，默认级别 %s，包级覆盖 %d 项，保留 %d 天", dir, root.String(), len(levels), keepDays)
	return func() { _ = writer.Close() }, nil
}

// For 返回指定包路径的日志入口；包路径需与配置中的前缀对应。
func For(pkg string) *Logger {
	return &Logger{name: pkg}
}

// WithField 返回附带单个结构化字段的子入口，原入口不受影响。
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return l.WithFields(Fields{key: value})
}

// WithFields 返回附带结构化字段的子入口，便于输出请求号、用户等上下文。
func (l *Logger) WithFields(fields Fields) *Logger {
	merged := make(logrus.Fields, len(l.fields)+len(fields))
	for k, v := range l.fields {
		merged[k] = v
	}
	for k, v := range fields {
		merged[k] = v
	}
	return &Logger{name: l.name, fields: merged}
}

// thresholdFor 选择最长匹配的包前缀，未命中时使用 root 级别。
func thresholdFor(pkg string) logrus.Level {
	best := ""
	bestLevel := root
	for prefix, lvl := range levels {
		if pkg != prefix && !strings.HasPrefix(pkg, prefix+"/") {
			continue
		}
		if len(prefix) > len(best) {
			best, bestLevel = prefix, lvl
		}
	}
	return bestLevel
}

// enabled 判断指定级别在当前包是否会被输出。
func (l *Logger) enabled(level logrus.Level) bool {
	return level <= thresholdFor(l.name)
}

func (l *Logger) logf(level logrus.Level, format string, args ...any) {
	if !l.enabled(level) {
		return
	}
	entry := logrus.WithField("pkg", displayName(l.name))
	if len(l.fields) > 0 {
		entry = entry.WithFields(l.fields)
	}
	entry.Logf(level, format, args...)
}

func (l *Logger) Debugf(format string, args ...any) { l.logf(logrus.DebugLevel, format, args...) }
func (l *Logger) Infof(format string, args ...any)  { l.logf(logrus.InfoLevel, format, args...) }
func (l *Logger) Warnf(format string, args ...any)  { l.logf(logrus.WarnLevel, format, args...) }
func (l *Logger) Errorf(format string, args ...any) { l.logf(logrus.ErrorLevel, format, args...) }

// Fatalf 输出日志后以状态码 1 退出；致命错误不受包级阈值过滤。
func (l *Logger) Fatalf(format string, args ...any) {
	entry := logrus.WithField("pkg", displayName(l.name))
	if len(l.fields) > 0 {
		entry = entry.WithFields(l.fields)
	}
	entry.Fatalf(format, args...)
}

func displayName(pkg string) string {
	if i := strings.LastIndex(pkg, "/"); i >= 0 {
		return pkg[i+1:]
	}
	return pkg
}
