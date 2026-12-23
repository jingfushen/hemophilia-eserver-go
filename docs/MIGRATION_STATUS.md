# EServer → Go 迁移状态

基线：EServer 目录下的 PHP 版（`hemophilia-eserver`）。
本仓库已经移除全部 PHP 源码；以下“未迁移”的接口目前没有 Go 路由。

## 已接通

| 模块 | 接口 |
| --- | --- |
| 患者认证/资料 | `patient_register.php`、`patient_login.php`、`get_patient_info.php`、`update_patient_info.php` |
| 医生认证/资料 | `doctor_login.php`、`get_doctor_info.php`、`update_doctor_info.php` |
| 注射记录 | `get_injection_records.php`、`add_injection_record.php`、`update_injection_record.php`、`delete_injection_record.php`、`export_pdf.php` |
| 患者留言 | `submit_message.php`、`get_patient_messages.php`、`retract_message.php` |
| 医生留言 | `get_messages.php`、`reply_message.php`、`search_patients.php`、`send_doctor_message.php` |
| DICOM | `upload_dicom.php`、`get_patient_dicom.php`、`delete_dicom.php`、`dicom_preview.php`、`dicom_download.php`、`dicom_optimized.php` |
| 管理端 | `admin.php`、`patients.php`、`doctors.php`（CRUD）、`messages.php`、`logs.php`、`records.php` |
| AI | `get_patient_ai_data.php`、`send_ai_message.php`、`send_ai_message_stream.php` |

## 未迁移（调用会 404）

| 模块 | EServer 接口 | 说明 |
| --- | --- | --- |
| 风险监测 | `/api/risk_monitoring.php`、`/doctor-management/api/risk_monitoring.php` | 预警、目标关节、手术监测等，PHP 原实现最大 |
| 出血报告 | `/doctor-management/api/bleeding_report.php`、`bleeding_risk_analysis.php` | 医生端报告与风险分析 |
| 手术/OCR | `/api/surgery_edit_api.php`、`/api/ocr_surgery.php` | 手术记录编辑、OCR 识别 |
| 马塔西单抗 | `/marstacimab-monitor/api/*.php`（save/get/update/delete） | 用药监测 |
| 医生 AI | `/doctor-management/api/doctor_ai_context.php`、`doctor_ai_stream.php` | 医生端 AI 助手 |
| AI 会话 | `/api/ai_sessions.php`（及 `hemophilia-ai/api/ai_sessions.php`） | 会话列表/重命名/删除 |
| 图片上传/显示 | `/api/upload_message_image.php`、`/api/message_image.php`、`/api/upload_dicom_chunked.php` | 留言图片、分块 DICOM 上传 |
| 医生邀请 | `/admin-panel/api/doctors.php` 的 invite actions | `create_invite`、`invite_detail`、`register_by_invite` |
| 运维诊断 | `clear_cache.php`、`cleanup_logs.php`、`diagnostics.php`、`optimize_database.php`、`export_db_schema.php`、`init_dicom.php` 等 | 管理/运维工具 |

## 已做的 EServer 适配

- `internal/server/eserver_compat.go`：EServer 各模块 API 前缀到旧兼容路由的映射，以及 `dicom_download.php` / `dicom_preview.php` 的文件名映射。
- `patients.id`、`doctors.id` 按 EServer 的 `varchar(11)` 手机号语义显式写入。
- JSON 请求里的 `patient_id`、`record_id` 同时接受数字和数字字符串。
- 增加 EServer 的因子类型（`VIII_RECOMB`、`IX_RECOMB`）与治疗类型（`围手术期治疗`）。
- 删除旧 Go 版的 Flutter 目录、旧中文页面、旧部署脚本和旧 SQL 迁移副本，前端整体换成 EServer 的页面。

## 建议后续顺序

1. 先补 `upload_message_image.php` + `message_image.php`（患者留言主流程需要）。
2. 再补 `risk_monitoring.php` 的核心 action（医生仪表盘依赖最多）。
3. 然后补 `bleeding_report.php`、`doctor_ai_*`、马塔西单抗与 AI 会话。
4. 最后补管理员邀请、运维诊断接口和 `upload_dicom_chunked.php`。
