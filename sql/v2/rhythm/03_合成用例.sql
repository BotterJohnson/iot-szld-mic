-- 只使用虚构参数，外层事务回滚。
SET LOCAL search_path = rhythm, pg_catalog;
INSERT INTO release_version(id,version,name) VALUES (1,'1.0','基线'),(2,'1.1','后续版本');
INSERT INTO category(id,code,revision,name) VALUES (3,'test',1,'测试分类');
INSERT INTO release_category(id,release_id,category_id,category_code) VALUES (4,1,3,'test'),(5,2,3,'test');
INSERT INTO mode(id,category_id,code,name) VALUES (6,3,'test','测试模式');
INSERT INTO level(id,category_id,mode_id,code,name,static_rate) VALUES (255,3,6,'low','低档',40);
INSERT INTO segment(id,category_id,level_id,position,rate_tenths,duration_minutes)
VALUES (8,3,255,1,40,3),(9,3,255,2,50,2);
DO $test$
BEGIN
    BEGIN
        UPDATE segment SET rate_tenths=81 WHERE id=8;
        RAISE EXCEPTION '越界频率未被拦截';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    DELETE FROM segment WHERE id=9;
    IF (SELECT payload_hex FROM level_payload WHERE level_id=255) IS DISTINCT FROM 'FF01012803' THEN
        RAISE EXCEPTION '单段编码不符';
    END IF;
    INSERT INTO segment(id,category_id,level_id,position,rate_tenths,duration_minutes)
    VALUES (9,3,255,2,50,2);
    IF (SELECT payload_hex FROM level_payload WHERE level_id=255) IS DISTINCT FROM 'FF010228033202' THEN
        RAISE EXCEPTION '协议数据不符';
    END IF;
    BEGIN
        UPDATE segment SET position=3 WHERE id=9;
        UPDATE release_version SET status='published' WHERE id=1;
        RAISE EXCEPTION '允许跳段发布';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    UPDATE release_version SET status='published', is_default=true WHERE id=1;
    BEGIN
        UPDATE segment SET rate_tenths=55 WHERE id=9;
        RAISE EXCEPTION '已发布内容被修改';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    UPDATE release_version SET status='published' WHERE id=2;
    BEGIN
        UPDATE release_version SET is_default=true WHERE id=2;
        RAISE EXCEPTION '允许两个默认版本';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    UPDATE release_version SET status='disabled' WHERE id=2;
    UPDATE release_version SET status='published' WHERE id=2;
    BEGIN
        DELETE FROM release_category WHERE id=5;
        RAISE EXCEPTION '版本被改写';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
END;
$test$;
SELECT 'PASS' AS tests;
