-- 只在隔离事务中使用虚构账号。
SET LOCAL search_path = identity, pg_catalog;
INSERT INTO sys_user(id,client,username,display_name) VALUES (-8500027091,'web','profile_case_91001','测试用户');
INSERT INTO sys_user_profile(id,client,user_id) VALUES(-8500027092,'web',-8500027091);
DO $test$
BEGIN
    BEGIN
        INSERT INTO sys_user_profile(id,client,user_id) VALUES(-8500027093,'web',-8500027091);
        RAISE EXCEPTION '重复资料未拦截';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        UPDATE sys_user_profile SET client='mini' WHERE id=-8500027092;
        RAISE EXCEPTION '跨端关联未拦截';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
END;
$test$;

-- 验证历史对象键不产生公开地址，换图和删除后只能按当前完整地址命中。
DO $avatar$
DECLARE
    first_url constant text := 'https://example.invalid/avatar/' || repeat('a',64);
    next_url constant text := 'https://example.invalid/avatar/' || repeat('b',64);
BEGIN
    INSERT INTO sys_user(id,client,username,display_name) VALUES (-8500027094,'web','profile_case_91004','头像测试账号');
    INSERT INTO sys_user_profile(id,client,user_id,avatar_key) VALUES (-8500027095,'web',-8500027094,'test/old');
    IF (SELECT count(*) FROM sys_user_profile WHERE id IN (-8500027092,-8500027095) AND avatar_url IS NULL) <> 2 THEN
        RAISE EXCEPTION '未上传和历史头像均应保留空地址';
    END IF;
    UPDATE sys_user_profile SET avatar_key='test/first',avatar_url=first_url WHERE id=-8500027092;
    BEGIN
        UPDATE sys_user_profile SET avatar_url=first_url WHERE id=-8500027095;
        RAISE EXCEPTION '重复头像地址未拦截';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    UPDATE sys_user_profile SET avatar_key='test/next',avatar_url=next_url WHERE id=-8500027092;
    IF EXISTS (SELECT FROM sys_user_profile WHERE avatar_url=first_url)
        OR NOT EXISTS (SELECT FROM sys_user_profile WHERE avatar_url=next_url AND avatar_key='test/next') THEN
        RAISE EXCEPTION '更换后地址与对象键不一致';
    END IF;
    UPDATE sys_user_profile SET avatar_key=NULL,avatar_url=NULL WHERE id=-8500027092;
    IF EXISTS (SELECT FROM sys_user_profile WHERE avatar_url=next_url) THEN
        RAISE EXCEPTION '删除后地址仍能命中';
    END IF;
END;
$avatar$;
