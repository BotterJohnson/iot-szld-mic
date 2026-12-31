-- 在本地 v2 库的外层事务中按文件编号执行。
SET LOCAL search_path = device, pg_catalog;

CREATE TABLE heartbeat_sample (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    received_at timestamptz NOT NULL,
    gap_ms bigint check(gap_ms>=0),
    hardware_code text check(btrim(hardware_code)<>''),
    version text check(btrim(version)<>''),
    expires_at timestamptz NOT NULL check(expires_at>received_at),
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(device_id,received_at)
);
CREATE INDEX ON heartbeat_sample (expires_at);
COMMENT ON TABLE heartbeat_sample IS '心跳时间线采样，按保留期清理';
COMMENT ON COLUMN heartbeat_sample.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN heartbeat_sample.device_id IS '设备';
COMMENT ON COLUMN heartbeat_sample.received_at IS '网关收到心跳时间';
COMMENT ON COLUMN heartbeat_sample.gap_ms IS '距上次实际心跳毫秒数';
COMMENT ON COLUMN heartbeat_sample.hardware_code IS '上报硬件代码';
COMMENT ON COLUMN heartbeat_sample.version IS '上报版本';
COMMENT ON COLUMN heartbeat_sample.expires_at IS '可清理时间';
COMMENT ON COLUMN heartbeat_sample.created_at IS '记录创建时间';

CREATE TABLE connectivity_period (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    online boolean NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz check(ended_at>started_at),
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(device_id,started_at)
);
CREATE UNIQUE INDEX ON connectivity_period (device_id) where ended_at is null;
COMMENT ON TABLE connectivity_period IS '实际在线离线区间，未知时段不补零';
COMMENT ON COLUMN connectivity_period.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN connectivity_period.device_id IS '设备';
COMMENT ON COLUMN connectivity_period.online IS '是否在线';
COMMENT ON COLUMN connectivity_period.started_at IS '状态开始时间';
COMMENT ON COLUMN connectivity_period.ended_at IS '状态结束时间';
COMMENT ON COLUMN connectivity_period.created_at IS '记录创建时间';

CREATE TABLE command_log (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    request_id text NOT NULL unique check(btrim(request_id)<>''),
    command text NOT NULL check(btrim(command)<>''),
    operator_id bigint,
    sent_at timestamptz,
    ack_at timestamptz,
    status text NOT NULL check(status in ('queued','sent','ack','timeout','failed')) check(btrim(status)<>''),
    reason varchar(500),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    check((status='ack')=(ack_at is not null) and ack_at>=sent_at and (status not in ('sent','ack','timeout') or sent_at is not null))
);
CREATE INDEX ON command_log (device_id,created_at);
CREATE INDEX ON command_log (expires_at);
COMMENT ON TABLE command_log IS '设备指令与应答摘要';
COMMENT ON COLUMN command_log.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN command_log.device_id IS '设备';
COMMENT ON COLUMN command_log.request_id IS '指令流水号';
COMMENT ON COLUMN command_log.command IS '指令类型';
COMMENT ON COLUMN command_log.operator_id IS '操作人';
COMMENT ON COLUMN command_log.sent_at IS '实际发送时间';
COMMENT ON COLUMN command_log.ack_at IS '收到应答时间';
COMMENT ON COLUMN command_log.status IS '指令结果';
COMMENT ON COLUMN command_log.reason IS '错误摘要';
COMMENT ON COLUMN command_log.expires_at IS '可清理时间';
COMMENT ON COLUMN command_log.created_at IS '记录创建时间';

CREATE TABLE fault (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    reported_by bigint NOT NULL,
    description text NOT NULL check(btrim(description)<>''),
    status text NOT NULL default 'open' check(status in ('open','processing','closed')) check(btrim(status)<>''),
    closed_at timestamptz,
    resolution text check(btrim(resolution)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    check((status='closed')=(closed_at is not null) and (status<>'closed' or resolution is not null))
);
CREATE INDEX ON fault (device_id,status,created_at);
COMMENT ON TABLE fault IS '人工反馈故障';
COMMENT ON COLUMN fault.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN fault.device_id IS '设备';
COMMENT ON COLUMN fault.reported_by IS '反馈用户';
COMMENT ON COLUMN fault.description IS '故障描述';
COMMENT ON COLUMN fault.status IS '处理状态';
COMMENT ON COLUMN fault.closed_at IS '关闭时间';
COMMENT ON COLUMN fault.resolution IS '最终结果';
COMMENT ON COLUMN fault.created_at IS '记录创建时间';
COMMENT ON COLUMN fault.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE fault_attachment (
    id bigint PRIMARY KEY,
    fault_id bigint NOT NULL references fault,
    file_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(fault_id,file_id)
);
COMMENT ON TABLE fault_attachment IS '故障图片关联';
COMMENT ON COLUMN fault_attachment.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN fault_attachment.fault_id IS '故障';
COMMENT ON COLUMN fault_attachment.file_id IS '平台文件标识';
COMMENT ON COLUMN fault_attachment.created_at IS '记录创建时间';

CREATE TABLE repair_record (
    id bigint PRIMARY KEY,
    fault_id bigint NOT NULL references fault,
    operator_id bigint NOT NULL,
    detail text NOT NULL check(btrim(detail)<>''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON repair_record (fault_id,created_at);
COMMENT ON TABLE repair_record IS '故障处理与维修时间线';
COMMENT ON COLUMN repair_record.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN repair_record.fault_id IS '故障';
COMMENT ON COLUMN repair_record.operator_id IS '处理人';
COMMENT ON COLUMN repair_record.detail IS '维修过程与结果';
COMMENT ON COLUMN repair_record.created_at IS '记录创建时间';
