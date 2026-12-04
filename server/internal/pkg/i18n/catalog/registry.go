package catalog

// 按业务域拆分的翻译目录：每个域文件提供 En/Ja/Ko/Es 四份 map，
// 键为服务端中文源文案（与代码中的字面量完全一致，含标点）。
// 域文件由各业务模块维护：user.go、incident.go、work.go、misc.go。

// All 合并指定语言的全部域目录。
func All(lang string) map[string]string {
	merged := make(map[string]string)
	for _, m := range byLang(lang) {
		for k, v := range m {
			if _, exists := merged[k]; !exists {
				merged[k] = v
			}
		}
	}
	return merged
}

func byLang(lang string) []map[string]string {
	switch lang {
	case "en":
		return []map[string]string{UserEn, IncidentEn, WorkEn, MiscEn}
	case "ja":
		return []map[string]string{UserJa, IncidentJa, WorkJa, MiscJa}
	case "ko":
		return []map[string]string{UserKo, IncidentKo, WorkKo, MiscKo}
	case "es":
		return []map[string]string{UserEs, IncidentEs, WorkEs, MiscEs}
	}
	return nil
}
