package i18n

import (
	"strings"

	"ops-server/internal/pkg/i18n/catalog"
)

// 支持的语言；zh-CN 为源语言，目录键即中文原文。
const (
	ZhCN = "zh-CN"
	En   = "en"
	Ja   = "ja"
	Ko   = "ko"
	Es   = "es"
)

var supported = map[string]bool{ZhCN: true, En: true, Ja: true, Ko: true, Es: true}

// catalogs: lang -> 中文源文案 -> 译文；zh-CN 不建目录（原样返回）。
var catalogs map[string]map[string]string

func init() {
	catalogs = map[string]map[string]string{
		En: catalog.All(En),
		Ja: catalog.All(Ja),
		Ko: catalog.All(Ko),
		Es: catalog.All(Es),
	}
}

// Supported 判断是否为受支持的语言代码。
func Supported(lang string) bool { return supported[lang] }

// Detect 解析请求语言：X-Language 优先，其次 Accept-Language，默认 zh-CN。
func Detect(xLanguage, acceptLanguage string) string {
	if lang := normalize(xLanguage); lang != "" {
		return lang
	}
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag := strings.TrimSpace(part)
		if tag == "" {
			continue
		}
		if i := strings.IndexByte(tag, ';'); i >= 0 {
			tag = tag[:i]
		}
		if lang := normalize(tag); lang != "" {
			return lang
		}
	}
	return ZhCN
}

func normalize(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	switch {
	case tag == "":
		return ""
	case strings.HasPrefix(tag, "zh"):
		return ZhCN
	case strings.HasPrefix(tag, "en"):
		return En
	case strings.HasPrefix(tag, "ja"):
		return Ja
	case strings.HasPrefix(tag, "ko"):
		return Ko
	case strings.HasPrefix(tag, "es"):
		return Es
	}
	return ""
}

// T 将中文源文案翻译为目标语言；zh-CN 或无译文时原样返回。
// 含动态参数的消息（fmt 拼接）无法精确匹配目录，同样原样返回。
func T(lang, message string) string {
	if lang == ZhCN || message == "" {
		return message
	}
	m := catalogs[lang]
	if m == nil {
		return message
	}
	if v, ok := m[message]; ok && v != "" {
		return v
	}
	return message
}
