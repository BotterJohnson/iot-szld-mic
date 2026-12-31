-- 仅供空白临时库，外层事务在测试结束后回滚。
SET LOCAL search_path = identity, pg_catalog;
INSERT INTO sys_user (id,client,username,display_name,mobile,enabled) VALUES
    (1,'web','lin','测试人员','13000000000',true),
    (2,'mini',NULL,'小程序测试人员','13000000000',true);
INSERT INTO sys_role (id,client,code,name,device_scope,enabled) VALUES
    (10,'web','viewer','售后查看','all',true),
    (11,'web','tester','固件测试','selected',true),
    (12,'web','parent','父组角色','all',true),
    (13,'mini','mini','小程序查看','none',true);
INSERT INTO sys_group (id,client,parent_id,code,name,enabled) VALUES
    (20,'web',NULL,'parent','父组',true),(21,'web',20,'child','子组',true);
INSERT INTO sys_permission (id,client,code,name,resource,action,enabled) VALUES
    (30,'web','device.read','查看','device','read',true),
    (31,'web','firmware.upgrade','升级','firmware','upgrade',true);
INSERT INTO sys_user_group (id,client,user_id,group_id) VALUES (40,'web',1,21);
INSERT INTO sys_group_role (id,client,group_id,role_id) VALUES (41,'web',21,10),(42,'web',20,12);
INSERT INTO sys_user_role (id,client,user_id,role_id) VALUES (43,'web',1,11);
INSERT INTO sys_role_permission (id,client,role_id,permission_id) VALUES
    (44,'web',10,30),(45,'web',11,31),(46,'web',12,31);
INSERT INTO sys_role_device (id,client,role_id,device_id) VALUES (47,'web',11,100);
DO $test$
BEGIN
    BEGIN
        INSERT INTO sys_user_role (id,client,user_id,role_id) VALUES (48,'web',2,10);
        RAISE EXCEPTION '允许了跨端绑定';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO sys_user_role (id,client,user_id,role_id) VALUES (49,'web',1,11);
        RAISE EXCEPTION '允许了重复授权';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO sys_role_field (id,client,role_id,field_code,access_level)
            VALUES (50,'mini',13,'hardware_dev_type','write');
        RAISE EXCEPTION '允许小程序写入硬件类型';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    IF NOT can_access_device('web',1,'device.read',101)
       OR NOT can_access_device('web',1,'firmware.upgrade',100)
       OR can_access_device('web',1,'firmware.upgrade',101)
       OR can_access_device('mini',2,'device.read',100) THEN
        RAISE EXCEPTION '权限错误继承或组合';
    END IF;
    INSERT INTO sys_permission (id,client,code,name,resource,action,enabled)
        VALUES (51,'web','device.update','修改','device','update',true);
    INSERT INTO sys_role_permission (id,client,role_id,permission_id)
        VALUES (52,'web',10,51),(53,'web',11,51);
    INSERT INTO sys_role_field (id,client,role_id,field_code,access_level)
        VALUES (54,'web',10,'name','write'),(55,'web',11,'is_wifi_config','write');
    IF NOT can_access_device('web',1,'device.update',100,ARRAY['name'])
       OR can_access_device('web',1,'device.update',100,ARRAY['name','is_wifi_config'])
       OR can_access_device('web',1,'device.update',101,ARRAY['is_wifi_config']) THEN
        RAISE EXCEPTION '字段权限跨角色或跨设备拼接';
    END IF;
    INSERT INTO sys_menu (id,client,code,title,kind,route,enabled)
        VALUES (56,'web','devices','设备','page','/devices',true);
    INSERT INTO sys_role_menu (id,client,role_id,menu_id) VALUES (57,'web',10,56);
    IF EXISTS (SELECT 1 FROM visible_page WHERE menu_id=56) THEN
        RAISE EXCEPTION '未配置页面权限时错误开放';
    END IF;
    INSERT INTO sys_menu_permission (id,client,menu_id,permission_id) VALUES (58,'web',56,30);
    IF NOT EXISTS (SELECT 1 FROM visible_page WHERE menu_id=56 AND user_id=1) THEN
        RAISE EXCEPTION '已授权页面不可见';
    END IF;
    INSERT INTO sys_menu_permission (id,client,menu_id,permission_id) VALUES (59,'web',56,31);
    IF EXISTS (SELECT 1 FROM visible_page WHERE menu_id=56) THEN
        RAISE EXCEPTION '跨角色错误拼接菜单权限';
    END IF;
    UPDATE sys_role SET device_scope='none' WHERE id=11;
    IF can_access_device('web',1,'firmware.upgrade',100) THEN
        RAISE EXCEPTION '无范围时沿用了历史设备清单';
    END IF;
    UPDATE sys_role SET device_scope='selected' WHERE id=11;
    DELETE FROM sys_user_group WHERE id=40;
    IF can_access_device('web',1,'device.read',101)
       OR NOT can_access_device('web',1,'firmware.upgrade',100) THEN
        RAISE EXCEPTION '退出组后权限错误';
    END IF;
    UPDATE sys_user SET enabled=false WHERE id=1;
    IF can_access_device('web',1,'firmware.upgrade',100) THEN
        RAISE EXCEPTION '停用账号仍有访问权';
    END IF;
END;
$test$;
SELECT 'PASS' AS identity_tests;
