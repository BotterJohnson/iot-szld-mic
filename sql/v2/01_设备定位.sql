-- 在本地 v2 库的外层事务中按文件编号执行。
SET LOCAL search_path = device, pg_catalog;

CREATE TABLE location_policy (
    id bigint PRIMARY KEY,
    name text NOT NULL unique check(btrim(name)<>''),
    enabled boolean NOT NULL default false,
    query_mode text NOT NULL check(btrim(query_mode)<>''),
    interval_days int NOT NULL check(interval_days>0),
    max_interval_days int NOT NULL check(max_interval_days>=interval_days),
    monthly_limit int NOT NULL check(monthly_limit>=0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE location_policy IS '定位策略与调用预算';
COMMENT ON COLUMN location_policy.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN location_policy.name IS '名称';
COMMENT ON COLUMN location_policy.enabled IS '自动定位总开关';
COMMENT ON COLUMN location_policy.query_mode IS '查询模式';
COMMENT ON COLUMN location_policy.interval_days IS '常规间隔天数';
COMMENT ON COLUMN location_policy.max_interval_days IS '最长间隔天数';
COMMENT ON COLUMN location_policy.monthly_limit IS '每月调用上限，零表示禁止';
COMMENT ON COLUMN location_policy.created_at IS '记录创建时间';
COMMENT ON COLUMN location_policy.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE location_setting (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL unique references device,
    policy_id bigint NOT NULL references location_policy,
    enabled boolean NOT NULL default false,
    next_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE location_setting IS '单机定位设置';
COMMENT ON COLUMN location_setting.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN location_setting.device_id IS '设备';
COMMENT ON COLUMN location_setting.policy_id IS '定位策略';
COMMENT ON COLUMN location_setting.enabled IS '单机自动定位开关';
COMMENT ON COLUMN location_setting.next_at IS '下次预计定位时间';
COMMENT ON COLUMN location_setting.created_at IS '记录创建时间';
COMMENT ON COLUMN location_setting.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE location_task (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    request_id text NOT NULL unique check(btrim(request_id)<>''),
    source text NOT NULL check(source in ('manual','auto')) check(btrim(source)<>''),
    policy_id bigint references location_policy,
    operator_id bigint,
    scheduled_at timestamptz NOT NULL,
    started_at timestamptz,
    finished_at timestamptz,
    status text NOT NULL default 'queued' check(status in ('queued','running','success','failed','cancelled')) check(btrim(status)<>''),
    reason text check(btrim(reason)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(id,device_id),
    check(source<>'auto' or policy_id is not null),
    check((status in ('success','failed','cancelled'))=(finished_at is not null) and finished_at>=started_at)
);
CREATE INDEX ON location_task (policy_id,started_at);
CREATE INDEX ON location_task (device_id,scheduled_at);
COMMENT ON TABLE location_task IS '手动与自动定位请求';
COMMENT ON COLUMN location_task.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN location_task.device_id IS '设备';
COMMENT ON COLUMN location_task.request_id IS '请求幂等号';
COMMENT ON COLUMN location_task.source IS '发起方式';
COMMENT ON COLUMN location_task.policy_id IS '执行策略';
COMMENT ON COLUMN location_task.operator_id IS '操作人';
COMMENT ON COLUMN location_task.scheduled_at IS '计划时间';
COMMENT ON COLUMN location_task.started_at IS '开始调用时间';
COMMENT ON COLUMN location_task.finished_at IS '结束时间';
COMMENT ON COLUMN location_task.status IS '任务状态';
COMMENT ON COLUMN location_task.reason IS '失败或取消原因';
COMMENT ON COLUMN location_task.created_at IS '记录创建时间';
COMMENT ON COLUMN location_task.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE location_fix (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    task_id bigint unique,
    longitude numeric(10,7) NOT NULL check(longitude between -180 and 180),
    latitude numeric(9,7) NOT NULL check(latitude between -90 and 90),
    coordinate_system text NOT NULL default 'GCJ02' check(coordinate_system in ('GCJ02','WGS84','BD09')) check(btrim(coordinate_system)<>''),
    accuracy_m numeric(12,2) NOT NULL check(accuracy_m>=0),
    province text check(btrim(province)<>''),
    city text check(btrim(city)<>''),
    district text check(btrim(district)<>''),
    address text check(btrim(address)<>''),
    located_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(id,device_id),
    foreign key(task_id,device_id) references location_task(id,device_id)
);
CREATE INDEX ON location_fix (device_id,located_at desc,id);
COMMENT ON TABLE location_fix IS '成功定位明细，按时间取最新位置';
COMMENT ON COLUMN location_fix.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN location_fix.device_id IS '设备';
COMMENT ON COLUMN location_fix.task_id IS '对应请求，历史补录可空';
COMMENT ON COLUMN location_fix.longitude IS '经度';
COMMENT ON COLUMN location_fix.latitude IS '纬度';
COMMENT ON COLUMN location_fix.coordinate_system IS '坐标系';
COMMENT ON COLUMN location_fix.accuracy_m IS '精度半径（米）';
COMMENT ON COLUMN location_fix.province IS '省';
COMMENT ON COLUMN location_fix.city IS '市';
COMMENT ON COLUMN location_fix.district IS '区县';
COMMENT ON COLUMN location_fix.address IS '详细地址';
COMMENT ON COLUMN location_fix.located_at IS '实际定位时间';
COMMENT ON COLUMN location_fix.created_at IS '记录创建时间';

CREATE TABLE location_review (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL references device,
    previous_id bigint NOT NULL,
    current_id bigint NOT NULL,
    distance_m numeric(12,2) NOT NULL check(distance_m>=0),
    status text NOT NULL default 'pending' check(status in ('pending','moved','unchanged')) check(btrim(status)<>''),
    reviewed_by bigint,
    reviewed_at timestamptz,
    note text check(btrim(note)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(previous_id,current_id),
    check(previous_id<>current_id and (status='pending')=(reviewed_at is null) and (reviewed_by is null)=(reviewed_at is null)),
    foreign key(previous_id,device_id) references location_fix(id,device_id),
    foreign key(current_id,device_id) references location_fix(id,device_id)
);
CREATE INDEX ON location_review (status,created_at);
COMMENT ON TABLE location_review IS '疑似位置变化复核';
COMMENT ON COLUMN location_review.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN location_review.device_id IS '设备';
COMMENT ON COLUMN location_review.previous_id IS '上次定位';
COMMENT ON COLUMN location_review.current_id IS '本次定位';
COMMENT ON COLUMN location_review.distance_m IS '两点距离（米）';
COMMENT ON COLUMN location_review.status IS '复核结论';
COMMENT ON COLUMN location_review.reviewed_by IS '复核人';
COMMENT ON COLUMN location_review.reviewed_at IS '复核时间';
COMMENT ON COLUMN location_review.note IS '复核说明';
COMMENT ON COLUMN location_review.created_at IS '记录创建时间';
