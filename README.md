# 血友病管理系统 · EServer Go 重构版

本仓库以 EServer 目录下的 PHP 版（`hemophilia-eserver`）为基线，将服务端 API 与路由迁到 Go，同时沿用 EServer 的中文前端页面、样式与设计规范。仓库内不再包含 PHP 源码。

> 当前是**核心流程的 Go 重构第一版**。已完成的部分见下方“迁移状态”；风险监测、手术监测、马塔西单抗等高级模块尚未迁移，详见 [docs/MIGRATION_STATUS.md](docs/MIGRATION_STATUS.md)。

## EServer 适配

- **模块路径兼容**：EServer 前端使用的 `/patient-messages/api/*`、`/patient-profile/api/*`、`/injection-activity/api/*`、`/doctor-management/api/*`、`/doctor-messages/api/*`、`/admin-panel/api/*`、`/hemophilia-ai/api/*` 会映射到 Go 的兼容路由。
- **文件名兼容**：`dicom_download.php` → `dicom-download.php`、`dicom_preview.php` → `dicom-preview.php` 等 EServer 下划线命名由兼容层处理。
- **EServer 数据模型**：`patients.id`、`doctors.id` 是 `varchar(11)`（手机号）；注册、后台创建患者/医生、种子数据会显式写入 `id`。
- **EServer 枚举值**：补充 `VIII_RECOMB`、`IX_RECOMB` 因子类型和 `围手术期治疗`。
- **EServer 前端提交的字符串 ID**：注射记录等 JSON 请求同时接受数字与数字字符串（`jsonInt64`）。
- **新增 Go 移植**：`search_patients.php`、`send_doctor_message.php`（此前旧 Go 版没有）。

原 EServer 的 `TECH_DOC.md`、`docs.html` 仍保留在仓库中作为 PHP 版的接口与数据库对照资料；其中涉及的 PHP 文件已不在本仓库。

## 已迁移（Go 路由已接通）

- 认证与资料：患者注册、患者登录、医生登录、管理员登录、患者/医生资料读取与更新
- 注射记录：列表、新增、修改、删除、导出报告
- 患者留言：提交、列表、撤回；医生留言：列表、回复
- 医生主动留言：患者搜索（`search_patients.php`）、发送留言（`send_doctor_message.php`）
- DICOM：上传、列表、预览、下载、优化列表、批次删除
- 管理端：统计、最近活动、患者管理、医生管理、留言管理、登录日志
- AI：`get_patient_ai_data.php`、`send_ai_message.php`、`send_ai_message_stream.php`

## 尚未迁移

下列 EServer 的 PHP 接口在本版中尚未提供 Go 路由，调用会得到 404：

- 风险管理：`/api/risk_monitoring.php`、`/doctor-management/api/risk_monitoring.php`、`bleeding_report.php`、`bleeding_risk_analysis.php`
- 手术/出血事件：`surgery_edit_api.php`、`ocr_surgery.php`
- 马塔西单抗：`marstacimab-monitor/api/*.php` 四个接口
- 医生 AI：`doctor_ai_context.php`、`doctor_ai_stream.php`
- AI 会话：`ai_sessions.php`
- 图片/分块上传：`upload_message_image.php`、`message_image.php`、`upload_dicom_chunked.php`
- 管理员邀请：`doctors.php` 的 `create_invite` / `invite_detail` / `register_by_invite` 等 action
- 运维/诊断接口：`clear_cache.php`、`cleanup_logs.php`、`diagnostics.php`、`optimize_database.php`、`export_db_schema.php` 等

完整的逐项清单与后续迁移建议见 [docs/MIGRATION_STATUS.md](docs/MIGRATION_STATUS.md)。

## 运行

要求 Go 1.22+、MySQL 5.7+。

1. 准备数据库：导入 EServer 的表结构 `hemophilia_db.sql`，再按其顺序执行 `migrations/003`～`006`。本仓库的 `hemophilia_db.sql` 是脱敏副本，只保留表结构。
2. 设置环境变量（见 `.env.example`）：

```bash
export AUTH_SECRET='至少16个字符的随机密钥'
export DB_DSN='user:password@tcp(127.0.0.1:3306)/hemophilia_db?charset=utf8mb4&parseTime=true'
export STATIC_ROOT="$PWD"
export UPLOAD_ROOT="$PWD/uploads"
export HTTP_ADDR='127.0.0.1:8080'
go run ./cmd/server
```

浏览器打开 `/patient-messages/patient_login.html` 是患者登录页；`/admin-panel/admin_login.html` 是管理员登录页；医生入口和各业务页仍使用 EServer 原来的相对路径。

其他可选配置（DeepSeek key、CORS、超时等）在 `.env.example` 中有说明。

## 测试

```bash
go test ./...
```

本次重构过程中还使用临时 MySQL 库验证了：患者注册 → 患者登录 → 读取资料 → 新增注射记录 → 读取注射记录，以及 EServer 模块路径别名。

## 目录

| 路径 | 说明 |
| --- | --- |
| `internal/auth` | 登录、注册、资料与 token |
| `internal/injections` | 注射记录与报告 |
| `internal/messages` | 留言、医生回复、患者搜索、医生主动留言 |
| `internal/dicom` | DICOM 上传、预览、下载、批次删除 |
| `internal/admin` | 管理员后台接口 |
| `internal/ai` | DeepSeek 问答 |
| `internal/server` | 路由、EServer 路径别名、静态资源与安全头 |
| `internal/config`、`internal/database` 等 | 配置与基础组件 |
| `admin-panel/`、`patient-messages/`、`doctor-management/` 等 | EServer 前端页面与静态资源 |
| `cmd/server` | 服务入口 |
| `cmd/seed` | 可选的演示账号创建 |
