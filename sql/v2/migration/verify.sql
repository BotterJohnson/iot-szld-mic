-- 当前本地快照的验收基线。源库变化后应重新审查，禁止自动降低门槛。
DO $verify$
BEGIN
    IF (SELECT count(*) FROM device.device_capability_override)<>11120
       OR (SELECT count(*) FROM device.ota_setting)<>2224
       OR (SELECT count(*) FROM device.location_task)<>52
       OR (SELECT count(*) FROM platform.sys_file)<>218
       OR (SELECT count(*) FROM rhythm.level)<>238
       OR (SELECT count(*) FROM rhythm.segment)<>1375
       OR (SELECT count(*) FROM identity.sys_user_role)<>14
       OR (SELECT count(*) FROM integration.model_config)<>2
       OR (SELECT count(*) FROM integration.voice_capability)<>3
    THEN RAISE EXCEPTION '本批关联数量与快照基线不一致'; END IF;
    IF EXISTS(SELECT FROM device.location_task t LEFT JOIN identity.sys_user u
              ON u.id=t.operator_id AND u.client='web' WHERE u.id IS NULL)
       OR EXISTS(SELECT FROM identity.sys_role_field WHERE access_level<>'read')
       OR EXISTS(SELECT FROM integration.model_config WHERE enabled)
       OR EXISTS(SELECT FROM integration.voice_capability WHERE enabled)
       OR EXISTS(SELECT FROM device.ota_task)
    THEN RAISE EXCEPTION '跨服务引用或自动执行边界异常'; END IF;
    IF (SELECT count(*) FROM device.device) <> 2224
       OR (SELECT count(*) FROM device.device_state) <> 2224
       OR EXISTS (SELECT FROM device.device d LEFT JOIN device.device_state s ON s.device_id=d.id WHERE s.id IS NULL)
    THEN RAISE EXCEPTION '设备档案或快照不完整'; END IF;
    IF (SELECT count(*) FROM identity.sys_user) <> 14
       OR EXISTS (SELECT FROM identity.sys_user WHERE enabled OR password_hash IS NOT NULL)
       OR EXISTS (SELECT FROM identity.sys_role_permission)
       OR EXISTS (SELECT FROM identity.sys_role WHERE enabled OR device_scope <> 'none')
    THEN RAISE EXCEPTION '账号数量或权限隔离异常'; END IF;
    IF (SELECT count(*) FROM device.location_fix) <> 17
       OR EXISTS (SELECT FROM device.location_task WHERE status NOT IN ('success','failed'))
       OR EXISTS (SELECT FROM device.location_policy WHERE enabled)
    THEN RAISE EXCEPTION '定位历史异常'; END IF;
    IF (SELECT count(*) FROM device.firmware) <> 3
       OR EXISTS (SELECT FROM device.firmware f LEFT JOIN platform.sys_file a ON a.id=f.file_id
                  WHERE a.id IS NULL OR a.status <> 'pending' OR f.enabled)
    THEN RAISE EXCEPTION '固件未隔离'; END IF;
    IF (SELECT count(*) FROM rhythm.release_version) <> 3
       OR EXISTS (SELECT FROM rhythm.release_version WHERE status <> 'draft' OR is_default)
       OR EXISTS (SELECT FROM rhythm.level l LEFT JOIN rhythm.level_payload p ON p.level_id=l.id WHERE p.level_id IS NULL)
    THEN RAISE EXCEPTION '律动草稿或分段异常'; END IF;
    IF (SELECT count(*) FROM integration.delivery_log) <> 292
       OR EXISTS (SELECT FROM integration.credential_item)
       OR EXISTS (SELECT FROM integration.provider WHERE enabled)
       OR EXISTS (SELECT FROM integration.credential WHERE enabled)
    THEN RAISE EXCEPTION '下发记录或凭证隔离异常'; END IF;
END
$verify$;
