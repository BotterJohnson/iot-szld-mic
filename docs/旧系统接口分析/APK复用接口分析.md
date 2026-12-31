# APK 复用接口分析

[回到总览](接口梳理总览.md) · [APK 专用接口](APK接口清单.md)

最先核实套餐取设备信息、蓝牙开始和结束、登录版律动树。现有材料能证明这些能力面向 App 或与 App 共用，尚不能确认每一版安装包都在调用。没有把会员 H5、微信小程序和后台 H5 合并成同一种客户端。

## 1. 四个容易误删的入口

1. **设备能力藏在套餐结果中。** `docs/device-detection-band-MAC.md:25` 明确写到手机 App 的 setMeal，会员 H5 也有 POST 调用。`Index.php:20–54,466–478` 对标识先检查标量并去空白，sn 优先，设备须共享、启用、心跳有效且最近上报不早于 60 秒前。还会查场地，缺场地直接失败。响应 device 去掉 hardware_dev_type，增加 station，保留 atDet 等能力字段。banner 是地址数组，meals 含 id、name、meal_time、meal_amount。只做设备详情接口不能替代它。
2. **蓝牙开始和结束成对保留。** `docs/api/module-api.md:187–202` 指向 App/小程序。开始时只检查设备存在且状态为 enable，不依赖在线心跳。对同设备最近一条未结束记录，旧逻辑置异常结束并把结束时间设为开始时间。随后写 order_type=20、order_status=1，允许匿名 user_id=0，Redis 缓存订单 ID 24 小时。结束先查缓存，未命中查库，命中但订单无效则直接报错。成功置状态 2、写结束时间、清缓存并返回分钟数。接口不能拆到两套互不相认的数据源，也不能把开始请求当作幂等查询。
3. **两个律动入口取同一棵树，登录要求不同。** `docs/prescription-device-api.md:121–122` 说明登录手机 App 可以使用会员路径；`docs/rhythm-version-app-integration.md:3–46` 把会员路径列为小程序、免登录路径列为 App。两份说明覆盖不同场景，不能据此停用任一路径。`/api/index/rhythmList` 的成功消息为“成功”，`/apk/index/rhythmList` 为“请求成功”。
4. **订单查询可能改变业务状态。** using 可能续开设备，orderDetail 可能写回到期状态，orderMode 会下发控制。故障提交还会把设备订单改成 3 或商城单改成 80。即使后台不再展示这些功能，也不能用空响应替换，更不能将请求同时投递给新旧服务。

## 2. API 模块逐方法复核

以下覆盖 `application/api/controller` 中除 [6 个第三方及桥接动作](第三方开放接口清单.md) 外的 58 个公开方法。`控制器:行号` 指向同名 PHP 文件。通用表示从请求集合取值或未限制动词，JSON 表示处理原始 JSON，均需补核实际动词。免指免会员登录，不表示允许向第三方公开。未注明的响应约定见总览。校验动作通常成功返回空 data，失败给业务消息。字段为源码可见取参，不说明全部必填。

**H5** 表示会员入口 `h5/user/index.html` 当前引用的 `static/js/app.1698641978226.js` 含对应请求路径。脚本里的 formData 封装发 POST，部分接口文档只写 GET，两种都列入回归。会员 H5 命中 18 条 /api 路径，另有 20 条插件路径见附录。未见原生调用代码时，不据此宣称 APK 在使用。

### 优先核实的 App 复用路径

| 调用形式与路径 | 登录与证据 | 取参和用途 | 返回或副作用 | 数据依赖及建议归属 |
| --- | --- | --- | --- | --- |
| GET/POST `/api/index/setMeal` | 免，可带会员 · Index:20 · H5 | 套餐与设备能力。sn/macno 至少一项 | banner、device、meals；按 VIP 分套餐 | device、admin、station_meal、block → device 联查旧套餐 |
| POST `/api/index/bluetoothStart` | 免，可带会员 · Index:368 | 蓝牙开始，macno 必填 | id；旧未完结记录改为 6 后新增使用记录 | device、device_order、Redis → device |
| POST `/api/index/bluetoothStop` | 免 · Index:428 | 蓝牙结束，macno 必填 | use_time 分钟，整分钟为 0 时返回 1；无在用记录失败 | device_order、Redis → device |
| GET/POST `/api/index/rhythmList` | 会员 · Index:486 | 可选 data_version 版本字符串 | 三级树，版本未初始化失败 | rhythm_version、rhythm_type、rhythm_function、rhythm_param、Redis → rhythm |

### 公共、会员、交易与体测候选

