# OTA升级设计

[返回 v2 总览](数据库设计总览V2.md) · [建表脚本](../sql/v2/03_OTA升级.sql)

在 `iot_szld_v2.device` 查看以下 5 张表。

| 表名 | 用途 |
| --- | --- |
| `firmware` | 固件版本与适配硬件 |
| `ota_setting` | 单机升级偏好 |
| `ota_task` | 升级任务及目标快照 |
| `ota_batch` | 灰度批次 |
| `ota_target` | 逐台适配、传输与后续心跳证据 |

## 业务规则与验收重点

单机也使用一个任务和一个批次。预览时核对最新心跳的四位硬件代码、固件启用状态及文件校验结果。未匹配项记录排除原因。任务锁定硬件和目标版本，同一任务内每台设备只出现一次。服务须禁止替换已使用的固件文件。

执行前再次检查硬件、批次放行和暂停状态。暂停阻止后续下发。数据库限制同一设备最多有一条发送中或等待应答的记录。安装保护时间由执行服务检查。

| 传输完成后的证据 | ota_result.confirmation |
| --- | --- |
| 尚未传完 | not_transferred |
| 没有后续心跳 | pending |
| 目标 0019，后来上报 0017 | mismatch |
| 目标 0019，后来上报 0019 | confirmed |

旧心跳和同一时刻的心跳不能确认版本。服务仅接受时间更新的证据，并保留关键心跳样本。失败项复核后从工作台移除，仍计入失败统计。

## 表关系

```mermaid
erDiagram
    device_hardware ||--o{ firmware : "关联"
    firmware o|--o{ ota_setting : "关联"
    firmware ||--o{ ota_task : "关联"
    ota_task ||--o{ ota_batch : "关联"
    ota_task ||--o{ ota_target : "关联"
    device_hardware o|--o{ ota_target : "关联"
    ota_batch o|--o{ ota_target : "关联"
    device ||--o{ ota_target : "关联"
    device ||--o| ota_setting : "偏好"
```

图中只画本模块使用的库内外键。跨服务引用由服务核验。后端实现、权限和回归范围见[设备升级接口](设备升级接口.md)，真实联调和验收另记在[项目开发进度](项目开发进度.md)。
