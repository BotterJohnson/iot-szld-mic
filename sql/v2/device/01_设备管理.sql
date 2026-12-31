-- 设备管理第一版，仅供空白 device 模式评审，与现有开发库表名有重叠。
-- 在外层事务中执行，禁止直接覆盖已迁移的数据。
SET LOCAL search_path = device, pg_catalog;

CREATE TABLE device_product (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (code),
    CHECK (btrim(code) <> '' AND code = btrim(code)),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE device_product IS '产品系列，归集多个销售或研发型号';
COMMENT ON COLUMN device_product.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_product.code IS '稳定业务编码';
COMMENT ON COLUMN device_product.name IS '展示名称';
COMMENT ON COLUMN device_product.enabled IS '是否允许新配置使用';
COMMENT ON COLUMN device_product.created_at IS '创建时间';
COMMENT ON COLUMN device_product.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_model (
    id bigint PRIMARY KEY,
    product_id bigint NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (product_id) REFERENCES device_product(id),
    UNIQUE (code),
    CHECK (btrim(code) <> '' AND code = btrim(code)),
    CHECK (btrim(name) <> '')
);
CREATE INDEX ON device_model (product_id, enabled);
COMMENT ON TABLE device_model IS '产品下的具体型号，作为能力默认值的配置单位';
COMMENT ON COLUMN device_model.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_model.product_id IS '所属产品主键';
COMMENT ON COLUMN device_model.code IS '稳定业务编码';
COMMENT ON COLUMN device_model.name IS '展示名称';
COMMENT ON COLUMN device_model.enabled IS '是否允许新配置使用';
COMMENT ON COLUMN device_model.created_at IS '创建时间';
COMMENT ON COLUMN device_model.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_hardware (
    id bigint PRIMARY KEY,
    code varchar(4) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (code),
    UNIQUE (id, code),
    CHECK (code ~ '^[0-9A-F]{4}$'),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE device_hardware IS '已识别的协议硬件类型，按四位代码匹配固件';
COMMENT ON COLUMN device_hardware.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_hardware.code IS '协议硬件类型，四位大写十六进制文本';
COMMENT ON COLUMN device_hardware.name IS '硬件名称';
COMMENT ON COLUMN device_hardware.enabled IS '是否允许作为升级适配依据';
COMMENT ON COLUMN device_hardware.created_at IS '创建时间';
COMMENT ON COLUMN device_hardware.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device (
    id bigint PRIMARY KEY,
    device_no text NOT NULL,
    sn text,
    name varchar(128) NOT NULL,
    model_id bigint,
    client_type text,
    language_code text,
    bluetooth_mac text,
    sensor_mac text,
    iccid text,
    status varchar(16) NOT NULL DEFAULT 'inactive',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (model_id) REFERENCES device_model(id),
    CHECK (device_no <> '' AND device_no = btrim(device_no)),
    CHECK (sn IS NULL OR (sn <> '' AND sn = btrim(sn))),
    CHECK (btrim(name) <> ''),
    CHECK (status IN ('inactive','enabled','disabled'))
);
CREATE UNIQUE INDEX ON device (lower(device_no));
CREATE UNIQUE INDEX ON device (lower(sn)) WHERE sn IS NOT NULL;
CREATE INDEX ON device (model_id, status, id);
CREATE INDEX ON device (status, id);
CREATE INDEX ON device (client_type, id);
COMMENT ON TABLE device IS '单台设备档案，允许尚未归类型号或分配序列号';
COMMENT ON COLUMN device.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device.device_no IS '网关通信设备号，保留前导零';
COMMENT ON COLUMN device.sn IS '出厂序列号，未分配时为空';
COMMENT ON COLUMN device.name IS '设备显示名称';
COMMENT ON COLUMN device.model_id IS '已核准的型号，未确认时为空';
COMMENT ON COLUMN device.client_type IS '后台维护的客户端类型，对应旧接口dev_type';
COMMENT ON COLUMN device.language_code IS '原客户端语言编码';
COMMENT ON COLUMN device.bluetooth_mac IS '蓝牙地址';
COMMENT ON COLUMN device.sensor_mac IS '检测带地址';
COMMENT ON COLUMN device.iccid IS '通信卡标识，展示时脱敏';
COMMENT ON COLUMN device.status IS '生命周期状态，未激活、启用或禁用';
COMMENT ON COLUMN device.created_at IS '创建时间';
COMMENT ON COLUMN device.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_capability (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (code),
    CHECK (btrim(code) <> '' AND code = btrim(code)),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE device_capability IS '设备布尔能力字典，停用后全局不可用';
COMMENT ON COLUMN device_capability.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_capability.code IS '稳定业务编码';
COMMENT ON COLUMN device_capability.name IS '展示名称';
COMMENT ON COLUMN device_capability.enabled IS '能力总开关';
COMMENT ON COLUMN device_capability.created_at IS '创建时间';
COMMENT ON COLUMN device_capability.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_model_capability (
    id bigint PRIMARY KEY,
    model_id bigint NOT NULL,
    capability_id bigint NOT NULL,
    enabled boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (model_id, capability_id),
    FOREIGN KEY (model_id) REFERENCES device_model(id),
    FOREIGN KEY (capability_id) REFERENCES device_capability(id)
);
CREATE INDEX ON device_model_capability (capability_id, model_id);
COMMENT ON TABLE device_model_capability IS '型号默认能力，未配置的能力默认关闭';
COMMENT ON COLUMN device_model_capability.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_model_capability.model_id IS '型号主键';
COMMENT ON COLUMN device_model_capability.capability_id IS '能力主键';
COMMENT ON COLUMN device_model_capability.enabled IS '型号默认开关';
COMMENT ON COLUMN device_model_capability.created_at IS '创建时间';
COMMENT ON COLUMN device_model_capability.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_capability_override (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL,
    capability_id bigint NOT NULL,
    enabled boolean NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (device_id, capability_id),
    FOREIGN KEY (device_id) REFERENCES device(id),
    FOREIGN KEY (capability_id) REFERENCES device_capability(id),
    CHECK (btrim(reason) <> '')
);
CREATE INDEX ON device_capability_override (capability_id, device_id);
COMMENT ON TABLE device_capability_override IS '单台设备的显式例外，删除后恢复型号默认值';
COMMENT ON COLUMN device_capability_override.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_capability_override.device_id IS '设备主键';
COMMENT ON COLUMN device_capability_override.capability_id IS '能力主键';
COMMENT ON COLUMN device_capability_override.enabled IS '单机开关，显式关闭优先于型号默认开启';
COMMENT ON COLUMN device_capability_override.reason IS '设置例外的原因或来源';
COMMENT ON COLUMN device_capability_override.created_at IS '创建时间';
COMMENT ON COLUMN device_capability_override.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_group (
    id bigint PRIMARY KEY,
    parent_id bigint,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (parent_id) REFERENCES device_group(id),
    CHECK (parent_id <> id),
    UNIQUE (code),
    CHECK (btrim(code) <> '' AND code = btrim(code)),
    CHECK (btrim(name) <> '')
);
CREATE INDEX ON device_group (parent_id, id);
COMMENT ON TABLE device_group IS '用于批量筛选的逻辑分组，不授予人员权限';
COMMENT ON COLUMN device_group.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_group.parent_id IS '上级分组，根组为空';
COMMENT ON COLUMN device_group.code IS '稳定业务编码';
COMMENT ON COLUMN device_group.name IS '展示名称';
COMMENT ON COLUMN device_group.enabled IS '是否允许新配置使用';
COMMENT ON COLUMN device_group.created_at IS '创建时间';
COMMENT ON COLUMN device_group.updated_at IS '最近修改时间，由写入方更新';

CREATE TABLE device_group_member (
    id bigint PRIMARY KEY,
    group_id bigint NOT NULL,
    device_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (group_id, device_id),
    FOREIGN KEY (group_id) REFERENCES device_group(id),
    FOREIGN KEY (device_id) REFERENCES device(id)
);
CREATE INDEX ON device_group_member (device_id, group_id);
COMMENT ON TABLE device_group_member IS '设备与逻辑分组的多对多关系';
COMMENT ON COLUMN device_group_member.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_group_member.group_id IS '逻辑分组主键';
COMMENT ON COLUMN device_group_member.device_id IS '设备主键';
COMMENT ON COLUMN device_group_member.created_at IS '加入时间';

CREATE TABLE device_state (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL,
    hardware_id bigint,
    reported_hardware_code varchar(4),
    firmware_version text,
    last_heartbeat_at timestamptz,
    last_reported_at timestamptz,
    state_event_at timestamptz,
    usage_state varchar(16) NOT NULL DEFAULT 'unknown',
    raw_run_status integer,
    mode_value integer,
    frequency_hz integer,
    reported_seconds integer,
    light integer,
    sound integer,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (device_id),
    FOREIGN KEY (device_id) REFERENCES device(id),
    FOREIGN KEY (hardware_id, reported_hardware_code) REFERENCES device_hardware(id, code),
    CHECK (hardware_id IS NULL OR reported_hardware_code IS NOT NULL),
    CHECK (reported_hardware_code ~ '^[0-9A-F]{4}$'),
    CHECK (usage_state IN ('using','idle','unknown')),
    CHECK (reported_seconds >= 0)
);
CREATE INDEX ON device_state (reported_hardware_code, firmware_version);
CREATE INDEX ON device_state (last_heartbeat_at, device_id);
COMMENT ON TABLE device_state IS '单台设备的最新有效上报快照，尚无上报时无记录';
COMMENT ON COLUMN device_state.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_state.device_id IS '设备主键';
COMMENT ON COLUMN device_state.hardware_id IS '已识别的硬件字典主键，未知时为空';
COMMENT ON COLUMN device_state.reported_hardware_code IS '原始心跳中的有效硬件码，转成大写';
COMMENT ON COLUMN device_state.firmware_version IS '最近有效心跳上报的固件版本';
COMMENT ON COLUMN device_state.last_heartbeat_at IS '网关最后接收有效心跳的时间';
COMMENT ON COLUMN device_state.last_reported_at IS '最近接收任意有效上报的时间';
COMMENT ON COLUMN device_state.state_event_at IS '形成当前运行状态的事件时间，用于拒绝乱序覆盖';
COMMENT ON COLUMN device_state.usage_state IS '运行判定，使用中、空闲或未知';
COMMENT ON COLUMN device_state.raw_run_status IS '协议原始运行状态码';
COMMENT ON COLUMN device_state.mode_value IS '协议模式值，非律动表主键';
COMMENT ON COLUMN device_state.frequency_hz IS '设备上报频率，单位赫兹';
COMMENT ON COLUMN device_state.reported_seconds IS '设备上报秒数，不等于累计使用时长';
COMMENT ON COLUMN device_state.light IS '灯光设置原值';
COMMENT ON COLUMN device_state.sound IS '音量设置原值';
COMMENT ON COLUMN device_state.updated_at IS '快照写入时间';

CREATE TABLE device_lifecycle_log (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL,
    event_id text NOT NULL,
    from_status varchar(16),
    to_status varchar(16) NOT NULL,
    operator_id bigint,
    reason text NOT NULL,
    occurred_at timestamptz NOT NULL,
    UNIQUE (device_id, event_id),
    FOREIGN KEY (device_id) REFERENCES device(id),
    CHECK (from_status IN ('inactive','enabled','disabled')),
    CHECK (to_status IN ('inactive','enabled','disabled')),
    CHECK (from_status IS DISTINCT FROM to_status),
    CHECK (btrim(reason) <> '' AND btrim(event_id) <> '')
);
CREATE INDEX ON device_lifecycle_log (device_id, occurred_at, id);
CREATE UNIQUE INDEX ON device_lifecycle_log (device_id) WHERE from_status IS NULL;
COMMENT ON TABLE device_lifecycle_log IS '设备建档及状态变更历史，只追加记录';
COMMENT ON COLUMN device_lifecycle_log.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_lifecycle_log.device_id IS '设备主键';
COMMENT ON COLUMN device_lifecycle_log.event_id IS '状态变更请求的稳定标识';
COMMENT ON COLUMN device_lifecycle_log.from_status IS '变更前状态，首次建档或导入基线为空';
COMMENT ON COLUMN device_lifecycle_log.to_status IS '变更后状态';
COMMENT ON COLUMN device_lifecycle_log.operator_id IS '操作人主键，系统初始化可空';
COMMENT ON COLUMN device_lifecycle_log.reason IS '建档或状态变更原因';
COMMENT ON COLUMN device_lifecycle_log.occurred_at IS '实际发生时间，导入基线用导入时间';

CREATE TABLE device_usage (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL,
    source varchar(32) NOT NULL,
    start_event_id text NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz,
    status varchar(16) NOT NULL DEFAULT 'running',
    mode_value integer,
    end_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (device_id, source, start_event_id),
    FOREIGN KEY (device_id) REFERENCES device(id),
    CHECK (btrim(source) <> '' AND btrim(start_event_id) <> ''),
    CHECK (ended_at >= started_at),
    CHECK ((status = 'completed' AND ended_at IS NOT NULL) OR (status IN ('running','unresolved') AND ended_at IS NULL))
);
CREATE INDEX ON device_usage (device_id, started_at, id);
CREATE UNIQUE INDEX ON device_usage (device_id) WHERE status = 'running';
COMMENT ON TABLE device_usage IS '一次设备使用时段，不依赖订单或会员';
COMMENT ON COLUMN device_usage.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_usage.device_id IS '设备主键';
COMMENT ON COLUMN device_usage.source IS '事件来源';
COMMENT ON COLUMN device_usage.start_event_id IS '来源内稳定的开始事件标识';
COMMENT ON COLUMN device_usage.started_at IS '有证据的开始时间';
COMMENT ON COLUMN device_usage.ended_at IS '有证据的结束时间，未知时留空';
COMMENT ON COLUMN device_usage.status IS '进行中、已结束或待核实';
COMMENT ON COLUMN device_usage.mode_value IS '开始时的协议模式值';
COMMENT ON COLUMN device_usage.end_reason IS '结束原因或待核实原因';
COMMENT ON COLUMN device_usage.created_at IS '创建时间';
COMMENT ON COLUMN device_usage.updated_at IS '最近修改时间，由写入方更新';

-- 按设备或本页设备 ID 查询，单机显式关闭与没有覆盖记录需要区分。
CREATE VIEW effective_device_capability AS
SELECT d.id AS device_id, c.code,
       c.enabled AND coalesce(o.enabled, m.enabled, false) AS enabled
FROM device d CROSS JOIN device_capability c
LEFT JOIN device_model_capability m ON m.model_id = d.model_id AND m.capability_id = c.id
LEFT JOIN device_capability_override o ON o.device_id = d.id AND o.capability_id = c.id;
COMMENT ON VIEW effective_device_capability IS '设备最终能力，不包含人员授权和设备启停判断';
COMMENT ON COLUMN effective_device_capability.device_id IS '设备主键';
COMMENT ON COLUMN effective_device_capability.code IS '能力编码';
COMMENT ON COLUMN effective_device_capability.enabled IS '应用单机例外、型号默认值和全局开关后的能力';
