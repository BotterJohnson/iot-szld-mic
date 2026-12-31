-- 在本地 v2 库的外层事务中按文件编号执行。
SET LOCAL search_path = integration, pg_catalog;

CREATE TABLE service_category (
    id bigint PRIMARY KEY,
    code text NOT NULL unique check(btrim(code)<>''),
    name text NOT NULL check(btrim(name)<>''),
    created_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE service_category IS '外部服务分类';
COMMENT ON COLUMN service_category.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN service_category.code IS '分类编码';
COMMENT ON COLUMN service_category.name IS '分类名称';
COMMENT ON COLUMN service_category.created_at IS '记录创建时间';

CREATE TABLE provider (
    id bigint PRIMARY KEY,
    code text NOT NULL unique check(btrim(code)<>''),
    name text NOT NULL check(btrim(name)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE provider IS '外部服务厂商';
COMMENT ON COLUMN provider.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN provider.code IS '厂商编码';
COMMENT ON COLUMN provider.name IS '厂商名称';
COMMENT ON COLUMN provider.enabled IS '是否启用';
COMMENT ON COLUMN provider.created_at IS '记录创建时间';
COMMENT ON COLUMN provider.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE credential (
    id bigint PRIMARY KEY,
    provider_id bigint NOT NULL references provider,
    category_id bigint NOT NULL references service_category,
    name text NOT NULL check(btrim(name)<>''),
    purpose text NOT NULL check(purpose in ('map','model','voice','other')) check(btrim(purpose)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    unique(provider_id,category_id,name),
    unique(id,purpose)
);
COMMENT ON TABLE credential IS '厂商凭证组';
COMMENT ON COLUMN credential.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN credential.provider_id IS '厂商';
COMMENT ON COLUMN credential.category_id IS '服务类别';
COMMENT ON COLUMN credential.name IS '凭证组名称';
COMMENT ON COLUMN credential.purpose IS '用途';
COMMENT ON COLUMN credential.enabled IS '是否启用';
COMMENT ON COLUMN credential.created_at IS '记录创建时间';
COMMENT ON COLUMN credential.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE credential_item (
    id bigint PRIMARY KEY,
    credential_id bigint NOT NULL references credential,
    field_key text NOT NULL check(btrim(field_key)<>''),
    secret_ref text NOT NULL check(btrim(secret_ref)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(credential_id,field_key)
);
COMMENT ON TABLE credential_item IS '凭证字段，仅存服务端密钥引用';
COMMENT ON COLUMN credential_item.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN credential_item.credential_id IS '凭证组';
COMMENT ON COLUMN credential_item.field_key IS '厂商要求的字段名';
COMMENT ON COLUMN credential_item.secret_ref IS '部署环境内的密钥引用名';
COMMENT ON COLUMN credential_item.created_at IS '记录创建时间';

CREATE TABLE model_config (
    id bigint PRIMARY KEY,
    credential_id bigint NOT NULL,
    purpose text NOT NULL default 'model' check(purpose='model') check(btrim(purpose)<>''),
    model_name text NOT NULL check(btrim(model_name)<>''),
    temperature numeric(5,3) check(temperature>=0),
    max_tokens int check(max_tokens>0),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    foreign key(credential_id,purpose) references credential(id,purpose),
    unique(credential_id,model_name)
);
COMMENT ON TABLE model_config IS '模型配置';
COMMENT ON COLUMN model_config.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN model_config.credential_id IS '模型凭证组';
COMMENT ON COLUMN model_config.purpose IS '凭证用途';
COMMENT ON COLUMN model_config.model_name IS '模型标识';
COMMENT ON COLUMN model_config.temperature IS '采样温度';
COMMENT ON COLUMN model_config.max_tokens IS '输出令牌上限';
COMMENT ON COLUMN model_config.enabled IS '是否启用';
COMMENT ON COLUMN model_config.created_at IS '记录创建时间';
COMMENT ON COLUMN model_config.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE voice_capability (
    id bigint PRIMARY KEY,
    credential_id bigint NOT NULL,
    purpose text NOT NULL default 'voice' check(purpose='voice') check(btrim(purpose)<>''),
    code text NOT NULL check(btrim(code)<>''),
    voice_name text check(btrim(voice_name)<>''),
    refresh_seconds int NOT NULL check(refresh_seconds>0),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    foreign key(credential_id,purpose) references credential(id,purpose),
    unique(credential_id,code)
);
COMMENT ON TABLE voice_capability IS '语音能力与刷新策略';
COMMENT ON COLUMN voice_capability.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN voice_capability.credential_id IS '语音凭证组';
COMMENT ON COLUMN voice_capability.purpose IS '凭证用途';
COMMENT ON COLUMN voice_capability.code IS '语音能力编码';
COMMENT ON COLUMN voice_capability.voice_name IS '发音人或语种';
COMMENT ON COLUMN voice_capability.refresh_seconds IS '刷新周期秒数';
COMMENT ON COLUMN voice_capability.enabled IS '是否启用';
COMMENT ON COLUMN voice_capability.created_at IS '记录创建时间';
COMMENT ON COLUMN voice_capability.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE delivery_policy (
    id bigint PRIMARY KEY,
    app_code text NOT NULL unique check(btrim(app_code)<>''),
    min_version text NOT NULL check(btrim(min_version)<>''),
    model_id bigint references model_config,
    voice_id bigint references voice_capability,
    allow_switch boolean NOT NULL default false,
    encryption_profile text NOT NULL check(btrim(encryption_profile)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    check(not enabled or model_id is not null or voice_id is not null)
);
COMMENT ON TABLE delivery_policy IS '应用配置下发策略';
COMMENT ON COLUMN delivery_policy.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN delivery_policy.app_code IS '应用编码';
COMMENT ON COLUMN delivery_policy.min_version IS '最低客户端版本';
COMMENT ON COLUMN delivery_policy.model_id IS '当前模型';
COMMENT ON COLUMN delivery_policy.voice_id IS '语音能力';
COMMENT ON COLUMN delivery_policy.allow_switch IS '允许切换模型';
COMMENT ON COLUMN delivery_policy.encryption_profile IS '加密策略名称';
COMMENT ON COLUMN delivery_policy.enabled IS '开放下发';
COMMENT ON COLUMN delivery_policy.created_at IS '记录创建时间';
COMMENT ON COLUMN delivery_policy.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE delivery_log (
    id bigint PRIMARY KEY,
    request_id text NOT NULL unique check(btrim(request_id)<>''),
    policy_id bigint references delivery_policy,
    device_id bigint,
    app_version text check(btrim(app_version)<>''),
    result text NOT NULL check(result in ('success','denied','failed')) check(btrim(result)<>''),
    reason_code text check(btrim(reason_code)<>''),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON delivery_log (device_id,created_at);
CREATE INDEX ON delivery_log (expires_at);
COMMENT ON TABLE delivery_log IS '应用配置下发接口请求摘要';
COMMENT ON COLUMN delivery_log.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN delivery_log.request_id IS '请求流水号';
COMMENT ON COLUMN delivery_log.policy_id IS '匹配策略';
COMMENT ON COLUMN delivery_log.device_id IS '设备';
COMMENT ON COLUMN delivery_log.app_version IS '应用版本';
COMMENT ON COLUMN delivery_log.result IS '下发结果';
COMMENT ON COLUMN delivery_log.reason_code IS '原因编码';
COMMENT ON COLUMN delivery_log.expires_at IS '可清理时间';
COMMENT ON COLUMN delivery_log.created_at IS '记录创建时间';

CREATE TABLE api_client (
    id bigint PRIMARY KEY,
    code text NOT NULL unique check(btrim(code)<>''),
    name text NOT NULL check(btrim(name)<>''),
    secret_ref text NOT NULL unique check(btrim(secret_ref)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE api_client IS '第三方调用方';
COMMENT ON COLUMN api_client.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN api_client.code IS '调用方编码';
COMMENT ON COLUMN api_client.name IS '调用方名称';
COMMENT ON COLUMN api_client.secret_ref IS '服务端认证材料引用名';
COMMENT ON COLUMN api_client.enabled IS '是否开放';
COMMENT ON COLUMN api_client.created_at IS '记录创建时间';
COMMENT ON COLUMN api_client.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE endpoint (
    id bigint PRIMARY KEY,
    operation_id text NOT NULL check(btrim(operation_id)<>''),
    method text NOT NULL check(method in ('GET','POST','PUT','DELETE','PATCH')) check(btrim(method)<>''),
    path text NOT NULL check(left(path,1)='/') check(btrim(path)<>''),
    version text NOT NULL check(btrim(version)<>''),
    audience text NOT NULL check(audience in ('apk','third_party')) check(btrim(audience)<>''),
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(audience,version,method,path),
    unique(audience,version,operation_id),
    unique(id,audience)
);
COMMENT ON TABLE endpoint IS '版本化接口目录，操作标识关联Swagger';
COMMENT ON COLUMN endpoint.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN endpoint.operation_id IS '契约操作标识';
COMMENT ON COLUMN endpoint.method IS '请求方法';
COMMENT ON COLUMN endpoint.path IS '路由模板';
COMMENT ON COLUMN endpoint.version IS '契约版本';
COMMENT ON COLUMN endpoint.audience IS '调用对象';
COMMENT ON COLUMN endpoint.created_at IS '记录创建时间';

CREATE TABLE api_grant (
    id bigint PRIMARY KEY,
    client_id bigint NOT NULL references api_client,
    endpoint_id bigint NOT NULL,
    audience text NOT NULL default 'third_party' check(audience='third_party') check(btrim(audience)<>''),
    daily_limit int NOT NULL check(daily_limit>=0),
    enabled boolean NOT NULL default false,
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    foreign key(endpoint_id,audience) references endpoint(id,audience),
    unique(client_id,endpoint_id)
);
COMMENT ON TABLE api_grant IS '第三方接口授权及每日额度';
COMMENT ON COLUMN api_grant.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN api_grant.client_id IS '调用方';
COMMENT ON COLUMN api_grant.endpoint_id IS '接口';
COMMENT ON COLUMN api_grant.audience IS '授权对象';
COMMENT ON COLUMN api_grant.daily_limit IS '日请求上限，零禁止';
COMMENT ON COLUMN api_grant.enabled IS '是否生效';
COMMENT ON COLUMN api_grant.expires_at IS '授权失效时间';
COMMENT ON COLUMN api_grant.created_at IS '记录创建时间';
COMMENT ON COLUMN api_grant.updated_at IS '最后修改时间，由写入服务维护';

CREATE TABLE grant_device (
    id bigint PRIMARY KEY,
    grant_id bigint NOT NULL references api_grant,
    device_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(grant_id,device_id)
);
COMMENT ON TABLE grant_device IS '单项接口授权的设备白名单';
COMMENT ON COLUMN grant_device.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN grant_device.grant_id IS '授权';
COMMENT ON COLUMN grant_device.device_id IS '设备';
COMMENT ON COLUMN grant_device.created_at IS '记录创建时间';

CREATE TABLE call_log (
    id bigint PRIMARY KEY,
    request_id text NOT NULL unique check(btrim(request_id)<>''),
    client_id bigint references api_client,
    endpoint_id bigint NOT NULL references endpoint,
    device_id bigint,
    http_status int NOT NULL check(http_status between 100 and 599),
    duration_ms int NOT NULL check(duration_ms>=0),
    error_code text check(btrim(error_code)<>''),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON call_log (client_id,endpoint_id,created_at);
CREATE INDEX ON call_log (expires_at);
COMMENT ON TABLE call_log IS '接口访问摘要，不含配置下发明细';
COMMENT ON COLUMN call_log.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN call_log.request_id IS '请求流水号';
COMMENT ON COLUMN call_log.client_id IS '外部调用方';
COMMENT ON COLUMN call_log.endpoint_id IS '接口';
COMMENT ON COLUMN call_log.device_id IS '相关设备';
COMMENT ON COLUMN call_log.http_status IS '响应码';
COMMENT ON COLUMN call_log.duration_ms IS '耗时毫秒';
COMMENT ON COLUMN call_log.error_code IS '错误编码';
COMMENT ON COLUMN call_log.expires_at IS '可清理时间';
COMMENT ON COLUMN call_log.created_at IS '记录创建时间';
