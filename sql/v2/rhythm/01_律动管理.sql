-- 仅在空白 rhythm 模式的外层事务内执行。
SET LOCAL search_path = rhythm, pg_catalog;

CREATE TABLE release_version (
    id bigint PRIMARY KEY,
    version varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    status varchar(16) NOT NULL DEFAULT 'draft',
    is_default boolean NOT NULL DEFAULT false,
    published_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (version),
    CHECK (version ~ '^[0-9]+([.][0-9]+){1,3}$'),
    CHECK (status IN ('draft','published','disabled')),
    CHECK (NOT is_default OR status='published')
);
COMMENT ON TABLE release_version IS '律动数据发布版本，独立于设备固件';
COMMENT ON COLUMN release_version.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN release_version.version IS '客户端数据版本，二至四段数字';
COMMENT ON COLUMN release_version.name IS '发布名称';
COMMENT ON COLUMN release_version.status IS '草稿、已发布或已停用';
COMMENT ON COLUMN release_version.is_default IS '是否为默认回退版本';
COMMENT ON COLUMN release_version.published_at IS '首次发布时间，重新启用不改写';
COMMENT ON COLUMN release_version.created_at IS '创建时间';
COMMENT ON COLUMN release_version.updated_at IS '最近修改时间，写入方维护';
CREATE UNIQUE INDEX ON release_version (is_default) WHERE is_default;

CREATE TABLE category (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    revision integer NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    icon text,
    frozen boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (code, revision),
    UNIQUE (id, code),
    CHECK (revision > 0)
);
COMMENT ON TABLE category IS '可由多个发布版本共用的分类修订';
COMMENT ON COLUMN category.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN category.code IS '稳定业务编码';
COMMENT ON COLUMN category.revision IS '同一分类的修订序号';
COMMENT ON COLUMN category.name IS '中文名称';
COMMENT ON COLUMN category.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN category.icon IS '图标文件引用';
COMMENT ON COLUMN category.frozen IS '首次发布后冻结分类及其下级内容';
COMMENT ON COLUMN category.created_at IS '创建时间';
COMMENT ON COLUMN category.updated_at IS '最近修改时间，写入方维护';

CREATE TABLE release_category (
    id bigint PRIMARY KEY,
    release_id bigint NOT NULL,
    category_id bigint NOT NULL,
    category_code varchar(64) NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (release_id, category_code),
    FOREIGN KEY (release_id) REFERENCES release_version(id),
    FOREIGN KEY (category_id, category_code) REFERENCES category(id, code)
);
COMMENT ON TABLE release_category IS '版本目录，同一版本同一分类只选一个修订';
COMMENT ON COLUMN release_category.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN release_category.release_id IS '发布版本主键';
COMMENT ON COLUMN release_category.category_id IS '分类修订主键';
COMMENT ON COLUMN release_category.category_code IS '对应的分类业务编码';
COMMENT ON COLUMN release_category.sort_order IS '同级展示顺序，值小优先';
CREATE INDEX ON release_category (category_id);

CREATE TABLE mode (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    icon text,
    background text,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (category_id, code),
    UNIQUE (category_id, id),
    FOREIGN KEY (category_id) REFERENCES category(id)
);
COMMENT ON TABLE mode IS '律动分类下的功能模式';
COMMENT ON COLUMN mode.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN mode.category_id IS '所属分类修订';
COMMENT ON COLUMN mode.code IS '稳定业务编码';
COMMENT ON COLUMN mode.name IS '中文名称';
COMMENT ON COLUMN mode.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN mode.icon IS '图标文件引用';
COMMENT ON COLUMN mode.background IS '背景图片引用';
COMMENT ON COLUMN mode.sort_order IS '同级展示顺序，值小优先';
COMMENT ON COLUMN mode.created_at IS '创建时间';
COMMENT ON COLUMN mode.updated_at IS '最近修改时间，写入方维护';

CREATE TABLE level (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    mode_id bigint NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    static_rate integer NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (mode_id, code),
    UNIQUE (category_id, id),
    FOREIGN KEY (category_id, mode_id) REFERENCES mode(category_id, id),
    CHECK (static_rate > 0)
);
COMMENT ON TABLE level IS '功能模式下的可选档位';
COMMENT ON COLUMN level.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN level.category_id IS '所属分类修订';
COMMENT ON COLUMN level.mode_id IS '所属功能模式';
COMMENT ON COLUMN level.code IS '稳定业务编码';
COMMENT ON COLUMN level.name IS '中文名称';
COMMENT ON COLUMN level.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN level.static_rate IS '旧静态协议和客户端使用的频率原值，不从变频段推测';
COMMENT ON COLUMN level.sort_order IS '同级展示顺序，值小优先';
COMMENT ON COLUMN level.created_at IS '创建时间';
COMMENT ON COLUMN level.updated_at IS '最近修改时间，写入方维护';

CREATE TABLE segment (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    level_id bigint NOT NULL,
    position smallint NOT NULL,
    rate_tenths smallint NOT NULL,
    duration_minutes smallint NOT NULL,
    UNIQUE (level_id, position),
    FOREIGN KEY (category_id, level_id) REFERENCES level(category_id, id),
    CHECK (position BETWEEN 1 AND 64),
    CHECK (rate_tenths BETWEEN 10 AND 80),
    CHECK (duration_minutes BETWEEN 1 AND 255)
);
COMMENT ON TABLE segment IS '档位执行阶段，固定频率只需一段';
COMMENT ON COLUMN segment.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN segment.category_id IS '所属分类修订';
COMMENT ON COLUMN segment.level_id IS '所属档位';
COMMENT ON COLUMN segment.position IS '执行顺序，从一开始连续编号';
COMMENT ON COLUMN segment.rate_tenths IS '以零点一赫兹为单位的频率值';
COMMENT ON COLUMN segment.duration_minutes IS '本段时长，单位分钟';

