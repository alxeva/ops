# 部署演示环境（Render + Neon 免费方案）

本方案使用两个永久免费层服务，无需信用卡：

| 服务 | 角色 | 免费额度 |
|---|---|---|
| [Neon](https://neon.tech) | PostgreSQL 数据库 | 0.5 GB 存储，无到期时间 |
| [Render](https://render.com) | 应用托管（Docker） | 免费 Web Service，15 分钟无访问自动休眠 |

## 前置条件

- 本仓库已推送到 GitHub（Render 从 GitHub 构建部署）
- 注册 Neon 与 Render 账号（可直接用 GitHub 账号登录）

## 第一步：创建 Neon 数据库

1. 登录 Neon → **Create project**，名称填 `ops-demo`，区域建议选 **Singapore**（离国内最近）
2. 创建完成后复制连接串（形如 `postgresql://user:pass@ep-xxx-pooler.aws-region-2.aws.neon.tech/neondb?sslmode=require`）
   - 选择带 **-pooler** 的连接串（连接池端点，更省连接数）
   - 确认串尾带 `sslmode=require`（Neon 默认已带）

> 数据库表结构与种子数据由服务启动时自动执行，无需手动建表。

## 第二步：Render 部署应用

1. 登录 Render → **New** → **Blueprint** → 选择本仓库
2. Render 自动读取根目录 [render.yaml](../render.yaml)，按提示填入环境变量：
   - `OPS_DATABASE_DSN`：粘贴第一步的 Neon 连接串
3. 点击 **Apply**，等待构建（首次约 5-10 分钟：前端 npm build + Go 编译）
4. 部署成功后获得公开访问地址（形如 `https://ops-demo-xxxx.onrender.com`）

配置通过环境变量注入（`OPS_DATABASE_DSN`、`OPS_AUTH_JWT_SECRET` 自动生成），仓库中不含任何真实配置。

## 第三步：初始化与安全设置

1. 访问站点，使用默认管理员登录：`admin / admin123`
2. **立即修改管理员密码**（右上角菜单 → 修改密码）——演示站是公开的
3. 如需限定演示数据范围，可在「基础配置」中清理不需要的种子数据

## 免费层行为说明

- **休眠**：15 分钟无访问自动休眠；下次访问冷启动约 1 分钟（免费层特性）
- **会话**：休眠唤醒后内存会话清空，需重新登录
- **自动更新**：push 到 GitHub 主分支后 Render 自动重新部署
- **国内访问**：`onrender.com` 可直连但速度一般（通常 300ms-1s 延迟）；如演示对象主要在国内且体验要求高，建议后续迁移到国内云主机（超出免费方案范围）

## 数据库用量提醒

Neon 免费层 0.5 GB。演示数据量很小，但日志类数据（审计、后台任务执行记录）会随使用增长；可在「后台任务」页观察到每日 04:00 的自动清理任务。
