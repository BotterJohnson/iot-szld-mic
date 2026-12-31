-- 只在临时空库的回滚事务内运行。
SET LOCAL search_path = platform, pg_catalog;
INSERT INTO sys_dict_type(id,code,name) VALUES (1,'test','测试');
INSERT INTO sys_dict_item(id,type_id,value,label,icon) VALUES (2,1,'normal','正常','circle-check');
INSERT INTO sys_config_group(id,code,name) VALUES (3,'display','显示');
INSERT INTO sys_config(id,group_id,config_key,name,value_type,config_value)
VALUES (4,3,'display.size','每页条数','number','25');
INSERT INTO sys_file_category(id,code,name) VALUES (5,'firmware','固件');
INSERT INTO sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type)
VALUES (6,5,'private','fw/a.bin','a.bin',24,'application/octet-stream');
DO $test$
BEGIN
    BEGIN
        INSERT INTO sys_dict_item(id,type_id,value,label) VALUES (7,1,'normal','重复');
        RAISE EXCEPTION '字典值冲突未拒绝';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        UPDATE sys_config SET config_value='"25"' WHERE id=4;
        RAISE EXCEPTION '字符串被当作数字';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type)
        SELECT 8,category_id,bucket,object_key,'b.bin',10,mime_type FROM sys_file WHERE id=6;
        RAISE EXCEPTION '对象引用不唯一';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
END;
$test$;

INSERT INTO sys_operation_log(id,client,user_id,action,resource_type,result)
VALUES (9,'mini',100,'device.update','device','success');
INSERT INTO sys_login_log(id,client,result,reason_code)
VALUES (10,'web','failure','invalid_credentials');
INSERT INTO sys_job(id,code,name,handler_key,cron_expr)
VALUES (11,'demo','测试任务','demo.check','0 2 * * *');
INSERT INTO sys_job_log(id,job_id,run_key,status,started_at)
VALUES (12,11,'run1','running',now());
INSERT INTO sys_notice(id,title,content,audience) VALUES (13,'测试','仅后台','web');
DO $test$
BEGIN
    BEGIN
        UPDATE sys_operation_log SET expires_at=occurred_at - interval '1 day' WHERE id=9;
        RAISE EXCEPTION '允许过早清理';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    BEGIN
        UPDATE sys_job SET handler_key='select 1;' WHERE id=11;
        RAISE EXCEPTION '处理器允许任意语句';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO sys_job_log(id,job_id,run_key,status,started_at)
        VALUES (14,11,'run2','running',now());
        RAISE EXCEPTION '同任务可同时运行';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    UPDATE sys_job_log SET status='failed',finished_at=now() WHERE id=12;
    INSERT INTO sys_job_log(id,job_id,run_key,attempt,status,started_at)
    VALUES (15,11,'run1',2,'running',now());
    BEGIN
        INSERT INTO sys_job_log(id,job_id,run_key,attempt,status)
        VALUES (16,11,'run1',2,'queued');
        RAISE EXCEPTION '重复创建同一次重试';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO sys_notice_read(id,notice_id,client,user_id) VALUES (17,13,'web',100);
        RAISE EXCEPTION '草稿被标记为已读';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    UPDATE sys_notice SET status='published',published_at=now() WHERE id=13;
    BEGIN
        INSERT INTO sys_notice_read(id,notice_id,client,user_id) VALUES (18,13,'mini',100);
        RAISE EXCEPTION '跨入口标记公告已读';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    INSERT INTO sys_notice_read(id,notice_id,client,user_id) VALUES (19,13,'web',100);
    BEGIN
        INSERT INTO sys_notice_read(id,notice_id,client,user_id) VALUES (20,13,'web',100);
        RAISE EXCEPTION '重复已读';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
END;
$test$;
SELECT 'PASS' AS platform_tests;
