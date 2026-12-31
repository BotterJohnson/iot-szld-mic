-- 只读核对旧结构。仅返回计数，不输出账号、手机号、凭证或业务内容。
-- 所有来源均在 identity 模式。转换映射需经审核，再另行执行写入。
WITH old_roles AS (
    SELECT role_id, 'web' AS client FROM identity.admin_role
    UNION
    SELECT role_id, 'mini' FROM identity.mini_user
), summary AS (
    SELECT 'web_accounts' AS metric, count(*) AS amount FROM identity.admin
    UNION ALL SELECT 'mini_accounts', count(*) FROM identity.mini_user
    UNION ALL SELECT 'duplicate_user_ids', count(*)
        FROM identity.admin a JOIN identity.mini_user m ON m.id = a.id
    UNION ALL SELECT 'web_username_conflicts', count(*) FROM (
        SELECT lower(btrim(username)) FROM identity.admin
        GROUP BY lower(btrim(username)) HAVING count(*) > 1
    ) conflicts
    UNION ALL SELECT 'invalid_web_username', count(*) FROM identity.admin
        WHERE nullif(btrim(username), '') IS NULL OR length(btrim(username)) > 64
    UNION ALL SELECT 'invalid_mini_mobile', count(*) FROM identity.mini_user
        WHERE nullif(btrim(mobile), '') IS NULL OR length(btrim(mobile)) > 20
    UNION ALL SELECT 'roles_in_both_clients', count(*) FROM (
        SELECT role_id FROM old_roles GROUP BY role_id HAVING count(*) > 1
    ) shared_roles
    UNION ALL SELECT 'roles_to_classify', count(*) FROM identity.role_group
    UNION ALL SELECT 'rules_to_classify', count(*) FROM identity.permission_rule
    UNION ALL SELECT 'web_role_edges', count(*) FROM identity.admin_role
    UNION ALL SELECT 'role_permission_edges', count(*) FROM identity.role_permission
    UNION ALL SELECT 'mini_field_edges', count(*) FROM identity.mini_field_rule
    UNION ALL SELECT 'write_without_read', count(*) FROM identity.mini_field_rule
        WHERE can_write AND NOT can_read
)
SELECT metric, amount FROM summary ORDER BY metric;
