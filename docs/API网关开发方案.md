# API 网关开发方案

M1 在 [iot-mic/api](../iot-mic/api/) 完成新管理系统的 HTTP 公共能力和接口规范。独立验收无需启动 RPC，使用现有探活路由和测试专用请求验证公共处理逻辑。业务数据沿用 V2，由所属服务维护，网关不直连业务表。对仍有调用方依赖的接口，保留原契约并补回归用例。

按[项目开发规划](项目开发规划.md)，M2 让 Web 管理端接入真实登录和权限，M3 逐模块接通五个服务的业务与页面，M4 验证跨服务流程、性能和部署。M1 的模拟结果、整套探活回归和后续真实联调分开记入[项目开发进度](项目开发进度.md)。下文代码路径均相对 `iot-mic/`。

## G01 现状和回归基线

[网关入口](../iot-mic/api/gateway.go)加载[本地配置](../iot-mic/api/etc/gateway-api.yaml)，注册全局错误处理、文档和生成路由。[服务上下文](../iot-mic/api/internal/svc/servicecontext.go)复用五个非阻塞直连客户端。各服务的 `.proto` 目前只有 `Check`，例如 [device](../iot-mic/rpc/device/device.proto) 只报告服务能否响应。

[路由回归测试](../iot-mic/api/gateway_test.go)逐条核对以下 8 个 GET。以[全量契约](../iot-mic/api/desc/api.api)和生成后的实际路由为准。

| 路径 | 应验证的行为 |
| --- | --- |
| `/health/live` | 只检查网关。五个下游全断仍返回 200，未调用任何 RPC。 |
| `/health/ready` | [并发检查五个服务](../iot-mic/api/internal/svc/ready.go)。全部就绪返回 200，任一异常或未就绪返回 503。 |
| `/health/services/identity`、`/health/services/device`、`/health/services/rhythm`、`/health/services/platform`、`/health/services/integration` | 每条只检查对应服务。让一个服务失败，其余四条仍返回 200。 |
| `/open/v1/health` | 只检查 integration，使用[独立公开类型](../iot-mic/api/desc/integration/open/health.api)，不暴露内部地址和故障详情。 |

成功响应保留 `code=0`、`message=OK`、`ready=true`，探活失败保留 HTTP 503、`code=503`、`ready=false`。两种响应都要有非全零的 32 位十六进制 `traceId`。另测未知路径和错误方法，确认未调用下游。

## G02 接口契约与生成

