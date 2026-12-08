package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config 汇总运行期配置。优先级：默认值 < 配置文件 < 命令行参数。
type Config struct {
	Addr         string
	DBDriver     string
	DBDSN        string
	DBUser       string
	DBPassword   string
	DBLogSQL     bool
	DBMaxOpen    int // 连接池上限
	DBMaxIdle    int // 最大空闲连接
	DBConnLife   int // 连接最长存活时间（秒）
	DBConnIdle   int // 空闲连接回收时间（秒）
	DBDialTimeout  int // 连接建立超时（秒）
	DBReadTimeout  int // 单次查询读超时（秒），需覆盖报表类慢查询
	DBWriteTimeout int // 写超时（秒）
	JWTSecret     string
	WebhookSecret string
	TokenHours    int
	CORSOrigin   string
	Timezone     string
	WebURL       string
	Debug        bool
	LogDir       string
	LogLevels    map[string]string // 包路径前缀 → 级别，root 为默认级别
	LogKeep      int
	File         string // 实际加载的配置文件路径
}

// 配置文件固定路径（相对工作目录或可执行文件所在目录）
const defaultConfigFile = "configs/config.yaml"

// DefaultJWTSecret 已知的不安全默认密钥，生产启动时必须替换。
const DefaultJWTSecret = "ops-dev-secret-please-change"

// EnvPrefix 环境变量前缀：键 server.addr → OPS_SERVER_ADDR，database.dsn → OPS_DATABASE_DSN。
const EnvPrefix = "OPS"

// 配置键与命令行参数名（键统一使用连字符风格，与 configs/config.example.yaml 一致）
var flagBindings = map[string]string{
	"server.addr":           "addr",
	"server.web-url":        "web-url",
	"server.cors-origin":    "cors-origin",
	"server.timezone":       "tz",
	"server.debug":          "debug",
	"database.driver":       "db-driver",
	"database.dsn":          "db-dsn",
	"database.user":         "db-user",
	"database.password":     "db-password",
	"database.log-sql":      "db-log-sql",
	"database.max-open":     "db-max-open",
	"database.max-idle":     "db-max-idle",
	"auth.jwt-secret":       "jwt-secret",
	"auth.webhook-secret":   "webhook-secret",
	"auth.token-hours":      "token-hours",
	"log.dir":               "log-dir",
	"log.level":             "log-level",
	"log.keep-days":         "log-keep-days",
}

// Load 加载配置。优先级：命令行参数 < OPS_ 环境变量 < 配置文件 < 默认值。
// 配置文件可选：云端部署可只通过环境变量提供配置（此时 File 为空）。
func Load(fs *flag.FlagSet) (*Config, error) {
	v := viper.New()
	setDefaults(v)
	// 云端部署支持：OPS_ 前缀环境变量，键中的 "." 与 "-" 均映射为 "_"
	// （如 auth.jwt-secret → OPS_AUTH_JWT_SECRET）
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()
	// PaaS（如 Render）通过 PORT 指定监听端口
	if os.Getenv("OPS_SERVER_ADDR") == "" {
		if port := os.Getenv("PORT"); port != "" {
			v.SetDefault("server.addr", "0.0.0.0:"+port)
		}
	}
	if fs != nil {
		// 仅覆盖命令行中显式指定的参数；未指定的仍使用配置文件值
		fs.Visit(func(f *flag.Flag) {
			for key, name := range flagBindings {
				if name == f.Name {
					// -log-level 只覆盖默认级别，不影响包级配置
					if key == "log.level" {
						v.Set("log.level.root", f.Value.String())
						continue
					}
					v.Set(key, f.Value.String())
				}
			}
		})
	}

	// 配置文件可选：找不到时跳过，靠默认值 + 环境变量 + 命令行参数运行
	path, _ := configFilePath()
	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("读取配置文件 %s: %w", path, err)
		}
	}

	cfg := &Config{
		Addr:         v.GetString("server.addr"),
		WebURL:       v.GetString("server.web-url"),
		CORSOrigin:   v.GetString("server.cors-origin"),
		Timezone:     v.GetString("server.timezone"),
		Debug:        boolValue(v, "server.debug"),
		DBDriver:     v.GetString("database.driver"),
		DBDSN:        v.GetString("database.dsn"),
		DBUser:       v.GetString("database.user"),
		DBPassword:   v.GetString("database.password"),
		DBLogSQL:     boolValue(v, "database.log-sql"),
		DBMaxOpen:    v.GetInt("database.max-open"),
		DBMaxIdle:    v.GetInt("database.max-idle"),
		DBConnLife:   v.GetInt("database.conn-max-lifetime"),
		DBConnIdle:   v.GetInt("database.conn-max-idle-time"),
		DBDialTimeout:  v.GetInt("database.dial-timeout"),
		DBReadTimeout:  v.GetInt("database.read-timeout"),
		DBWriteTimeout: v.GetInt("database.write-timeout"),
		JWTSecret:     v.GetString("auth.jwt-secret"),
		WebhookSecret: v.GetString("auth.webhook-secret"),
		TokenHours:    v.GetInt("auth.token-hours"),
		LogDir:       v.GetString("log.dir"),
		LogLevels:    logLevels(v),
		LogKeep:      v.GetInt("log.keep_days"),
		File:         path,
	}
	return cfg, nil
}

