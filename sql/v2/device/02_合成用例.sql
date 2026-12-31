-- 仅用于空白临时库，在建表事务内运行，最后由测试入口回滚。
SET LOCAL search_path = device, pg_catalog;
INSERT INTO device_product (id, code, name) VALUES (1,'P1','测试产品');
INSERT INTO device_model (id, product_id, code, name) VALUES (2,1,'M1','测试型号');
INSERT INTO device_hardware (id, code, name) VALUES (3,'00AF','测试硬件');
INSERT INTO device (id, device_no, name, model_id, client_type)
VALUES (4,'000012345678901234567','样机甲',2,'APP1'), (5,'B2','样机乙',NULL,NULL);
INSERT INTO device_state (id,device_id,hardware_id,reported_hardware_code)
VALUES (6,4,3,'00AF'),(7,5,NULL,'ABCD');
INSERT INTO device_group (id,code,name) VALUES (8,'A','测试组'),(9,'B','灰度组');
INSERT INTO device_group_member (id,group_id,device_id) VALUES (10,8,4),(11,9,4);
INSERT INTO device_usage (id,device_id,source,start_event_id,started_at)
VALUES (12,4,'gateway','start-1','2026-01-01 12:00:00+08');
DO $test$
BEGIN
    BEGIN
        INSERT INTO device (id,device_no,name) VALUES (13,'b2','重复设备');
        RAISE EXCEPTION '设备编号未去重';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        UPDATE device_state SET hardware_id=3 WHERE device_id=5;
        RAISE EXCEPTION '硬件字典与实报值不一致';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO device_group_member (id,group_id,device_id) VALUES (14,8,4);
        RAISE EXCEPTION '同一设备重复入组';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO device_usage (id,device_id,source,start_event_id,started_at)
        VALUES (15,4,'gateway','start-2',now());
        RAISE EXCEPTION '同一设备存在两个进行中时段';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        UPDATE device_usage SET ended_at=started_at - interval '1 second', status='completed' WHERE id=12;
        RAISE EXCEPTION '允许结束早于开始';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
END;
$test$;

INSERT INTO device_capability (id,code,name) VALUES (20,'wifi_config','无线配网');
INSERT INTO device_model_capability (id,model_id,capability_id,enabled) VALUES (21,2,20,true);
INSERT INTO device_capability_override (id,device_id,capability_id,enabled,reason)
VALUES (22,4,20,false,'测试机关闭');
INSERT INTO device_lifecycle_log (id,device_id,event_id,to_status,reason,occurred_at)
VALUES (23,4,'created','inactive','建档',now());
DO $verify$
BEGIN
    IF (SELECT enabled FROM effective_device_capability WHERE device_id=4 AND code='wifi_config')
        IS DISTINCT FROM false THEN RAISE EXCEPTION '单机关闭未生效'; END IF;
    DELETE FROM device_capability_override WHERE id=22;
    IF (SELECT enabled FROM effective_device_capability WHERE device_id=4 AND code='wifi_config')
        IS DISTINCT FROM true THEN RAISE EXCEPTION '未恢复型号默认能力'; END IF;
    IF (SELECT enabled FROM effective_device_capability WHERE device_id=5 AND code='wifi_config')
        IS DISTINCT FROM false THEN RAISE EXCEPTION '无型号设备默认能力异常'; END IF;
    UPDATE device_capability SET enabled=false WHERE id=20;
    IF EXISTS (SELECT 1 FROM effective_device_capability WHERE enabled) THEN
        RAISE EXCEPTION '全局停用未生效';
    END IF;
    BEGIN
        INSERT INTO device_lifecycle_log (id,device_id,event_id,to_status,reason,occurred_at)
        VALUES (24,4,'created-again','inactive','重复建档',now());
        RAISE EXCEPTION '重复写入初始状态';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    UPDATE device_usage SET status='unresolved' WHERE id=12;
    INSERT INTO device_usage (id,device_id,source,start_event_id,started_at)
    VALUES (25,4,'gateway','start-3',now());
    IF (SELECT count(*) FROM pg_tables WHERE schemaname='device') <> 12 OR EXISTS (
        SELECT 1 FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid
        WHERE c.relnamespace='device'::regnamespace AND c.relkind='r'
          AND a.attnum>0 AND NOT a.attisdropped AND (
              coalesce(obj_description(c.oid,'pg_class'),'') !~ '[一-龥]'
              OR coalesce(col_description(c.oid,a.attnum),'') !~ '[一-龥]'
          )
    ) THEN RAISE EXCEPTION '表数量或中英文注释检查失败'; END IF;
END;
$verify$;
SELECT 'PASS' AS device_tests, count(*) AS annotated_columns
FROM information_schema.columns WHERE table_schema='device' AND table_name LIKE 'device%';
