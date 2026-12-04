# OPS — 运维值班与故障管理平台

> 面向中小运维团队的值班管理、故障闭环与考核统计一体化平台。
> Go (Gin + sqlx) + Vue 3 (Element Plus + ECharts)，支持 MySQL / PostgreSQL。

## 功能特性

- **值班排班**：排班计划（每 x 天/每 x 周重复间隔、周末与节假日跳过）、临时调整、请假与交接联动，当班记录定时物化 + 每 5 分钟刷新
- **巡检任务**：模板驱动按日生成，按 `dedupe_key` 幂等；补跑历史日期自动登记统计重算
- **故障管理**：故障单全流程（响应、跟进、归因、转派、交接、重开），响应时效与 SLA 统计
- **改进项**：提交、指派、推进记录、审核奖励，纳入 KPI
- **KPI 考核**：按月/季/年周期结算，任务完成率、漏检、响应率、出勤率等指标可配权重，改进项奖励加分，口径版本化管理
- **日报统计与对账**：按「全部/项目/人员」维度物化日报；近 120 天定时对账 + 业务变更触发脏区间增量重算
- **后台任务调度**：按业务日期调度的定时任务（T+1 结算、对账、清理），分布式锁 + 租约续期，失败自动重试，漏跑自愈补跑，执行记录与尝试明细可视
- **仪表盘**：值班台、趋势、归属分析、KPI 详情与走势
- **告警接入**：Webhook + JWT 签名 Token，自动建单

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go 1.23、Gin、sqlx、golang.org/x/crypto (bcrypt)、robfig/cron |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、ECharts、Pinia、dayjs |
| 数据库 | MySQL 8 或 PostgreSQL 14+ |
| 部署 | 单二进制（后端托管前端静态资源）或 Docker / Kubernetes |

## 快速开始

### 1. 准备数据库

MySQL 或 PostgreSQL 任一，创建空库（如 `ops`）。服务启动时自动执行 `server/migrations` 下的迁移脚本，并写入种子数据。

### 2. 配置并启动后端

```bash
cd server
cp configs/config.example.yaml configs/config.yaml
# 编辑 configs/config.yaml：填写数据库连接与 jwt-secret（openssl rand -hex 24 生成）
go run ./cmd/api
```

默认管理员：`admin / admin123`，**首次登录后请立即修改**。

### 3. 启动前端（开发模式）

```bash
cd web
npm ci
npm run dev   # http://localhost:5173，/api 已代理到 127.0.0.1:8080
```

### 4. 生产部署

```bash
# 单机（Windows/Linux）：编译单二进制，后端直接托管前端构建产物
cd server && npm --prefix ../web run build
go build -trimpath -ldflags="-s -w" -o ops ./cmd/api

# Docker（前端构建 + 后端编译在同一镜像内完成）
docker build -t ops:latest .
```

Kubernetes 部署参考 `docker/` 下的示例清单。

## 项目结构

```
server/                 Go 后端
  cmd/api/              入口
  internal/
    handler/            HTTP 接口层
    service/            业务逻辑（结算、调度、KPI 等）
    repository/         数据访问
    query/              报表类只读查询
    scheduler/          后台任务调度、分布式锁、自愈
    domain/             实体与枚举
    pkg/                dateutil、dbx、auth 等基础库
  migrations/           MySQL / PostgreSQL 迁移脚本（自动执行，版本化）
web/                    Vue 3 前端
docker/                 K8s 部署示例
```

## 配置说明

服务按固定路径查找配置文件（工作目录或可执行文件目录下的 `configs/config.yaml`），命令行参数可覆盖任意项（`--db-dsn`、`--jwt-secret`、`--log-level` 等）。完整字段见 [`server/configs/config.example.yaml`](server/configs/config.example.yaml)。

> 真实配置包含数据库凭据与签名密钥，已被 `.gitignore` 排除，请勿提交。

## 后台任务

| 任务 | 计划 | 说明 |
|---|---|---|
| 当班物化 | 每日 00:05 | 物化当天值班记录 |
| 当班刷新 | 每 5 分钟 | 高频重算当日当班 |
| 任务生成 | 每日 01:10 | 按模板生成当日巡检任务 |
| 报表日统计 | 每日 03:00 | 结算昨日日报（T+1） |
| 统计对账 | 每日 03:00 | 近 120 天窗口重算，兜底修复 |
| KPI 结算 | 随每日补跑 | 当前月 + 上一月 |
| 清理 | 每日 04:00 | 过期执行记录、锁与脏区间 |
| 自愈 | 每日 05:00 及每次启动 | 检测漏跑班次并补跑 |

任务执行记录（含每次尝试、错误与堆栈）可在页面「后台任务」中查看与重跑。

## License

[MIT](LICENSE)
