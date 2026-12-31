import {
  ArrowUpCircle,
  ChevronDown,
  CirclePlus,
  Eye,
  Inbox,
  KeyRound,
  LoaderCircle,
  LockKeyhole,
  type LucideIcon,
  Pencil,
  Power,
  ScanEye,
  Settings2,
  ShieldCheck,
  Trash2,
  Users,
} from "lucide-react";
import { motion, useReducedMotion } from "motion/react";
import { type CSSProperties, type ReactNode, useId, useState } from "react";
import { type Client, listPermissions, type Permission, savePermission } from "./menus-api";
import { Catalog, type CatalogCardsProps } from "./menus-catalog";
import { Field } from "./ui";
import "./permissions.css";

const resourceNames = new Map([
  ["account", "个人主页"],
  ["login_log", "登录记录"],
  ["user", "用户"],
  ["group", "用户组"],
  ["role", "角色"],
  ["permission", "权限"],
  ["menu", "菜单"],
  ["device_scope", "设备范围"],
  ["field_scope", "字段权限"],
  ["mini", "小程序"],
  ["device", "设备"],
  ["firmware", "固件"],
]);

const actionIcons = new Map<string, [LucideIcon, "blue" | "indigo" | "teal"]>([
  ["read", [Eye, "blue"]],
  ["view", [Eye, "blue"]],
  ["create", [CirclePlus, "teal"]],
  ["update", [Pencil, "indigo"]],
  ["delete", [Trash2, "indigo"]],
  ["status", [Power, "indigo"]],
  ["approve", [ShieldCheck, "teal"]],
  ["reset_password", [LockKeyhole, "indigo"]],
  ["members", [Users, "indigo"]],
  ["assign", [Users, "indigo"]],
  ["grant", [ShieldCheck, "indigo"]],
  ["preview", [ScanEye, "blue"]],
  ["manage", [Settings2, "indigo"]],
  ["upgrade", [ArrowUpCircle, "teal"]],
]);

// 同时匹配资源标题、动作名称和完整编码，允许自定义资源沿用原始编码。
export function matchesPermission(item: Permission, keyword: string) {
  return `${item.name} ${item.code} ${resourceNames.get(item.resource) ?? item.resource}`
    .toLowerCase()
    .includes(keyword);
}

// 只在筛选变化时平移分组和卡片，避免文字被缩放或打断手动收放。
function useFilterMotion(filter: string) {
  const reduce = useReducedMotion();
  return {
    layout: reduce ? false : "position",
    layoutDependency: filter,
    transition: { duration: 0.2, ease: "easeOut" },
  } as const;
}

// 卡片按动作选择图标，名称和完整编码均沿用服务端字典。
function PermissionCard({
  item,
  selected,
  movement,
  children,
}: {
  item: Permission;
  selected: boolean;
  movement: ReturnType<typeof useFilterMotion>;
  children: ReactNode;
}) {
  const [Icon, tone] = actionIcons.get(item.action) ?? [KeyRound, "blue"];
  return (
    <motion.article
      {...movement}
      className="permission-card"
      aria-label={item.name}
      data-selected={selected}
      data-enabled={item.enabled}
    >
      <span className="permission-icon" data-tone={tone}>
        <Icon aria-hidden />
      </span>
      <h4 className="permission-name">{item.name}</h4>
      <code className="permission-code">{item.code}</code>
      {children}
    </motion.article>
  );
}

