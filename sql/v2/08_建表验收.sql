-- 仅检查本批新增对象，数据写入前执行。
DO $verify$
DECLARE
    rel regclass;
    has_data boolean;
    columns_checked int := 0;
BEGIN
    FOREACH rel IN ARRAY ARRAY[
        'device.location_policy'::regclass,
        'device.location_setting'::regclass,
        'device.location_task'::regclass,
        'device.location_fix'::regclass,
        'device.location_review'::regclass,
        'device.heartbeat_sample'::regclass,
        'device.connectivity_period'::regclass,
        'device.command_log'::regclass,
        'device.fault'::regclass,
        'device.fault_attachment'::regclass,
        'device.repair_record'::regclass,
        'device.firmware'::regclass,
        'device.ota_setting'::regclass,
        'device.ota_task'::regclass,
        'device.ota_batch'::regclass,
        'device.ota_target'::regclass,
        'alert.rule'::regclass,
        'alert.rule_device'::regclass,
        'alert.event'::regclass,
        'alert.event_action'::regclass,
        'alert.notification'::regclass,
        'integration.service_category'::regclass,
        'integration.provider'::regclass,
        'integration.credential'::regclass,
        'integration.credential_item'::regclass,
        'integration.model_config'::regclass,
        'integration.voice_capability'::regclass,
        'integration.delivery_policy'::regclass,
        'integration.delivery_log'::regclass,
        'integration.api_client'::regclass,
        'integration.endpoint'::regclass,
        'integration.api_grant'::regclass,
        'integration.grant_device'::regclass,
        'integration.call_log'::regclass,
        'assistant.conversation'::regclass,
        'assistant.message'::regclass,
        'assistant.report'::regclass,
        'assistant.knowledge_document'::regclass,
        'assistant.knowledge_chunk'::regclass
    ] LOOP
        IF NOT EXISTS (SELECT FROM pg_constraint c JOIN pg_attribute a ON a.attrelid=c.conrelid
            WHERE c.conrelid=rel AND contype='p' AND conkey=ARRAY[a.attnum] AND a.attname='id'
              AND a.atttypid='bigint'::regtype AND NOT a.atthasdef AND a.attidentity='' AND a.attgenerated='')
        THEN RAISE EXCEPTION '主键不符合约定 %',rel; END IF;
        IF coalesce(obj_description(rel,'pg_class'),'') !~ '[一-龥]' OR EXISTS (
            SELECT FROM pg_attribute WHERE attrelid=rel AND attnum>0 AND NOT attisdropped
            AND coalesce(col_description(rel,attnum),'') !~ '[一-龥]')
        THEN RAISE EXCEPTION '中文注释缺失 %',rel; END IF;
        EXECUTE format('SELECT EXISTS(SELECT FROM %s)',rel) INTO has_data;
        IF has_data THEN RAISE EXCEPTION '存在数据 %',rel; END IF;
        columns_checked := columns_checked + (SELECT count(*) FROM pg_attribute WHERE attrelid=rel AND attnum>0 AND NOT attisdropped);
    END LOOP;
    PERFORM 'device.ota_result'::regclass,'device.latest_location'::regclass,
            'device.work_item'::regclass,'device.communication_daily'::regclass;
    RAISE NOTICE '通过：39 张空表、% 个字段、4 个视图',columns_checked;
END;
$verify$;
