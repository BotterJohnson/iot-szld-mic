-- 仅在身份服务内使用，按请求检查有效角色。组树不参与角色继承。
SET LOCAL search_path = identity, pg_catalog;

CREATE VIEW effective_role AS
WITH assigned AS (
    SELECT client, user_id, role_id FROM sys_user_role
    UNION
    SELECT ug.client, ug.user_id, gr.role_id
    FROM sys_user_group ug
    JOIN sys_group g ON (g.client, g.id) = (ug.client, ug.group_id)
    JOIN sys_group_role gr ON (gr.client, gr.group_id) = (ug.client, ug.group_id)
    WHERE g.enabled
)
SELECT a.client, a.user_id, a.role_id, r.device_scope
FROM assigned a
JOIN sys_user u ON (u.client, u.id) = (a.client, a.user_id)
JOIN sys_role r ON (r.client, r.id) = (a.client, a.role_id)
WHERE u.enabled AND r.enabled
  AND (u.client = 'web' OR u.mobile_verified_at IS NOT NULL);

-- 设备必须已由设备服务确认存在。动作和范围必须命中同一个角色。
-- 传入待写字段时，该角色还必须具备所有字段的写权限。未知字段默认拒绝。
CREATE FUNCTION can_access_device(
    p_client text, p_user bigint, p_action text, p_device bigint,
    p_write_fields text[] DEFAULT ARRAY[]::text[]
) RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER
SET search_path = pg_catalog, identity, pg_temp
AS $access$
    SELECT EXISTS (
        SELECT 1
        FROM effective_role r
        JOIN sys_role_permission rp ON (rp.client, rp.role_id) = (r.client, r.role_id)
        JOIN sys_permission p ON (p.client, p.id) = (rp.client, rp.permission_id)
        WHERE r.client = p_client AND r.user_id = p_user AND p_device IS NOT NULL
          AND p.enabled AND p.code = p_action
          AND (r.device_scope = 'all' OR (r.device_scope = 'selected' AND EXISTS (
              SELECT 1 FROM sys_role_device d
              WHERE (d.client, d.role_id, d.device_id) = (r.client, r.role_id, p_device)
          )))
          AND p_write_fields IS NOT NULL AND NOT EXISTS (
              SELECT 1 FROM unnest(p_write_fields) AS f(code)
              WHERE NOT EXISTS (
                  SELECT 1 FROM sys_role_field rf
                  WHERE (rf.client, rf.role_id, rf.field_code) = (r.client, r.role_id, f.code)
                    AND rf.access_level = 'write'
              )
          )
    );
$access$;
COMMENT ON FUNCTION can_access_device(text,bigint,text,bigint,text[]) IS '按用户、动作、设备和可选写入字段校验同一角色授权';

-- 仅返回满足全部动作权限的页面。目录由可见子页面向上生成，不能借菜单授权接口。
CREATE VIEW visible_page AS
SELECT DISTINCT r.client, r.user_id, m.id AS menu_id
FROM effective_role r
JOIN sys_role_menu rm ON (rm.client, rm.role_id) = (r.client, r.role_id)
JOIN sys_menu m ON (m.client, m.id) = (rm.client, rm.menu_id)
WHERE m.enabled AND m.kind = 'page'
  AND EXISTS (SELECT 1 FROM sys_menu_permission mp
              WHERE (mp.client, mp.menu_id) = (m.client, m.id))
  AND NOT EXISTS (
      SELECT 1 FROM sys_menu_permission mp
      JOIN sys_permission p ON (p.client, p.id) = (mp.client, mp.permission_id)
      WHERE (mp.client, mp.menu_id) = (m.client, m.id)
        AND (NOT p.enabled OR NOT EXISTS (
             SELECT 1 FROM sys_role_permission rp
             WHERE (rp.client, rp.role_id, rp.permission_id) = (r.client, r.role_id, p.id)
        ))
  );
