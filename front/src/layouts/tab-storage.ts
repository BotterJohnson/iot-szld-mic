import { session } from "@/api/session";
import { type AccountRoute, accountAccess } from "@/features/account/access";

const key = "ui.workspace.tabs.v1";

// 可跨刷新保留的普通筛选。自由输入、详情目标和编辑状态不在此列。
export type TabFilters = {
  client?: "web" | "mini";
  page?: number;
  pageSize?: 10 | 20 | 50;
  enabled?: boolean;
  status?: "" | "enabled" | "disabled";
};

// 仅使用本页会话存储，刷新后仍须以后端恢复的身份与菜单为准。
interface TabSnapshot {
  owner: string;
  expiresAt: number;
  routes: AccountRoute[];
  filters: Partial<Record<AccountRoute, TabFilters>>;
  collapsed: string[];
}

// 侧栏与持久化统一使用内建分组编号，不依赖服务端返回的标题。
export function navGroup(
  route: AccountRoute,
): "account" | "identity" | "mini" | "device" | "rhythm" | "platform" {
  if (route.startsWith("/platform/")) return "platform";
  if (route.startsWith("/rhythm/")) return "rhythm";
  if (
    [
      "/devices",
      "/device-catalog",
      "/device-location",
      "/location-policies",
      "/firmware",
      "/ota",
    ].includes(route)
  )
    return "device";
  if (route === "/identity/mini-users") return "mini";
  return route.startsWith("/account") ? "account" : "identity";
}

// 分页遵循接口正 int32 约束，只挑选本路由可使用的枚举和布尔值。
function filtersFor(
  route: AccountRoute,
  source: TabFilters | undefined,
  permissions: string[],
): TabFilters {
  // 设备查询与选中目标只随打开的标签保留，不跨刷新恢复。
  if (["device", "rhythm", "platform"].includes(navGroup(route))) return {};
  if (!source || typeof source !== "object" || route.startsWith("/account")) return {};
  const { client, page, pageSize, enabled, status } = source;
  const result: TabFilters = {};
  if (typeof page === "number" && Number.isInteger(page) && page > 0 && page <= 2_147_483_647)
    result.page = page;
  if (route === "/identity/users" || route === "/identity/mini-users") {
    if (!permissions.includes("user.read")) return {};
    // 旧记录缺省时保持每页 20 条的页码；未知条数对应的页码不能沿用。
    if (pageSize === 10 || pageSize === 20 || pageSize === 50) result.pageSize = pageSize;
    else if (pageSize !== undefined) delete result.page;
    if (typeof enabled === "boolean") result.enabled = enabled;
    return result;
  }
  if (client === "mini" && !permissions.includes("mini.manage")) return {};
  if (client === "web" || client === "mini") result.client = client;
  if (route !== "/identity/roles") delete result.page;
  if (
    (route === "/identity/roles" ||
      route === "/identity/menus" ||
      route === "/identity/permissions") &&
    (status === "" || status === "enabled" || status === "disabled")
  )
    result.status = status;
  return result;
}

// 只移除本功能的键，不影响主题、侧栏和其他页面偏好。
function clearStorage() {
  try {
    sessionStorage.removeItem(key);
  } catch {
    // 浏览器禁止存储时，页面仍可继续使用。
  }
}

// 先核对当前会话，再按最新授权重建字段，避免把未知数据带回存储。
function snapshot(
  routes?: readonly AccountRoute[],
  groups?: readonly string[],
): TabSnapshot | undefined {
  const state = session.getSnapshot();
  if (state.status !== "authenticated") return;
  const { profile, expiresAt } = state;
  if (Date.now() >= expiresAt) {
    clearStorage();
    return;
  }
  let saved: Partial<TabSnapshot> | undefined;
  try {
    const raw = sessionStorage.getItem(key);
    if (raw) {
      const item: Partial<TabSnapshot> | null = JSON.parse(raw);
      if (item?.owner === profile.userId && item.expiresAt === expiresAt) saved = item;
      else clearStorage();
    }
  } catch {
    clearStorage();
  }
  const allowed = new Set<AccountRoute>();
  const allowedGroups = new Set<string>();
  for (const link of accountAccess(profile).links) {
    allowed.add(link.route);
    allowedGroups.add(navGroup(link.route));
  }
  const collapsed = new Set<string>();
  const folded = groups ?? saved?.collapsed;
  if (Array.isArray(folded)) {
    for (const group of folded) if (allowedGroups.has(group)) collapsed.add(group);
  }
  const ordered = new Set<AccountRoute>();
  const requested = routes ?? saved?.routes;
  if (Array.isArray(requested)) {
    for (const route of requested) if (allowed.has(route)) ordered.add(route);
  }
  const filters: TabSnapshot["filters"] = {};
  for (const route of ordered) {
    const data = filtersFor(route, saved?.filters?.[route], profile.permissions);
    if (Object.keys(data).length) filters[route] = data;
  }
  return {
    owner: profile.userId,
    expiresAt,
    routes: [...ordered],
    filters,
    collapsed: [...collapsed],
  };
}

// 写入失败时不让旧标签在下次刷新中重新出现。
function save(value?: TabSnapshot) {
  if (!value) return;
  if (!value.routes.length && !value.collapsed.length) {
    clearStorage();
    return;
  }
  try {
    sessionStorage.setItem(key, JSON.stringify(value));
  } catch {
    clearStorage();
  }
}

// 首次恢复的 loading 等待 Cookie 验证；已经登录后离开会话则立即清理，不等注销响应。
export function watchTabSession() {
  let active = session.getSnapshot().status === "authenticated";
  // 权限更新时同步裁掉失效标签、分组和条件，防止以后重新获权时恢复旧内容。
  return session.subscribe(() => {
    const { status } = session.getSnapshot();
    if (status === "authenticated") save(snapshot());
    else if (active || status !== "loading") clearStorage();
    active = status === "authenticated";
  });
}

// 活动页由当前地址决定，恢复时仅取授权范围内的打开顺序。
export function loadTabs(): AccountRoute[] {
  return snapshot()?.routes ?? [];
}

// 保存本次仍打开的页面。
export function saveTabs(routes: readonly AccountRoute[]): void {
  save(snapshot(routes));
}

// 按当前会话和路由恢复筛选，默认值由业务页自行决定。
export function readFilters(route: AccountRoute): TabFilters {
  return snapshot()?.filters[route] ?? {};
}

// 从最新快照中替换单页条件，忽略已经关闭或撤权页面的延迟回调。
export function writeFilters(route: AccountRoute, value: TabFilters): void {
  const state = session.getSnapshot();
  const tabs = snapshot();
  if (state.status !== "authenticated" || !tabs?.routes.includes(route)) return;
  const filters = filtersFor(route, value, state.profile.permissions);
  if (Object.keys(filters).length) tabs.filters[route] = filters;
  else delete tabs.filters[route];
  save(tabs);
}

// 重置指定页面，不改变其他标签的顺序和条件。
export function clearFilters(route: AccountRoute): void {
  writeFilters(route, {});
}

// 恢复当前授权菜单中仍然存在的收起分组。
export function loadCollapsed(): string[] {
  return snapshot()?.collapsed ?? [];
}

// 只更新分组，保留同时变更的标签和条件。
export function saveCollapsed(groups: readonly string[]): void {
  save(snapshot(undefined, groups));
}
