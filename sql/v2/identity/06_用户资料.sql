-- 在外层事务中执行，保留现有账号与授权关系。
SET LOCAL search_path = identity, pg_catalog;

CREATE TABLE sys_user_profile (
    id bigint PRIMARY KEY,
    client varchar(16) NOT NULL,
    user_id bigint NOT NULL,
    real_name varchar(100),
    avatar_key text,
    email varchar(254),
    employee_no varchar(64),
    department_name varchar(128),
    job_title varchar(100),
    remark text,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by bigint,
    avatar_url text,
    UNIQUE (user_id),
    FOREIGN KEY (client, user_id) REFERENCES sys_user(client, id)
);
CREATE UNIQUE INDEX sys_user_profile_avatar_url_uq ON sys_user_profile (avatar_url) WHERE avatar_url IS NOT NULL;
COMMENT ON TABLE sys_user_profile IS '用户详情，每个入口账号最多拥有一份资料';
COMMENT ON COLUMN sys_user_profile.id IS '独立主键，由服务提供雪花ID或沿用历史ID';
COMMENT ON COLUMN sys_user_profile.client IS '所属入口，必须与账号一致';
COMMENT ON COLUMN sys_user_profile.user_id IS '关联用户主键';
COMMENT ON COLUMN sys_user_profile.real_name IS '真实姓名，按需采集';
COMMENT ON COLUMN sys_user_profile.avatar_key IS '头像文件对象键，不含临时签名';
COMMENT ON COLUMN sys_user_profile.email IS '联系邮箱，不作为登录凭证';
COMMENT ON COLUMN sys_user_profile.employee_no IS '工号，文本保留前导零';
COMMENT ON COLUMN sys_user_profile.department_name IS '部门显示名称，不参与权限判定';
COMMENT ON COLUMN sys_user_profile.job_title IS '职位名称，不自动授予角色';
COMMENT ON COLUMN sys_user_profile.remark IS '管理备注，限制查看';
COMMENT ON COLUMN sys_user_profile.created_at IS '创建时间';
COMMENT ON COLUMN sys_user_profile.created_by IS '初始化时可为空的创建人主键';
COMMENT ON COLUMN sys_user_profile.updated_at IS '最近修改时间，由服务更新';
COMMENT ON COLUMN sys_user_profile.updated_by IS '最近修改人主键';
COMMENT ON COLUMN sys_user_profile.avatar_url IS '后端生成的当前头像完整长期链接，历史头像或未上传时为空';
