# 设备云管理平台 · 本地启动

在仓库根目录打开 PowerShell，以下命令从根目录执行。**首次启动后端**按第 1～7 步操作。**日常启动**打开 Docker Desktop，执行第 2、6、7 步。已运行的服务改动后按第 6 步更新。使用 Web 管理端时接着看[第 8 步](#8-web-管理端)。

## 1. 环境要求

- Windows x64、PowerShell 7.3+、Docker Desktop（Linux 容器，含 Docker Compose）。
- Go 1.27.5、Python 3.10+，确保 `go`、`python`、`pwsh` 和 `tar` 在 PATH 中。
- 首次安装需要联网。Docker 运行五个基础服务、Go 网关和五个 RPC。宿主机负责生成代码、执行测试和初始化命令。Windows 后端进程仅作备用，不与容器后端同时启动。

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

**已有 V2 库时不要重建。** 已有 `identity.sys_user_profile` 但尚未增加 `avatar_url` 时，只执行下方[头像地址增量迁移](#头像地址增量迁移)。已有完整结构时直接跳到第 4 步。如果列表中没有 `iot_szld_v2`，执行以下命令创建空库。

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

### 头像地址增量迁移

新库的 [06_用户资料.sql](sql/v2/identity/06_用户资料.sql) 已包含头像地址列和唯一索引，无需执行本段。升级旧开发库时，先确认目标为本机 `iot_szld_v2`，备份资料表，在获准写库后从仓库根目录单独执行 [identity/08_头像长期链接.sql](sql/v2/identity/08_头像长期链接.sql)。该脚本保留 `avatar_key`，新增可空的 `avatar_url`，仅对非空地址建唯一索引，不公开历史头像。

```powershell
Get-Content -LiteralPath 'sql/v2/identity/08_头像长期链接.sql' -Raw -Encoding utf8 -ErrorAction Stop |
    docker compose -f docker/compose.yaml exec -T postgres sh -ec 'PGPASSWORD="$POSTGRES_PASSWORD" psql -X -h 127.0.0.1 -U "$POSTGRES_USER" -d iot_szld_v2 -v ON_ERROR_STOP=1 -1 -f -'
if ($LASTEXITCODE -ne 0) { throw '头像地址迁移失败，请核对目标库和表结构' }
```

脚本在同一事务中检查列和索引定义。成功后再生成模型、更新后端，按[本地 Docker 环境](docs/本地Docker环境.md#头像访问地址)配置网关和存储。失败时先排查原因，不要重跑整套建库脚本。

**回退程序时**保留列、索引和对象，先停用头像写入，再回退相关服务。旧版只更新对象键，可能让已发出的旧地址指向另一张图。若回退期间发生过写入，重新开放取图前，逐条对照回退前备份和变更记录核实地址与对象键的绑定。无法确认的地址保持停用，经确认后再处理，不直接删列、删对象或批量回填链接。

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

首次克隆或缺少生成模型时执行。保持 Docker 和 V2 库可用。只改 `.api` 或 `.proto` 时将下方 `gen` 换成 `contracts`。表结构调整按[后端代码生成](docs/后端代码生成.md)限定生成范围。

```powershell
pwsh -File iot-mic/scripts/generate.ps1 gen
```

Git 忽略自动生成的模型、路由、接口类型、RPC 客户端和服务端、Protobuf 代码及 Swagger JSON。首次生成要带 `gen`，省略时不会生成数据库模型。

## 6. 编译并启动微服务

确认第 2 步的基础服务已就绪，原 Windows 后端未占用端口。两种方式切换、资源占用和回退见[本地 Docker 环境](docs/本地Docker环境.md)。首次启动先预热编译缓存，失败时先检查日志。日常无需重复预热。

```powershell
docker compose -f docker/compose.dev.yaml config -q
docker compose -f docker/compose.dev.yaml run --rm --no-deps api build-all
if ($LASTEXITCODE -ne 0) { throw '预热编译失败' }
```

用开发启动脚本核对基础网络，并为本次 Compose 启动传入单个私网网关地址。每个容器启动时编译对应服务，等待编译完成再验证就绪状态。

```powershell
pwsh -File docker/up-dev.ps1
docker compose -f docker/compose.dev.yaml ps -a
```

只改身份服务 Go 代码时执行 `docker compose -f docker/compose.dev.yaml restart identity`。共享包改动后重启所有受影响服务，契约改动先生成。Compose 配置改动后重新执行 `pwsh -File docker/up-dev.ps1`，由脚本调用 `up -d` 重建受影响容器。

## 7. 验证服务

```powershell
Invoke-RestMethod http://127.0.0.1:18080/health/ready
pwsh -File iot-mic/scripts/test.ps1
```

就绪接口应返回 `ready = true`。测试通过后会显示“网关、五个 RPC 与两份 Swagger 检查通过”。启动失败时执行 `docker compose -f docker/compose.dev.yaml logs --tail 50 api`，按需将 `api` 替换为出错服务。应用日志仍在 `iot-mic/logs/`。

## 8. Web 管理端

本机开发使用 Node.js 26.13.1、pnpm 11.28.5，浏览器测试使用 Chrome。已有本地账号时直接启动前端，无需重建 V2 库或重新初始化账号。

### 首次准备账号

仅在获准写入本机开发库 `iot_szld_v2` 时执行。下列[初始化工具](iot-mic/rpc/identity/cmd/initadmin/command.go)从 `iot-mic/` 读取相对路径 `../docker/.env`，按用途选择一种模式。创建首位管理员时，按提示输入登录名，再输入两次密码（12 至 256 字节，终端不回显）。

```powershell
Push-Location iot-mic
try {
    go run ./rpc/identity/cmd/initadmin -username (Read-Host '首位管理员登录名')
} finally { Pop-Location }
```

仅需准备本地联调账号时，改用以下命令。它会新建管理员、通过组授权的普通用户、受限用户和禁用用户，并将随机凭据写到仓库根目录下 Git 已忽略的 `.local/m2-accounts.json`。文件含明文密码，仅供本机联调，不提交、不外传、不写入日志。已有同名账号或凭据文件时不要重复初始化。提交结果不明时先核对账号和文件状态。

```powershell
Push-Location iot-mic
try {
    go run ./rpc/identity/cmd/initadmin -dev
} finally { Pop-Location }
```

### 启动与测试

首次安装或锁文件变更时执行第一行。启动后访问 [Web 登录页](http://127.0.0.1:5173/login)。Vite 保留原始 Host，将 `/api/` 请求代理至本机 18080 端口。端口已占用时先核对现有进程，不另起一套服务。

```powershell
pnpm --dir front install --frozen-lockfile
pnpm --dir front dev
```

保持 Vite 运行，在另一个 PowerShell 窗口从仓库根目录执行检查。默认浏览器测试使用模拟响应，未设置 `M2_LIVE=1` 时跳过真实账号联调。

```powershell
pnpm --dir front typecheck
pnpm --dir front check
pnpm --dir front test
pnpm --dir front build
pnpm --dir front test:e2e
```

[真实登录联调](front/tests/e2e/live.spec.ts)会打开 Chrome，使用本地隔离账号并写入登录、退出和失败审计。仅在获准执行、前后端已启动且已准备好联调账号时运行。保持调试、跟踪、截图和录屏关闭。每次出现验证框后，在 2 分钟内按提示手动点选 3 个图标，第 3 次点击后自动提交。选错或超时会停止测试。

```powershell
pwsh -NoProfile -Command '$env:M2_LIVE="1"; $env:HEADLESS="false"; pnpm --dir front test:e2e live.spec.ts'
```

该脚本不创建注册账号。自助注册成功后，账号默认禁用且没有角色，须等待管理员启用并授权。当前验证范围见[项目开发进度](docs/项目开发进度.md)。

## 9. Swagger 访问地址

- [全局 Swagger](http://127.0.0.1:18080/swagger/) 按服务分组展示接口。
- [外部集成 Swagger](http://127.0.0.1:18080/open/swagger/) 仅展示对外开放的接口。

## 10. 停止服务

在启动 Vite 的终端按 Ctrl+C 停止前端。确认容器归属和停止授权后再停止后端。若还要使用本地数据库，只执行第一行。备用 Windows 方式的停止命令见[微服务开发指南](docs/微服务开发指南.md)。

```powershell
docker compose -f docker/compose.dev.yaml stop
docker compose -f docker/compose.yaml stop
```

## 11. 相关文档

[本地 Docker 环境](docs/本地Docker环境.md) · [数据库设计总览 V2](docs/数据库设计总览V2.md) · [后端代码生成](docs/后端代码生成.md) · [微服务开发指南](docs/微服务开发指南.md)
