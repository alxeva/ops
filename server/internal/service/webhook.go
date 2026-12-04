package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/repository"
)

type (
	WebhookTokenRow = dto.WebhookTokenRow
	WebhookLogRow   = dto.WebhookLogRow
	IngestResult    = dto.IngestResult
)

type WebhookService struct {
	base
	Projects  *ProjectService
	Incidents *IncidentService
	secret    string // Token 签名密钥（HS256），与登录 JWT 密钥分离
}

func NewWebhookService(repo *repository.Repository, secret string) *WebhookService {
	return &WebhookService{base: base{repo: repo}, secret: secret}
}

// webhookTokenPrefix 告警接入 Token 的固定前缀，便于识别与剥离。
const webhookTokenPrefix = "ops_wh_"

// webhookClaims 告警接入 Token 的载荷：仅含项目 ID/环境/随机 jti，不含明文项目编号。
type webhookClaims struct {
	ProjectID uint64 `json:"pid"`
	Env       string `json:"env,omitempty"`
	jwt.RegisteredClaims
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// GenerateToken 生成新 Token 并使该「项目+环境」的旧 Token 失效；完整 Token 仅返回一次。
// 格式：ops_wh_<HS256 签名的 JWT>，服务端验签防伪造，查库校验撤回状态。
func (s *WebhookService) GenerateToken(p principal.Principal, projectID uint64, env string) (string, error) {
	if !p.IsAdmin() {
		return "", apperr.Forbidden("仅管理员可管理告警接入")
	}
	if projectID == 0 || env == "" {
		return "", apperr.BadRequest("项目与环境不能为空")
	}
	if s.secret == "" {
		return "", apperr.Internal("未配置 Token 签名密钥（auth.webhook_secret）")
	}
	_, err := s.repo.FindProject(projectID)
	if err != nil {
		return "", apperr.NotFound("项目不存在")
	}
	now := time.Now()
	claims := webhookClaims{
		ProjectID: projectID,
		Env:       env,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "ops-webhook",
			ID:        randomHex(12),
			IssuedAt:  jwt.NewNumericDate(now),
			// 长有效期，实际失效以页面撤回为准
			ExpiresAt: jwt.NewNumericDate(now.AddDate(10, 0, 0)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}
	token := webhookTokenPrefix + signed
	sum := sha256.Sum256([]byte(token))
	prefix := token[:10]
	tail := token[len(token)-4:]
	if _, err := s.repo.CreateWebhookToken(p, projectID, env, prefix, tail, hex.EncodeToString(sum[:]), now); err != nil {
		return "", err
	}
	return token, nil
}

func (s *WebhookService) RevokeToken(p principal.Principal, id uint64) error {
	if !p.IsAdmin() {
		return apperr.Forbidden("仅管理员可管理告警接入")
	}
	return s.repo.RevokeWebhookToken(p, id, time.Now())
}

type alertItem struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
	Fingerprint string            `json:"fingerprint"`
}

type alertPayload struct {
	Version string      `json:"version"`
	Status  string      `json:"status"`
	Alerts  []alertItem `json:"alerts"`
}

// Ingest 接收 Alertmanager 风格告警，按「告警名 + 实例 + 开始时间」幂等建单。
// Token 为 ops_wh_<HS256 签名的 JWT>：先验签，再哈希查库校验有效性（撤回立即生效）。
func (s *WebhookService) Ingest(token string, raw []byte) (*IngestResult, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, apperr.Unauthorized("缺少 Webhook Token")
	}
	tk, err := s.resolveToken(token)
	if err != nil {
		return nil, err
	}
	return s.ingestWithToken(&tk, raw)
}

// resolveToken 校验告警接入 Token：JWT 验签 → 哈希查库 → 撤回/一致性校验。
func (s *WebhookService) resolveToken(token string) (entity.WebhookToken, error) {
	invalid := apperr.Unauthorized("Webhook Token 无效或已失效")
	claims, err := s.parseWebhookJWT(strings.TrimPrefix(token, webhookTokenPrefix))
	if err != nil {
		return entity.WebhookToken{}, invalid
	}
	var tk entity.WebhookToken
	sum := sha256.Sum256([]byte(token))
	if tk, err = s.repo.FindWebhookTokenByHash(hex.EncodeToString(sum[:])); err != nil {
		return tk, invalid
	}
	// 防御性校验：签名声称的项目/环境必须与库中记录一致
	if claims.ProjectID != tk.ProjectID || claims.Env != tk.EnvCode {
		return tk, invalid
	}
	return tk, nil
}

