-- 账号映射候选，仅查询。两端同号时，Web 沿用旧 ID，小程序需由服务分配雪花 ID。
-- 禁止把结果作为已授权账号直接导入。目标账号默认停用，密码与手机号验证状态重新建立。
WITH candidates AS (
    SELECT 'web' AS client, a.id AS source_id, a.id AS target_id,
           btrim(a.username) AS username,
           coalesce(nullif(btrim(a.nickname), ''), btrim(a.username)) AS display_name,
           nullif(btrim(a.mobile), '') AS mobile
    FROM identity.admin a
    UNION ALL
    SELECT 'mini', m.id, CASE WHEN a.id IS NULL THEN m.id END,
           NULL, coalesce(nullif(btrim(m.nickname), ''), '小程序用户'), btrim(m.mobile)
    FROM identity.mini_user m LEFT JOIN identity.admin a ON a.id = m.id
), checked AS (
    SELECT client, source_id, target_id,
           CASE
             WHEN target_id IS NULL THEN 'allocate_snowflake'
             WHEN EXISTS (SELECT 1 FROM identity.sys_user u WHERE u.id = c.target_id)
               THEN 'review_existing_id'
             WHEN length(display_name) > 100 OR length(mobile) > 20 THEN 'review_length'
             WHEN client = 'web' AND (
                 nullif(username, '') IS NULL OR length(username) > 64 OR
                 count(*) OVER (PARTITION BY client, lower(username)) > 1 OR
                 EXISTS (SELECT 1 FROM identity.sys_user u
                         WHERE u.client = 'web' AND lower(u.username) = lower(c.username))
             ) THEN 'review_username'
             WHEN client = 'mini' AND (
                 nullif(mobile, '') IS NULL OR
                 count(*) OVER (PARTITION BY client, mobile) > 1 OR
                 EXISTS (SELECT 1 FROM identity.sys_user u
                         WHERE u.client = 'mini' AND u.mobile = c.mobile)
             ) THEN 'review_mobile'
             ELSE 'ready_disabled'
           END AS decision
    FROM candidates c
)
SELECT client, source_id, target_id, decision FROM checked ORDER BY client, source_id;
