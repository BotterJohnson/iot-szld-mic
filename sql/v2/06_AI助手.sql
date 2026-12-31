-- 在本地 v2 库的外层事务中按文件编号执行。
CREATE SCHEMA assistant;
COMMENT ON SCHEMA assistant IS 'AI助手';
SET LOCAL search_path = assistant, pg_catalog;

CREATE TABLE conversation (
    id bigint PRIMARY KEY,
    user_id bigint NOT NULL,
    device_id bigint,
    title text check(btrim(title)<>''),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON conversation (user_id,created_at);
COMMENT ON TABLE conversation IS '用户私有只读分析会话';
COMMENT ON COLUMN conversation.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN conversation.user_id IS '所属后台用户';
COMMENT ON COLUMN conversation.device_id IS '单机入口设备';
COMMENT ON COLUMN conversation.title IS '会话标题';
COMMENT ON COLUMN conversation.expires_at IS '可清理时间';
COMMENT ON COLUMN conversation.created_at IS '记录创建时间';

CREATE TABLE message (
    id bigint PRIMARY KEY,
    conversation_id bigint NOT NULL references conversation,
    sequence_no int NOT NULL check(sequence_no>0),
    role text NOT NULL check(role in ('user','assistant')) check(btrim(role)<>''),
    content text NOT NULL check(btrim(content)<>''),
    model_id bigint,
    source_summary text check(btrim(source_summary)<>''),
    missing_data text check(btrim(missing_data)<>''),
    range_start timestamptz,
    range_end timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(conversation_id,sequence_no),
    check((range_start is null)=(range_end is null) and range_end>range_start)
);
COMMENT ON TABLE message IS '会话消息及分析依据';
COMMENT ON COLUMN message.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN message.conversation_id IS '会话';
COMMENT ON COLUMN message.sequence_no IS '消息顺序';
COMMENT ON COLUMN message.role IS '消息角色';
COMMENT ON COLUMN message.content IS '脱敏后的文本';
COMMENT ON COLUMN message.model_id IS '使用的模型标识';
COMMENT ON COLUMN message.source_summary IS '数据来源和可核对记录摘要';
COMMENT ON COLUMN message.missing_data IS '数据缺口';
COMMENT ON COLUMN message.range_start IS '查询起点';
COMMENT ON COLUMN message.range_end IS '查询终点';
COMMENT ON COLUMN message.created_at IS '记录创建时间';

CREATE TABLE report (
    id bigint PRIMARY KEY,
    user_id bigint NOT NULL,
    kind text NOT NULL check(kind in ('daily','device','communication','ota','trend')) check(btrim(kind)<>''),
    device_id bigint,
    range_start timestamptz NOT NULL,
    range_end timestamptz NOT NULL check(range_end>range_start),
    content text NOT NULL check(btrim(content)<>''),
    source_summary text NOT NULL check(btrim(source_summary)<>''),
    missing_data text check(btrim(missing_data)<>''),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON report (user_id,kind,range_start);
COMMENT ON TABLE report IS '按用户权限生成的设备分析报告';
COMMENT ON COLUMN report.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN report.user_id IS '所属用户';
COMMENT ON COLUMN report.kind IS '报告类型';
COMMENT ON COLUMN report.device_id IS '单机分析对象';
COMMENT ON COLUMN report.range_start IS '统计起点';
COMMENT ON COLUMN report.range_end IS '统计终点';
COMMENT ON COLUMN report.content IS '报告正文';
COMMENT ON COLUMN report.source_summary IS '数据来源与复查依据';
COMMENT ON COLUMN report.missing_data IS '缺失数据说明';
COMMENT ON COLUMN report.expires_at IS '可清理时间';
COMMENT ON COLUMN report.created_at IS '记录创建时间';

CREATE TABLE knowledge_document (
    id bigint PRIMARY KEY,
    file_id bigint NOT NULL unique,
    title text NOT NULL check(btrim(title)<>''),
    version text NOT NULL check(btrim(version)<>''),
    enabled boolean NOT NULL default false,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(title,version)
);
COMMENT ON TABLE knowledge_document IS '只读知识库文档版本';
COMMENT ON COLUMN knowledge_document.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN knowledge_document.file_id IS '文档文件标识';
COMMENT ON COLUMN knowledge_document.title IS '文档标题';
COMMENT ON COLUMN knowledge_document.version IS '资料版本';
COMMENT ON COLUMN knowledge_document.enabled IS '允许检索';
COMMENT ON COLUMN knowledge_document.created_at IS '记录创建时间';

CREATE TABLE knowledge_chunk (
    id bigint PRIMARY KEY,
    document_id bigint NOT NULL references knowledge_document,
    sequence_no int NOT NULL check(sequence_no>0),
    content text NOT NULL check(btrim(content)<>''),
    embedding_model text check(btrim(embedding_model)<>''),
    embedding public.vector,
    created_at timestamptz NOT NULL DEFAULT now(),
    unique(document_id,sequence_no),
    check((embedding is null)=(embedding_model is null))
);
COMMENT ON TABLE knowledge_chunk IS '文档分段及可选向量';
COMMENT ON COLUMN knowledge_chunk.id IS '独立主键，由应用生成雪花ID';
COMMENT ON COLUMN knowledge_chunk.document_id IS '来源文档';
COMMENT ON COLUMN knowledge_chunk.sequence_no IS '段落顺序';
COMMENT ON COLUMN knowledge_chunk.content IS '脱敏段落';
COMMENT ON COLUMN knowledge_chunk.embedding_model IS '向量模型标识';
COMMENT ON COLUMN knowledge_chunk.embedding IS '段落向量';
COMMENT ON COLUMN knowledge_chunk.created_at IS '记录创建时间';
