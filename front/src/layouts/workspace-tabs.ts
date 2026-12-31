import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import type { AccountRoute } from "@/features/account/access";
import type { TabAction } from "./tab-bar";
import type { TabGuardState } from "./tab-guard";
import { clearFilters, loadTabs, saveTabs } from "./tab-storage";
import {
  canDiscard,
  moveTab,
  planAction,
  restoreTabs,
  syncTabs,
  type TabLink,
  type WorkspaceTab,
} from "./workspace-tabs-state";

// 关闭当前页时只在路由提交前保留旧页面，避免短暂出现空工作区。
interface TabState {
  tabs: WorkspaceTab[];
  closing?: AccountRoute;
}

// 工作区按会话挂载。当前地址唯一决定选中页，直达无权地址时不擅自导航。
export function useWorkspaceTabs(
  links: readonly TabLink[],
  active: AccountRoute | undefined,
  navigate: (route: AccountRoute) => void,
) {
  const [state, setState] = useState<TabState>(
    // 会话存储仅提供顺序和已授权筛选，不恢复表单。
    () => ({ tabs: restoreTabs(loadTabs(), links, active) }),
  );
  const tabs = syncTabs(state.tabs, links, active, state.closing);
  const closing = state.closing === active ? state.closing : undefined;
  // 先收敛到最新菜单和路由再渲染子页面，撤权无需等待副作用或编辑确认。
  if (tabs !== state.tabs || closing !== state.closing) setState({ tabs, closing });
  const guards = useRef(new Map<AccountRoute, TabGuardState>());
  const current = useRef({ tabs, active, closing, navigate });
  // 稳定的事件处理器只访问最近已提交的界面，避免重排和异步导航捕获旧标签。
  useLayoutEffect(() => {
    current.current = { tabs, active, closing, navigate };
  }, [tabs, active, closing, navigate]);
  // 在业务页面的普通效果写入筛选之前保存路由；清除已关和已撤权页面的筛选和保护。
  useLayoutEffect(() => {
    const routes: AccountRoute[] = [];
    for (const tab of tabs) if (tab.route !== closing) routes.push(tab.route);
    saveTabs(routes);
    for (const route of guards.current.keys())
      if (!routes.includes(route)) guards.current.delete(route);
  }, [tabs, closing]);
  // 浏览器刷新或关闭窗口时交由浏览器确认一次。
  useEffect(() => {
    // 同时保护后台页的修改和未确认提交。
    function protect(event: BeforeUnloadEvent) {
      if (!guards.current.size) return;
      event.preventDefault();
      event.returnValue = true;
    }
    window.addEventListener("beforeunload", protect);
    // 离开工作区后不影响后续登录。
    return () => window.removeEventListener("beforeunload", protect);
  }, []);
  const onGuardChange = useCallback(
    // 每页只保留保护标记，编辑清空后立即解除。
    (route: AccountRoute, guard: TabGuardState) => {
      if (guard.busy || guard.dirty) guards.current.set(route, guard);
      else guards.current.delete(route);
    },
    [],
  );
  const confirmLeave = useCallback(
    // 仅供用户主动退出使用。
    () => canDiscard(guards.current.keys(), guards.current, "logout"),
    [],
  );
  const onActivate = useCallback(
    // 激活已打开标签，不在地址提交前提前改变选中项。
    (route: AccountRoute) => {
      const view = current.current;
      if (route === view.active) return;
      for (const tab of view.tabs) if (tab.route === route) return view.navigate(route);
    },
    [],
  );
  const onReorder = useCallback(
    // 拖动只影响顺序，不改变当前地址。
    (from: AccountRoute, to: AccountRoute) => {
      const view = current.current;
      if (view.closing) return;
      const ordered = moveTab(view.tabs, from, to);
      if (ordered !== view.tabs) setState({ tabs: ordered });
    },
    [],
  );
  const onAction = useCallback(
    // 校验整批变更后再执行，拒绝时不清存储、不卸载任何页面。
    (action: TabAction, route: AccountRoute) => {
      const view = current.current;
      if (view.closing) return;
      const plan = planAction(view.tabs, view.active, action, route);
      if (plan.tabs === view.tabs) return;
      const affected = action === "refresh" ? [route] : plan.removed;
      if (!canDiscard(affected, guards.current, action)) return;
      for (const item of affected) guards.current.delete(item);
      if (action === "refresh") clearFilters(route);
      if (plan.destination && view.active) {
        const remaining = view.tabs.filter(
          // 未完成导航期间保留当前页，其他应关闭的后台页面立即移除。
          (tab) => tab.route === view.active || !plan.removed.includes(tab.route),
        );
        setState({ tabs: remaining, closing: view.active });
        view.navigate(plan.destination);
      } else setState({ tabs: plan.tabs });
    },
    [],
  );
  return { tabs, onActivate, onReorder, onAction, onGuardChange, confirmLeave };
}
