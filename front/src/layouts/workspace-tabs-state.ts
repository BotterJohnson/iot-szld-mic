import type { AccountRoute } from "@/features/account/access";
import type { TabAction } from "./tab-bar";
import type { TabGuardState } from "./tab-guard";

// 菜单提供合法路由与最新标题。
export interface TabLink {
  route: AccountRoute;
  title: string;
}

// 已访问标签保留页面实例，只有局部刷新才改变版本。
export interface WorkspaceTab extends TabLink {
  revision: number;
  visited: boolean;
}

const home = "/account";

// 仅恢复账号获准的标签顺序。未实际访问的页面不得加载模块或请求数据。
export function restoreTabs(
  routes: readonly AccountRoute[],
  links: readonly TabLink[],
  active?: AccountRoute,
) {
  const previous = routes.map(
    // 标题必须重新读取菜单，不能相信持久化的旧权限信息。
    (route) => ({ route, title: "", revision: 0, visited: false }),
  );
  return syncTabs(previous, links, active);
}

// URL 变化才首次激活页面。无权直达保留其余标签，撤权时立即剔除旧实例。
export function syncTabs(
  previous: WorkspaceTab[],
  links: readonly TabLink[],
  active?: AccountRoute,
  closing?: AccountRoute,
): WorkspaceTab[] {
  const order = new Set<AccountRoute>([home]);
  const old = new Map<AccountRoute, WorkspaceTab>();
  for (const tab of previous) {
    if (tab.route === closing && closing !== active) continue;
    old.set(tab.route, tab);
    order.add(tab.route);
  }
  if (active) order.add(active);
  const next: WorkspaceTab[] = [];
  for (const route of order) {
    const link = links.find(
      // 主页也必须通过当前账号的访问校验。
      (item) => item.route === route,
    );
    if (!link) continue;
    const tab = old.get(route);
    if (tab && tab.title === link.title && (tab.visited || route !== active)) next.push(tab);
    else
      next.push({
        route,
        title: link.title,
        revision: tab?.revision ?? 0,
        visited: !!tab?.visited || route === active,
      });
  }
  return next.length === previous.length &&
    next.every(
      // 链接数组重建但内容未变时沿用标签和页面引用。
      (tab, index) => tab === previous[index],
    )
    ? previous
    : next;
}
// 目标位置使用移动前的下标，防止向右拖动时差一位；禁止移动或覆盖固定主页。
export function moveTab(tabs: WorkspaceTab[], from: AccountRoute, to: AccountRoute) {
  if (from === home || to === home || from === to) return tabs;
  const routes = tabs.map(
    // 排序只看路由，标签同名也不混淆。
    (tab) => tab.route,
  );
  const start = routes.indexOf(from);
  const end = routes.indexOf(to);
  const source = tabs[start];
  if (!source || end < 0) return tabs;
  const next = [...tabs];
  next.splice(start, 1);
  next.splice(end, 0, source);
  return next;
}
// 先计算受影响范围，完成所有保护检查后才能统一卸载。
interface Change {
  tabs: WorkspaceTab[];
  removed: AccountRoute[];
  destination?: AccountRoute;
}

// 根据右键目标裁剪，只有当前页确实被移除才通知路由切换。
export function planAction(
  tabs: WorkspaceTab[],
  active: AccountRoute | undefined,
  action: TabAction,
  target: AccountRoute,
): Change {
  const routes = tabs.map(
    // 以操作发生前的可见顺序定位相邻页面。
    (tab) => tab.route,
  );
  const index = routes.indexOf(target);
  const noop = { tabs, removed: [] };
  const source = tabs[index];
  if (!source) return noop;
  if (action === "refresh") {
    const next = [...tabs];
    next[index] = { ...source, revision: source.revision + 1 };
    return { tabs: next, removed: [] };
  }
  const removed: AccountRoute[] = [];
  // 没有主页时，关闭全部至少留下一个合法页面。无权直达时不主动导航。
  const fallback = routes.includes(home)
    ? home
    : active && routes.includes(active)
      ? active
      : routes[0];
  const next = tabs.filter(
    // 固定页在所有关闭方式下都保留。
    ({ route }, i) => {
      if (route === home || (action === "all" && route === fallback)) return true;
      const close =
        action === "all" ||
        (action === "close" && i === index) ||
        (action === "others" && i !== index) ||
        (action === "left" && i < index) ||
        (action === "right" && i > index);
      if (close) removed.push(route);
      return !close;
    },
  );
  if (!removed.length || !next.length) return noop;
  if (!active || !removed.includes(active)) return { tabs: next, removed };
  const current = routes.indexOf(active);
  const destination =
    next.find(
      // 首选右侧首个保留项，否则取最后一个左邻。
      (tab) => routes.indexOf(tab.route) > current,
    ) ?? next.at(-1);
  return { tabs: next, removed, destination: destination?.route };
}

// 确认只发生在用户操作时，撤权或失效直接卸载。主动退出时允许放弃未确认的提交。
export function canDiscard(
  routes: Iterable<AccountRoute>,
  guards: ReadonlyMap<AccountRoute, TabGuardState>,
  action: TabAction | "logout",
) {
  let dirty = false;
  let busy = false;
  for (const route of routes) {
    const guard = guards.get(route);
    if (!guard) continue;
    dirty ||= guard.dirty;
    busy ||= guard.busy;
  }
  if (!dirty && !busy) return true;
  if (action === "logout")
    return window.confirm(
      `${busy ? "存在正在提交的操作，退出不会撤销已发送的请求。" : ""}${dirty ? "未保存的修改将丢失。" : ""}确定退出登录吗？`,
    );
  const verb = action === "refresh" ? "刷新" : "关闭";
  if (busy) {
    window.alert(`页面正在提交，请待操作完成后再${verb}。`);
    return false;
  }
  return window.confirm(`有修改尚未保存，确定放弃修改并${verb}吗？`);
}
