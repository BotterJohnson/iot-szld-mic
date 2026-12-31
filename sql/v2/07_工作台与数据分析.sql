-- 均按设备保留过滤键，用户可见范围由服务在聚合前限定。
SET LOCAL search_path = device, pg_catalog;

CREATE VIEW ota_result AS
SELECT x.id, x.task_id, x.batch_id, x.device_id, t.firmware_id, t.target_version,
       x.status, x.progress, x.transferred_at, x.reported_at, x.reported_version,
       CASE WHEN x.status <> 'transferred' THEN 'not_transferred'
            WHEN x.reported_at IS NULL THEN 'pending'
            WHEN x.reported_version = t.target_version THEN 'confirmed'
            ELSE 'mismatch' END AS confirmation
FROM ota_target x JOIN ota_task t ON t.id=x.task_id;
COMMENT ON VIEW ota_result IS '逐台升级结果，传输完成后仅依据新心跳确认版本';

CREATE VIEW latest_location AS
SELECT DISTINCT ON (device_id) device_id, id, longitude, latitude, coordinate_system,
       accuracy_m, province, city, district, address, located_at
FROM location_fix ORDER BY device_id, located_at DESC, id;
COMMENT ON VIEW latest_location IS '设备最新定位，地域统计从设备表左连接以保留未定位设备';

CREATE VIEW work_item AS
SELECT device_id, 'fault'::text AS kind, id AS source_id, created_at FROM fault WHERE status<>'closed'
UNION ALL
SELECT device_id, 'location_review', id, created_at FROM location_review WHERE status='pending'
UNION ALL
SELECT device_id, 'ota_failed', id, created_at FROM ota_target WHERE status='failed' AND reviewed_at IS NULL;
COMMENT ON VIEW work_item IS '工作台待核查来源，保留原记录标识，由调用方限定时间范围';

CREATE VIEW communication_daily AS
SELECT device_id, (sent_at AT TIME ZONE 'Asia/Shanghai')::date AS business_date,
       count(*) AS sent_count, count(*) FILTER (WHERE status='timeout') AS timeout_count,
       count(ack_at) AS ack_count,
       sum(extract(epoch FROM (ack_at-sent_at))*1000) AS total_ack_ms
FROM command_log WHERE sent_at IS NOT NULL GROUP BY 1,2;
COMMENT ON VIEW communication_daily IS '设备每日指令统计，跨设备按总应答耗时和应答数计算均值';
