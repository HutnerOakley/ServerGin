# ServeGin

ServeGin 是一个基于 Go 和 Gin 的后端服务，提供用户登录、退出登录、角色管理和 API 资源管理。GORM 负责数据存储，JWT 用于识别用户，Redis 记录已退出的令牌，Casbin 按角色判断用户能否访问某个接口。

首次运行建议先用 `GET /api/users` 验证登录，再按[首次授权](#首次授权)给测试用户开放角色列表。新建用户默认没有管理权限。

## 本地启动

### 1. 准备环境

- 安装 Go 1.25.0 或更高版本，版本要求见 [go.mod](go.mod)。
- 准备 MySQL 和 Redis。下面以本机 MySQL 8、无密码的本地 Redis 为例。请先创建空数据库 `servegin`，并为应用账号授予该库的建表、修改表结构和读写权限。
- 在项目根目录执行以下命令，检查 Go 环境并下载依赖。

```sh
go version
go mod download
go run . -h
```

### 2. 创建本地配置

默认读取项目根目录下的 `settings.yaml`，该文件已被 Git 忽略。如果文件已存在，请核对配置，避免覆盖。将下面的数据库账号、密码和 JWT 密钥换成本地值。

```yaml
db:
  mode: mysql
  db_name: servegin
  host: 127.0.0.1
  port: 3306
  user: servegin
  password: "替换为数据库密码"
redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0
system:
  mode: debug
  ip: 127.0.0.1
  port: 8088
jwt:
  expires: 8
  issuer: servegin
  secret: "替换为随机生成的私密字符串"
```

- 数据库类型的字段名是 **`db.mode`**。[开发配置](settings-dev.yaml)和 [SQLite 配置](settings-sqlite.yaml)里的 `db.model` 不会被读取。使用其他配置文件时，每条命令都要指定 `-f`，例如 `go run . -f ../settings-local.yaml -db`。
- 切换 PostgreSQL 时用 `pgsql` 并调整连接信息。使用 SQLite 时用 `sqlite`，将 `db_name` 设为数据库文件路径，补齐 `system` 和 `jwt`。当前 SQLite 驱动需要启用 CGO 并安装 C 编译器。
- `jwt.expires` 的单位是小时。Redis 连接失败时服务仍可能启动，但受保护的接口需要访问 Redis 检查令牌黑名单。

### 3. 迁移、创建用户并启动

依次执行下列命令。第一条命令会在目标库中创建或更新表结构。第二条命令需要交互式终端，按提示输入用户名 `demo` 和两次密码，输入密码时终端不会回显。

```sh
go run . -db
go run . -m user -t create
go run .
```

前两条命令执行完会退出。最后一条启动 HTTP 服务，保持该终端运行。按上面的配置，服务地址为 `http://127.0.0.1:8088`。日志按日期保存在 `logs/YYYY-MM-DD/` 下的 `info.log` 和 `error.log`。

## 验证登录和退出

在另一个 PowerShell 终端中执行以下示例，输入刚才创建的用户密码。

```powershell
$base = 'http://127.0.0.1:8088/api'
$cred = Get-Credential -UserName demo -Message '输入 ServeGin 用户密码'
$body = @{ username = $cred.UserName; password = $cred.GetNetworkCredential().Password } | ConvertTo-Json
$login = Invoke-RestMethod -Method Post -Uri "$base/users/login" -ContentType 'application/json; charset=utf-8' -Body $body
if (-not $login.success) { throw $login.msg }

$headers = @{ Authorization = "Bearer $($login.data.token)" }
Invoke-RestMethod -Uri "$base/users" -Headers $headers
```

查询应返回纯文本 `ok`。要验证退出登录，在同一终端继续执行以下命令。

```powershell
Invoke-RestMethod -Method Post -Uri "$base/users/logout" -Headers $headers
Invoke-RestMethod -Uri "$base/users" -Headers $headers
```

退出后，用同一令牌再次查询应收到 `success=false`、`msg=token已失效`。如需继续调用接口，重新执行第一段命令。

大多数接口使用[统一 JSON 响应](internal/utils/res/enter.go)。业务成功和失败都可能返回 HTTP 200，请检查 `success` 或 `res_code`（`0` 成功，`7` 失败）。登录成功时，`data` 包含 `token`、`id`、`username` 和 `nickname`。

## 接口速查

除登录外，以下接口都要求请求头 `Authorization: Bearer <token>`。写入请求使用 JSON，路径中的 `:id` 替换为实际数字 ID。

| 方法 | 路径 | 用途 | 访问条件 |
| --- | --- | --- | --- |
| POST | `/api/users/login` | 提交 `username` 和 `password` | 每个 IP 每分钟最多 5 次 |
| POST | `/api/users/logout` | 将当前令牌加入黑名单，直到过期 | 已登录 |
| GET | `/api/users` | 当前仅返回 `ok`，尚未返回用户列表 | 已登录 |
| GET / POST | `/api/roles` | 查询角色列表或创建角色 | 已登录且有对应权限 |
| GET / PATCH / DELETE | `/api/roles/:id` | 查看、部分更新或删除角色 | 同上 |
| GET / POST | `/api/resources` | 查询启用的 API 资源或创建资源 | 同上 |
| GET / PATCH / DELETE | `/api/resources/:id` | 查看、部分更新或删除资源 | 同上 |

角色列表可用 `?status=1` 或 `?status=0` 筛选。创建角色必填 `name`，创建资源必填 `name`、`path` 和大写的 `method`。登记 API 资源不会自动注册 Gin 路由或授予权限。

## 首次授权

迁移只建立表结构。当前[权限服务](internal/service/rbac_ser/)已实现用户分配角色和角色分配 API，但[路由](internal/routers/)尚未暴露这两个操作。新用户访问角色或资源接口时会收到「权限不足，拒绝访问」。

要在**新建的本地测试库**中验证权限，可在创建 `demo` 后执行一次以下 SQL。它创建一个只能查看角色列表的角色，并把它分配给 `demo`。如果使用 SQLite，将首行改为 `BEGIN TRANSACTION;`。

```sql
START TRANSACTION;
INSERT INTO role_models (name, title, status, created_time, updated_time)
VALUES ('role_reader', '角色查看者', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

INSERT INTO user_role_models (user_id, role_id)
SELECT u.id, r.id FROM user_models u CROSS JOIN role_models r
WHERE u.user_name = 'demo' AND r.name = 'role_reader';

INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5)
SELECT 'p', id, '/api/roles', 'GET', '', '', ''
FROM role_models WHERE name = 'role_reader';
COMMIT;
```

手动写入策略后，重启服务以重新加载 Casbin 策略。重新登录并设置 `$headers` 后，运行 `Invoke-RestMethod -Uri "$base/roles" -Headers $headers`，返回的 `data` 中应包含 `role_reader`。

[鉴权中间件](internal/middleware/casbin_rbac.go)会逐个检查用户关联的角色。只要一个角色的 ID、Gin 路由模板、HTTP 方法与策略完全匹配，请求就能通过。例如查询角色详情需要单独授权 `GET /api/roles/:id`，策略里保留 `:id`。当前[查询角色的逻辑](internal/service/rbac_ser/user_role.go)只排除已删除角色，单独将角色的 `status` 改为 `0` 不会撤销已有权限。

## 从哪里读代码

从 [main.go](main.go) 查看启动顺序。排查请求时，按路由、中间件、接口处理、业务逻辑、数据模型的顺序查找。

| 目录 | 职责 |
| --- | --- |
| [internal/config](internal/config/) 和 [internal/core](internal/core/) | 配置字段、日志、数据库、Casbin 与 Redis 初始化 |
| [internal/flags](internal/flags/) | 命令行参数、表迁移与用户创建 |
| [internal/routers](internal/routers/) 和 [internal/middleware](internal/middleware/) | 注册路由、登录限流、JWT 认证和权限校验 |
| [internal/api](internal/api/) | 解析请求、校验参数并返回响应 |
| [internal/service](internal/service/) 和 [internal/models](internal/models/) | 业务逻辑、数据查询、表结构和关联关系 |
| [internal/utils](internal/utils/) | 密码哈希、JWT、校验消息和响应封装 |

## Docker 部署注意事项

[Dockerfile](Dockerfile) 和 [Compose 文件](deploy/docker-compose.yaml) 提供了 MySQL、Redis、后端和 Nginx 的部署示例。使用前请先核对以下几项。

- 后端配置的挂载源误写为 `settings-pord.yaml`。可将该项改为 `./server/settings-prod.yaml:/app/settings.yaml:ro`，与程序默认配置路径一致。
- Compose 创建的库名是 `db`，[服务配置](deploy/server/settings-prod.yaml)填写的是 `server_db`。请统一库名、创建对应账号并替换示例密码、JWT 密钥和证书。
- [data.sql](deploy/mysql/data.sql) 目前为空。数据库就绪后仍需执行迁移并创建用户。