CREATE TABLE mode_model (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    mode_id bigint NOT NULL,
    model_id bigint NOT NULL,
    UNIQUE (mode_id, model_id),
    FOREIGN KEY (category_id, mode_id) REFERENCES mode(category_id, id)
);
COMMENT ON TABLE mode_model IS '模式允许的设备型号，未配置表示不限定型号';
COMMENT ON COLUMN mode_model.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN mode_model.category_id IS '所属分类修订';
COMMENT ON COLUMN mode_model.mode_id IS '功能模式主键';
COMMENT ON COLUMN mode_model.model_id IS '设备服务的型号主键';

CREATE TABLE mode_capability (
    id bigint PRIMARY KEY,
    category_id bigint NOT NULL,
    mode_id bigint NOT NULL,
    capability_code varchar(64) NOT NULL,
    UNIQUE (mode_id, capability_code),
    FOREIGN KEY (category_id, mode_id) REFERENCES mode(category_id, id)
);
COMMENT ON TABLE mode_capability IS '模式运行所需能力，多项必须全部满足';
COMMENT ON COLUMN mode_capability.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN mode_capability.category_id IS '所属分类修订';
COMMENT ON COLUMN mode_capability.mode_id IS '功能模式主键';
COMMENT ON COLUMN mode_capability.capability_code IS '设备服务的稳定能力编码';

CREATE TABLE device_mode (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    icon text,
    animation text,
    color text,
    enabled boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    protocol_value integer NOT NULL,
    rate integer NOT NULL,
    duration_minutes integer NOT NULL,
    UNIQUE (code),
    CHECK (duration_minutes > 0)
);
COMMENT ON TABLE device_mode IS '旧客户端独立设备模式目录';
COMMENT ON COLUMN device_mode.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN device_mode.code IS '稳定业务编码';
COMMENT ON COLUMN device_mode.name IS '中文名称';
COMMENT ON COLUMN device_mode.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN device_mode.icon IS '图标文件引用';
COMMENT ON COLUMN device_mode.animation IS '动画文件引用';
COMMENT ON COLUMN device_mode.color IS '展示颜色';
COMMENT ON COLUMN device_mode.enabled IS '是否可供客户端选择';
COMMENT ON COLUMN device_mode.sort_order IS '同级展示顺序，值小优先';
COMMENT ON COLUMN device_mode.created_at IS '创建时间';
COMMENT ON COLUMN device_mode.updated_at IS '最近修改时间，写入方维护';
COMMENT ON COLUMN device_mode.protocol_value IS '设备协议模式值，不是档位主键';
COMMENT ON COLUMN device_mode.rate IS '旧接口频率原值';
COMMENT ON COLUMN device_mode.duration_minutes IS '模式持续分钟数';
CREATE INDEX ON device_mode (protocol_value);

CREATE TABLE prescription_group (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    icon text,
    animation text,
    color text,
    enabled boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    rate integer,
    UNIQUE (code)
);
COMMENT ON TABLE prescription_group IS '旧客户端一级处方分类';
COMMENT ON COLUMN prescription_group.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN prescription_group.code IS '稳定业务编码';
COMMENT ON COLUMN prescription_group.name IS '中文名称';
COMMENT ON COLUMN prescription_group.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN prescription_group.icon IS '图标文件引用';
COMMENT ON COLUMN prescription_group.animation IS '动画文件引用';
COMMENT ON COLUMN prescription_group.color IS '展示颜色';
COMMENT ON COLUMN prescription_group.enabled IS '是否可供客户端选择';
COMMENT ON COLUMN prescription_group.sort_order IS '同级展示顺序，值小优先';
COMMENT ON COLUMN prescription_group.created_at IS '创建时间';
COMMENT ON COLUMN prescription_group.updated_at IS '最近修改时间，写入方维护';
COMMENT ON COLUMN prescription_group.rate IS '一级列表的展示频率原值';

CREATE TABLE prescription (
    id bigint PRIMARY KEY,
    group_id bigint NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    name_en varchar(160),
    icon text,
    animation text,
    color text,
    enabled boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    protocol_value integer NOT NULL,
    rate integer NOT NULL,
    duration_minutes integer NOT NULL,
    UNIQUE (group_id, code),
    FOREIGN KEY (group_id) REFERENCES prescription_group(id),
    CHECK (duration_minutes > 0)
);
COMMENT ON TABLE prescription IS '旧客户端二级处方，独立于档位生成的指令';
COMMENT ON COLUMN prescription.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN prescription.group_id IS '一级处方分类主键';
COMMENT ON COLUMN prescription.code IS '稳定业务编码';
COMMENT ON COLUMN prescription.name IS '中文名称';
COMMENT ON COLUMN prescription.name_en IS '英文名称，缺失时显示中文';
COMMENT ON COLUMN prescription.icon IS '图标文件引用';
COMMENT ON COLUMN prescription.animation IS '动画文件引用';
COMMENT ON COLUMN prescription.color IS '展示颜色';
COMMENT ON COLUMN prescription.enabled IS '是否可供客户端选择';
COMMENT ON COLUMN prescription.sort_order IS '同级展示顺序，值小优先';
COMMENT ON COLUMN prescription.created_at IS '创建时间';
COMMENT ON COLUMN prescription.updated_at IS '最近修改时间，写入方维护';
COMMENT ON COLUMN prescription.protocol_value IS '原协议模式值';
COMMENT ON COLUMN prescription.rate IS '旧处方频率原值';
COMMENT ON COLUMN prescription.duration_minutes IS '处方持续分钟数';