| 调用形式与路径 | 登录与证据 | 取参和用途 | 返回或副作用 | 数据依赖及建议归属 |
| --- | --- | --- | --- | --- |
| GET `/api/common/init` | 免 · Common:29 | version 必填，lng、lat 可选 | citydata、versiondata、uploaddata、coverdata；缺版本失败 | Area、Version、上传和封面配置 → platform |
| POST `/api/common/upload` | 免 · Common:69 · H5 | 文件 file；分片 chunkid、chunkindex、chunkcount、filename、action | 普通及合并返回 url、fullurl；分片阶段可返回空，保留合并与清理分支 | Upload、附件与文件存储 → platform |
| GET/POST `/api/common/config` | 免 · Common:131 · H5 | 配置键 key | 直接返回配置值，需核实在用键及敏感边界，禁止照搬为公开查询 | Config → platform |
| GET/POST `/api/index/using` | 会员 · Index:56 · H5 | sn 或 macno，检查使用中订单 | id 或 null；设备忙、重复使用失败，可能发起续开 | device_order、device、控制网关 → device 联查旧订单 |
| GET/POST `/api/index/chargeMeal` | 会员 · Index:120 · H5 | 充值套餐，无显式参数 | 正常状态套餐列表 | RechargeMeal → 旧交易 |
| POST `/api/index/charge` | 会员 · Index:125 · H5 | 充值，sn/macno 二选一，meal_id、pay_type、pay_method 必填 | id、payment；套餐不存在或支付异常失败 | RechargeMeal、设备、订单、支付 → 旧交易 |
| POST `/api/index/payment` | 会员 · Index:195 · H5 | 套餐下单，同上必填项 | id、payment；保留支付为空的分支，不能重复下单 | StationMeal、device_order、支付 → 旧交易 |
| GET/POST `/api/index/order` | 会员 · Index:275 · H5 | status、page、size | total、totalpage、list；admin 可为 null | device_order、agent → 旧交易 |
| GET/POST `/api/index/orderDetail` | 会员 · Index:294 · H5 | 订单 id，按会员过滤 | 订单、left_time、fault、admin；可能更新到期状态 | device_order 写、fault、agent → 旧交易 |
| POST `/api/index/orderMode` | 会员 · Index:319 · H5 | id、mode、rate、head、foot，按模式取值 | 成功空，非本人的在用订单或网关失败报错 | device_order 写、网关 start → device 联查订单 |
| POST `/api/fault/submit` | 会员 · Fault:17 · H5 | order_type、order_id、content、img_url | 成功空；校验归属、状态及售后时限，事务内改原单状态 | fault、device_order 或 litestore_order → device 联查订单 |
| POST `/api/feedback/submit` | 会员 · Feedback:17 · H5 | content、img_url、mobile | 成功空；当前读取 mobile 但插入数组未含此字段 | feedback → platform |
| POST `/api/coupon/index` | 会员 · Coupon:17 · H5 | status、type、full_limit、page、size | 我的优惠券列表 | 券及会员 → 旧交易 |
| POST `/api/coupon/getlist` | 会员 · Coupon:41 · H5 | qrcode | 扫码查券结果 | 券 → 旧交易 |
| POST `/api/coupon/get` | 会员 · Coupon:48 · H5 | id | 领券成功空，重复与无效需比对 | 券写入 → 旧交易 |
| POST `/api/user/profile` | 会员 · User:28 · H5 | 无显式参数 | 当前用户信息 | 会员会话、user → identity |
| POST `/api/user/mobile` | 会员 · User:32 · H5 | mobile、smscode | 校验后改手机号，成功空 | user、短信校验 → identity |
| POST `/api/user/bindWechatMobile` | 会员 · User:47 | code 非空字符串 | phoneNumber，微信授权失败报错 | user、微信 → identity |
| 通用 `/api/token/check` | 会员 · Token:20 | 当前令牌 | token、expires_in | 令牌存储 → identity |
| 通用 `/api/token/refresh` | 会员 · Token:31 | 当前令牌 | 先删旧再发新，token、expires_in，期限 30 天 | 令牌存储写 → identity |
| POST `/api/sms/send` | 免 · Sms:24 · H5 | mobile、event | 发送验证码，频率或用途不符失败 | Sms、短信插件 → identity |
| 通用 `/api/sms/check` | 免 · Sms:72 | mobile、event、captcha | 短信校验结果 | Sms → identity |
| 通用 `/api/ems/send` | 免 · Ems:37 | email、event | 发送邮箱验证码 | Ems、邮件 → identity |
| 通用 `/api/ems/check` | 免 · Ems:75 | email、event、captcha | 邮箱校验结果 | Ems → identity |
| 通用 `/api/validate/check_email_available` | 免 · Validate:28 | email、排除 id | 邮箱是否可用 | user → identity |
| 通用 `/api/validate/check_username_available` | 免 · Validate:45 | username、排除 id | 用户名是否可用 | user → identity |
| 通用 `/api/validate/check_nickname_available` | 免 · Validate:62 | nickname、排除 id | 昵称是否可用 | user → identity |
| 通用 `/api/validate/check_mobile_available` | 免 · Validate:79 | mobile、排除 id | 手机号是否可用 | user → identity |
| 通用 `/api/validate/check_mobile_exist` | 免 · Validate:95 | mobile | 手机号存在性 | user → identity |
| 通用 `/api/validate/check_email_exist` | 免 · Validate:110 | email | 邮箱存在性 | user → identity |
| 通用 `/api/validate/check_sms_correct` | 免 · Validate:127 | mobile、captcha、event | 短信验证码是否正确 | Sms → identity |
| 通用 `/api/validate/check_ems_correct` | 免 · Validate:145 | email、captcha、event | 邮箱验证码是否正确 | Ems → identity |
| JSON `/api/visbody/claim` | 会员＋手机 · Visbody:18 | ref、scan_id、device_id、name、sex、height、birthday | 认领报告，代理体测响应，连接失败 502 | 外部体测 → integration |
| JSON `/api/visbody/reports` | 会员＋手机 · Visbody:23 | currentPage、pageSize | 体测报告列表，代理响应 | 外部体测 → integration |
| JSON `/api/visbody/report` | 会员＋手机 · Visbody:28 | scan_id | 体测报告详情，代理响应 | 外部体测 → integration |

### 小程序专用链路

