// Package version 应用版本号与数据库脚本版本换算。
//
// 版本规范（语义化版本「主.次.修订」）：
//   - 主版本：不兼容的库结构/接口变更
//   - 次版本：向下兼容的功能新增或表结构变更
//   - 修订号：问题修复（一般不涉及表结构）
//
// 数据库脚本版本号为整数，按「主*1_000_000 + 次*1_000 + 修订」由应用版本号生成，
// 脚本命名 V<整数>__<描述>.sql（如 1.2.3 → V1002003__add_xx.sql），存放于 migrations/<driver>/，
// 程序启动时自动执行未应用的脚本（见 bootstrap.Migrate）。
// 脚本末尾【必须】包含自记录行（缺失会导致脚本每次启动重复执行）：
//
//	MySQL:    INSERT IGNORE INTO schema_migrations (version, name, applied_at) VALUES (<整数>, '<文件名>', NOW());
//	Postgres: INSERT INTO schema_migrations (version, name, applied_at) VALUES (<整数>, '<文件名>', NOW()) ON CONFLICT DO NOTHING;
//
// 初始基线 V1__init.sql 为历史编号，固定对应 1.0.0 的初始结构。
// 每次改动按大小升级对应部分；涉及表结构改动时，除升级 Version 外必须新增对应整数版本号的迁移脚本。
package version

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Version 应用版本号。
const Version = "1.0.3"

var semverRe = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// DBVersion 由应用版本号生成数据库脚本版本整数：主*1_000_000 + 次*1_000 + 修订。
func DBVersion(ver string) (int64, error) {
	m := semverRe.FindStringSubmatch(strings.TrimSpace(ver))
	if m == nil {
		return 0, fmt.Errorf("非法版本号 %q，应为「主.次.修订」格式", ver)
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	return int64(major)*1_000_000 + int64(minor)*1_000 + int64(patch), nil
}
