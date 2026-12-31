-- 本地快照封闭映射。@ 行列出目标及参与重放比对的列，其余列使用 V2 默认值。
-- 从本批次固定雪花号段分配新记录 ID，保证回滚、重放和跨表引用一致。
CREATE TEMP TABLE people AS
SELECT id, 'web' AS client,btrim(username) AS username,coalesce(nullif(btrim(nickname),''),btrim(username)) AS display_name,
 nullif(btrim(mobile),'') AS mobile,NULL::timestamptz AS verified_at,created_at,coalesce(updated_at,created_at) AS updated_at FROM old_admin
UNION ALL
SELECT 926302345216655360,'mini',NULL,coalesce(nullif(btrim(nickname),''),'小程序用户'),btrim(mobile),verified_at,created_at,coalesce(updated_at,created_at) FROM old_mini_user;
CREATE TEMP TABLE hardware AS
SELECT 926302345216655400+row_number() over(order by code) AS id,code FROM (
 SELECT upper(hardware_dev_type) AS code FROM old_device WHERE hardware_dev_type ~* '^[a-f0-9]{4}$'
 UNION SELECT upper(device_type) FROM old_firmware
) h;
CREATE TEMP TABLE flags(id,code,name) AS VALUES
(926302345216655370::bigint,'is_brain','脑波'),(926302345216655371,'is_dynamic','动态频率'),
(926302345216655372,'is_health','健康检测'),(926302345216655373,'is_prescription','处方'),(926302345216655374,'is_wifi_config','Wi-Fi 配置');
-- 所有重试和复核必须能追溯到同一设备的一条手动请求。
CREATE TEMP TABLE tasks AS WITH RECURSIVE chain AS (
 SELECT * FROM old_device_location_task WHERE trigger_type='manual' AND parent_task_id IS NULL
 UNION SELECT t.* FROM old_device_location_task t JOIN chain p ON t.parent_task_id=p.id AND t.device_id=p.device_id
 WHERE t.trigger_type IN ('review','retry')
) SELECT * FROM chain;
-- 旧处方有已删除、停用和跨版本复制的缓存。仅选择完整有效的父子链。
CREATE TEMP TABLE levels AS
SELECT p.*,f.pid AS category_id FROM old_rhythm_param p
JOIN old_rhythm_function f ON f.id=p.func_id AND f.version_id=p.version_id
JOIN old_rhythm_type t ON t.id=f.pid AND t.version_id=p.version_id
WHERE p.status AND f.status AND t.status AND p.deleted_at IS NULL AND f.deleted_at IS NULL AND t.deleted_at IS NULL
-- 344 的缓存为两段，编辑数据为十一段，等待业务核实。
AND p.id<>344;
CREATE TEMP TABLE stages AS
SELECT p.id AS level_id,p.category_id,s.pos,(s.item->>'rate')::numeric AS rate,
 (s.item->>'start')::numeric AS start_min,(s.item->>'end')::numeric AS end_min
FROM levels p CROSS JOIN LATERAL jsonb_array_elements(coalesce(nullif(p.rate_cycle,'')::jsonb,
 jsonb_build_array(jsonb_build_object('rate',p.rate,'start',0,'end',p.duration)))) WITH ORDINALITY s(item,pos);
DO $guard$
BEGIN
 IF current_database()<>'iot_szld_v2' OR (SELECT count(*) FROM old_device)<>2224 OR (SELECT count(*) FROM old_mini_user)<>1
 OR (SELECT count(*) FROM old_device_location_task)<>52 OR (SELECT count(*) FROM tasks)<>52
 OR EXISTS(SELECT FROM old_device WHERE deleted_at IS NOT NULL OR status NOT IN ('enable','hidden'))
 OR EXISTS(SELECT FROM old_api_provider WHERE category NOT IN ('llm','voice','map'))
 THEN RAISE EXCEPTION '快照边界变化，需要复核'; END IF;
 IF EXISTS(SELECT FROM (SELECT *,lag(end_min,1,0::numeric) OVER(PARTITION BY level_id ORDER BY pos) AS prev FROM stages) z
 WHERE start_min IS DISTINCT FROM prev OR end_min<>trunc(end_min))
 THEN RAISE EXCEPTION '阶段不连续或单位待核'; END IF;
END $guard$;

-- @identity.sys_user id,client,username,display_name,mobile,mobile_verified_at,enabled,created_at,updated_at
SELECT id,client,username,display_name,mobile,verified_at,false,created_at,updated_at FROM people;
-- @identity.sys_user_profile id,client,user_id,email,created_at,updated_at
SELECT id,'web',id,nullif(trim(email),''),created_at,coalesce(updated_at,created_at) FROM old_admin WHERE nullif(trim(email),'') IS NOT NULL;
-- @identity.sys_role id,client,code,name,device_scope,enabled,created_at,updated_at
SELECT id,CASE WHEN id IN (SELECT role_id FROM old_mini_user) THEN 'mini' ELSE 'web' END,
 'legacy_'||id,name,'none',false,created_at,coalesce(updated_at,created_at) FROM old_role_group;
