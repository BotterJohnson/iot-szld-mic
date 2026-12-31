-- 先执行同目录的表结构。函数只使用本服务内的数据。
SET LOCAL search_path = rhythm, pg_catalog;

-- 直接从有序阶段产生旧协议数据区，避免缓存过期后旧指令与参数不符。
CREATE VIEW level_payload AS
WITH encoded AS (
    SELECT level_id, ((level_id % 255 + 254) % 255 + 1)::integer AS prescription_no,
           count(*)::integer AS segment_count, sum(duration_minutes) AS total_minutes,
           string_agg(lpad(to_hex(rate_tenths::int),2,'0') ||
                      lpad(to_hex(duration_minutes::int),2,'0'), '' ORDER BY position) AS body
    FROM segment GROUP BY level_id HAVING count(*) = max(position)
)
SELECT level_id, prescription_no, segment_count, total_minutes,
       upper(lpad(to_hex(prescription_no),2,'0') || '01' ||
             lpad(to_hex(segment_count),2,'0') || body) AS payload_hex
FROM encoded;
COMMENT ON VIEW level_payload IS '可编码的连续档位数据区，不含帧头、命令码和校验码';
COMMENT ON COLUMN level_payload.level_id IS '档位主键';
COMMENT ON COLUMN level_payload.prescription_no IS '单字节回包比对编号，不保证全局唯一';
COMMENT ON COLUMN level_payload.segment_count IS '连续阶段数';
COMMENT ON COLUMN level_payload.total_minutes IS '各段时长之和';
COMMENT ON COLUMN level_payload.payload_hex IS '旧协议大写十六进制数据区';

-- 分类冻结后连同各级参数及适配规则一起只读，禁止通过移动关联绕过冻结。
CREATE FUNCTION guard_revision() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, rhythm, pg_temp AS $guard$
DECLARE
    parent_id bigint;
BEGIN
    IF TG_TABLE_NAME = 'category' THEN
        IF OLD.frozen THEN
            RAISE EXCEPTION '请复制已冻结分类并编辑新修订' USING ERRCODE='23514';
        END IF;
    ELSE
        IF TG_OP = 'UPDATE' AND NEW.category_id <> OLD.category_id THEN
            RAISE EXCEPTION '不能跨分类移动记录' USING ERRCODE='23514';
        END IF;
        parent_id := CASE WHEN TG_OP='DELETE' THEN OLD.category_id ELSE NEW.category_id END;
        PERFORM id FROM category WHERE id=parent_id AND NOT frozen FOR UPDATE;
        IF NOT FOUND THEN
            RAISE EXCEPTION '分类不存在或已冻结' USING ERRCODE='23514';
        END IF;
    END IF;
    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$guard$;
CREATE TRIGGER protect_revision BEFORE UPDATE OR DELETE ON category
FOR EACH ROW EXECUTE FUNCTION guard_revision();
CREATE TRIGGER protect_revision BEFORE INSERT OR UPDATE OR DELETE ON mode
FOR EACH ROW EXECUTE FUNCTION guard_revision();
CREATE TRIGGER protect_revision BEFORE INSERT OR UPDATE OR DELETE ON level
FOR EACH ROW EXECUTE FUNCTION guard_revision();
CREATE TRIGGER protect_revision BEFORE INSERT OR UPDATE OR DELETE ON segment
FOR EACH ROW EXECUTE FUNCTION guard_revision();
CREATE TRIGGER protect_revision BEFORE INSERT OR UPDATE OR DELETE ON mode_model
FOR EACH ROW EXECUTE FUNCTION guard_revision();
CREATE TRIGGER protect_revision BEFORE INSERT OR UPDATE OR DELETE ON mode_capability
FOR EACH ROW EXECUTE FUNCTION guard_revision();

-- 目录只能在草稿期调整，锁住所属版本以串行化发布与目录变更。
CREATE FUNCTION guard_catalog() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, rhythm, pg_temp AS $guard$
DECLARE
    target bigint;
BEGIN
    IF TG_OP='UPDATE' AND NEW.release_id <> OLD.release_id THEN
        RAISE EXCEPTION '不能跨版本移动目录项' USING ERRCODE='23514';
    END IF;
    target := CASE WHEN TG_OP='DELETE' THEN OLD.release_id ELSE NEW.release_id END;
    PERFORM id FROM release_version WHERE id=target AND status='draft' FOR UPDATE;
    IF NOT FOUND THEN
        RAISE EXCEPTION '只能修改草稿目录' USING ERRCODE='23514';
    END IF;
    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$guard$;
CREATE TRIGGER protect_catalog BEFORE INSERT OR UPDATE OR DELETE ON release_category
FOR EACH ROW EXECUTE FUNCTION guard_catalog();

-- 发布时按固定顺序锁定分类，检查完整性后一次性冻结。停用和回退不解除冻结。
CREATE FUNCTION guard_release() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, rhythm, pg_temp AS $guard$
BEGIN
    IF TG_OP='INSERT' THEN
        IF NEW.status <> 'draft' THEN
            RAISE EXCEPTION '版本必须从草稿开始' USING ERRCODE='23514';
        END IF;
        NEW.published_at := NULL;
        RETURN NEW;
    END IF;
    IF TG_OP='DELETE' THEN
        IF OLD.status <> 'draft' THEN
            RAISE EXCEPTION '历史版本只能停用' USING ERRCODE='23514';
        END IF;
        RETURN OLD;
    END IF;
    NEW.published_at := OLD.published_at;
    NEW.updated_at := now();
    IF OLD.status <> 'draft' THEN
        IF NEW.status='draft' OR NEW.version <> OLD.version OR NEW.id <> OLD.id OR NEW.name <> OLD.name THEN
            RAISE EXCEPTION '历史版本不能改写或退回草稿' USING ERRCODE='23514';
        END IF;
    ELSIF NEW.status = 'disabled' THEN
        RAISE EXCEPTION '草稿不能直接停用' USING ERRCODE='23514';
    ELSIF NEW.status = 'published' THEN
        PERFORM c.id FROM category c JOIN release_category rc ON rc.category_id=c.id
            WHERE rc.release_id=OLD.id ORDER BY c.id FOR UPDATE OF c;
        IF NOT FOUND OR EXISTS (
            SELECT 1 FROM release_category rc
            LEFT JOIN mode m ON m.category_id=rc.category_id
            LEFT JOIN level l ON l.mode_id=m.id
            LEFT JOIN level_payload p ON p.level_id=l.id
            WHERE rc.release_id=OLD.id AND p.level_id IS NULL
        ) THEN
            RAISE EXCEPTION '目录、模式、档位不能为空，阶段必须从一连续编号' USING ERRCODE='23514';
        END IF;
        UPDATE category SET frozen=true WHERE NOT frozen AND id IN
            (SELECT category_id FROM release_category WHERE release_id=OLD.id);
        NEW.published_at := now();
    END IF;
    RETURN NEW;
END;
$guard$;
CREATE TRIGGER protect_release BEFORE INSERT OR UPDATE OR DELETE ON release_version
FOR EACH ROW EXECUTE FUNCTION guard_release();
