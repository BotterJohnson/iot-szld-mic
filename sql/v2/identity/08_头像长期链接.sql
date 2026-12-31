-- 已有 V2 资料表用 psql -1 -v ON_ERROR_STOP=1 单事务执行。空库直接使用 06_用户资料.sql。
-- 保留历史对象键，不回填链接。应用回滚时保留可空列与索引，避免丢失已签发的地址。
SET LOCAL lock_timeout = '3s';
SET LOCAL statement_timeout = '10s';

ALTER TABLE identity.sys_user_profile ADD COLUMN IF NOT EXISTS avatar_url text;
COMMENT ON COLUMN identity.sys_user_profile.avatar_url IS '后端生成的当前头像完整长期链接，历史头像或未上传时为空';
CREATE UNIQUE INDEX IF NOT EXISTS sys_user_profile_avatar_url_uq
    ON identity.sys_user_profile (avatar_url) WHERE avatar_url IS NOT NULL;

-- 避免同名列或索引定义不一致时被 IF NOT EXISTS 静默跳过。
DO $verify$
BEGIN
    IF NOT EXISTS (
        SELECT FROM pg_attribute a JOIN pg_index i ON i.indrelid=a.attrelid
        WHERE a.attrelid='identity.sys_user_profile'::regclass
          AND a.attname='avatar_url' AND a.atttypid='text'::regtype
          AND NOT a.attnotnull AND NOT a.atthasdef AND NOT a.attisdropped
          AND i.indexrelid='identity.sys_user_profile_avatar_url_uq'::regclass
          AND i.indisunique AND i.indisvalid AND i.indisready
          AND i.indnatts=1 AND i.indkey[0]=a.attnum
          AND pg_get_expr(i.indpred,i.indrelid)='(avatar_url IS NOT NULL)'
    ) THEN
        RAISE EXCEPTION '头像地址列或部分唯一索引定义不符合要求';
    END IF;
END;
$verify$;