// parseWebhookJWT 验签并解析告警接入 Token 的 JWT 载荷。
func (s *WebhookService) parseWebhookJWT(raw string) (*webhookClaims, error) {
	parsed, err := jwt.ParseWithClaims(raw, &webhookClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer("ops-webhook"))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*webhookClaims)
	if !ok || !parsed.Valid || claims.ProjectID == 0 {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

// TestIngest 管理员模拟推送：不依赖明文 Token，按项目 + 环境取有效 Token 后走同一建单逻辑。
func (s *WebhookService) TestIngest(p principal.Principal, projectID uint64, env string, raw []byte) (*IngestResult, error) {
	if !p.IsAdmin() {
		return nil, apperr.Forbidden("仅管理员可模拟告警推送")
	}
	tk, err := s.repo.FindActiveWebhookToken(projectID, env)
	if err != nil {
		return nil, apperr.BadRequest("该项目与环境尚未生成有效 Token，请先生成 Token")
	}
	return s.ingestWithToken(&tk, raw)
}

func (s *WebhookService) ingestWithToken(tk *entity.WebhookToken, raw []byte) (*IngestResult, error) {
	alerts, err := parseAlerts(raw)
	if err != nil {
		return nil, apperr.BadRequest("告警报文格式不合法")
	}
	if len(alerts) == 0 {
		return nil, apperr.BadRequest("告警报文为空")
	}
	// 责任人自动指派为当前当班人/顶班人（可能多人）；无人当班时回退项目 owner，再回退管理员。
	var owners []uint64
	if s.Incidents != nil {
		owners = s.Incidents.dutyOwnerIDs()
	}
	if len(owners) == 0 {
		var owner uint64
		if proj, err := s.repo.FindProject(tk.ProjectID); err == nil {
			owner = proj.OwnerID
		}
		if owner == 0 {
			if admin, err := s.repo.FirstActiveAdmin(); err == nil {
				owner = admin.ID
			}
		}
		if owner > 0 {
			owners = []uint64{owner}
		}
	}
	var owner uint64
	if len(owners) > 0 {
		owner = owners[0]
	}
	// 先批量取回已存在的建单，避免逐条告警查库。
	type alertKey struct {
		name, instance, startsAt, dedupe string
	}
	keys := make([]alertKey, len(alerts))
	dedupes := []string{}
	seen := map[string]bool{}
	for i, a := range alerts {
		status := a.Status
		if status == "" {
			status = "firing"
		}
		startsAt := a.StartsAt.Format("2006-01-02 15:04:05")
		if a.StartsAt.IsZero() {
			startsAt = time.Now().Format("2006-01-02 15:04:05")
		}
		name := a.Labels["alertname"]
		instance := a.Labels["instance"]
		dedupe := ""
		if status != "resolved" {
			sum := sha256.Sum256([]byte(fmt.Sprintf("wh|%s|%s|%s", name, instance, startsAt)))
			dedupe = hex.EncodeToString(sum[:])
			if !seen[dedupe] {
				seen[dedupe] = true
				dedupes = append(dedupes, dedupe)
			}
		}
		keys[i] = alertKey{name: name, instance: instance, startsAt: startsAt, dedupe: dedupe}
	}
	existing := s.repo.IncidentIDsByDedupe(dedupes)
	slaCache := map[string]*int{}
	res := &IngestResult{}
	for i, a := range alerts {
		status := a.Status
		if status == "" {
			status = "firing"
		}
		name := keys[i].name
		instance := keys[i].instance
		severity := a.Labels["severity"]
		startsAt := keys[i].startsAt
		if status == "resolved" {
			res.Ignored++
			s.writeLog(tk, name, instance, severity, startsAt, "ignored", nil, raw)
			continue
		}
		dedupe := keys[i].dedupe
		if incID, ok := existing[dedupe]; ok {
			res.Duplicated++
			s.writeLog(tk, name, instance, severity, startsAt, "duplicated", &incID, raw)
			continue
		}
		title := name
		if title == "" {
			title = "未命名告警"
		}
		scope := instance
		if a.Annotations["summary"] != "" {
			title = a.Annotations["summary"]
		}
		desc := a.Annotations["description"]
		if desc == "" {
			desc = name + " @ " + instance
		}
		level := levelFromSeverity(severity)
		category := enumInferCategory(name + " " + title + " " + desc)
		sla, ok := slaCache[level]
		if !ok {
			sla = s.repo.SLAResponseMinutes(level)
			slaCache[level] = sla
		}
		incidentID, err := s.repo.CreateAlertIncident(repository.AlertIncidentInput{
			ProjectID: tk.ProjectID, EnvCode: tk.EnvCode, Title: title, Level: level, Category: category,
			Scope: scope, Description: desc, DedupeKey: dedupe, Name: name, Instance: instance,
			Severity: severity, OwnerID: owner, OwnerIDs: idsJSON(owners), StartsAt: a.StartsAt, SLA: sla,
		})
		if err != nil {
			if dbx.IsDuplicate(err) {
				res.Duplicated++
				s.writeLog(tk, name, instance, severity, startsAt, "duplicated", nil, raw)
				continue
			}
			return nil, err
		}
		existing[dedupe] = incidentID
		res.Accepted++
		res.Incidents = append(res.Incidents, incidentID)
		s.writeLog(tk, name, instance, severity, startsAt, "created", &incidentID, raw)
	}
	return res, nil
}

func (s *WebhookService) writeLog(tk *entity.WebhookToken, name, instance, severity, startsAt, result string, incidentID *uint64, raw []byte) {
	// webhook_logs.payload 为 TEXT（64KB），超限截断，避免严格模式下写入失败
	if len(raw) > maxLogPayload {
		runes := []rune(string(raw))
		if len(runes) > maxLogRunes {
			runes = runes[:maxLogRunes]
		}
		raw = []byte(string(runes))
	}
	s.repo.WriteWebhookLog(repository.WebhookLogInput{
		ProjectID: tk.ProjectID, EnvCode: tk.EnvCode, AlertName: name, Instance: instance, Severity: severity,
		StartsAt: startsAt, Result: result, IncidentID: incidentID, Payload: raw,
	})
}

// 日志 payload 上限：按字节不超过 TEXT 容量，按字符数兜底避免截断多字节字符产生非法 UTF-8
const (
	maxLogPayload = 60 << 10
	maxLogRunes   = 15000
)

func parseAlerts(raw []byte) ([]alertItem, error) {
	var payload alertPayload
	if err := json.Unmarshal(raw, &payload); err == nil && len(payload.Alerts) > 0 {
		return payload.Alerts, nil
	}
	var single alertItem
	if err := json.Unmarshal(raw, &single); err == nil && single.Labels != nil {
		return []alertItem{single}, nil
	}
	return nil, fmt.Errorf("unsupported payload")
}

func levelFromSeverity(severity string) string {
	switch strings.ToLower(severity) {
	case "critical", "p1":
		return "P1"
	case "warning", "p2":
		return "P2"
	case "info", "p3":
		return "P3"
	default:
		return "P3"
	}
}

func enumInferCategory(text string) string {
	type rule struct {
		code string
		keys []string
	}
	rules := []rule{
		{"cache", []string{"缓存", "cache", "redis"}},
		{"database", []string{"数据库", "mysql", "慢查询", "连接池", "主从"}},
		{"network", []string{"网络", "丢包", "延迟", "dns", "带宽"}},
		{"host", []string{"主机", "内存", "cpu", "磁盘", "负载"}},
		{"capacity", []string{"容量", "扩容", "配额"}},
		{"security", []string{"安全", "攻击", "漏洞", "证书"}},
		{"app", []string{"应用", "服务", "接口", "超时", "5xx"}},
	}
	lower := strings.ToLower(text)
	for _, r := range rules {
		for _, k := range r.keys {
			if strings.Contains(lower, strings.ToLower(k)) {
				return r.code
			}
		}
	}
	return "other"
}
