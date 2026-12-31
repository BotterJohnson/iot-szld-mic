# APK 接口清单

[回到总览](接口梳理总览.md) · [模块外复用](APK复用接口分析.md)

`application/apk/controller/` 下查到 20 个直接业务动作。以下行号对应 Index.php 和 Credential.php。方法以 `docs/api/module-api.md` 第 14 节及专项文档为基准，取值位置按代码复核。除明确强制 POST 外，表中的 POST 是应保留的调用形式，不表示其他方法已被服务器拒绝。

## 1. 设备端 18 个动作

`Index.php:19` 对整个控制器跳过 APK 登录。`Base.php:60–89` 虽实现了独立令牌查验，但不能把 getToken 的结果设成其他 17 个接口新的必填条件。也不能把这些免登录控制动作公开到合作方 Swagger。保留前需核实外层网络访问限制。

下表 D 表示字符串 sn 或 macno 至少一项，非空 sn 优先，未命中不回退。`application/common/model/device/Device.php:188` 注释出现 dev_no，实际只读取 sn、macno。**只写 macno 的接口不要擅自换成 D。** 数值字段按含义标注，旧表单传数字字符串的情况也要验收。普通成功和失败见总览，表内写 data 及特殊分支。

| 原请求与源码行 | 用途、取参 | 返回与兼容风险 | 依赖 → 建议归属 |
| --- | --- | --- | --- |
| POST `/apk/index/index` L22 | 连通性，无参 | 请求成功，data=null。不是新网关的健康响应格式 | 无数据库 → 网关 |
| POST `/apk/index/getToken` L30 | 表单 D、password 校验码必填 | 设备不存在、校验码错误、状态不为 normal 分别失败。成功 token 字符串、expired=0，旧实现不过期 | device、apktoken 配置、Token 存储 → identity 联查 device |
| POST `/apk/index/slideList` L54 | 表单 D，按场地找第 2 页广告 | 预期 slideList 数组，元素 title、image，空时取默认。当前代码存在模型缺口，见下文 | device、Slide 模型 → platform |
| POST `/apk/index/deviceModeList` L72 | 模式列表，无参 | 数组，id、name、name_en、images、gif、rate、time、color | device_mode → rhythm |
| POST `/apk/index/firstPrescription` L77 | 一级处方，无参 | type=1 数组，id、name、name_en、images、gif、rate、color | device_prescription → rhythm |
| POST `/apk/index/secondPrescription` L82 | pid 父级 ID，通用输入，未显式判空 | type=2 子项数组，id、name、name_en、rate、time | device_prescription → rhythm |
| POST `/apk/index/modeSet` L88 | 表单 D，key、operate 或 type、mode_id，分支见下文 | 可返回 null、控制应答或处方结果，不能合并成单一布尔值 | device、device_mode、device_prescription、rhythm_param、网关 → device 联查 rhythm |
| POST `/apk/index/betModeSet` L292 | 床垫，表单 D、mode、key，时间固定 10 | 原拼写 bet，网关成功取 data.data，失败透传 msg | device、网关 mode → device |
| POST `/apk/index/openDevice` L308 | macno 通用输入，表单 type、mode_id。type=1 查模式，其余查处方，分钟转秒 | 成功 data=null，失败提示网络异常。保留 start 回调，不以请求成功推定已开机 | device_mode、device_prescription、网关 start → device |
| POST `/apk/index/stopDevice` L331 | macno 通用输入 | 成功 data=null，失败提示网络异常。保留 stop 回调 | 网关 stop → device |
| POST `/apk/index/getDeviceType` L344 | D，通用输入 | macno、sn、order_no、dev_type、lang 和下列能力字段。未找到设备失败 | device → device |
| POST `/apk/index/setDevice` L354 | 表单 macno、key | 返回网关 data.data 或失败 msg | 网关 modeSet → device |
| POST `/apk/index/setSound` L364 | 表单 macno、key | 同上，客户端路径仍独立 | 网关 modeSet → device |
| POST `/apk/index/blueSet` L375 | 表单 D、mac 蓝牙地址 | 更新 mac，影响行数为 0 也可成功，回显原提交字段。设备不存在或写入失败报错 | device 写入 → device |
| POST `/apk/index/getMac` L386 | 表单 D | mac、sn、order_no 和下列能力字段，不等同于 getDeviceType | device → device |
| POST `/apk/index/setRate` L396 | 表单 macno、rate 频率；转 value1，mode=5、key=17 | 返回网关 data.data 或失败 msg | 网关 modeSet → device |
| POST `/apk/index/prescriptionSet` L420 | 表单 macno、param_id 档位 ID，均必填 | 缺档位、未生成频率表、网关无响应、设备拒绝分开。只有 result=1 成功，业务失败也可能带结果对象 | rhythm_param、网关 prescription → device 联查 rhythm |
| GET/POST `/apk/index/rhythmList` L462 | 可选 data_version 字符串 | 返回部位、功能、档位三级数组，版本未初始化失败。保留空树、旧版和缓存分支 | rhythm_version、rhythm_type、rhythm_function、rhythm_param、Redis → rhythm |

