-- 在本地 v2 库的外层事务中按文件编号执行。
SET LOCAL search_path = device, pg_catalog;

CREATE TABLE firmware (
    id bigint PRIMARY KEY,
    hardware_id bigint NOT NULL references device_hardware,
    version text NOT NULL check(btrim(version)<>''),
    file_id bigint NOT NULL,
    release_notes text check(btrim(release_notes)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(hardware_id,version),
    unique(id,version,hardware_id)
);
COMMENT ON TABLE firmware IS '固件版本与适配硬件';
COMMENT ON COLUMN firmware.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN firmware.hardware_id IS '适配硬件';
COMMENT ON COLUMN firmware.version IS '版本文本，保留前导零';
COMMENT ON COLUMN firmware.file_id IS '私有固件文件标识';
COMMENT ON COLUMN firmware.release_notes IS '更新说明';
COMMENT ON COLUMN firmware.enabled IS '是否允许新任务使用';
COMMENT ON COLUMN firmware.created_at IS '记录创建时间';
COMMENT ON COLUMN firmware.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE ota_setting (
    id bigint PRIMARY KEY,
    device_id bigint NOT NULL unique references device,
    mode text NOT NULL check(mode in ('auto','manual')) check(btrim(mode)<>''),
    firmware_id bigint references firmware,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    check(mode='manual' or firmware_id is null)
);
COMMENT ON TABLE ota_setting IS '单机升级偏好';
COMMENT ON COLUMN ota_setting.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN ota_setting.device_id IS '设备';
COMMENT ON COLUMN ota_setting.mode IS '升级方式';
COMMENT ON COLUMN ota_setting.firmware_id IS '手动选定的固件';
COMMENT ON COLUMN ota_setting.created_at IS '记录创建时间';
COMMENT ON COLUMN ota_setting.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE ota_task (
    id bigint PRIMARY KEY,
    firmware_id bigint NOT NULL,
    target_version text NOT NULL check(btrim(target_version)<>''),
    hardware_id bigint NOT NULL,
    created_by bigint NOT NULL,
    status text NOT NULL default 'preview' check(status in ('preview','approved','running','paused','closed','cancelled')) check(btrim(status)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(id,hardware_id),
    foreign key(firmware_id,target_version,hardware_id) references firmware(id,version,hardware_id)
);
CREATE INDEX ON ota_task (status,created_at);
COMMENT ON TABLE ota_task IS '升级任务及目标快照';
COMMENT ON COLUMN ota_task.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN ota_task.firmware_id IS '固件';
COMMENT ON COLUMN ota_task.target_version IS '目标版本';
COMMENT ON COLUMN ota_task.hardware_id IS '适用硬件';
COMMENT ON COLUMN ota_task.created_by IS '发起人';
COMMENT ON COLUMN ota_task.status IS '任务阶段';
COMMENT ON COLUMN ota_task.created_at IS '记录创建时间';
COMMENT ON COLUMN ota_task.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE ota_batch (
    id bigint PRIMARY KEY,
    task_id bigint NOT NULL references ota_task,
    sequence_no int NOT NULL check(sequence_no>0),
    status text NOT NULL default 'waiting' check(status in ('waiting','running','paused','finished','cancelled')) check(btrim(status)<>''),
    approved_by bigint,
    approved_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(task_id,sequence_no),
    unique(id,task_id),
    check((approved_at is null)=(approved_by is null))
);
COMMENT ON TABLE ota_batch IS '灰度批次';
COMMENT ON COLUMN ota_batch.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN ota_batch.task_id IS '升级任务';
COMMENT ON COLUMN ota_batch.sequence_no IS '批次顺序';
COMMENT ON COLUMN ota_batch.status IS '批次状态';
COMMENT ON COLUMN ota_batch.approved_by IS '放行人';
COMMENT ON COLUMN ota_batch.approved_at IS '放行时间';
COMMENT ON COLUMN ota_batch.created_at IS '记录创建时间';
COMMENT ON COLUMN ota_batch.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE ota_target (
    id bigint PRIMARY KEY,
    task_id bigint NOT NULL references ota_task,
    batch_id bigint,
    device_id bigint NOT NULL references device,
    hardware_id bigint,
    hardware_code text check(btrim(hardware_code)<>''),
    original_version text check(btrim(original_version)<>''),
    status text NOT NULL check(status in ('excluded','waiting','sending','awaiting_ack','transferred','failed','cancelled')) check(btrim(status)<>''),
    reason text check(btrim(reason)<>''),
    progress int NOT NULL default 0 check(progress between 0 and 100),
    transferred_at timestamptz,
    protected_until timestamptz,
    reported_at timestamptz,
    reported_version text check(btrim(reported_version)<>''),
    reviewed_at timestamptz,
    reviewed_by bigint,
    check((reviewed_at is null)=(reviewed_by is null)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(task_id,device_id),
    foreign key(task_id,hardware_id) references ota_task(id,hardware_id),
    foreign key(hardware_id,hardware_code) references device_hardware(id,code),
    check(status='excluded' or (hardware_id is not null and hardware_code is not null)),
    foreign key(batch_id,task_id) references ota_batch(id,task_id),
    check((status='excluded' or batch_id is not null) and (status not in ('excluded','failed') or reason is not null)),
    check((status='transferred')=(transferred_at is not null) and (progress=100)=(status='transferred')),
    check((reported_at is null)=(reported_version is null) and (reported_at is null or (transferred_at is not null and reported_at>transferred_at)) and (protected_until is null or (transferred_at is not null and protected_until>=transferred_at)))
);
CREATE INDEX ON ota_target (batch_id,status);
CREATE INDEX ON ota_target (device_id,created_at);
CREATE UNIQUE INDEX ON ota_target (device_id) where status in ('sending','awaiting_ack');
COMMENT ON TABLE ota_target IS '逐台适配、传输与后续心跳证据';
COMMENT ON COLUMN ota_target.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN ota_target.task_id IS '所属任务';
COMMENT ON COLUMN ota_target.batch_id IS '所属批次，排除项可空';
COMMENT ON COLUMN ota_target.device_id IS '设备';
COMMENT ON COLUMN ota_target.hardware_id IS '匹配硬件，排除项可空';
COMMENT ON COLUMN ota_target.hardware_code IS '预览时上报的硬件代码';
COMMENT ON COLUMN ota_target.original_version IS '升级前版本';
COMMENT ON COLUMN ota_target.status IS '传输阶段';
COMMENT ON COLUMN ota_target.reason IS '排除或失败原因';
COMMENT ON COLUMN ota_target.progress IS '传输百分比';
COMMENT ON COLUMN ota_target.transferred_at IS '文件传完时间';
COMMENT ON COLUMN ota_target.protected_until IS '安装保护截止时间';
COMMENT ON COLUMN ota_target.reported_at IS '传输后的心跳时间';
COMMENT ON COLUMN ota_target.reported_version IS '心跳实际版本';
COMMENT ON COLUMN ota_target.reviewed_at IS '人工复核完成时间';
COMMENT ON COLUMN ota_target.reviewed_by IS '复核用户标识';
COMMENT ON COLUMN ota_target.created_at IS '记录创建时间';
COMMENT ON COLUMN ota_target.updated_at IS '最后修改时间，由写入服务维护';
