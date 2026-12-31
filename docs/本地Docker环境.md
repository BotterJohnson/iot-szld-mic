# 本地 Docker 开发环境

本机开发默认使用两份 Compose。[基础环境](../docker/compose.yaml)项目 `iot-szld-mic` 运行 PostgreSQL、Redis、NATS、SeaweedFS 和 Prometheus。[开发后端](../docker/compose.dev.yaml)项目 `iot-szld-mic-dev` 运行网关和五个 RPC，复用基础环境的 `iot-szld-mic_default` 网络。宿主机访问地址不变。本配置仅供本地开发，不用于生产。

## 1. 首次启动

启动 Docker Desktop，选择 Linux 容器。在仓库根目录打开 PowerShell，进入 [docker 目录](../docker/)，只在缺少本地配置时复制模板。

```powershell
Set-Location docker
if (-not (Test-Path -LiteralPath .env)) {
    Copy-Item -LiteralPath .env.example -Destination .env
}
```

在本地编辑 `.env`，填好下面五项。已有配置请保留，重新复制模板会覆盖凭证。

| 变量 | 如何填写 |
| --- | --- |
| `POSTGRES_PASSWORD` | PostgreSQL 初始化用户的密码 |
| `REDIS_PASSWORD` | Redis 默认用户的密码 |
| `NATS_PASSWORD` | 消息客户端连接 NATS 的密码 |
| `S3_ACCESS_KEY` | 自己设定的本地对象存储访问标识，建议用字母和数字 |
| `S3_SECRET_KEY` | 对应的本地对象存储密钥，无需注册云服务 |

每个值写一行。含有 `$`、空格或 `#` 时，用英文单引号包住整个值，详见 [Compose 变量规则](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/)。注意当前终端的同名环境变量优先于 `.env`。检查配置请用 `config -q`，直接输出完整配置会显示凭证。

```powershell
docker compose config -q
docker compose up -d --wait --wait-timeout 180
docker compose ps
```

空凭证会阻止启动。首次启动需要下载镜像并初始化数据。等五个服务都显示 `healthy` 后，再连接客户端。启动时不会导入旧库、创建业务表或向设备下发指令。

## 2. 连接服务

