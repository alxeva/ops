# OPS — 运维值班与故障管理平台

<p>
  <a href="https://github.com/alxeva/ops/releases"><img src="https://img.shields.io/github/v/release/alxeva/ops?color=2f6fed" alt="release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="license"></a>
  <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="go">
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white" alt="vue">
  <img src="https://img.shields.io/badge/Docker-ghcr.io%2Falxeva%2Fops-2496ED?logo=docker&logoColor=white" alt="docker">
  <a href="https://github.com/alxeva/ops/stargazers"><img src="https://img.shields.io/github/stars/alxeva/ops?style=social" alt="stars"></a>
</p>

> 简体中文 | [English](README.en.md)

**把「谁在值班、巡检做没做、故障怎么闭环、绩效怎么算」放进一个自托管平台。** 面向 10–100 人规模的运维 / SRE 团队，替代 Excel 排班 + 群消息找记录 + 月底手工统计。

- **值班排班**：按天/周重复、跳过周末与节假日、临时调整与请假交接联动
- **巡检任务**：模板按日生成、幂等去重、补跑历史自动重算统计
- **故障闭环**：响应 → 跟进 → 归因 → 转派 → 重开，SLA 与响应时效可度量
- **KPI 考核**：月/季/年结算，指标权重可配，考核口径版本化可追溯
- **日报对账**：按项目/人员维度物化，近 120 天自动对账，数字经得起追问

技术栈：Go 1.23（Gin + sqlx）+ Vue 3（Element Plus + ECharts），支持 MySQL 8 / PostgreSQL 14+，可单二进制或 Docker 部署。

## 一分钟启动

```bash
git clone https://github.com/alxeva/ops.git && cd ops
cp .env.example .env   # 填写 JWT_SECRET（openssl rand -hex 24）、MYSQL_PASSWORD、MYSQL_ROOT_PASSWORD
docker compose up -d --build
```

打开 `http://localhost:8080`，账号 `admin / admin123`，**首次登录请立即修改密码**。

## 在线体验

