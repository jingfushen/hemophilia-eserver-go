# 血友病管理系统（Go 版）

面向患者、医生和管理员的血友病管理系统。服务端使用 Go 语言实现，前端为原生 HTML / CSS / JavaScript。

## 技术实现

- **语言与运行时**：Go 1.22+，无 PHP、Node.js 运行时依赖。
- **HTTP 服务**：Go 标准库 `net/http`；`internal/server` 负责路由、静态资源、CORS、安全响应头与路径兼容。
- **数据访问**：`database/sql` + `github.com/go-sql-driver/mysql`，数据库为 MySQL 5.7+。
- **认证授权**：HMAC-SHA256 签名 JWT、`Authorization: Bearer` 令牌；密码使用 bcrypt 哈希存储。
- **业务模块**：`internal/auth`（登录/注册/资料）、`internal/injections`（注射记录）、`internal/messages`（患者留言与医生回复）、`internal/dicom`（影像上传与读取）、`internal/admin`（管理后台）、`internal/ai`（AI 助手）。
- **前端**：原生 HTML / CSS / JavaScript，静态依赖已本地化；通过同源 API 与 Go 服务通信。
- **配置**：环境变量驱动，示例见 `.env.example`。
- **测试**：`go test ./...`。

```
cmd/server/          服务入口
cmd/seed/            可选的演示账号初始化
internal/            按业务模块划分的 Go 包
admin-panel/         管理员页面
doctor-management/   医生页面
doctor-messages/     医生留言页面
patient-messages/    患者留言页面
patient-profile/     患者资料页面
injection-activity/  注射与活性记录页面
medical-imaging/     医学影像浏览器
```

## 部署方法

要求：Go 1.22+、MySQL 5.7+。

1. **初始化数据库**：导入 `hemophilia_db.sql`，再按其顺序执行 `migrations/003`～`006`。`hemophilia_db.sql` 是脱敏副本，只保留表结构。
2. **设置环境变量**（各项说明见 `.env.example`）：

```bash
export AUTH_SECRET='至少16个字符的随机密钥'
export DB_DSN='user:password@tcp(127.0.0.1:3306)/hemophilia_db?charset=utf8mb4&parseTime=true'
export STATIC_ROOT="$PWD"
export UPLOAD_ROOT="$PWD/uploads"
export HTTP_ADDR='127.0.0.1:8080'
```

3. **启动服务**：

```bash
go run ./cmd/server
```

或者编译后运行：

```bash
go build -o hemophilia-server ./cmd/server
./hemophilia-server
```

4. **访问页面**：患者登录页 `/patient-messages/patient_login.html`，管理员登录页 `/admin-panel/admin_login.html`，医生入口 `/doctor-management/doctor.html`。

可选：`go run ./cmd/seed` 可创建演示账号（所需的 `DEMO_*` 环境变量见该命令源码）。

接口覆盖与尚未实现的功能见 [docs/MIGRATION_STATUS.md](docs/MIGRATION_STATUS.md)。

## License

MIT License. See [LICENSE](LICENSE).
