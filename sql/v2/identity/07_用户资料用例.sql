-- 只在隔离事务中使用虚构账号。
SET LOCAL search_path = identity, pg_catalog;
INSERT INTO sys_user(id,client,username,display_name) VALUES (91,'web','test91','测试用户');
INSERT INTO sys_user_profile(id,client,user_id) VALUES(92,'web',91);
DO $test$
BEGIN
    BEGIN
        INSERT INTO sys_user_profile(id,client,user_id) VALUES(93,'web',91);
        RAISE EXCEPTION '重复资料未拦截';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        UPDATE sys_user_profile SET client='mini' WHERE id=92;
        RAISE EXCEPTION '跨端关联未拦截';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
END;
$test$;