| 服务 | 宿主机地址 | 连接设置 | 本地数据目录 |
| --- | --- | --- | --- |
| PostgreSQL 19.0 + pgvector 1.0.0 | `127.0.0.1:15432` | 默认数据库 `iot_szld`，用户 `iot_admin`，由 `POSTGRES_DB`、`POSTGRES_USER` 设置 | `postgres/data/` |
| Redis 8.12.2 | `127.0.0.1:16379` | 用户 `default`，默认数据库 0 | `redis/data/` |
| NATS 2.15.4 | `nats://127.0.0.1:14222` | 用户由 `NATS_USER` 设置，默认 `iot_admin`。JetStream 已配置，业务流由应用按需创建 | `nats/data/` |
| SeaweedFS 4.59 | `http://127.0.0.1:18333` | S3 路径式寻址，区域可填 `us-east-1`，`S3_BUCKET` 默认为 `iot-files` | `seaweedfs/data/` |
| Prometheus 3.17.0 | [打开查询页](http://127.0.0.1:19090/) | 本机访问，无额外登录。每 30 秒采集自身与六个 Go 服务的指标 | `prometheus/data/` |

所有端口只发布到本机。数据库首次初始化时执行 [init.sql](../docker/postgres/init.sql)，仅为指定库启用 `vector` 扩展。新建的其他数据库需要单独启用。

## 3. 开发后端

以下命令均在 `docker/` 下执行。先按 [README](../README.md) 准备本机 V2 库、宿主机生成工具和生成物。保留已有数据与配置。开发容器只读挂载 `../iot-mic`，单独将 `../iot-mic/logs` 挂为可写目录。命名卷 `gomod` 缓存模块，`gobuild` 缓存编译结果。

### 头像访问地址

[头像接口](用户与权限后端联调.md#i01-头像)改由网关提供只读图片地址，停用原来的 `IOT_S3_PUBLIC_URL` 和短期签名。已有开发库先核对[头像地址增量迁移](../README.md#头像地址增量迁移)。开发环境负责人按[开发 Compose](../docker/compose.dev.yaml)区分两个地址。

- `api` 和 `identity` 使用相同的 `IOT_AVATAR_PUBLIC_URL`，默认 `http://127.0.0.1:18080`，只适用于本机浏览器。其他内网环境由部署方在首次上传前配置浏览器可达的网关地址，并确保 `/media/avatars/` 路径转发到网关。代理日志也应隐藏随机串，只保留路径模板 `/media/avatars/:token`。
- `platform` 使用 `IOT_FILER_URL`，开发容器默认 `http://seaweedfs:8888`。备用 Windows 进程需显式指定可达的回环或私有 IP 地址，[未配置或地址无效时停用头像存储](../iot-mic/internal/localdev/filer.go)。不要将 Filer 暴露到公网，也不要把 S3 的 18333 端口当成 Filer。沿用 `S3_BUCKET` 和原对象路径，桶保持私有。

服务仅按[部署配置](../iot-mic/internal/avatarkey/public.go)构造地址，不从请求头推断来源。身份服务用完整地址[精确查询当前绑定](../iot-mic/rpc/identity/internal/logic/resolveavatarlogic.go)。只改协议、域名或端口会导致旧地址无法匹配，前端替换域名也无效。切换前先核对已有绑定并确定迁移方案，不能自动为历史私有头像补地址。

更改开发环境变量时，在 `docker/` 下用 `pwsh -File ./up-dev.ps1 -Service api` 等命令更新对应服务。头像读写不接 NATS。任何持有完整链接的人都能读取当前头像，排查时不要粘贴链接或记录随机路径。

### 首次启动和切换

1. 先启动五个基础服务，检查健康状态。首次预热会下载 Go 镜像及缺失的依赖，消耗网络、CPU、内存和磁盘。预热只编译，不发布六个服务的端口。失败时保留原后端，先排查网络、缓存空间和 Docker Desktop 内存。

```powershell
docker compose -f compose.dev.yaml config -q
pwsh -File test-dev.ps1
docker compose -f compose.dev.yaml run --rm --no-deps api build-all
if ($LASTEXITCODE -ne 0) { throw '预热编译失败' }
```

2. 若原 Windows 后端仍在运行，核对六个进程的归属、端口及停止授权后，执行 `pwsh -File ../iot-mic/scripts/stop.ps1`。确认 18080、18101 至 18105、19100 至 19105 端口已释放。不与 Windows 方式并行，不改端口另起服务。
3. [开发启动脚本](../docker/up-dev.ps1)从 `iot-szld-mic_default` 核对唯一的 RFC 1918 私网网关，仅为本次 Compose 命令设置 `IOT_DOCKER_HTTP_PEER`，由 api 容器接收，不修改用户环境。只做检查时用 `pwsh -File ./up-dev.ps1 -CheckOnly`。网络重建后重新核对实际来源并运行启动脚本，不能硬编码地址、信任整个网段或用请求头代替对端地址。
4. 启动后观察编译与就绪状态。容器显示运行中时可能还在编译，待 `ready` 为 `true` 再执行回归。探活不验证真实登录。

```powershell
pwsh -File ./up-dev.ps1
docker compose -f compose.dev.yaml ps -a
docker compose -f compose.dev.yaml logs --tail 50 api
Invoke-RestMethod http://127.0.0.1:18080/health/ready
pwsh -File ../iot-mic/scripts/test.ps1
```

### 修改代码与配置

[启动脚本](../docker/dev/start.sh)在每个容器启动时用 `go build -mod=readonly -p=1` 编译对应服务。编译共用文件锁，多个容器同时启动时会排队。编译失败则退出，不复用旧程序。运行中改源码不会自动载入。先确认本次重启范围，按改动选择命令。

| 改动 | 在 `docker/` 下操作 |
|---|---|
| 只改 identity 的 Go 代码 | `docker compose -f compose.dev.yaml restart identity` |
| 修改共享包 | 重启所有引用方。若仅涉及 identity 和 platform，执行 `docker compose -f compose.dev.yaml restart identity platform` |
| 修改 `.api` 或 `.proto` | 宿主机先执行 `pwsh -File ../iot-mic/scripts/generate.ps1 contracts`，再重启受影响的 RPC 和网关 |
| 修改 Compose 设置或容器环境变量 | 用 `pwsh -File ./up-dev.ps1 -Service api` 更新单个服务，按实际情况替换 `api`。多服务改动用 `pwsh -File ./up-dev.ps1`，由脚本执行 `up -d`。单纯 `restart` 不会应用新的容器配置 |

执行 `docker compose -f compose.dev.yaml logs --tail 50 identity` 查看启动错误，应用日志在 `../iot-mic/logs/`。日志对外提供前先脱敏。开发者负责检查资源和维护缓存，本地不新增付费服务。

### 停止和回退

执行 `docker compose -f compose.dev.yaml stop` 停止六个后端，保留容器、命名卷、基础服务与数据。确需移除开发后端容器时，只对 `compose.dev.yaml` 执行 `down`，不加 `-v`。切回 Windows 时确认原端口已释放，再按[微服务开发指南](微服务开发指南.md)恢复匹配的宿主机程序和配置，重测探活及登录。切换运行方式不重建库、不回滚数据。

## 4. 基础服务启停和修改密码

以下命令在 `docker/` 下执行，仅管理基础服务。停止前先停开发后端。开发后端容器仍连接共用网络时，不要移除基础网络。修改配置后用 `up -d` 应用变更。

```powershell
# 启动五个基础服务，也可以在命令末尾指定 postgres 等单个服务
docker compose up -d

# 查看状态和最近日志，分享日志前先脱敏
docker compose ps
docker compose logs --tail 50 postgres

# 暂停使用时停止容器，保留现场
docker compose stop
```

**PostgreSQL 已有数据时，单改 .env 不会修改库内密码。** 先在运行中的容器打开 psql，执行 `\password`，按提示输入两次新密码，再用 `\q` 退出。随后更新 `.env` 中的 `POSTGRES_PASSWORD`，执行 `docker compose up -d postgres`。参见 [psql 密码命令](https://www.postgresql.org/docs/19/app-psql.html#APP-PSQL-META-COMMAND-PASSWORD)。

```powershell
docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

修改 Redis、NATS 或 S3 凭证后，更新相应客户端配置，执行 `docker compose up -d`。基础服务恢复后，用 `pwsh -File ./up-dev.ps1` 更新接收新环境变量的后端容器并验证连接。不要通过删除数据目录重置密码。

## 5. 检查和排障

- **数据库**　在上面的 psql 会话中执行 `SELECT '[1,2]'::vector <-> '[4,6]'::vector;`，结果应为 `5`。
- **缓存**　执行 `docker compose exec redis sh -c 'REDISCLI_AUTH="$REDIS_PASSWORD" redis-cli ping'`，应返回 `PONG`。
- **消息**　通过 NATS 客户端建立测试流，使用文件存储，发布一条消息并确认消费。普通发布订阅不验证 JetStream 持久化。
- **对象存储**　用 S3 客户端向私有桶上传一个小文件，下载核对内容。直接匿名读取同一个对象应被拒绝。
- **监控**　在查询页输入 `up{job="prometheus"}`，首次采集后应返回 `1`。后端就绪后查询 `up{job="iot-mic"}`，检查六个业务目标是否各为 `1`。
- **启动失败**　先看 `docker compose ps -a` 和对应服务日志。端口占用时先核实占用进程。目录不可写时检查 Docker Desktop 对项目盘符的访问权限。内存不足时按需启动组件，可用 `docker stats --no-stream` 查看占用。

## 6. 资源和备份

开发后端使用 `golang:1.27.5` 镜像，每个容器上限 1 CPU、768 MiB 内存，六个容器内存上限合计 4.5 GiB。实际占用用 `docker stats --no-stream` 核对。模块和编译卷用于加速重建，无需随业务数据备份。

五个基础容器的内存上限合计 2.5 GiB，另需为六个 Go 容器、编译、Docker Desktop 和系统预留内存。Redis 缓存上限 128 MiB，启用 AOF。JetStream 文件存储上限 2 GB。Prometheus 保留 7 天或 3 GB 的数据，先到的限制生效。每个基础容器的控制台日志最多保留 3 个文件，每个 10 MB。这些设置没有限制整个项目的磁盘占用，需定期检查数据库、对象文件和编译缓存的增长。

本地开发者负责保管凭证和备份。`.env` 与各组件的 `data/` 均被 Git 忽略。备份前先停止写入，依次停止当前后端和基础服务。确认容器已退出，再将五个完整数据目录复制到仓库外受保护的位置，单独保管匹配的凭证和配置。SeaweedFS 要保留整个 `data/`，其中包含对象和元数据。

恢复前保留原目录，先在隔离目录用相同镜像和对应凭证验证备份。确认数据可读后再切换。单机目录挂载不能防止误删或磁盘损坏，重要数据需另存一份异机备份。
