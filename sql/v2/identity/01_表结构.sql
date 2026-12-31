-- 设计验证脚本。要求外层事务和已存在的 identity 模式，不接入旧数据迁移器。
SET LOCAL search_path = identity, pg_catalog;

CREATE TABLE sys_user (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    username varchar(64),
    display_name varchar(100) NOT NULL,
    mobile varchar(20),
    password_hash text,
    mobile_verified_at timestamptz,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, id),
    CHECK (username IS NULL OR (username = btrim(username) AND username <> '')),
    CHECK (mobile IS NULL OR (mobile = btrim(mobile) AND mobile <> '')),
    CHECK ((client = 'web' AND username IS NOT NULL) OR (client = 'mini' AND mobile IS NOT NULL AND password_hash IS NULL))
);
CREATE UNIQUE INDEX ON sys_user (client, lower(username)) WHERE username IS NOT NULL;
CREATE UNIQUE INDEX ON sys_user (client, mobile) WHERE client = 'mini';
CREATE INDEX ON sys_user (client, enabled, id);
COMMENT ON TABLE sys_user IS '登录账号';
COMMENT ON COLUMN sys_user.id IS '独立主键';
COMMENT ON COLUMN sys_user.client IS '账号入口';
COMMENT ON COLUMN sys_user.username IS '登录名';
COMMENT ON COLUMN sys_user.display_name IS '显示名';
COMMENT ON COLUMN sys_user.mobile IS '手机号';
COMMENT ON COLUMN sys_user.password_hash IS '密码摘要';
COMMENT ON COLUMN sys_user.mobile_verified_at IS '最近一次手机号验证时间';
COMMENT ON COLUMN sys_user.enabled IS '是否启用';
COMMENT ON COLUMN sys_user.created_at IS '创建时间';
COMMENT ON COLUMN sys_user.created_by IS '创建操作者';
COMMENT ON COLUMN sys_user.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_user.updated_by IS '最近修改人';

CREATE TABLE sys_role (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    description text,
    device_scope varchar(16) NOT NULL DEFAULT 'none',
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, id),
    UNIQUE (client, code),
    CHECK (device_scope IN ('none','selected','all'))
);
COMMENT ON TABLE sys_role IS '角色';
COMMENT ON COLUMN sys_role.id IS '独立主键';
COMMENT ON COLUMN sys_role.client IS '账号入口';
COMMENT ON COLUMN sys_role.code IS '角色编码';
COMMENT ON COLUMN sys_role.name IS '角色名称';
COMMENT ON COLUMN sys_role.description IS '职责说明';
COMMENT ON COLUMN sys_role.device_scope IS '设备范围';
COMMENT ON COLUMN sys_role.enabled IS '是否启用';
COMMENT ON COLUMN sys_role.created_at IS '创建时间';
COMMENT ON COLUMN sys_role.created_by IS '创建操作者';
COMMENT ON COLUMN sys_role.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_role.updated_by IS '最近修改人';

CREATE TABLE sys_group (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    parent_id bigint,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, id),
    UNIQUE (client, code),
    CHECK (parent_id <> id),
    FOREIGN KEY (client, parent_id) REFERENCES sys_group(client, id)
);
CREATE INDEX ON sys_group (client, parent_id);
COMMENT ON TABLE sys_group IS '用户组';
COMMENT ON COLUMN sys_group.id IS '独立主键';
COMMENT ON COLUMN sys_group.client IS '账号入口';
COMMENT ON COLUMN sys_group.parent_id IS '上级组';
COMMENT ON COLUMN sys_group.code IS '组编码';
COMMENT ON COLUMN sys_group.name IS '组名';
COMMENT ON COLUMN sys_group.enabled IS '是否启用';
COMMENT ON COLUMN sys_group.created_at IS '创建时间';
COMMENT ON COLUMN sys_group.created_by IS '创建操作者';
COMMENT ON COLUMN sys_group.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_group.updated_by IS '最近修改人';

CREATE TABLE sys_permission (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    code varchar(128) NOT NULL,
    name varchar(100) NOT NULL,
    resource varchar(64) NOT NULL,
    action varchar(64) NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, id),
    UNIQUE (client, code),
    UNIQUE (client, resource, action),
    CHECK (code = resource || '.' || action AND resource <> '' AND action <> '')
);
COMMENT ON TABLE sys_permission IS '操作权限';
COMMENT ON COLUMN sys_permission.id IS '独立主键';
COMMENT ON COLUMN sys_permission.client IS '账号入口';
COMMENT ON COLUMN sys_permission.code IS '权限标识';
COMMENT ON COLUMN sys_permission.name IS '权限名称';
COMMENT ON COLUMN sys_permission.resource IS '资源';
COMMENT ON COLUMN sys_permission.action IS '动作';
COMMENT ON COLUMN sys_permission.enabled IS '是否启用';
COMMENT ON COLUMN sys_permission.created_at IS '创建时间';
COMMENT ON COLUMN sys_permission.created_by IS '创建操作者';
COMMENT ON COLUMN sys_permission.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_permission.updated_by IS '最近修改人';