### 对接时容易漏掉的差异

- 两个设备查询共同返回 `is_brain,is_dynamic,is_health,is_prescription,atDet,is_wifi_config`。保留 atDet 大小写，Wi-Fi 标志显式转整数，其他字段不能一律改成布尔值。不要把这些字段扩展到第三方在线查询。
- 广告接口使用 `app\admin\model\moyi\Slide`，本地 application 未找到对应类。设备解析返回数组，广告逻辑却使用对象属性 station_id，状态比较也不同于 getToken。表中列的是代码意图，不能据此承诺线上能正常返回。应核对原部署文件与脱敏响应后再定迁移行为。
- `RhythmVersion.php:41–78` 从可用版本中挑选不高于请求值的最高版本。缺失、格式非法或无匹配走默认版本。读取默认版本异常可回旧树；查不到默认版本时返回未初始化错误。data_version 不是固件版本。接入依据见 `docs/rhythm-version-app-integration.md:12,37,191`。
- 开停机代码中的回调地址为独立的历史主机。保留 `/api/device/notify/type/start`、`/api/device/notify/type/stop` 的路由、回调方向及投递去重，域名与实际转发关系待核实。

### modeSet 分支回归表

| 输入组合 | 应观察的旧行为 |
| --- | --- |
| 传 key=switch | 设备模式 0 或 1 时直接成功，不触发下发。其余走网关 |
| key 配合 operate | timeSet、rate 对应 add/subtract，light 对应 open/close，sound 对应 add/subtract/mute。还要覆盖 blood、zhenhu、zhenhu_set |
| 独立按键 | gravity、adv、prev_song、next_song、retract、expand、gravity_zero、release_key、retract_long、expand_long 保留字面值 |
| 无 key，type=1 | mode_id 非零查设备模式，0 时按 operate 处理特殊模式 |
| 无 key，type=3 | mode_id 是 rhythm_param.id。支持动态频率时先尝试 0x09CA，必要时构造频率表。无动态支持、无可用数据或网关未成功受理时可走 0x09C6 静态模式 |
| 动态请求被网关受理 | 解析设备 0x09CB 结果，data 含 macno、prescription_no、result、result_msg。缺少设备结果按 0 处理，已受理但设备未确认时不能再补发普通模式 |
| 无 key，其他 type | 按 mode_id 找常规处方，走普通控制应答 |

直接调用 prescriptionSet 要求已有预生成表，不具备 modeSet 的静态兜底。证据见 Index.php:202–255、420–458 和 `docs/prescription-device-api.md`。本地 `szld-modeset-demo/Run-ModeSetDemo.ps1:52` 是演示调用，不是量产 APK 的网络记录。

## 2. 配置下发 2 个动作

`Credential.php:11,29–79` 跳过 APK 会话，另验固定 `token` 请求头。必须 POST 原始 JSON，请求体不超过 8192 字节。publicKey 为必填字符串，长度上限 512 字节，getBundle 配置了 minAppVersion 时，appVersion 必须含符合最低版本要求的数字版本前缀，否则返回 APP_VERSION_TOO_LOW（Credential.php:181–193）。保留 `X-Request-Id`、`Cache-Control: no-store`、加密响应与失败审计。写 api_key_request_log 失败也会导致业务失败。禁止把令牌、明文配置或客户端密钥放进文档或日志。

| 原路径 | 请求与返回 | 依赖及证据 |
| --- | --- | --- |
| POST `/apk/credential/getConfig` | provider 必填且区分大小写，按启用配置返回 encryptedKey；令牌错误、输入错误和配置不可用分开 | Credential.php:14、82–119。api_key_config；`docs/api/examples/ApiKeyClient.java:14` 给出 Android 示例 |
| POST `/apk/credential/getBundle` | scope 可选 all、llm、voice，默认 all；可选 provider、model、capability、supportsAuthType。返回 schemaVersion、scope、configVersion、aad、encryptedConfig | Credential.php:22、122–257。api_provider、api_llm_model、api_voice_capability；`docs/api/api-bundle.md:3,323–328` |

model 与 capability 互斥，不允许跨 scope 筛选。未传 scope 时可按筛选字段推断。capability 仅允许 wakeup、asr、tts、wakeupFallback。supportsAuthType 仅 JSON 布尔 true 生效。旧单项接口不能因组合接口上线而删除。两条均建议由 integration 负责，保持 APK 专用访问边界。