- **体验地址**：[https://ops-nmcr.onrender.com](https://ops-nmcr.onrender.com)
- **管理员账号**：`admin` / `admin123`（内置演示数据，请勿用于生产）
- 顶栏可切换界面语言（简体中文 / English / 日本語 / 한국어 / Español）
- 免费实例 15 分钟无访问会休眠，首次访问约需 1 分钟冷启动，属正常现象

## 界面预览

| 值班台 | 排班管理 |
| --- | --- |
| ![值班台](docs/screenshots/dashboard.png) | ![排班管理](docs/screenshots/schedule.png) |

| 故障管理 | 故障详情 |
| --- | --- |
| ![故障管理](docs/screenshots/incidents.png) | ![故障详情](docs/screenshots/incident-detail.png) |

| 项目管理 | 改进计划 |
| --- | --- |
| ![项目管理](docs/screenshots/projects.png) | ![改进计划](docs/screenshots/improvements.png) |

| 任务中心 | 知识库 |
| --- | --- |
| ![任务中心](docs/screenshots/tasks.png) | ![知识库](docs/screenshots/knowledge.png) |

| KPI 考核 | 统计报表 |
| --- | --- |
| ![KPI 考核](docs/screenshots/kpi.png) | ![统计报表](docs/screenshots/statistic.png) |

| 审批中心 | 后台任务 |
| --- | --- |
| ![审批中心](docs/screenshots/approvals.png) | ![后台任务](docs/screenshots/jobs.png) |

## 为什么是 OPS

| 能力 | Excel / 在线表格 | 通用告警平台 | PagerDuty 类 SaaS | OPS |
| --- | :---: | :---: | :---: | :---: |
| 值班排班与交接联动 | 手动 | 部分 | 支持 | 支持 |
| 巡检任务与漏检统计 | 手动 | 不支持 | 不支持 | 支持 |
| 故障全流程闭环 | 手动 | 部分 | 支持 | 支持 |
| KPI 考核与口径版本化 | 手动 | 不支持 | 不支持 | 支持 |
| 数据自托管 / 内网离线 | 支持 | 支持 | 不支持 | 支持 |
| 中文界面与服务端中文报错 | 支持 | 视产品而定 | 不支持 | 支持 |

> 对比仅基于各产品公开的功能定位，非精确评测。若只需要告警收敛与可观测性，专业监控告警系统更合适；OPS 侧重「值班 + 巡检 + 故障 + 考核」的团队闭环。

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
- **多语言**：界面与后端错误信息支持简体中文 / English / 日本語 / 한국어 / Español，顶栏一键切换

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go 1.23、Gin、sqlx、golang.org/x/crypto (bcrypt)、robfig/cron |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、ECharts、Pinia、dayjs |
| 数据库 | MySQL 8 或 PostgreSQL 14+ |
| 部署 | 单二进制（后端托管前端静态资源）或 Docker / Kubernetes |

## Docker 快速部署

已发布镜像（`ghcr.io/alxeva/ops:latest`，amd64/arm64），无需本地构建：

```bash
# 1. 创建容器网络（容器间按名称互访）
docker network create ops-net

# 2. 启动 MySQL（已有数据库可跳过；密码示例请换成自己的）
docker run -d --name ops-mysql --network ops-net \
  -e MYSQL_ROOT_PASSWORD=请替换root密码 \
  -e MYSQL_DATABASE=ops -e MYSQL_USER=ops -e MYSQL_PASSWORD=请替换应用密码 \
  -v ops-mysql-data:/var/lib/mysql \
  --restart unless-stopped mysql:8.4 \
  --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci

# 3. 启动 OPS（JWT 密钥用 openssl rand -hex 24 生成）
docker run -d --name ops-app --network ops-net -p 8080:8080 \
  -e OPS_DATABASE_DRIVER=mysql \
  -e OPS_DATABASE_DSN="ops:请替换应用密码@tcp(ops-mysql:3306)/ops?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true" \
  -e OPS_AUTH_JWT_SECRET=请替换为openssl生成的强随机密钥 \
  -v ops-data:/app/server/data -v ops-logs:/app/server/logs \
  --restart unless-stopped ghcr.io/alxeva/ops:latest
```

完成后访问 `http://localhost:8080`，默认管理员 `admin / admin123`，**首次登录请立即修改密码**。数据持久化在 named volumes 中，`docker rm` 不丢数据（`docker volume rm` 才会清除）。

> 使用 PostgreSQL：将第 2 步替换为 `postgres:16`（`-e POSTGRES_DB=ops -e POSTGRES_USER=ops -e POSTGRES_PASSWORD=...`），第 3 步改为 `-e OPS_DATABASE_DRIVER=postgres -e OPS_DATABASE_DSN="postgres://ops:密码@ops-postgres:5432/ops?sslmode=disable"`。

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

# Docker Compose 一键部署（应用 + MySQL 8，含数据卷与健康检查）
cp .env.example .env   # 编辑 JWT_SECRET（openssl rand -hex 24 生成）与 MySQL 密码
docker compose up -d --build

# Docker（仅构建镜像，前端构建 + 后端编译在同一镜像内完成）
docker build -t ops:latest .

# Linux 服务器：交叉编译单二进制并打包（默认 amd64，arm64 可选）
./build-linux.sh
# 产物 build/ops-linux-amd64.tar.gz：上传解压后填写 server/configs/config.yaml，
# cd server && ./ops 启动
```

> Windows 本地构建使用 [build-local.ps1](build-local.ps1)。

Kubernetes 部署参考 `docker/` 下的示例清单；免费云端演示环境（Render + Neon）部署步骤见 [`docs/deploy-render-neon.md`](docs/deploy-render-neon.md)。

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

配置优先级：命令行参数 > `OPS_` 前缀环境变量（如 `OPS_DATABASE_DSN`） > 配置文件 > 默认值。Docker 镜像内置了数据库相关的环境变量默认值（见 Dockerfile `ENV` 段），运行时可直接 `-e` 覆盖；配置文件在容器/云端部署中可省略。

> 真实配置包含数据库凭据与签名密钥，已被 `.gitignore` 排除，请勿提交。

## 多语言

前端基于 vue-i18n，语言文件位于 `web/src/i18n/locales/groups/`（按业务域分组，每种语言一份）；默认跟随浏览器语言，可在顶栏手动切换，选择持久化到 localStorage。

后端错误信息按请求头 `X-Language`（其次 `Accept-Language`）返回对应语言，译文目录在 `server/internal/pkg/i18n/catalog/`，键为中文源文案。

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

## 支持这个项目

如果 OPS 对你的团队有帮助，欢迎请作者喝杯咖啡 ☕

<p align="center">
  <img src="docs/sponsor/alipay-label.jpg" alt="支付宝收款码" width="240" />
&nbsp;&nbsp;&nbsp;&nbsp;
  <img src="docs/sponsor/wechat-label.jpg" alt="微信赞赏码" width="240" />
</p>