CREATE TABLE sys_menu (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    parent_id bigint,
    code varchar(64) NOT NULL,
    title varchar(100) NOT NULL,
    kind varchar(16) NOT NULL,
    route varchar(255),
    icon varchar(100),
    sort_order integer NOT NULL DEFAULT 0,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, id),
    UNIQUE (client, code),
    CHECK (parent_id <> id),
    FOREIGN KEY (client, parent_id) REFERENCES sys_menu(client, id),
    CHECK (kind = 'directory' OR (kind = 'page' AND nullif(btrim(route),'') IS NOT NULL))
);
CREATE INDEX ON sys_menu (client, parent_id, sort_order, id);
COMMENT ON TABLE sys_menu IS '菜单';
COMMENT ON COLUMN sys_menu.id IS '独立主键';
COMMENT ON COLUMN sys_menu.client IS '账号入口';
COMMENT ON COLUMN sys_menu.parent_id IS '上级菜单';
COMMENT ON COLUMN sys_menu.code IS '菜单编码';
COMMENT ON COLUMN sys_menu.title IS '标题';
COMMENT ON COLUMN sys_menu.kind IS '目录或页面';
COMMENT ON COLUMN sys_menu.route IS '页面路由';
COMMENT ON COLUMN sys_menu.icon IS '图标';
COMMENT ON COLUMN sys_menu.sort_order IS '展示顺序';
COMMENT ON COLUMN sys_menu.enabled IS '是否启用';
COMMENT ON COLUMN sys_menu.created_at IS '创建时间';
COMMENT ON COLUMN sys_menu.created_by IS '创建操作者';
COMMENT ON COLUMN sys_menu.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_menu.updated_by IS '最近修改人';

CREATE TABLE sys_user_role (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    user_id bigint NOT NULL,
    role_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, user_id, role_id),
    FOREIGN KEY (client, user_id) REFERENCES sys_user(client, id),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id)
);
CREATE INDEX ON sys_user_role (client, role_id, user_id);
COMMENT ON TABLE sys_user_role IS '登录账号与角色的关联';
COMMENT ON COLUMN sys_user_role.id IS '独立主键';
COMMENT ON COLUMN sys_user_role.client IS '账号入口';
COMMENT ON COLUMN sys_user_role.user_id IS '登录账号主键';
COMMENT ON COLUMN sys_user_role.role_id IS '角色主键';
COMMENT ON COLUMN sys_user_role.created_at IS '创建时间';
COMMENT ON COLUMN sys_user_role.created_by IS '创建操作者';

CREATE TABLE sys_user_group (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    user_id bigint NOT NULL,
    group_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, user_id, group_id),
    FOREIGN KEY (client, user_id) REFERENCES sys_user(client, id),
    FOREIGN KEY (client, group_id) REFERENCES sys_group(client, id)
);
CREATE INDEX ON sys_user_group (client, group_id, user_id);
COMMENT ON TABLE sys_user_group IS '登录账号与用户组的关联';
COMMENT ON COLUMN sys_user_group.id IS '独立主键';
COMMENT ON COLUMN sys_user_group.client IS '账号入口';
COMMENT ON COLUMN sys_user_group.user_id IS '登录账号主键';
COMMENT ON COLUMN sys_user_group.group_id IS '用户组主键';
COMMENT ON COLUMN sys_user_group.created_at IS '创建时间';
COMMENT ON COLUMN sys_user_group.created_by IS '创建操作者';

CREATE TABLE sys_group_role (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    group_id bigint NOT NULL,
    role_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, group_id, role_id),
    FOREIGN KEY (client, group_id) REFERENCES sys_group(client, id),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id)
);
CREATE INDEX ON sys_group_role (client, role_id, group_id);
COMMENT ON TABLE sys_group_role IS '用户组与角色的关联';
COMMENT ON COLUMN sys_group_role.id IS '独立主键';
COMMENT ON COLUMN sys_group_role.client IS '账号入口';
COMMENT ON COLUMN sys_group_role.group_id IS '用户组主键';
COMMENT ON COLUMN sys_group_role.role_id IS '角色主键';
COMMENT ON COLUMN sys_group_role.created_at IS '创建时间';
COMMENT ON COLUMN sys_group_role.created_by IS '创建操作者';