-- @identity.sys_user_role id,client,user_id,role_id
SELECT id,'web',admin_id,role_id FROM old_admin_role
UNION ALL SELECT 926302345216655361,'mini',926302345216655360,role_id FROM old_mini_user;
-- @identity.sys_role_field id,client,role_id,field_code,access_level
SELECT id,'mini',role_id,field,'read' FROM old_mini_field_rule WHERE can_read AND NOT can_write;

-- @device.device_hardware id,code,name
SELECT id,code,code FROM hardware;
-- @device.device id,device_no,sn,name,client_type,language_code,bluetooth_mac,sensor_mac,iccid,status,created_at,updated_at
SELECT id,btrim(macno),nullif(btrim(sn),''),name,nullif(dev_type,''),lang::text,nullif(mac,''),nullif(at_det,''),nullif(iccid,''),
 CASE status WHEN 'enable' THEN 'enabled' ELSE 'disabled' END,created_at,updated_at FROM old_device;
-- @device.device_state id,device_id,hardware_id,reported_hardware_code,firmware_version,last_reported_at,usage_state,raw_run_status,mode_value,frequency_hz,reported_seconds,light,sound,updated_at
SELECT s.id,s.device_id,h.id,h.code,nullif(s.version,''),s.last_reported_at,'unknown',s.run_status,s.device_mode,s.device_hz,
 s.duration_seconds,s.light,s.sound,coalesce(s.last_reported_at,d.updated_at)
FROM old_device_snapshot s JOIN old_device d ON d.id=s.device_id LEFT JOIN hardware h ON h.code=upper(d.hardware_dev_type);
-- @device.device_capability id,code,name
SELECT * FROM flags;
-- @device.device_capability_override id,device_id,capability_id,enabled,reason
SELECT 926302345220849664+((row_number() over(order by d.id,f.id)-1)/4096)*4194304+
 ((row_number() over(order by d.id,f.id)-1)%4096),d.id,f.id,(to_jsonb(d)->>f.code)::boolean,'旧设备能力标志' FROM old_device d CROSS JOIN flags f;

-- @platform.sys_file_category id,code,name
SELECT 926302345216655362,'legacy','旧系统附件';
-- @platform.sys_file id,category_id,bucket,object_key,original_name,size_bytes,mime_type,status,created_at
SELECT id,926302345216655362,'legacy-pending',ltrim(legacy_path,'/'),filename,filesize,mimetype,'pending',uploaded_at FROM old_attachment;
-- @platform.sys_config_group id,code,name
SELECT 926302345216655363,'basic','基础设置';
-- @platform.sys_config id,group_id,config_key,name,value_type,config_value,enabled
SELECT id,926302345216655363,name,title,'string',to_jsonb(value),false FROM old_system_config;
-- @device.firmware id,hardware_id,version,file_id,release_notes,enabled,created_at,updated_at
SELECT f.id,h.id,f.new_version,a.id,nullif(btrim(f.description),''),false,f.created_at,f.updated_at
FROM old_firmware f JOIN hardware h ON h.code=upper(f.device_type) JOIN old_attachment a ON a.legacy_path=f.download_path;
-- @device.ota_setting id,device_id,mode
SELECT id,device_id,upgrade_mode FROM old_device_upgrade_setting;

-- @device.location_policy id,name,enabled,query_mode,interval_days,max_interval_days,monthly_limit,created_at
SELECT id,'旧策略 V'||version,false,mode,1,max_interval_days,month_limit,created_at FROM old_device_location_policy WHERE month_limit IS NOT NULL;
-- @device.location_task id,device_id,request_id,source,policy_id,operator_id,scheduled_at,started_at,finished_at,status,reason,created_at,updated_at
SELECT t.id,t.device_id,t.request_id,'manual',p.id,a.id,t.created_at,t.sent_at,t.finished_at,
 CASE WHEN t.result='collect_timeout' THEN 'failed' ELSE 'success' END,t.trigger_type||'/'||t.result,t.created_at,t.finished_at
FROM tasks t JOIN old_device_location_policy p ON p.version=t.policy_version JOIN old_admin a ON a.id=t.admin_id
WHERE t.status='done' AND t.result IN ('same','first','overlap','collect_timeout');
-- @device.location_fix id,device_id,task_id,longitude,latitude,coordinate_system,accuracy_m,province,city,district,address,located_at,created_at
SELECT h.id,h.device_id,t.id,h.lng,h.lat,'GCJ02',h.radius_m,nullif(trim(h.province),''),nullif(trim(h.city),''),
 nullif(trim(h.district),''),nullif(trim(h.address),''),d.located_at,h.changed_at
FROM old_device_location_history h JOIN tasks t ON t.history_id=h.id AND t.device_id=h.device_id
JOIN old_device_location d ON d.history_id=h.id AND d.device_id=h.device_id
WHERE h.source='09CC' AND h.radius_m IS NOT NULL AND d.located_at IS NOT NULL;