按[仓库约定](../AGENTS.md#http-接口约定)，新管理端接口以 `/api/v1/` 开头，新开放业务接口以 `/open/v1/` 开头。请求正文用 JSON，查询参数按契约传递。G01 的 8 个探活保留原路径、状态码和响应结构，包括 `/open/v1/health`。在用旧接口继续遵守原契约。

每个动作在 `api/desc/<服务>/` 明确方法、路径、参数来源、类型、必填条件、凭证、权限、成功与失败响应，附脱敏示例。按用途分组，逐项导入全量入口。登录和开放接口单列，公开范围按 G06 审核。禁止用路径或请求体里的动作名选择业务方法。

实际接入时，先在 `rpc/<服务>/<服务>.proto` 声明独立方法与强类型消息。identity 提供身份和权限，device 管理设备，rhythm 负责律动与处方，platform 提供配置、文件和审计，integration 管理外部集成。沿用这五个服务，告警和 AI 模型目录不单独启动进程。

通过[生成脚本](../iot-mic/scripts/generate.py)调用 `goctl api go`、`goctl rpc protoc` 和 `goctl api swagger`。手写适配放在 `api/internal/` 下允许编辑的 handler、logic、svc 和配置中。对照生成前后的文件和注册结果，确认每个方法与路径组合只注册一次，重复生成不会覆盖手写逻辑。M1 以现有契约验证流程，不为测试提前发布业务接口。

## G03 请求参数、响应与错误处理

在 `api/internal/handler/` 按契约解析路径、查询、请求头和正文。[参数读取函数](../iot-mic/api/internal/request/request.go)适用于两类契约，必填条件和取值范围由各动作校验。

- 无正文的 GET 用 `request.QueryString(r, "sn")` 读取单值。用 `present` 区分未传和空串，保留 SN 的前导零。同名多值、非法编码或携带正文时拒绝请求。
- 不接收查询参数、字段不允许 `null` 的 JSON 对象用 `request.DecodeJSON(r, &input, maxBytes)`。指定正数的正文字节上限，使用 `application/json` 和契约结构体。用指针字段区分缺省、空串和零值。重复键、未知字段、类型不符或超过该上限均返回参数错误。

新业务成功时用 `httpx.OkJsonCtx(ctx, w, status.Success(ctx, data))` 返回 `code=0`、`message=OK`、契约声明的 `data` 和当前请求的 `traceId`。失败时调用 `httpx.ErrorCtx(ctx, w, err)` 后立即返回。网关注册的 [status.Error](../iot-mic/api/internal/status/status.go) 单独处理探活失败，业务错误按[固定错误、上下文和 gRPC 状态](../iot-mic/api/internal/status/response.go)分类，`code` 等于 HTTP 状态码，`data=null`，只返回固定提示和追踪号，不透传原始错误。未知错误归为 500。

| 请求结果 | HTTP 状态码 |
| --- | --- |
| 参数错误 | 400 |
| 未登录或凭证无效 | 401 |
| 无权限 | 403 |
| 资源不存在 | 404 |
| 业务冲突 | 409 |
| 内部错误 | 500 |
| 服务不可用 | 503 |
| 下游超时 | 504 |

表中的 404 表示业务资源不存在。路由未命中、方法不符、框架提前拦截超大请求分别沿用原生 404、405、413，不经过受保护动作的审计，也不保证有业务 JSON。请求进入处理器后才触发的 `DecodeJSON` 大小限制返回 400。

## G04 鉴权、授权与审计

现有探活不要求业务凭证。管理端访问受保护接口时发送 `Authorization: Bearer <token>`。网关核验凭证后传递可信身份，缺少授权规则或权限服务不可用时拒绝访问。

M1 通过真实 HTTP 处理链和测试替身验证公共能力，不发布样板、登录或设备查询路由。M2 再确认登录流程、会话实现、测试账号及授权范围，接入真实 identity 服务，完成登录和会话签发。接入 integration 时确认第三方应用凭证、签名规则、开放范围和可见字段。

| 入口 | 权限边界与反例 |
| --- | --- |
| 登录 | 允许未登录用户提交凭证，由 identity 核验。错误凭证不得建立会话，也不能据此访问管理接口。 |
| 管理端 | 按[用户与权限设计](用户与权限设计.md)核验账号所属入口和动作权限。普通系统动作无需设备范围。设备服务逐台筛选同时具备目标动作和该设备访问权的有效角色。读取只返回这些角色允许查看的字段，缺省隐藏。写入须由其中一个角色覆盖全部提交字段，不能拼接多个角色的写权限。任一字段越权就拒绝整次修改。 |
| 开放平台业务 | 由 integration 核验应用、动作及授权设备范围，只返回该入口允许的字段。管理端凭证不能直接换取开放权限，反向也要拒绝。 |

受保护的管理端动作通过 [middleware.Require(action, authorize, audit)](../iot-mic/api/internal/middleware/access.go) 绑定固定动作、授权函数和审计回调。只接受一份 Bearer 凭证。凭证无效返回 401，动作为空或未获授权返回 403，回调缺失、授权服务不可用或核验后主体为空返回 503，授权超时返回 504。拒绝后不进入业务处理器。处理器通过 `middleware.PrincipalFrom(r.Context())` 读取可信主体，不能采信客户端自报的账号。

参数通过校验后，在发起业务调用前执行 `middleware.MarkDispatch(ctx, "device")`。只传固定服务类别，不传设备号、路径或其他请求值。审计回调接收主体、动作、首个目标类别、HTTP 状态、追踪号和分派标记。`Forwarded=true` 只表示网关已标记分派，下游是否收到请求、是否执行成功须另查业务记录。M1 只提供回调，M2 接入登录审计，M3 由 platform 落库并提供管理操作审计查询。

[网关入口](../iot-mic/api/gateway.go)关闭框架默认访问日志，使用路由模板记录方法、状态与耗时，文档和未知路径统一记为 `/fallback`。通过 `traceId` 关联响应、日志和动作审计。用[脱敏回归测试](../iot-mic/api/access_test.go)和业务隔离用例检查正常、拒绝、异常与 5xx 路径，核对日志无令牌、查询串、密码、签名原文或完整敏感正文。

## G05 下游调用、故障和隔离验证

本地 HTTP 超时为 3500 毫秒，每个 RPC 为 1000 毫秒。调用下游时沿用请求上下文和剩余时限，客户端取消后停止等待。应用层将取消映射为 503，超时映射为 504，断开的客户端可能收不到响应。写请求若已发出但结果未知，保留追踪信息，先查任务或业务记录，禁止直接重发。用调用计数确认没有第二次写入。

以管理端按 SN 查询设备为例，使用 go-zero 1.11.0 的进程内 HTTP 测试能力。

1. 测试配置关闭 `DevServer`、外部指标与追踪导出，捕获日志。构造 `ServiceContext` 时注入五个 `Check` 的替身。复用 `api/gateway.go` 的错误处理和 `handler.RegisterHandlers`，用实际生成路由跑 G01。
2. 仅在 [business_test.go](../iot-mic/api/business_test.go) 注册查询和重命名测试路由，复用参数、鉴权、错误和审计处理逻辑。用强类型替身返回身份核验和设备调用结果，禁止通过测试请求头直接放行。路由注册完成后用 `rest.NewServerless` 构建处理链，向其 `Serve` 传入 `httptest.NewRecorder` 和 `httptest.NewRequest`。全程无需监听端口或连接数据库。
3. 用虚构 SN `000123` 和获准身份查询。断言设备替身收到原始 SN 和可信身份，调用一次，返回值只含允许字段。换成失效凭证或缺少动作权限的身份，设备替身调用应为零。再让设备替身拒绝越权资源、延迟至超时，逐次核对响应和审计。
4. 检查正式路由和 Swagger 均无测试入口，正式构建不含替身。上述用例仅验证公共处理逻辑。首个业务契约确定后，用生成路由补同类回归，再接入真实身份、业务服务和授权数据验证。

后续接入[管理端 SSE](前端技术选型.md)时单独验证长连接超时、重连鉴权、权限变化和事件过滤，断流不应把设备标记为离线。

## G06 内外 Swagger 和完成验收

[全量入口](../iot-mic/api/desc/api.api)生成 `swagger/internal/swagger.json`，当前按网关和五个服务分组。[开放入口](../iot-mic/api/desc/open.api)生成 `swagger/open/swagger.json`，当前仅含 `GET /open/v1/health` 和 `OpenStatus`。生成脚本的 `complete_health_responses` 只为契约已有的探活 200、503 响应补齐对应类型和 JSON 示例，不新增状态码。[文档回归测试](../iot-mic/api/swagger_test.go)对照路由、类型和示例，探活失败另由 G01 验证。增加公开动作时同步更新[验证脚本](../iot-mic/scripts/test.ps1)的路径、方法、类型和字段清单。对照实际注册与响应，逐项检查请求位置、鉴权声明、状态码和字段。

[文档处理器](../iot-mic/api/internal/docs/docs.go)用 `InternalDocs` 和 `OpenDocs` 分别控制 `/swagger/` 和 `/open/swagger/`。验证四种开关组合下的页面、JSON 和静态资源，关闭时对应入口返回 404，业务权限不变。文件相对模块根目录读取。全量文档只供内部使用，打开开放文档不能读到内部定义。

### 实施与验证顺序

以下命令在 `iot-mic/` 执行。按[开发指南](微服务开发指南.md)核对工具和本地资源。首次缺生成模型时按 [README](../README.md) 准备完整的本地 `iot_szld_v2`，再执行 `pwsh -File scripts/generate.ps1 gen`。已有库不重复建表。只改契约使用 `contracts`，它不生成模型，全模块测试仍需模型文件。

1. 保留工作区差异，先跑 G01，再为变更补失败用例。执行 `pwsh -File scripts/generate.ps1 contracts`，实现后执行同一命令，核对被 Git 忽略的生成物和手写文件。
2. 执行 `go test -count=1 ./api/...` 验证隔离用例，再执行 `go test ./...` 和 `go vet ./...`。若改生成脚本，补跑 `python -B -m unittest discover -s scripts -p test_generate.py`。
3. 单独做全套探活回归。按[开发后端说明](本地Docker环境.md#3-开发后端)更新受影响的容器，网关和五个 RPC 就绪后执行 `pwsh -File scripts/test.ps1`。脚本检查探活成功、页面资源与文档一致性，另需实际打开两套 UI 核对分组和请求示例。Windows 备用方式见[开发指南](微服务开发指南.md#备用-windows-进程)。

G01 至 G06 的交付证据包括路由及公开字段对照、脱敏请求与响应、替身调用次数、日志核验、重复生成差异和回归结果。未执行的项目单列，实际登录、数据权限和业务效果留到相应阶段验收。

### 运行与回退

M1 复用现有工具和进程，不新增常驻服务、数据库表或付费资源。全套本地回归由开发人员管理网关和五个 RPC，占用回环端口 18080、18101 至 18105、19100 至 19105。首次生成模型会临时启动 PostgreSQL 容器，占用内存、CPU 和随机回环端口，详见[后端代码生成](后端代码生成.md)。回退时只停止本次启动的进程，恢复上一个可用版本的程序、配置和配套文档，再复查八条探活。M1 不切换线上流量。
