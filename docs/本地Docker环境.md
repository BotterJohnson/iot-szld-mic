# 本地 Docker 开发环境

这套环境运行[后端技术选型](后端技术选型.md)中的五个基础服务。Go 后端在宿主机调试，连接 `127.0.0.1`。容器使用独立的 Compose 项目 `iot-szld-mic`，不依赖旧项目的 MySQL、Redis 或 MQTT。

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
| Prometheus 3.17.0 | [打开查询页](http://127.0.0.1:19090/) | 本机访问，无额外登录。每 30 秒采集自身指标，暂未接入 Go 应用 | `prometheus/data/` |

所有端口只发布到本机。数据库首次初始化时执行 [init.sql](../docker/postgres/init.sql)，仅为指定库启用 `vector` 扩展。新建的其他数据库需要单独启用。

## 3. 日常启停和修改密码

以下命令都在 `docker/` 下执行。容器不随 Docker Desktop 自动启动。修改配置后用 `up -d` 应用变更。

```powershell
# 启动整套环境，也可以在命令末尾指定 postgres 等单个服务
docker compose up -d

# 查看状态和最近日志，分享日志前先脱敏
docker compose ps
docker compose logs --tail 50 postgres

# 暂停使用时停止容器，保留现场
docker compose stop

# 需要移除本项目的容器和网络时执行，保留各组件的宿主机数据目录
docker compose down
```

**PostgreSQL 已有数据时，单改 .env 不会修改库内密码。** 先在运行中的容器打开 psql，执行 `\password`，按提示输入两次新密码，再用 `\q` 退出。随后更新 `.env` 中的 `POSTGRES_PASSWORD`，执行 `docker compose up -d postgres`。参见 [psql 密码命令](https://www.postgresql.org/docs/19/app-psql.html#APP-PSQL-META-COMMAND-PASSWORD)。

```powershell
docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

修改 Redis、NATS 或 S3 凭证后，更新相应客户端配置，执行 `docker compose up -d` 并重新连接验证。不要通过删除数据目录重置密码。

## 4. 检查和排障

- **数据库**　在上面的 psql 会话中执行 `SELECT '[1,2]'::vector <-> '[4,6]'::vector;`，结果应为 `5`。
- **缓存**　执行 `docker compose exec redis sh -c 'REDISCLI_AUTH="$REDIS_PASSWORD" redis-cli ping'`，应返回 `PONG`。
- **消息**　通过 NATS 客户端建立测试流，使用文件存储，发布一条消息并确认消费。普通发布订阅不验证 JetStream 持久化。
- **对象存储**　用 S3 客户端向私有桶上传一个小文件，下载核对内容。直接匿名读取同一个对象应被拒绝。
- **监控**　在查询页输入 `up{job="prometheus"}`，首次采集后应返回 `1`。这只说明 Prometheus 能采集自身指标。
- **启动失败**　先看 `docker compose ps -a` 和对应服务日志。端口占用时先核实占用进程。目录不可写时检查 Docker Desktop 对项目盘符的访问权限。内存不足时按需启动组件，可用 `docker stats --no-stream` 查看占用。

## 5. 资源和备份

五个容器的内存上限合计 2.5 GiB，另需为 Docker Desktop 和系统预留内存。Redis 缓存上限 128 MiB，启用 AOF。JetStream 文件存储上限 2 GB。Prometheus 保留 7 天或 3 GB 的数据，先到的限制生效。每个容器的控制台日志最多保留 3 个文件，每个 10 MB。这些设置没有限制整个项目的磁盘占用，需定期检查数据库和对象文件的增长。

本地开发者负责保管凭证和备份。`.env` 与各组件的 `data/` 均被 Git 忽略。备份前先停止写入并执行 `docker compose stop`，确认容器已退出，再将五个完整数据目录复制到仓库外受保护的位置，单独保管匹配的凭证和配置。SeaweedFS 要保留整个 `data/`，其中包含对象和元数据。

恢复前保留原目录，先在隔离目录用相同镜像和对应凭证验证备份。确认数据可读后再切换。单机目录挂载不能防止误删或磁盘损坏，重要数据需另存一份异机备份。
