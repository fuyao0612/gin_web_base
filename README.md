# gin_web_base

基于 Gin 的通用 Go Web 脚手架。包含 Viper YAML 配置、Zap 控制台和文件日志、请求 ID、panic 恢复、统一业务响应、可选的 MySQL 和 Redis，以及 HTTP 优雅关机。

## 快速启动

项目的 `go.mod` 声明 Go 1.26.2。在项目根目录执行：

```powershell
go run ./cmd/server
```

默认读取 [configs/config.example.yaml](configs/config.example.yaml)。样例关闭了 MySQL 和 Redis，可以直接启动。使用 **GoLand 中文版**时，在「运行 → 编辑配置」里把「工作目录」设为项目根目录。

启动后，在 **Apifox** 发送 `GET http://127.0.0.1:8080/health`。预期 HTTP 状态码为 `200`，响应头包含 `X-Request-ID`，响应体如下：

```json
{"code":1000,"msg":"success","data":"ok"}
```

`/health` 用于确认 HTTP 服务能响应。MySQL 和 Redis 的连通性通过启动日志确认。

## 本地配置

首次使用时将样例复制为本地配置，已有文件可直接编辑。真实凭据填写在 `configs/config.yaml`，该文件已加入 Git 忽略规则。

```powershell
Copy-Item configs/config.example.yaml configs/config.yaml
go run ./cmd/server -config configs/config.yaml
```

在 GoLand 的「程序参数」中也可以填写 `-config configs/config.yaml`。配置只从指定的 YAML 文件读取，相对配置路径和日志路径都以进程工作目录为基准。

| 配置块 | 用途 |
| --- | --- |
| `http` | `addr` 指定监听地址，样例为 `127.0.0.1:8080`。 |
| `log` | `level` 设置最低日志级别，`filename` 设置文件路径。 `max_size_mb`、`max_backups`、`max_age_days` 控制文件轮转和保留。 |
| `mysql` | 设置 `enabled: true` 后，使用 `addr`、`user`、`password`、`database` 连接已创建的数据库。 `max_open_conns` 和 `max_idle_conns` 控制连接池。 |
| `redis` | 设置 `enabled: true` 后，使用 `addr`、`password` 和 `db` 创建客户端。 `max_active_conns` 已能从 YAML 读取，尚未传给 Redis 客户端。 |

启用的依赖会在 HTTP 监听前执行带超时的连接探测。探测失败时，程序会输出初始化错误并退出。

## 日志与关机

Zap 同时向控制台输出可读文本，并向样例指定的 `logs/app.log` 写入逐行 JSON。日志文件由 Lumberjack 轮转。每次请求的访问日志和 panic 日志都带有 `request_id`，可用 Apifox 响应头里的 `X-Request-ID` 查询。

当前保留 `GET /debug/panic` 供本地验证 Recovery。它会主动触发 panic，并返回 HTTP `500` 和 `{"message":"服务器内部错误"}`。对外部署前请移除这条调试路由。

在 Windows 上，可以直接运行编译产物，然后在同一个终端按 `Ctrl+C` 验证优雅关机。

```powershell
go build -o gin-web.exe ./cmd/server
.\gin-web.exe
```

收到退出信号后，服务停止接受新连接，最多等待 5 秒让在途 HTTP 请求结束，然后释放已启用的 Redis、MySQL 和日志资源。

## 项目结构

| 路径 | 职责 |
| --- | --- |
| `cmd/server/main.go` | 解析 `-config` 参数，处理退出错误。 |
| `cmd/server/run.go` | 组装配置、日志和依赖，管理 HTTP 启停。 |
| `configs/`、`internal/setting/` | 保存 YAML 样例及配置加载、校验代码。 |
| `internal/router/`、`internal/middleware/` | 注册路由，处理请求 ID、访问日志和 panic 恢复。 |
| `internal/response/` | 定义业务码及 `code`、`msg`、可选 `data` 的 JSON 响应。业务响应助手使用 HTTP `200`。 |
| `internal/controller/`、`internal/logic/` | 预留 HTTP 接入和业务规则的位置。 |
| `internal/dao/mysql/`、`internal/dao/redis/` | 初始化和探测数据库连接，供后续 DAO 复用。 |
| `internal/model/` | 预留业务数据类型。 |
| `pkg/logger/`、`pkg/jwt/` | 日志器初始化和预留的 JWT 工具目录。 |
| `migrations/` | 存放有版本号的数据库结构变更脚本，服务启动时不会自动执行。 |

接入业务时，按 `Router → Controller → Logic → DAO` 组织调用。可以先在各层用文件名区分业务，例如 `controller/auth.go` 和 `logic/auth.go`。SQL 查询和数据写入由 DAO 负责，表结构变更脚本放在 `migrations/`。

## 检查

```powershell
go test ./...
```

现有路由测试覆盖 `/health` 和 `X-Request-ID`，可以在 MySQL 和 Redis 关闭时运行。