| 调用形式与路径 | 登录与证据 | 取参和用途 | 返回或副作用 | 数据依赖及建议归属 |
| --- | --- | --- | --- | --- |
| GET/POST `/api/mini_device/entry` | 会员 · MiniDevice:84 | 入口授权 | 授权时返回 authorized、group_id、fields，未授权返回 authorized=false，需验证手机时附 needs_phone_verification=true | 小程序授权表 → identity |
| GET `/api/mini_device/deviceList` | 会员＋角色 · MiniDevice:115 | keyword 可选 | list，最多 200 条，只返回可读字段 | device、权限 → device |
| GET `/api/mini_device/deviceInfo` | 会员＋角色 · MiniDevice:140 | id、sn、macno 或 code | 裁剪后的设备详情 | device、权限 → device |
| POST `/api/mini_device/updateParam` | 会员＋角色 · MiniDevice:169 | id、row 对象 | 只更新可写字段，成功空 | device 写、权限 → device |

### 网关回调、任务及辅助方法

| 调用形式与路径 | 登录与证据 | 取参和用途 | 返回或副作用 | 数据依赖及建议归属 |
| --- | --- | --- | --- | --- |
| POST `/api/device/notify` | 免会员 · Device:50 | type＋表单，默认 beat | 按事件处理，详见下文 | 设备、订单、统计、升级、定位 → 内部网关 |
| POST JSON `/api/device_location/collect` | 定位专用头 · DeviceLocation:17 | 事件 ID、原始采集体 | 保留 HTTP 状态和重投语义 | GeoTask、定位任务 → device |
| POST 表单 `/api/device_location/report` | 定位专用头 · DeviceLocation:61 | application/x-www-form-urlencoded，旧位置字段 | event_id、result，关闭写入时返回 HTTP 503 | 定位记录 → device |
| 通用 `/api/task/activityStart` | 免会员 · Task:20 | 定时活动开始 | 模型执行结果 | Activity → 旧任务 |
| 通用 `/api/task/activityDraw` | 免会员 · Task:27 | 开奖 | 模型执行结果 | Activity → 旧任务 |
| 通用 `/api/task/cuffUnbind` | 免会员 · Task:34 | 手环解绑 | 模型执行结果 | Order → 旧任务 |
| 通用 `/api/task/checkOrder` | 免会员 · Task:41 | 检查超时订单 | 过期在用单转完成 | device_order → 旧任务 |
| 通用 `/api/task/upgrade` | 免会员 · Task:51 | macno | 版本判断后触发升级检查 | device、网关 → device |
| 通用 `/api/crontab/run` | 免会员 · Crontab:16 | 定时结算 | 处理到期分成，非 App 查询 | device_order、分成 → 旧任务 |
| 内部 `Device::notifyH5` | 不作授权依据 · Device:394 | code、msg、udid、list、url | 发送 H5 消息 | 消息网关 |
| 内部 `Device::createOrder` | 不作授权依据 · Device:408 | device、macno | 内部建单逻辑 | 订单 |

### 示例控制器

| 调用形式与路径 | 登录与证据 | 取参和用途 | 返回或副作用 | 数据依赖及建议归属 |
| --- | --- | --- | --- | --- |
| 示例 `/api/demo/test` | 免 · Demo:42 | 通用参数 | 示例回显 | 不迁移为业务 |
| 示例 `/api/demo/test1` | 免 · Demo:51 | 示例数据 | 示例 action | 不迁移为业务 |
| 示例 `/api/demo/test2` | 会员 · Demo:77 | 示例 | 示例 action | 不迁移为业务 |
| 示例 `/api/demo/test3` | 会员 · Demo:86 | 示例 | 示例 action | 不迁移为业务 |

### 入口边界

- 会员会话从 token 头、请求参数、Cookie 读取。允许匿名的 setMeal 和蓝牙记录仍可能读已登录用户，测试要区分匿名和已登录。会员令牌刷新会删除旧令牌。
- 体测代理由服务端补会员信息，保留上游状态和原始响应的处理。小程序登录先走 `/addons/third/api/login`，微信绑定手机号后再核对设备字段权限。`docs/mini-program-device-api.md:32,63–66` 是小程序依据，不是 APK 调用证据。
- `/api/device/notify/type/{type}` 是旧网关事件入口。`Device.php:50–71` 在 switch 前单独处理 start、stop，使用 GatewayDelivery 事务去重，成功仅返回 code=1，异常 HTTP 503。其余十项为 beat、control、check_update、upgrade、mode、logon、mode_matt、mode_bed、beat_matt、beat_bed。control 还按 action 区分 workStart、modelSet、motorSet。notifyH5 和 createOrder 只记录为公开辅助方法，不建议注册成新 HTTP 接口。
- 定位 collect 与 report 都校验 X-Location-Token 并读取 X-Gateway-Event-Id。设备回调、定位和任务是服务端调用边界，不能出现在开放平台 Swagger。Job 只有构造方法，validate/Address 是校验类。Demo 属示例，不计为实际业务。

## 3. 跨模块排漏附录

以下 156 条是检索索引，**不计入 APK 已调用数**。以旧重构项目 `docs/接口文档/PHP原系统接口/原系统接口清单.md` 的 S079–S144、S435 起前台与插件条目为线索，逐一在当前 PHP 找到同名方法并重新定位行号。方法和权限栏沿用历史分类，未逐项运行验证。参数节选只包含动作内直接按名字取的字段，不包含整包取参、父类和动态字段。未命中不表示无参。范围包含网页和部分示例，方便对照未来抓到的旧地址，不代表要迁移所有页面。

