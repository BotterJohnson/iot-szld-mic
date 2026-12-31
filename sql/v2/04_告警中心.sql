-- 在本地 v2 库的外层事务中按文件编号执行。
CREATE SCHEMA alert;
COMMENT ON SCHEMA alert IS '告警中心';
SET LOCAL search_path = alert, pg_catalog;

CREATE TABLE rule (
    id bigint PRIMARY KEY,
    name text NOT NULL unique check(btrim(name)<>''),
    kind text NOT NULL check(kind in ('offline','flapping','timeout','ota_failed','ota_pending','ota_mismatch','movement')) check(btrim(kind)<>''),
    severity text NOT NULL check(severity in ('low','medium','high')) check(btrim(severity)<>''),
    scope text NOT NULL default 'selected' check(scope in ('all','selected')) check(btrim(scope)<>''),
    threshold int NOT NULL default 1 check(threshold>0),
    window_seconds int NOT NULL default 300 check(window_seconds>0),
    duration_seconds int NOT NULL default 0 check(duration_seconds>=0),
    repeat_seconds int NOT NULL default 0 check(repeat_seconds>=0),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE rule IS '设备告警规则';
COMMENT ON COLUMN rule.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN rule.name IS '规则名称';
COMMENT ON COLUMN rule.kind IS '检测类型';
COMMENT ON COLUMN rule.severity IS '告警等级';
COMMENT ON COLUMN rule.scope IS '适用范围';
COMMENT ON COLUMN rule.threshold IS '触发次数';
COMMENT ON COLUMN rule.window_seconds IS '统计窗口秒数';
COMMENT ON COLUMN rule.duration_seconds IS '持续秒数';
COMMENT ON COLUMN rule.repeat_seconds IS '重复提醒间隔秒数，零不重复';
COMMENT ON COLUMN rule.enabled IS '是否启用';
COMMENT ON COLUMN rule.created_at IS '记录创建时间';
COMMENT ON COLUMN rule.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE rule_device (
    id bigint PRIMARY KEY,
    rule_id bigint NOT NULL references rule,
    device_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(rule_id,device_id)
);
COMMENT ON TABLE rule_device IS '规则指定设备范围';
COMMENT ON COLUMN rule_device.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN rule_device.rule_id IS '规则';
COMMENT ON COLUMN rule_device.device_id IS '设备';
COMMENT ON COLUMN rule_device.created_at IS '记录创建时间';

CREATE TABLE event (
    id bigint PRIMARY KEY,
    rule_id bigint NOT NULL references rule,
    device_id bigint NOT NULL,
    severity text NOT NULL check(severity in ('low','medium','high')) check(btrim(severity)<>''),
    source_type text check(btrim(source_type)<>''),
    source_id bigint,
    status text NOT NULL default 'open' check(status in ('open','claimed','recovered','closed')) check(btrim(status)<>''),
    owner_id bigint,
    recovered_at timestamptz,
    closed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    check((source_type is null)=(source_id is null) and (status='closed')=(closed_at is not null) and (status<>'claimed' or owner_id is not null) and (status<>'recovered' or recovered_at is not null))
);
CREATE UNIQUE INDEX ON event (rule_id,device_id) where status<>'closed';
CREATE INDEX ON event (status,severity,created_at);
CREATE INDEX ON event (device_id,created_at);
COMMENT ON TABLE event IS '告警实例，同一规则每台设备最多一条未关闭记录';
COMMENT ON COLUMN event.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN event.rule_id IS '规则';
COMMENT ON COLUMN event.device_id IS '设备';
COMMENT ON COLUMN event.severity IS '触发等级快照';
COMMENT ON COLUMN event.source_type IS '证据资源类型';
COMMENT ON COLUMN event.source_id IS '证据记录标识';
COMMENT ON COLUMN event.status IS '处理阶段';
COMMENT ON COLUMN event.owner_id IS '认领用户';
COMMENT ON COLUMN event.recovered_at IS '恢复时间';
COMMENT ON COLUMN event.closed_at IS '关闭时间';
COMMENT ON COLUMN event.created_at IS '记录创建时间';
COMMENT ON COLUMN event.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE event_action (
    id bigint PRIMARY KEY,
    event_id bigint NOT NULL references event,
    operator_id bigint,
    action text NOT NULL check(action in ('claim','note','recover','close')) check(btrim(action)<>''),
    detail text NOT NULL check(btrim(detail)<>''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON event_action (event_id,created_at);
COMMENT ON TABLE event_action IS '告警处理时间线';
COMMENT ON COLUMN event_action.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN event_action.event_id IS '告警';
COMMENT ON COLUMN event_action.operator_id IS '处理人，系统动作可空';
COMMENT ON COLUMN event_action.action IS '操作类型';
COMMENT ON COLUMN event_action.detail IS '处理说明';
COMMENT ON COLUMN event_action.created_at IS '记录创建时间';

CREATE TABLE notification (
    id bigint PRIMARY KEY,
    event_id bigint NOT NULL references event,
    user_id bigint NOT NULL,
    round_no int NOT NULL check(round_no>0),
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(event_id,user_id,round_no)
);
CREATE INDEX ON notification (user_id,read_at,created_at);
COMMENT ON TABLE notification IS '站内告警提醒与阅读状态';
COMMENT ON COLUMN notification.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN notification.event_id IS '告警';
COMMENT ON COLUMN notification.user_id IS '接收用户';
COMMENT ON COLUMN notification.round_no IS '第几次提醒';
COMMENT ON COLUMN notification.read_at IS '阅读时间';
COMMENT ON COLUMN notification.created_at IS '记录创建时间';