// configFilePath 依次在工作目录、可执行文件目录查找固定路径的配置文件。
func configFilePath() (string, error) {
	candidates := []string{defaultConfigFile}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), defaultConfigFile))
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(p)
			if err != nil {
				return p, nil
			}
			return abs, nil
		}
	}
	return "", fmt.Errorf("未找到配置文件，请在 %s 或可执行文件同级的 %s 提供配置", candidates[0], defaultConfigFile)
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.addr", ":8080")
	v.SetDefault("server.web-url", "http://localhost:5173")
	v.SetDefault("server.cors-origin", "*")
	v.SetDefault("server.timezone", "Asia/Shanghai")
	v.SetDefault("server.debug", false)
	v.SetDefault("database.driver", "mysql") // mysql | postgres
	v.SetDefault("database.dsn", "ops@tcp(127.0.0.1:3306)/ops?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true")
	v.SetDefault("database.log-sql", false)
	v.SetDefault("database.max-open", 10)              // 连接池上限
	v.SetDefault("database.max-idle", 5)               // 最大空闲连接
	v.SetDefault("database.conn-max-lifetime", 3600)   // 连接最长存活（秒）
	v.SetDefault("database.conn-max-idle-time", 600)   // 空闲连接回收时间（秒）
	v.SetDefault("database.dial-timeout", 5)           // 连接建立超时（秒）
	v.SetDefault("database.read-timeout", 60)          // 单次查询读超时（秒），报表类慢查询按需调大
	v.SetDefault("database.write-timeout", 15)         // 写超时（秒）
	v.SetDefault("auth.jwt-secret", "ops-dev-secret-please-change")
	v.SetDefault("auth.token-hours", 8)
	v.SetDefault("log.dir", "logs")
	v.SetDefault("log.level.root", "info")
	v.SetDefault("log.keep-days", 30)
}

// logLevels 读取“包路径前缀 → 级别”的映射，未配置 root 时默认 info。
func logLevels(v *viper.Viper) map[string]string {
	levels := v.GetStringMapString("log.level")
	if levels == nil {
		levels = map[string]string{}
	}
	if levels["root"] == "" {
		levels["root"] = "info"
	}
	return levels
}

// boolValue 兼容 true/false、on/off、yes/no、1/0 等写法。
func boolValue(v *viper.Viper, key string) bool {
	switch strings.ToLower(strings.TrimSpace(v.GetString(key))) {
	case "", "0", "false", "off", "no":
		return false
	default:
		return true
	}
}
