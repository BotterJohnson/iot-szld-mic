# 设备云管理平台 · 本地启动

在仓库根目录打开 PowerShell，以下命令都从根目录执行。**首次启动**按第 1～7 步操作。**日常启动**只需启动 Docker Desktop，执行第 2 步的启动命令，再执行第 6、7 步。已有可用的编译产物且代码未变时，可跳过编译。

## 1. 环境要求

- Windows x64、PowerShell 7.3+、Docker Desktop（Linux 容器，含 Docker Compose）。
- Go 1.27.5、Python 3.10+，确保 `go`、`python`、`pwsh` 和 `tar` 在 PATH 中。
- 首次安装需要联网。Docker 运行基础服务，Go 网关和五个 RPC 服务在宿主机运行。

## 2. 启动 Docker 基础服务

首次使用时复制模板，已有配置会保留。

```powershell
if (-not (Test-Path -LiteralPath docker/.env)) {
    Copy-Item docker/.env.example docker/.env
}
```

在 `docker/.env` 中自行填写 `POSTGRES_PASSWORD`、`REDIS_PASSWORD`、`NATS_PASSWORD`、`S3_ACCESS_KEY` 和 `S3_SECRET_KEY`。保存后启动服务。

```powershell
docker compose -f docker/compose.yaml config -q
docker compose -f docker/compose.yaml up -d --wait --wait-timeout 180
docker compose -f docker/compose.yaml ps
```

确认 PostgreSQL、Redis、NATS、SeaweedFS 和 Prometheus 均为 `healthy`。

## 3. 初始化数据库（仅首次）

代码生成读取 `iot_szld_v2`。模板默认创建的 `iot_szld` 是另一个库。先检查 V2 库是否存在。

```powershell
docker compose -f docker/compose.yaml exec -T postgres sh -ec 'PGPASSWORD="$POSTGRES_PASSWORD" psql -X -h 127.0.0.1 -U "$POSTGRES_USER" -d postgres -Atc "SELECT datname FROM pg_database"'
```

**已有完整 V2 库时直接跳到第 4 步。** 如果列表中没有 `iot_szld_v2`，执行以下命令创建空库。

```powershell
docker compose -f docker/compose.yaml exec -T postgres sh -ec 'PGPASSWORD="$POSTGRES_PASSWORD" createdb -h 127.0.0.1 -U "$POSTGRES_USER" iot_szld_v2'
```

仅在空的 V2 库上执行下面整段命令。它按顺序创建 49 张基础表和 39 张新增表，最后执行验收。建表失败时事务会回滚。已有部分业务表时先核对[数据库设计总览 V2](docs/数据库设计总览V2.md)，不要重复执行或递归导入整个目录。

```powershell
$files = @(
    'identity/01_表结构.sql', 'identity/02_有效授权.sql', 'identity/06_用户资料.sql'
    'device/01_设备管理.sql', 'platform/01_系统管理.sql'
    'rhythm/01_律动管理.sql', 'rhythm/02_发布校验.sql'
    '01_设备定位.sql', '02_设备运维.sql', '03_OTA升级.sql', '04_告警中心.sql'
    '05_开放平台.sql', '06_AI助手.sql', '07_工作台与数据分析.sql', '08_建表验收.sql'
)
$sql = @(
    'CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public;'
    'CREATE SCHEMA identity; CREATE SCHEMA device; CREATE SCHEMA platform;'
    'CREATE SCHEMA rhythm; CREATE SCHEMA integration;'
    foreach ($file in $files) {
        Get-Content -LiteralPath "sql/v2/$file" -Raw -Encoding utf8 -ErrorAction Stop
    }
)
$sql -join "`n" | docker compose -f docker/compose.yaml exec -T postgres sh -ec 'PGPASSWORD="$POSTGRES_PASSWORD" psql -X -h 127.0.0.1 -U "$POSTGRES_USER" -d iot_szld_v2 -v ON_ERROR_STOP=1 -1 -f -'
if ($LASTEXITCODE -ne 0) { throw '建表失败，请检查上方错误' }
```

验收提示中的 **39 张空表、4 个视图** 只统计本批新增对象。

## 4. 安装开发工具（仅首次）

```powershell
go install github.com/zeromicro/go-zero/tools/goctl@v1.11.0
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
$bin = go env GOBIN
if (-not $bin) { $bin = Join-Path (go env GOPATH) 'bin' }
$env:PATH = "$bin;$env:PATH"
pwsh -File iot-mic/scripts/setup.ps1
```

安装脚本会下载 protoc、Swagger UI 和 Go 依赖。上面的 PATH 设置仅对当前终端有效，换终端后若找不到生成工具，重新执行设置 PATH 的三行命令。

## 5. 生成后端代码

首次克隆或表结构、契约变更后执行。保持 Docker 和 V2 库可用。

```powershell
pwsh -File iot-mic/scripts/generate.ps1 gen
```

Git 忽略自动生成的模型、路由、接口类型、RPC 客户端和服务端、Protobuf 代码及 Swagger JSON。首次生成要带 `gen`，省略时不会生成数据库模型。

## 6. 编译并启动微服务

如需重新编译正在运行的服务，先执行第 9 步的后端停止命令。

```powershell
pwsh -File iot-mic/scripts/build.ps1
if ($LASTEXITCODE -ne 0) { throw '编译失败' }
pwsh -File iot-mic/scripts/start.ps1
```

## 7. 验证服务

```powershell
Invoke-RestMethod http://127.0.0.1:18080/health/ready
pwsh -File iot-mic/scripts/test.ps1
```

就绪接口应返回 `ready = true`。测试通过后会显示“网关、五个 RPC 与两份 Swagger 检查通过”。启动失败时查看 `iot-mic/.run/` 和 `iot-mic/logs/`。

## 8. Swagger 访问地址

- [全局 Swagger](http://127.0.0.1:18080/swagger/) 按服务分组展示接口。
- [外部集成 Swagger](http://127.0.0.1:18080/open/swagger/) 仅展示对外开放的接口。

## 9. 停止服务

先停止 Go 后端。若还要使用本地数据库，只执行第一行。

```powershell
pwsh -File iot-mic/scripts/stop.ps1
docker compose -f docker/compose.yaml stop
```

## 10. 相关文档

[本地 Docker 环境](docs/本地Docker环境.md) · [数据库设计总览 V2](docs/数据库设计总览V2.md) · [后端代码生成](docs/后端代码生成.md) · [微服务开发指南](docs/微服务开发指南.md)