// 按接口首次出现的资源顺序归组，保留自定义资源和未识别的动作。
function PermissionCards({
  client,
  filter,
  rows,
  loading,
  empty,
  selectedId,
  actions,
}: CatalogCardsProps<Permission>) {
  const prefix = useId();
  const movement = useFilterMotion(filter);
  const [saved, setSaved] = useState(new Set<string>());
  const [temporary, setTemporary] = useState({ filter, keys: new Set<string>() });
  // 新筛选条件直接展开命中项；筛选内仍可收起，清空后回到两端各自的选择。
  if (temporary.filter !== filter) setTemporary({ filter, keys: new Set<string>() });
  const collapsed = filter ? temporary.keys : saved;
  // 仅切换当前入口的目标资源。
  function toggle(key: string) {
    const next = new Set(collapsed);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    if (filter) setTemporary({ filter, keys: next });
    else setSaved(next);
  }
  const groups = new Map<string, Permission[]>();
  for (const item of rows) {
    const group = groups.get(item.resource);
    if (group) group.push(item);
    else groups.set(item.resource, [item]);
  }
  if (!rows.length) {
    return (
      <div className="id-empty" role="status">
        {loading ? <LoaderCircle className="id-spin" aria-hidden /> : <Inbox aria-hidden />}
        {loading ? "正在加载…" : empty}
      </div>
    );
  }
  return (
    <div className="permission-groups" aria-busy={loading}>
      {Array.from(
        groups,
        // 已知资源提供中文标题，自定义资源直接显示原始编码。
        ([resource, items]) => {
          const name = resourceNames.get(resource);
          const label = name ? `${name} ${resource}` : resource;
          const id = `${prefix}-${resource}`;
          const key = `${client}:${resource}`;
          const expanded = !collapsed.has(key);
          return (
            <motion.section
              {...movement}
              className="permission-group"
              key={key}
              aria-label={label}
              data-expanded={expanded}
              style={{ "--permission-count": items.length } as CSSProperties}
            >
              <h3>
                <button
                  className="permission-toggle"
                  type="button"
                  aria-label={`${label}，${items.length} 项动作`}
                  aria-expanded={expanded}
                  aria-controls={id}
                  onClick={
                    // 原生按钮同时支持点击、回车及空格。
                    () => toggle(key)
                  }
                >
                  <ChevronDown className="permission-chevron" aria-hidden />
                  {name && <span className="permission-title">{name}</span>}
                  <code className="permission-resource">{resource}</code>
                  <span className="permission-total">{items.length}</span>
                </button>
              </h3>
              <div className="permission-fold" id={id} inert={!expanded}>
                <div className="permission-clip">
                  <div className="permission-grid">
                    {items.map(
                      // 卡片和操作始终对应同一动作。
                      (item) => (
                        <PermissionCard
                          key={item.id}
                          item={item}
                          selected={item.id === selectedId}
                          movement={movement}
                        >
                          {actions(item)}
                        </PermissionCard>
                      ),
                    )}
                  </div>
                </div>
              </div>
            </motion.section>
          );
        },
      )}
    </div>
  );
}

// 编辑仅更新显示名，新建按资源和动作分段提交。
function save(client: Client, form: FormData, item?: Permission) {
  const name = String(form.get("name") ?? "").trim();
  if (!name) return "请输入动作名称。";
  return savePermission(
    client,
    {
      name,
      resource: item?.resource ?? String(form.get("resource")),
      action: item?.action ?? String(form.get("action")),
    },
    item?.id,
  );
}

const pattern = "[a-z][a-z0-9_]{0,63}";
const hint = "以小写字母开头，只能包含小写字母、数字和下划线。";

// 实时展示最终动作编码，编辑时不允许改变资源与动作。
export function PermissionFields({ item }: { item?: Permission }) {
  const [resource, setResource] = useState("");
  const [action, setAction] = useState("");
  return (
    <>
      <Field label="动作名称">
        <input
          name="name"
          defaultValue={item?.name}
          maxLength={100}
          required
          placeholder="例如 查看设备"
        />
      </Field>
      {!item && (
        <div className="id-stack">
          <div className="id-grid">
            <Field label="资源">
              <input
                name="resource"
                required
                pattern={pattern}
                title={hint}
                maxLength={64}
                placeholder="device"
                value={resource}
                onChange={
                  // 展示填写中的资源段。
                  (event) => setResource(event.target.value)
                }
              />
            </Field>
            <Field label="动作">
              <input
                name="action"
                required
                pattern={pattern}
                title={hint}
                maxLength={64}
                placeholder="read"
                value={action}
                onChange={
                  // 展示填写中的动作段。
                  (event) => setAction(event.target.value)
                }
              />
            </Field>
          </div>
          <div className="id-muted">{hint}</div>
        </div>
      )}
      <Field label="动作编码" hint="编码由资源和动作组成，创建后不可修改。">
        <input
          className="id-code"
          readOnly
          value={item?.code ?? `${resource || "资源"}.${action || "动作"}`}
        />
      </Field>
    </>
  );
}

// 维护动作字典，角色授权通过独立页面管理。
export default function Permissions() {
  return (
    <Catalog
      resource="permission"
      title="权限管理"
      label="动作"
      placeholder="搜索名称、资源或动作编码"
      load={listPermissions}
      matches={matchesPermission}
      Cards={PermissionCards}
      Fields={PermissionFields}
      save={save}
    />
  );
}