CREATE TABLE sys_role_permission (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    role_id bigint NOT NULL,
    permission_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, role_id, permission_id),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id),
    FOREIGN KEY (client, permission_id) REFERENCES sys_permission(client, id)
);
CREATE INDEX ON sys_role_permission (client, permission_id, role_id);
COMMENT ON TABLE sys_role_permission IS '角色与操作权限的关联';
COMMENT ON COLUMN sys_role_permission.id IS '独立主键';
COMMENT ON COLUMN sys_role_permission.client IS '账号入口';
COMMENT ON COLUMN sys_role_permission.role_id IS '角色主键';
COMMENT ON COLUMN sys_role_permission.permission_id IS '操作权限主键';
COMMENT ON COLUMN sys_role_permission.created_at IS '创建时间';
COMMENT ON COLUMN sys_role_permission.created_by IS '创建操作者';

CREATE TABLE sys_role_menu (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    role_id bigint NOT NULL,
    menu_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, role_id, menu_id),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id),
    FOREIGN KEY (client, menu_id) REFERENCES sys_menu(client, id)
);
CREATE INDEX ON sys_role_menu (client, menu_id, role_id);
COMMENT ON TABLE sys_role_menu IS '角色与菜单的关联';
COMMENT ON COLUMN sys_role_menu.id IS '独立主键';
COMMENT ON COLUMN sys_role_menu.client IS '账号入口';
COMMENT ON COLUMN sys_role_menu.role_id IS '角色主键';
COMMENT ON COLUMN sys_role_menu.menu_id IS '菜单主键';
COMMENT ON COLUMN sys_role_menu.created_at IS '创建时间';
COMMENT ON COLUMN sys_role_menu.created_by IS '创建操作者';

CREATE TABLE sys_menu_permission (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    menu_id bigint NOT NULL,
    permission_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, menu_id, permission_id),
    FOREIGN KEY (client, menu_id) REFERENCES sys_menu(client, id),
    FOREIGN KEY (client, permission_id) REFERENCES sys_permission(client, id)
);
CREATE INDEX ON sys_menu_permission (client, permission_id, menu_id);
COMMENT ON TABLE sys_menu_permission IS '菜单与操作权限的关联';
COMMENT ON COLUMN sys_menu_permission.id IS '独立主键';
COMMENT ON COLUMN sys_menu_permission.client IS '账号入口';
COMMENT ON COLUMN sys_menu_permission.menu_id IS '菜单主键';
COMMENT ON COLUMN sys_menu_permission.permission_id IS '操作权限主键';
COMMENT ON COLUMN sys_menu_permission.created_at IS '创建时间';
COMMENT ON COLUMN sys_menu_permission.created_by IS '创建操作者';

CREATE TABLE sys_role_device (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    role_id bigint NOT NULL,
    device_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    UNIQUE (client, role_id, device_id),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id)
);
CREATE INDEX ON sys_role_device (client, device_id, role_id);
COMMENT ON TABLE sys_role_device IS '角色与设备的关联';
COMMENT ON COLUMN sys_role_device.id IS '独立主键';
COMMENT ON COLUMN sys_role_device.client IS '账号入口';
COMMENT ON COLUMN sys_role_device.role_id IS '角色主键';
COMMENT ON COLUMN sys_role_device.device_id IS '设备主键';
COMMENT ON COLUMN sys_role_device.created_at IS '创建时间';
COMMENT ON COLUMN sys_role_device.created_by IS '创建操作者';

CREATE TABLE sys_role_field (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL CHECK (client IN ('web','mini')),
    role_id bigint NOT NULL,
    field_code varchar(64) NOT NULL,
    access_level varchar(16) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    UNIQUE (client, role_id, field_code),
    FOREIGN KEY (client, role_id) REFERENCES sys_role(client, id),
    CHECK (access_level IN ('read','write')),
    CHECK (client <> 'mini' OR access_level <> 'write' OR field_code IN ('name','is_wifi_config'))
);
COMMENT ON TABLE sys_role_field IS '角色对设备字段的读写范围';
COMMENT ON COLUMN sys_role_field.id IS '独立主键';
COMMENT ON COLUMN sys_role_field.client IS '账号入口';
COMMENT ON COLUMN sys_role_field.role_id IS '角色主键';
COMMENT ON COLUMN sys_role_field.field_code IS '设备字段编码';
COMMENT ON COLUMN sys_role_field.access_level IS '可读或可读写';
COMMENT ON COLUMN sys_role_field.created_at IS '创建时间';
COMMENT ON COLUMN sys_role_field.created_by IS '创建操作者';
COMMENT ON COLUMN sys_role_field.updated_at IS '最近更新时间';
COMMENT ON COLUMN sys_role_field.updated_by IS '最近修改人';