优先核对微信登录、票据、付款、商城订单和地址。H5 实际路径里有 `api.adress` 的旧拼写和 `Get_order_num` 的大小写。插件路由不应按文件夹机械改写。若后续获得 WebView 入口或 APK 网络证据，再按具体动作确认响应、数据表与权限。后台 H5 的 `/_ajax/1` 后缀也应保留在匹配样本中。

### 插件（73）

| 路径 | 用途 | 入口与权限线索 | 显式取参节选 | 现行源码 |
| --- | --- | --- | --- | --- |
| `/addons/address/index/index` | 地图选址入口 | 页面 · 插件自管 | 待查 | `addons/address/controller/Index.php:12` |
| `/addons/address/index/select` | 选择地图坐标 | 页面 · 插件自管 | lat,lng | `addons/address/controller/Index.php:46` |
| `/addons/alisms/index/index` | 后台短信测试页 | 页面 · 后台身份 | 待查 | `addons/alisms/controller/Index.php:23` |
| `/addons/alisms/index/send` | 后台按模板发送短信 | 读 POST · 后台身份 | mobile,template,sign,param | `addons/alisms/controller/Index.php:28` |
| `/addons/crontab/index/index` | 定时任务插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/crontab/controller/Index.php:10` |
| `/addons/editable/index/index` | 行内编辑插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/editable/controller/Index.php:10` |
| `/addons/epay/api/index` | 支付插件空方法 | 无有效操作 · 插件自管 | 待查 | `addons/epay/controller/Api.php:30` |
| `/addons/epay/api/submit` | 通用代下单 | 通用取参 · 插件自管 | out_trade_no,title,amount,type,method,openid,auth_code,notifyurl,returnurl | `addons/epay/controller/Api.php:38` |
| `/addons/epay/api/wechat` | 微信支付页面与状态 | 页面＋AJAX · 插件自管 | orderid | `addons/epay/controller/Api.php:77` |
| `/addons/epay/api/alipay` | 支付宝支付页面与状态 | 页面＋AJAX · 插件自管 | orderid | `addons/epay/controller/Api.php:140` |
| `/addons/epay/api/notifyx` | 异步支付通知 | 渠道通知 · 支付校验 | type,target,agent_id | `addons/epay/controller/Api.php:187` |
| `/addons/epay/api/returnx` | 同步支付结果跳转 | 通用取参 · 支付校验 | type | `addons/epay/controller/Api.php:228` |
| `/addons/epay/api/qrcode` | 支付二维码 | 读 GET · 插件自管 | text | `addons/epay/controller/Api.php:245` |
| `/addons/epay/index/index` | 支付示例页 | 页面 · 仅调试环境 | 待查 | `addons/epay/controller/Index.php:33` |
| `/addons/epay/index/experience` | 模拟支付下单 | 通用取参 · 仅调试环境 | amount,type,method | `addons/epay/controller/Index.php:42` |
| `/addons/epay/index/notifyx` | 示例异步通知 | 渠道通知 · 仅调试环境 | paytype | `addons/epay/controller/Index.php:74` |
| `/addons/epay/index/returnx` | 示例同步跳转 | 通用取参 · 仅调试环境 | paytype,out_trade_no | `addons/epay/controller/Index.php:96` |
| `/addons/litestore/api.aboutwechat/get_PhoneNum` | 商城微信手机号获取 | 读 POST · 会员登录 | encryptedData,iv | `addons/litestore/controller/api/Aboutwechat.php:12` |
| `/addons/litestore/api.adress/lists` | 收货地址列表 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Adress.php:19` |
| `/addons/litestore/api.adress/add` | 新增收货地址 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Adress.php:25` |
| `/addons/litestore/api.adress/setdefault` | 设为默认地址 | 通用取参 · 会员登录 | id | `addons/litestore/controller/api/Adress.php:33` |
| `/addons/litestore/api.adress/del` | 删除收货地址 · 会员 H5 命中 | H5 POST · 会员登录 | id | `addons/litestore/controller/api/Adress.php:39` |
| `/addons/litestore/api.adress/detail` | 收货地址详情 · 会员 H5 命中 | H5 POST · 会员登录 | id | `addons/litestore/controller/api/Adress.php:47` |
| `/addons/litestore/api.adress/edit` | 修改收货地址 · 会员 H5 命中 | H5 POST · 会员登录 | id | `addons/litestore/controller/api/Adress.php:54` |
| `/addons/litestore/api.cart/add` | 加入购物车 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Cart.php:24` |
| `/addons/litestore/api.cart/getTotalNum` | 购物车数量 | 未见限制 · 会员登录 | 待查 | `addons/litestore/controller/api/Cart.php:39` |
| `/addons/litestore/api.cart/getlists` | 购物车明细 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Cart.php:44` |
| `/addons/litestore/api.cart/sub` | 减少购物车数量 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Cart.php:49` |
| `/addons/litestore/api.cart/delete` | 移除购物车商品 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Cart.php:56` |
| `/addons/litestore/api.category/Showlist` | 商城分类列表 · 会员 H5 命中 | H5 POST · 跳过会员登录 | 待查 | `addons/litestore/controller/api/Category.php:18` |
| `/addons/litestore/api.goods/detail` | 商品详情与规格 · 会员 H5 命中 | H5 POST · 跳过会员登录 | goods_id | `addons/litestore/controller/api/Goods.php:18` |
| `/addons/litestore/api.goods/category_list` | 按分类查商品 · 会员 H5 命中 | H5 POST · 跳过会员登录 | id,page,size,types,name | `addons/litestore/controller/api/Goods.php:56` |
| `/addons/litestore/api.index/index` | 商城首页推荐与轮播 | 未见限制 · 跳过会员登录 | 待查 | `addons/litestore/controller/api/Index.php:18` |
| `/addons/litestore/api.index/getnew` | 商城资讯详情 | 通用取参 · 跳过会员登录 | new_id | `addons/litestore/controller/api/Index.php:45` |
| `/addons/litestore/api.order/buyNow` | 立即购买结算预览 | 通用取参 · 会员登录 | goods_id,goods_num,goods_sku_id | `addons/litestore/controller/api/Order.php:24` |
| `/addons/litestore/api.order/buyNow_pay` | 立即购买下单 | 通用取参 · 会员登录 | goods_id,goods_num,goods_sku_id,type | `addons/litestore/controller/api/Order.php:35` |
| `/addons/litestore/api.order/Get_order_num` | 各状态订单数量 · 会员 H5 命中 | H5 POST · 会员登录 | 待查 | `addons/litestore/controller/api/Order.php:62` |
| `/addons/litestore/api.order/my` | 我的商城订单 · 会员 H5 命中 | H5 POST · 会员登录 | status,page,size | `addons/litestore/controller/api/Order.php:81` |
| `/addons/litestore/api.order/detail` | 商城订单详情 · 会员 H5 命中 | H5 POST · 会员登录 | id | `addons/litestore/controller/api/Order.php:89` |
| `/addons/litestore/api.order/cart_pay` | 购物车结算 · 会员 H5 命中 | H5 POST · 会员登录 | address_id,coupon_id,pay_type,pay_method,type | `addons/litestore/controller/api/Order.php:104` |
| `/addons/litestore/api.order/finish` | 确认收货 · 会员 H5 命中 | H5 POST · 会员登录 | id | `addons/litestore/controller/api/Order.php:151` |
| `/addons/litestore/api.order/cancel` | 取消商城订单 · 会员 H5 命中 | H5 POST · 会员登录 | id,person | `addons/litestore/controller/api/Order.php:160` |
| `/addons/litestore/api.order/order_pay` | 继续支付商城订单 | 读 POST · 会员登录 | id,type | `addons/litestore/controller/api/Order.php:171` |
| `/addons/litestore/api.order/callback_for_wxgzh` | 商城公众号支付通知 | 渠道通知 · 支付通知 | 待查 | `addons/litestore/controller/api/Order.php:259` |
| `/addons/litestore/api.order/callback_for_wxapp` | 商城小程序支付通知 | 渠道通知 · 支付通知 | 待查 | `addons/litestore/controller/api/Order.php:280` |
| `/addons/litestore/api.user/Updata_user_hawk` | 旧商城用户信息更新 | 读 POST · 跳过会员登录 | userInfo,mobile | `addons/litestore/controller/api/User.php:37` |
| `/addons/litestore/api.user/login_hawk` | 旧商城登录 | 读 POST · 跳过会员登录 | code | `addons/litestore/controller/api/User.php:60` |
| `/addons/litestore/api.uservue/index` | 旧商城当前会员与绑定资料 | 未见限制 · 会员登录 | 待查 | `addons/litestore/controller/api/Uservue.php:42` |
| `/addons/litestore/api.uservue/connect` | 商城网页发起授权 | 通用取参 · 跳过会员登录 | platform,url | `addons/litestore/controller/api/Uservue.php:54` |
| `/addons/litestore/api.uservue/callback` | 商城网页授权返回 | 授权回调 · 跳过会员登录 | platform | `addons/litestore/controller/api/Uservue.php:74` |
| `/addons/litestore/api.wxapp/base` | 商城小程序展示配置 | 未见限制 · 跳过会员登录 | 待查 | `addons/litestore/controller/api/Wxapp.php:17` |
| `/addons/litestore/index/index` | 商城移动页面 | 页面 · 插件自管 | 待查 | `addons/litestore/controller/Index.php:10` |
| `/addons/log/index/index` | 日志插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/log/controller/Index.php:9` |
| `/addons/qrcode/index/index` | 二维码页面 | 页面 · 插件自管 | 待查 | `addons/qrcode/controller/Index.php:15` |
| `/addons/qrcode/index/build` | 生成二维码图片 | 读 GET · 插件自管 | text,size,padding,errorlevel,foreground,background,logo,logosize,label,labelfontsize,labelalignment | `addons/qrcode/controller/Index.php:24` |
| `/addons/summernote/index/index` | 编辑器插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/summernote/controller/Index.php:10` |
| `/addons/third/api/getAuthUrl` | 构造第三方授权地址 | 通用取参 · 跳过会员登录 | url,platform | `addons/third/controller/Api.php:45` |
| `/addons/third/api/callback` | 第三方授权返回 | 通用取参 · 跳过会员登录 | platform | `addons/third/controller/Api.php:64` |
| `/addons/third/api/account` | 关联会员账号 | POST 分支 · 跳过会员登录 | mobile,code,__token__ | `addons/third/controller/Api.php:96` |
| `/addons/third/api/login` | 社交平台登录 · 会员 H5 命中 | H5 POST · 跳过会员登录 | platform | `addons/third/controller/Api.php:141` |
| `/addons/third/api/ticket` | 获取微信票据 · 会员 H5 命中 | H5 POST · 跳过会员登录 | platform | `addons/third/controller/Api.php:175` |
| `/addons/third/api/phoneNumber` | 获取微信绑定手机号 | 通用取参 · 跳过会员登录 | platform,openid,appid,app_secret | `addons/third/controller/Api.php:185` |
| `/addons/third/index/index` | 网页第三方登录入口 | 页面 · 后台身份 | 待查 | `addons/third/controller/Index.php:33` |
| `/addons/third/index/connect` | 网页发起第三方授权 | 跳转 · 插件自管 | platform,url | `addons/third/controller/Index.php:49` |
| `/addons/third/index/callback` | 网页授权返回 | 授权回调 · 插件自管 | platform | `addons/third/controller/Index.php:67` |
| `/addons/third/index/bind` | 跳转至前台绑定页面 | 跳转 · 插件自管 | platform,url | `addons/third/controller/Index.php:116` |
| `/addons/third/index/unbind` | 跳转至前台解绑页面 | 跳转 · 插件自管 | platform,url | `addons/third/controller/Index.php:128` |
| `/addons/version/index/index` | 版本插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/version/controller/Index.php:10` |
| `/addons/withdraw/index/index` | 提现插件占位页 | 无有效操作 · 插件自管 | 待查 | `addons/withdraw/controller/Index.php:10` |
| `/addons/example/demo/index` | 示例动作 | 页面 · 插件自管 | 待查 | `addons/example/controller/Demo.php:17` |
| `/addons/example/demo/demo1` | 示例动作 | 页面 · 插件自管 | 待查 | `addons/example/controller/Demo.php:22` |
| `/addons/example/demo/demo2` | 示例动作 | 页面 · 插件自管 | 待查 | `addons/example/controller/Demo.php:27` |
| `/addons/example/index/index` | 示例动作 | 页面 · 插件自管 | 待查 | `addons/example/controller/Index.php:12` |

### 前台页面（17）

| 路径 | 用途 | 入口与权限线索 | 显式取参节选 | 现行源码 |
| --- | --- | --- | --- | --- |
| `/index/ajax/lang` | 加载前台语言包 | 通用取参 · 跳过会员登录 | controllername | `application/index/controller/Ajax.php:22` |
| `/index/ajax/upload` | 前台上传转发 | 转上传 · 跳过会员登录 | 待查 | `application/index/controller/Ajax.php:41` |
| `/index/index/index` | 前台根页面重定向到后台 | 跳转 · 初始化跳转 | 待查 | `application/index/controller/Index.php:19` |
| `/index/third/prepare` | 第三方账号绑定准备页 | 页面 · 跳过会员登录 | platform,url | `application/index/controller/Third.php:31` |
| `/index/third/bind` | 绑定第三方账号 | 读 GET · 会员登录 | platform,url | `application/index/controller/Third.php:62` |
| `/index/third/unbind` | 解除第三方绑定 | 通用取参 · 会员登录 | platform | `application/index/controller/Third.php:102` |
| `/index/user/index` | 会员中心页面 | 页面 · 会员登录 | 待查 | `application/index/controller/User.php:57` |
| `/index/user/register` | 前台会员注册 | 页面＋POST · 跳过会员登录 | url,username,password,email,mobile,captcha,__token__ | `application/index/controller/User.php:66` |
| `/index/user/login` | 前台会员登录 | 页面＋POST · 跳过会员登录 | url,account,password,keeplogin,__token__ | `application/index/controller/User.php:145` |
| `/index/user/logout` | 会员退出 | 未见限制 · 会员登录 | 待查 | `application/index/controller/User.php:199` |
| `/index/user/profile` | 个人资料页 | 页面 · 会员登录 | 待查 | `application/index/controller/User.php:209` |
| `/index/user/changepwd` | 修改会员密码 | 页面＋POST · 会员登录 | oldpassword,newpassword,renewpassword,__token__ | `application/index/controller/User.php:218` |
| `/index/user/attachment` | 会员附件选择 | 页面＋AJAX · 会员登录 | filter,offset,limit | `application/index/controller/User.php:264` |
| `/index/withdraw/withdraw` | 提现申请页 | 页面 · 会员登录 | 待查 | `application/index/controller/Withdraw.php:24` |
| `/index/withdraw/withdrawlog` | 提现历史 | 页面 · 会员登录 | 待查 | `application/index/controller/Withdraw.php:36` |
| `/index/withdraw/submit` | 提交会员提现 | 读 POST · 会员登录 | money,account,name,__token__ | `application/index/controller/Withdraw.php:51` |
| `/index/withdraw/epay` | 企业支付通知与跳转 | 通用取参 · 会员＋支付校验 | type,paytype | `application/index/controller/Withdraw.php:119` |

### 合作方后台 H5（66）

| 路径 | 用途 | 入口与权限线索 | 显式取参节选 | 现行源码 |
| --- | --- | --- | --- | --- |
| `/admin/agent/api/agent/roleList/_ajax/1` | 查询当前账号可选角色 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:34` |
| `/admin/agent/api/agent/bindWx/_ajax/1` | 绑定合作端微信与提现标识 | H5 POST · 后台登录 | wx_openid,heard_img | `application/admin/controller/agent/api/Agent.php:64` |
| `/admin/agent/api/agent/index/_ajax/1` | 代理商首页汇总 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:77` |
| `/admin/agent/api/agent/home/_ajax/1` | 当前角色资料 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:100` |
| `/admin/agent/api/agent/withdrawFee/_ajax/1` | 查询提现费率 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:137` |
| `/admin/agent/api/agent/withdrawApply/_ajax/1` | 代理商提交提现 | H5 POST · 后台登录 | money | `application/admin/controller/agent/api/Agent.php:142` |
| `/admin/agent/api/agent/withdrawList/_ajax/1` | 代理商提现记录 | H5 POST · 后台登录 | page,size | `application/admin/controller/agent/api/Agent.php:166` |
| `/admin/agent/api/agent/editMobile/_ajax/1` | 合作端更新登录手机号 | H5 POST · 后台登录 | mobile,smscode | `application/admin/controller/agent/api/Agent.php:174` |
| `/admin/agent/api/agent/managerList/_ajax/1` | 下属经理列表 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Agent.php:195` |
| `/admin/agent/api/agent/addManager/_ajax/1` | 新增业务经理 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:229` |
| `/admin/agent/api/agent/editManager/_ajax/1` | 修改业务经理 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Agent.php:290` |
| `/admin/agent/api/agent/delManager/_ajax/1` | 删除业务经理 | H5 POST · 后台登录 | id | `application/admin/controller/agent/api/Agent.php:328` |
| `/admin/agent/api/agent/orderList/_ajax/1` | 代理商订单列表 | H5 POST · 后台登录 | order_type,order_no,page,size | `application/admin/controller/agent/api/Agent.php:344` |
| `/admin/agent/api/agent/orderDetail/_ajax/1` | 代理商订单详情 | H5 POST · 后台登录 | id | `application/admin/controller/agent/api/Agent.php:365` |
| `/admin/agent/api/agent/hotelList/_ajax/1` | 代理商下属酒店 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Agent.php:393` |
| `/admin/agent/api/agent/stationList/_ajax/1` | 代理商下属场地 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Agent.php:428` |
| `/admin/agent/api/agent/deviceList/_ajax/1` | 代理商设备列表 | H5 POST · 后台登录 | macno,device_type,page,size | `application/admin/controller/agent/api/Agent.php:456` |
| `/admin/agent/api/agent/hotelOrStationSelect/_ajax/1` | 代理商商户选择 | H5 POST · 后台登录 | utype,page,size | `application/admin/controller/agent/api/Agent.php:503` |
| `/admin/agent/api/agent/income/_ajax/1` | 代理商收入统计 | H5 POST · 后台登录 | stime,etime,id,order_type | `application/admin/controller/agent/api/Agent.php:522` |
| `/admin/agent/api/manager/index/_ajax/1` | 业务经理首页汇总 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Manager.php:34` |
| `/admin/agent/api/manager/withdrawApply/_ajax/1` | 业务经理提交提现 | H5 POST · 后台登录 | money | `application/admin/controller/agent/api/Manager.php:65` |
| `/admin/agent/api/manager/withdrawList/_ajax/1` | 业务经理提现记录 | H5 POST · 后台登录 | page,size | `application/admin/controller/agent/api/Manager.php:89` |
| `/admin/agent/api/manager/sellerList/_ajax/1` | 下属业务员列表 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Manager.php:97` |
| `/admin/agent/api/manager/addSeller/_ajax/1` | 新增业务员 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Manager.php:127` |
| `/admin/agent/api/manager/editSeller/_ajax/1` | 编辑业务员 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Manager.php:188` |
| `/admin/agent/api/manager/delSeller/_ajax/1` | 删除业务员 | H5 POST · 后台登录 | id | `application/admin/controller/agent/api/Manager.php:226` |
| `/admin/agent/api/manager/orderList/_ajax/1` | 业务经理订单列表 | H5 POST · 后台登录 | order_type,order_no,page,size | `application/admin/controller/agent/api/Manager.php:242` |
| `/admin/agent/api/manager/orderDetail/_ajax/1` | 业务经理订单详情 | H5 POST · 后台登录 | id | `application/admin/controller/agent/api/Manager.php:263` |
| `/admin/agent/api/manager/hotelList/_ajax/1` | 业务经理下属酒店 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Manager.php:289` |
| `/admin/agent/api/manager/stationList/_ajax/1` | 业务经理下属场地 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Manager.php:317` |
| `/admin/agent/api/manager/deviceList/_ajax/1` | 业务经理设备列表 | H5 POST · 后台登录 | macno,device_type,page,size | `application/admin/controller/agent/api/Manager.php:345` |
| `/admin/agent/api/manager/hotelOrStationSelect/_ajax/1` | 业务经理商户选择 | H5 POST · 后台登录 | utype,page,size | `application/admin/controller/agent/api/Manager.php:388` |
| `/admin/agent/api/manager/income/_ajax/1` | 业务经理收入统计 | H5 POST · 后台登录 | stime,etime,id,order_type | `application/admin/controller/agent/api/Manager.php:406` |
| `/admin/agent/api/seller/index/_ajax/1` | 业务员首页汇总 | H5 POST · 后台登录 | 待查 | `application/admin/controller/agent/api/Seller.php:34` |
| `/admin/agent/api/seller/withdrawApply/_ajax/1` | 业务员提交提现 | H5 POST · 后台登录 | money | `application/admin/controller/agent/api/Seller.php:65` |
| `/admin/agent/api/seller/withdrawList/_ajax/1` | 业务员提现记录 | H5 POST · 后台登录 | page,size | `application/admin/controller/agent/api/Seller.php:89` |
| `/admin/agent/api/seller/orderList/_ajax/1` | 业务员订单列表 | H5 POST · 后台登录 | order_type,order_no,page,size | `application/admin/controller/agent/api/Seller.php:96` |
| `/admin/agent/api/seller/orderDetail/_ajax/1` | 业务员订单详情 | H5 POST · 后台登录 | id | `application/admin/controller/agent/api/Seller.php:117` |
| `/admin/agent/api/seller/hotelList/_ajax/1` | 业务员下属酒店 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Seller.php:142` |
| `/admin/agent/api/seller/stationList/_ajax/1` | 业务员下属场地 | H5 POST · 后台登录 | keystring,page,size | `application/admin/controller/agent/api/Seller.php:170` |
| `/admin/agent/api/seller/deviceList/_ajax/1` | 业务员设备列表 | H5 POST · 后台登录 | macno,device_type,page,size | `application/admin/controller/agent/api/Seller.php:198` |
| `/admin/agent/api/seller/hotelOrStationSelect/_ajax/1` | 业务员商户选择 | H5 POST · 后台登录 | utype,page,size | `application/admin/controller/agent/api/Seller.php:232` |
| `/admin/agent/api/seller/income/_ajax/1` | 业务员收入统计 | H5 POST · 后台登录 | stime,etime,id,order_type | `application/admin/controller/agent/api/Seller.php:250` |
| `/admin/merchant/api/hotel/index/_ajax/1` | 酒店首页汇总 | H5 POST · 后台登录 | 待查 | `application/admin/controller/merchant/api/Hotel.php:34` |
| `/admin/merchant/api/hotel/getTrial/_ajax/1` | 读取酒店剩余试用次数 | H5 POST · 后台登录 | 待查 | `application/admin/controller/merchant/api/Hotel.php:67` |
| `/admin/merchant/api/hotel/fault/_ajax/1` | 酒店设备报修 | H5 POST · 后台登录 | macno,content,mobile,img_url | `application/admin/controller/merchant/api/Hotel.php:77` |
| `/admin/merchant/api/hotel/orderList/_ajax/1` | 酒店订单列表 | H5 POST · 后台登录 | order_no,page,size | `application/admin/controller/merchant/api/Hotel.php:101` |
| `/admin/merchant/api/hotel/orderDetail/_ajax/1` | 酒店订单详情 | H5 POST · 后台登录 | id | `application/admin/controller/merchant/api/Hotel.php:118` |
| `/admin/merchant/api/hotel/deviceList/_ajax/1` | 酒店设备列表 | H5 POST · 后台登录 | macno,page,size | `application/admin/controller/merchant/api/Hotel.php:135` |
| `/admin/merchant/api/hotel/editDevice/_ajax/1` | 酒店改名、分配试用或启停设备 | H5 POST · 后台登录 | id,operate,device_name,trial_num | `application/admin/controller/merchant/api/Hotel.php:164` |
| `/admin/merchant/api/hotel/income/_ajax/1` | 酒店收入统计 | H5 POST · 后台登录 | stime,etime | `application/admin/controller/merchant/api/Hotel.php:197` |
| `/admin/merchant/api/hotel/mealList/_ajax/1` | 酒店充值套餐 | H5 POST · 后台登录 | 待查 | `application/admin/controller/merchant/api/Hotel.php:254` |
| `/admin/merchant/api/hotel/log/_ajax/1` | 酒店资金明细 | H5 POST · 后台登录 | page,size | `application/admin/controller/merchant/api/Hotel.php:260` |
| `/admin/merchant/api/hotel/mealRecharge/_ajax/1` | 酒店充值下单 | H5 POST · 后台登录 | meal_id,pay_type,pay_method | `application/admin/controller/merchant/api/Hotel.php:270` |
| `/admin/merchant/api/station/index/_ajax/1` | 场地首页汇总 | H5 POST · 后台登录 | 待查 | `application/admin/controller/merchant/api/Station.php:34` |
| `/admin/merchant/api/station/withdrawApply/_ajax/1` | 场地提交提现 | H5 POST · 后台登录 | money | `application/admin/controller/merchant/api/Station.php:61` |
| `/admin/merchant/api/station/withdrawList/_ajax/1` | 场地提现记录 | H5 POST · 后台登录 | page,size | `application/admin/controller/merchant/api/Station.php:85` |
| `/admin/merchant/api/station/orderList/_ajax/1` | 场地订单列表 | H5 POST · 后台登录 | order_no,page,size | `application/admin/controller/merchant/api/Station.php:92` |
| `/admin/merchant/api/station/orderDetail/_ajax/1` | 场地订单详情 | H5 POST · 后台登录 | id | `application/admin/controller/merchant/api/Station.php:112` |
| `/admin/merchant/api/station/deviceList/_ajax/1` | 场地设备列表 | H5 POST · 后台登录 | macno,page,size | `application/admin/controller/merchant/api/Station.php:137` |
| `/admin/merchant/api/station/income/_ajax/1` | 场地收入统计 | H5 POST · 后台登录 | stime,etime | `application/admin/controller/merchant/api/Station.php:167` |
| `/admin/staff/api/staff/distributeDevice/_ajax/1` | 扫码校验设备是否可分配 | H5 POST · 后台登录 | macno | `application/admin/controller/staff/api/Staff.php:34` |
| `/admin/staff/api/staff/agentList/_ajax/1` | 运维选择代理商 | H5 POST · 后台登录 | 待查 | `application/admin/controller/staff/api/Staff.php:42` |
| `/admin/staff/api/staff/adminByAgent/_ajax/1` | 按代理层级和角色查商户 | H5 POST · 后台登录 | agent_id,manager_id,seller_id,utype | `application/admin/controller/staff/api/Staff.php:47` |
| `/admin/staff/api/staff/distribute/_ajax/1` | 确认设备分配 | H5 POST · 后台登录 | 待查 | `application/admin/controller/staff/api/Staff.php:71` |
| `/admin/staff/api/staff/testDevice/_ajax/1` | 员工设备检测 | H5 POST · 后台登录 | 待查 | `application/admin/controller/staff/api/Staff.php:88` |
