-- 仅由外层事务在空白 platform 模式内执行。账号、设备等跨服务引用只保存标识。
SET LOCAL search_path = platform, pg_catalog;

CREATE TABLE sys_dict_type (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    description varchar(500),
    sort_order integer NOT NULL DEFAULT 0,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (code),
    CHECK (code ~ '^[a-z][a-z0-9_.-]*$'),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE sys_dict_type IS '字典类型，管理同一业务含义的可选值';
COMMENT ON COLUMN sys_dict_type.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_dict_type.code IS '稳定业务编码';
COMMENT ON COLUMN sys_dict_type.name IS '展示名称';
COMMENT ON COLUMN sys_dict_type.description IS '业务说明';
COMMENT ON COLUMN sys_dict_type.sort_order IS '展示顺序，数值小的优先';
COMMENT ON COLUMN sys_dict_type.enabled IS '是否启用';
COMMENT ON COLUMN sys_dict_type.created_at IS '创建时间';
COMMENT ON COLUMN sys_dict_type.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_dict_type.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_dict_type.updated_by IS '最近修改人账号主键';

CREATE TABLE sys_dict_item (
    id bigint PRIMARY KEY,
    type_id bigint NOT NULL,
    value varchar(128) NOT NULL,
    label varchar(128) NOT NULL,
    color varchar(7),
    sort_order integer NOT NULL DEFAULT 0,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (type_id, value),
    FOREIGN KEY (type_id) REFERENCES sys_dict_type(id),
    CHECK (value = btrim(value) AND value <> '' AND btrim(label) <> ''),
    CHECK (color ~ '^#[0-9a-fA-F]{6}$')
);
ALTER TABLE sys_dict_item ADD COLUMN icon varchar(64);
COMMENT ON COLUMN sys_dict_item.icon IS '可选图标名，由前端按内置图标清单解析';
COMMENT ON TABLE sys_dict_item IS '字典项，按类型维护显示标签、颜色和图标';
COMMENT ON COLUMN sys_dict_item.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_dict_item.type_id IS '字典类型主键';
COMMENT ON COLUMN sys_dict_item.value IS '接口使用的稳定值';
COMMENT ON COLUMN sys_dict_item.label IS '显示名称';
COMMENT ON COLUMN sys_dict_item.color IS '可选的六位十六进制颜色，含井号';
COMMENT ON COLUMN sys_dict_item.sort_order IS '同类显示顺序';
COMMENT ON COLUMN sys_dict_item.enabled IS '是否可选';
COMMENT ON COLUMN sys_dict_item.created_at IS '创建时间';
COMMENT ON COLUMN sys_dict_item.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_dict_item.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_dict_item.updated_by IS '最近修改人账号主键';
CREATE INDEX ON sys_dict_item (type_id, enabled, sort_order, id);

CREATE TABLE sys_config_group (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    description varchar(500),
    sort_order integer NOT NULL DEFAULT 0,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (code),
    CHECK (code ~ '^[a-z][a-z0-9_.-]*$'),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE sys_config_group IS '普通参数展示分组，不包含服务密钥';
COMMENT ON COLUMN sys_config_group.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_config_group.code IS '稳定业务编码';
COMMENT ON COLUMN sys_config_group.name IS '展示名称';
COMMENT ON COLUMN sys_config_group.description IS '业务说明';
COMMENT ON COLUMN sys_config_group.sort_order IS '展示顺序，数值小的优先';
COMMENT ON COLUMN sys_config_group.enabled IS '是否启用';
COMMENT ON COLUMN sys_config_group.created_at IS '创建时间';
COMMENT ON COLUMN sys_config_group.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_config_group.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_config_group.updated_by IS '最近修改人账号主键';

CREATE TABLE sys_config (
    id bigint PRIMARY KEY,
    group_id bigint NOT NULL,
    config_key varchar(128) NOT NULL,
    name varchar(100) NOT NULL,
    value_type varchar(16) NOT NULL,
    config_value jsonb NOT NULL,
    description varchar(500),
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (config_key),
    FOREIGN KEY (group_id) REFERENCES sys_config_group(id),
    CHECK (config_key ~ '^[a-z][a-z0-9_.-]*$' AND btrim(name) <> ''),
    CHECK (value_type IN ('string','number','boolean') AND jsonb_typeof(config_value) = value_type)
);
COMMENT ON TABLE sys_config IS '普通运行参数，只允许文本、数字或布尔单值';
COMMENT ON COLUMN sys_config.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_config.group_id IS '参数所属分组';
COMMENT ON COLUMN sys_config.config_key IS '全局唯一参数键，调整分组不改变键';
COMMENT ON COLUMN sys_config.name IS '参数名称';
COMMENT ON COLUMN sys_config.value_type IS '参数类型，字符串、数字或布尔';
COMMENT ON COLUMN sys_config.config_value IS '单个有类型的参数值，不接受对象和数组';
COMMENT ON COLUMN sys_config.description IS '用途、范围或单位说明';
COMMENT ON COLUMN sys_config.enabled IS '是否生效';
COMMENT ON COLUMN sys_config.created_at IS '创建时间';
COMMENT ON COLUMN sys_config.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_config.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_config.updated_by IS '最近修改人账号主键';
CREATE INDEX ON sys_config (group_id, enabled, id);

CREATE TABLE sys_file_category (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    description varchar(500),
    sort_order integer NOT NULL DEFAULT 0,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (code),
    CHECK (code ~ '^[a-z][a-z0-9_.-]*$'),
    CHECK (btrim(name) <> '')
);
COMMENT ON TABLE sys_file_category IS '文件用途分类，用于固件、头像和故障图片等';
COMMENT ON COLUMN sys_file_category.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_file_category.code IS '稳定业务编码';
COMMENT ON COLUMN sys_file_category.name IS '展示名称';
COMMENT ON COLUMN sys_file_category.description IS '业务说明';
COMMENT ON COLUMN sys_file_category.sort_order IS '展示顺序，数值小的优先';
COMMENT ON COLUMN sys_file_category.enabled IS '是否启用';
COMMENT ON COLUMN sys_file_category.created_at IS '创建时间';
COMMENT ON COLUMN sys_file_category.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_file_category.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_file_category.updated_by IS '最近修改人账号主键';

CREATE TABLE sys_file (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    bucket varchar(63) NOT NULL,
    object_key text NOT NULL,
    original_name varchar(512) NOT NULL,
    size_bytes bigint NOT NULL,
    mime_type varchar(128) NOT NULL,
    sha256 varchar(64),
    status varchar(16) NOT NULL DEFAULT 'pending',
    uploaded_by bigint,
    created_at timestamptz NOT NULL DEFAULT now(),
    verified_at timestamptz,
    deleted_at timestamptz,
    UNIQUE (bucket, object_key),
    FOREIGN KEY (category_id) REFERENCES sys_file_category(id),
    CHECK (size_bytes >= 0 AND btrim(bucket) <> '' AND btrim(original_name) <> ''),
    CHECK (btrim(object_key) <> '' AND object_key !~ '(^/|://|[?])'),
    CHECK (sha256 ~ '^[a-f0-9]{64}$'),
    CHECK (status IN ('pending','ready','deleted')),
    CHECK ((status = 'deleted') = (deleted_at IS NOT NULL)),
    CHECK (status <> 'ready' OR (verified_at IS NOT NULL AND sha256 IS NOT NULL))
);
COMMENT ON TABLE sys_file IS 'SeaweedFS 私有桶文件元数据，不保存文件正文和签名链接';
COMMENT ON COLUMN sys_file.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_file.category_id IS '文件分类主键';
COMMENT ON COLUMN sys_file.bucket IS '私有桶名称';
COMMENT ON COLUMN sys_file.object_key IS '桶内对象键';
COMMENT ON COLUMN sys_file.original_name IS '上传时文件名称';
COMMENT ON COLUMN sys_file.size_bytes IS '文件大小，单位字节';
COMMENT ON COLUMN sys_file.mime_type IS '服务端核实的媒体类型';
COMMENT ON COLUMN sys_file.sha256 IS '文件内容校验摘要，小写十六进制';
COMMENT ON COLUMN sys_file.status IS '待核验、可用或已删除';
COMMENT ON COLUMN sys_file.uploaded_by IS '上传人账号主键，系统上传时可空';
COMMENT ON COLUMN sys_file.created_at IS '元数据登记时间';
COMMENT ON COLUMN sys_file.verified_at IS '对象核验完成时间';
COMMENT ON COLUMN sys_file.deleted_at IS '确认删除时间';
CREATE INDEX ON sys_file (category_id, status, created_at DESC, id);

-- 仅保存可查询的业务摘要，运行日志仍写本地文件。

CREATE TABLE sys_operation_log (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL,
    user_id bigint NOT NULL,
    action varchar(128) NOT NULL,
    resource_type varchar(64) NOT NULL,
    resource_id bigint,
    device_id bigint,
    changed_fields text[],
    summary varchar(500),
    request_id varchar(128),
    result varchar(16) NOT NULL,
    reason_code varchar(100),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    CHECK (client IN ('web','mini')),
    CHECK (result IN ('success','failure','denied')),
    CHECK (expires_at > occurred_at)
);
COMMENT ON TABLE sys_operation_log IS '后台与小程序操作审计，按操作人或设备追溯';
COMMENT ON COLUMN sys_operation_log.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_operation_log.client IS '操作入口';
COMMENT ON COLUMN sys_operation_log.user_id IS '身份服务的操作者主键';
COMMENT ON COLUMN sys_operation_log.action IS '业务动作编码';
COMMENT ON COLUMN sys_operation_log.resource_type IS '被操作的资源类型';
COMMENT ON COLUMN sys_operation_log.resource_id IS '资源主键，批量操作或创建失败时可空';
COMMENT ON COLUMN sys_operation_log.device_id IS '涉及的设备主键，非设备操作留空';
COMMENT ON COLUMN sys_operation_log.changed_fields IS '发生变化的字段名称，不含敏感字段值';
COMMENT ON COLUMN sys_operation_log.summary IS '脱敏后的操作差异摘要';
COMMENT ON COLUMN sys_operation_log.request_id IS '请求关联号，不保存访问令牌';
COMMENT ON COLUMN sys_operation_log.result IS '成功、失败或拒绝';
COMMENT ON COLUMN sys_operation_log.reason_code IS '失败或拒绝原因编码';
COMMENT ON COLUMN sys_operation_log.occurred_at IS '业务发生时间';
COMMENT ON COLUMN sys_operation_log.expires_at IS '最早允许清理时间，空值不自动清理';
CREATE INDEX ON sys_operation_log (user_id, occurred_at DESC);
CREATE INDEX ON sys_operation_log (device_id, occurred_at DESC) WHERE device_id IS NOT NULL;
CREATE INDEX ON sys_operation_log (expires_at, id) WHERE expires_at IS NOT NULL;

CREATE TABLE sys_login_log (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL,
    user_id bigint,
    account_hint varchar(100),
    source_network cidr,
    request_id varchar(128),
    result varchar(16) NOT NULL,
    reason_code varchar(100),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    CHECK (client IN ('web','mini')),
    CHECK (result IN ('success','failure','denied')),
    CHECK (expires_at > occurred_at),
    CHECK (result <> 'success' OR user_id IS NOT NULL)
);
COMMENT ON TABLE sys_login_log IS '后台与小程序认证结果，不保存口令、验证码或令牌';
COMMENT ON COLUMN sys_login_log.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_login_log.client IS '登录入口';
COMMENT ON COLUMN sys_login_log.user_id IS '已识别的用户主键，身份未知时为空';
COMMENT ON COLUMN sys_login_log.account_hint IS '脱敏登录标识';
COMMENT ON COLUMN sys_login_log.source_network IS '脱敏后的来源网段';
COMMENT ON COLUMN sys_login_log.request_id IS '请求关联号，不保存访问令牌';
COMMENT ON COLUMN sys_login_log.result IS '成功、失败或拒绝';
COMMENT ON COLUMN sys_login_log.reason_code IS '失败或拒绝原因编码';
COMMENT ON COLUMN sys_login_log.occurred_at IS '业务发生时间';
COMMENT ON COLUMN sys_login_log.expires_at IS '最早允许清理时间，空值不自动清理';
CREATE INDEX ON sys_login_log (user_id, occurred_at DESC);
CREATE INDEX ON sys_login_log (expires_at, id) WHERE expires_at IS NOT NULL;

CREATE TABLE sys_job (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    handler_key varchar(128) NOT NULL,
    cron_expr varchar(128) NOT NULL,
    timezone varchar(64) NOT NULL DEFAULT 'Asia/Shanghai',
    enabled boolean NOT NULL DEFAULT false,
    timeout_seconds integer NOT NULL DEFAULT 300,
    max_retries integer NOT NULL DEFAULT 0,
    retry_delay_seconds integer NOT NULL DEFAULT 60,
    overlap_policy varchar(16) NOT NULL DEFAULT 'skip',
    next_run_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (code),
    CHECK (code ~ '^[a-z][a-z0-9_.-]*$'),
    CHECK (btrim(name) <> ''),
    CHECK (handler_key ~ '^[a-z][a-z0-9_.-]*$'),
    CHECK (cron_expr ~ '^[0-9*/,-]+( [0-9*/,-]+){4}$'),
    CHECK (btrim(timezone) <> ''),
    CHECK (timeout_seconds > 0 AND max_retries >= 0 AND retry_delay_seconds > 0),
    CHECK (overlap_policy IN ('skip','queue'))
);
COMMENT ON TABLE sys_job IS '预注册定时任务定义，默认停用';
COMMENT ON COLUMN sys_job.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_job.code IS '唯一任务编码';
COMMENT ON COLUMN sys_job.name IS '任务名称';
COMMENT ON COLUMN sys_job.handler_key IS '服务端已注册的处理器标识';
COMMENT ON COLUMN sys_job.cron_expr IS '五段式调度表达式，最小单位分钟';
COMMENT ON COLUMN sys_job.timezone IS '执行时区名称';
COMMENT ON COLUMN sys_job.enabled IS '是否允许自动触发';
COMMENT ON COLUMN sys_job.timeout_seconds IS '单次执行超时秒数';
COMMENT ON COLUMN sys_job.max_retries IS '首次失败后的最大额外重试次数';
COMMENT ON COLUMN sys_job.retry_delay_seconds IS '重试等待秒数';
COMMENT ON COLUMN sys_job.overlap_policy IS '重叠触发时跳过或排队';
COMMENT ON COLUMN sys_job.next_run_at IS '下次预计触发时间';
COMMENT ON COLUMN sys_job.created_at IS '创建时间';
COMMENT ON COLUMN sys_job.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_job.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_job.updated_by IS '最近修改人账号主键';
CREATE INDEX ON sys_job (next_run_at, id) WHERE enabled;

CREATE TABLE sys_job_log (
    id bigint PRIMARY KEY,
    job_id bigint NOT NULL,
    run_key varchar(128) NOT NULL,
    attempt integer NOT NULL DEFAULT 1,
    trigger_type varchar(16) NOT NULL DEFAULT 'scheduled',
    scheduled_at timestamptz NOT NULL DEFAULT now(),
    status varchar(16) NOT NULL,
    started_at timestamptz,
    finished_at timestamptz,
    summary varchar(500),
    expires_at timestamptz,
    FOREIGN KEY (job_id) REFERENCES sys_job(id),
    UNIQUE (job_id, run_key, attempt),
    CHECK (attempt >= 1 AND btrim(run_key) <> ''),
    CHECK (trigger_type IN ('scheduled','manual')),
    CHECK (finished_at >= started_at),
    CHECK (expires_at IS NULL OR (finished_at IS NOT NULL AND expires_at > finished_at)),
    CHECK (
        (status='queued' AND started_at IS NULL AND finished_at IS NULL) OR
        (status='running' AND started_at IS NOT NULL AND finished_at IS NULL) OR
        (status='skipped' AND started_at IS NULL AND finished_at IS NOT NULL) OR
        (status IN ('success','failed','timeout') AND started_at IS NOT NULL AND finished_at IS NOT NULL)
    )
);
COMMENT ON TABLE sys_job_log IS '定时任务执行记录，每次尝试独立留痕';
COMMENT ON COLUMN sys_job_log.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_job_log.job_id IS '定时任务主键';
COMMENT ON COLUMN sys_job_log.run_key IS '同一触发的稳定标识，重试时保持不变';
COMMENT ON COLUMN sys_job_log.attempt IS '尝试序号，从一开始';
COMMENT ON COLUMN sys_job_log.trigger_type IS '计划或手动触发';
COMMENT ON COLUMN sys_job_log.scheduled_at IS '本次计划触发时间';
COMMENT ON COLUMN sys_job_log.status IS '执行状态，排队、运行、成功、失败、超时或跳过';
COMMENT ON COLUMN sys_job_log.started_at IS '实际开始时间，未执行时为空';
COMMENT ON COLUMN sys_job_log.finished_at IS '结束时间，未结束时为空';
COMMENT ON COLUMN sys_job_log.summary IS '脱敏结果或错误摘要';
COMMENT ON COLUMN sys_job_log.expires_at IS '最早允许清理时间，任务结束后设置';
CREATE UNIQUE INDEX ON sys_job_log (job_id) WHERE status='running';
CREATE INDEX ON sys_job_log (job_id, scheduled_at DESC);
CREATE INDEX ON sys_job_log (expires_at, id) WHERE expires_at IS NOT NULL;

CREATE TABLE sys_notice (
    id bigint PRIMARY KEY,
    title varchar(200) NOT NULL,
    content text NOT NULL,
    audience varchar(16) NOT NULL,
    status varchar(16) NOT NULL DEFAULT 'draft',
    published_at timestamptz,
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    CHECK (btrim(title) <> '' AND btrim(content) <> ''),
    CHECK (audience IN ('web','mini','all')),
    CHECK (status IN ('draft','published','withdrawn')),
    CHECK ((status = 'draft') = (published_at IS NULL)),
    CHECK (expires_at > published_at)
);
COMMENT ON TABLE sys_notice IS '站内通知与公告，按入口发布';
COMMENT ON COLUMN sys_notice.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_notice.title IS '公告标题';
COMMENT ON COLUMN sys_notice.content IS '公告纯文本正文';
COMMENT ON COLUMN sys_notice.audience IS '展示范围，后台、小程序或两端';
COMMENT ON COLUMN sys_notice.status IS '草稿、已发布或已撤回';
COMMENT ON COLUMN sys_notice.published_at IS '发布时间，可设置为未来时间';
COMMENT ON COLUMN sys_notice.expires_at IS '停止展示时间，空值表示持续展示';
COMMENT ON COLUMN sys_notice.created_at IS '创建时间';
COMMENT ON COLUMN sys_notice.created_by IS '创建人账号主键，系统初始化可空';
COMMENT ON COLUMN sys_notice.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_notice.updated_by IS '最近修改人账号主键';
CREATE INDEX ON sys_notice (audience, published_at DESC, id) WHERE status='published';

CREATE TABLE sys_notice_read (
    id bigint PRIMARY KEY,
    notice_id bigint NOT NULL,
    client varchar(16) NOT NULL,
    user_id bigint NOT NULL,
    read_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    FOREIGN KEY (notice_id) REFERENCES sys_notice(id),
    UNIQUE (notice_id, client, user_id),
    CHECK (client IN ('web','mini'))
);
COMMENT ON TABLE sys_notice_read IS '公告首次已读记录，未读状态由可见公告减去已读记录得到';
COMMENT ON COLUMN sys_notice_read.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_notice_read.notice_id IS '公告主键';
COMMENT ON COLUMN sys_notice_read.client IS '阅读入口';
COMMENT ON COLUMN sys_notice_read.user_id IS '身份服务的阅读账号主键';
COMMENT ON COLUMN sys_notice_read.read_at IS '首次阅读时间';
CREATE INDEX ON sys_notice_read (client, user_id, notice_id);

-- 按数据库当前时间核对公告可见性，锁定公告避免撤回和已读登记交错。
CREATE FUNCTION check_notice_read() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, platform, pg_temp AS $guard$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        RAISE EXCEPTION '首次阅读记录不可改写' USING ERRCODE='23514';
    END IF;
    NEW.read_at := statement_timestamp();
    PERFORM id FROM platform.sys_notice
        WHERE id = NEW.notice_id AND status='published'
          AND audience IN ('all', NEW.client) AND published_at <= NEW.read_at
          AND (expires_at IS NULL OR expires_at > NEW.read_at)
        FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION '当前入口不可阅读该公告' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$guard$;
COMMENT ON FUNCTION check_notice_read() IS '检查公告的展示入口和有效时间，保护首次已读记录';
CREATE TRIGGER verify_notice_read BEFORE INSERT OR UPDATE ON sys_notice_read
FOR EACH ROW EXECUTE FUNCTION check_notice_read();
