-- 仅在隔离空库内执行，外层事务结束时回滚。
INSERT INTO device.device(id,device_no,name) VALUES (1,'0001','甲'),(2,'0002','乙');
INSERT INTO device.device_hardware(id,code,name) VALUES (1,'001A','测试机');
INSERT INTO device.location_fix(id,device_id,longitude,latitude,accuracy_m,located_at) VALUES
 (1,1,120,30,12,now()),(2,2,121,31,15,now());
INSERT INTO device.firmware(id,hardware_id,version,file_id) VALUES (1,1,'0019',11);
INSERT INTO device.ota_task(id,firmware_id,target_version,hardware_id,created_by) VALUES(1,1,'0019',1,9);
INSERT INTO device.ota_batch(id,task_id,sequence_no) VALUES(1,1,1);
INSERT INTO device.ota_target(id,task_id,batch_id,device_id,hardware_id,hardware_code,status,progress,transferred_at)
 VALUES(1,1,1,1,1,'001A','transferred',100,now());
INSERT INTO alert.rule(id,name,kind,severity) VALUES(1,'超时','timeout','high');
INSERT INTO alert.event(id,rule_id,device_id,severity) VALUES(1,1,1,'high');
INSERT INTO integration.api_client(id,code,name,secret_ref) VALUES(1,'demo','测试','ref1');
INSERT INTO integration.endpoint(id,operation_id,method,path,version,audience) VALUES(1,'list','GET','/list','v1','third_party');
INSERT INTO integration.api_grant(id,client_id,endpoint_id,daily_limit) VALUES(1,1,1,10);
INSERT INTO assistant.conversation(id,user_id) VALUES(1,9);
INSERT INTO assistant.message(id,conversation_id,sequence_no,role,content) VALUES(1,1,1,'user','测试');
-- 分别验证仅对应类型的错误可以通过，避免把语法错误误判为约束生效。
DO $test$
BEGIN
 BEGIN
  UPDATE device.ota_target SET hardware_code='002B' WHERE id=1;
  RAISE EXCEPTION '硬件不匹配';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 BEGIN
  UPDATE integration.endpoint SET audience='apk' WHERE id=1;
  RAISE EXCEPTION '授权范围错误';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 BEGIN
  INSERT INTO device.location_review(id,device_id,previous_id,current_id,distance_m) VALUES(1,1,1,2,10);
  RAISE EXCEPTION '跨设备复核未拦截';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 BEGIN
  INSERT INTO device.command_log(id,device_id,request_id,command,status) VALUES(1,1,'test','control','ack');
  RAISE EXCEPTION '缺失应答时间';
 EXCEPTION WHEN check_violation THEN NULL; END;
 IF (SELECT confirmation FROM device.ota_result WHERE id=1) IS DISTINCT FROM 'pending' THEN RAISE EXCEPTION '传完即确认'; END IF;
 BEGIN
  UPDATE device.ota_target SET reported_version='0019',reported_at=transferred_at WHERE id=1;
  RAISE EXCEPTION '接受了旧心跳';
 EXCEPTION WHEN check_violation THEN NULL; END;
 UPDATE device.ota_target SET reported_version='0017',reported_at=transferred_at+interval '1 minute' WHERE id=1;
 IF (SELECT confirmation FROM device.ota_result WHERE id=1) IS DISTINCT FROM 'mismatch' THEN RAISE EXCEPTION '漏判版本差异'; END IF;
 UPDATE device.ota_target SET reported_version='0019',reported_at=transferred_at+interval '2 minutes' WHERE id=1;
 IF (SELECT confirmation FROM device.ota_result WHERE id=1) IS DISTINCT FROM 'confirmed' THEN RAISE EXCEPTION '未确认目标版本'; END IF;
 BEGIN
  UPDATE device.firmware SET version='0020' WHERE id=1;
  RAISE EXCEPTION '历史目标版本被改写';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 BEGIN
  INSERT INTO alert.event(id,rule_id,device_id,severity) VALUES(2,1,1,'high');
  RAISE EXCEPTION '未关闭告警重复';
 EXCEPTION WHEN unique_violation THEN NULL; END;
 BEGIN
  UPDATE integration.api_grant SET daily_limit=-1 WHERE id=1;
  RAISE EXCEPTION '额度越界';
 EXCEPTION WHEN check_violation THEN NULL; END;
 BEGIN
  INSERT INTO assistant.message(id,conversation_id,sequence_no,role,content) VALUES(2,1,1,'assistant','重复');
  RAISE EXCEPTION '重复消息序号';
 EXCEPTION WHEN unique_violation THEN NULL; END;
END;
$test$;
-- 补充工作台消项、通信跨日、位置与凭证隔离场景。
INSERT INTO device.command_log(id,device_id,request_id,command,status,sent_at,ack_at)
 VALUES(1,1,'req','test','ack','2026-01-01 16:00:00+00','2026-01-01 16:00:00.150+00');
INSERT INTO integration.service_category(id,code,name) VALUES(1,'maps','地图');
INSERT INTO integration.provider(id,code,name) VALUES(1,'demo','测试');
INSERT INTO integration.credential(id,provider_id,category_id,name,purpose) VALUES(1,1,1,'地图服务','map');
DO $check$
BEGIN
 IF NOT EXISTS(SELECT FROM device.communication_daily WHERE business_date='2026-01-02' AND total_ack_ms=150)
 THEN RAISE EXCEPTION '通信时间或耗时错误'; END IF;
 IF (SELECT count(*) FROM device.latest_location)<>2 THEN RAISE EXCEPTION '最新定位缺失'; END IF;
 BEGIN
  INSERT INTO integration.model_config(id,credential_id,model_name) VALUES(1,1,'demo');
  RAISE EXCEPTION '地图凭证用于模型';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 INSERT INTO device.ota_target(id,task_id,batch_id,device_id,hardware_id,hardware_code,status,reason)
 VALUES(2,1,1,2,1,'001A','failed','超时');
 IF NOT EXISTS(SELECT FROM device.work_item WHERE source_id=2 AND kind='ota_failed') THEN RAISE EXCEPTION '遗漏失败'; END IF;
 UPDATE device.ota_target SET reviewed_at=now(),reviewed_by=9 WHERE id=2;
 IF EXISTS(SELECT FROM device.work_item WHERE source_id=2 AND kind='ota_failed') THEN RAISE EXCEPTION '已复核仍待办'; END IF;
END;
$check$;
SELECT 'PASS' AS v2_tests;