-- @rhythm.release_version id,version,name,status,is_default,created_at,updated_at
SELECT id,version,name,'draft',false,created_at,coalesce(updated_at,created_at) FROM old_rhythm_version;
-- @rhythm.category id,code,revision,name,name_en,icon,created_at,updated_at
SELECT id,'legacy_'||id,1,name,nullif(name_en,''),nullif(icon,''),created_at,coalesce(updated_at,created_at) FROM old_rhythm_type WHERE id IN (SELECT category_id FROM levels);
-- @rhythm.release_category id,release_id,category_id,category_code,sort_order
SELECT id,version_id,id,'legacy_'||id,sort FROM old_rhythm_type WHERE id IN (SELECT category_id FROM levels);
-- @rhythm.mode id,category_id,code,name,name_en,icon,background,sort_order,created_at,updated_at
SELECT id,pid,'legacy_'||id,name,nullif(name_en,''),nullif(icon,''),nullif(background,''),sort,created_at,coalesce(updated_at,created_at)
FROM old_rhythm_function WHERE id IN (SELECT func_id FROM levels);
-- @rhythm.level id,category_id,mode_id,code,name,name_en,static_rate,sort_order,created_at,updated_at
SELECT id,category_id,func_id,'legacy_'||id,name,nullif(name_en,''),rate,sort,created_at,coalesce(updated_at,created_at) FROM levels;
-- @rhythm.segment id,category_id,level_id,position,rate_tenths,duration_minutes
-- 沿用 PHP PrescriptionCommand::buildData 对两种频率单位的取整方式。
SELECT 926302345237626880+row_number() OVER(ORDER BY level_id,pos),category_id,level_id,pos,
 round(CASE WHEN rate<10 THEN rate*10 ELSE rate END),end_min-start_min FROM stages;
-- @rhythm.device_mode id,code,name,name_en,icon,animation,color,protocol_value,rate,duration_minutes,enabled,created_at
SELECT id,'legacy_'||id,name,nullif(name_en,''),nullif(images,''),nullif(gif,''),nullif(color,''),device_mode,rate,duration,false,created_at
FROM old_device_mode WHERE deleted_at IS NULL AND duration>0;
-- @rhythm.prescription_group id,code,name,name_en,icon,animation,color,rate,enabled,created_at
SELECT id,'legacy_'||id,name,nullif(name_en,''),nullif(images,''),nullif(gif,''),nullif(color,''),rate,false,created_at
FROM old_device_prescription WHERE type=1 AND deleted_at IS NULL;
-- @rhythm.prescription id,group_id,code,name,name_en,icon,animation,color,protocol_value,rate,duration_minutes,enabled,created_at
SELECT id,pid,'legacy_'||id,name,nullif(name_en,''),nullif(images,''),nullif(gif,''),nullif(color,''),device_mode,rate,duration,false,created_at
FROM old_device_prescription WHERE type=2 AND deleted_at IS NULL AND duration>0;

-- @integration.service_category id,code,name
SELECT id,code,name FROM old_api_category;
-- @integration.provider id,code,name,enabled,created_at,updated_at
SELECT id,code,name,false,created_at,updated_at FROM old_api_provider;
-- @integration.credential id,provider_id,category_id,name,purpose,enabled
SELECT c.id,p.id,a.id,c.name,CASE p.category WHEN 'llm' THEN 'model' ELSE p.category END,false FROM old_api_credential c
JOIN old_api_provider p ON p.id=c.provider_id JOIN old_api_category a ON a.code=p.category;
-- @integration.model_config id,credential_id,model_name,temperature,max_tokens,enabled,created_at,updated_at
SELECT m.id,c.id,m.model_code,m.temperature,m.max_tokens,false,m.created_at,m.updated_at
FROM old_api_llm_model m JOIN old_api_credential c ON c.provider_id=m.provider_id AND
(c.id=m.credential_id OR (m.credential_id IS NULL AND c.is_default));
-- @integration.voice_capability id,credential_id,code,refresh_seconds,enabled,created_at,updated_at
SELECT v.id,c.id,v.capability,v.token_ttl_seconds-v.refresh_ahead_seconds,false,v.created_at,v.updated_at
FROM old_api_voice_capability v JOIN old_api_credential c ON c.provider_id=v.provider_id AND c.is_default
WHERE v.token_ttl_seconds>v.refresh_ahead_seconds AND v.refresh_ahead_seconds>=0;
-- @integration.delivery_log id,request_id,app_version,result,reason_code,created_at
SELECT id,request_id,nullif(trim(app_version),''),CASE result WHEN 'success' THEN 'success' WHEN 'server_error' THEN 'failed' ELSE 'denied' END,
 nullif(result,'success'),created_at FROM old_api_key_request_log WHERE result IN ('success','server_error','disabled','auth_failed');
