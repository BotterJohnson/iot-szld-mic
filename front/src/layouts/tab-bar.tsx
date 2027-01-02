import {
  Activity,
  Archive,
  ArrowLeftToLine,
  ArrowRightToLine,
  AudioLines,
  BookOpen,
  CalendarRange,
  ChevronDown,
  CircleUserRound,
  Clock3,
  CloudUpload,
  Cpu,
  FolderLock,
  HardDrive,
  History,
  Inbox,
  KeyRound,
  ListChecks,
  ListMusic,
  ListTree,
  LogIn,
  MapPinned,
  Megaphone,
  Package,
  PanelsTopLeft,
  RotateCw,
  ScrollText,
  ShieldCheck,
  SlidersHorizontal,
  Smartphone,
  UserRoundCog,
  UsersRound,
  X,
} from "lucide-react";
import { DropdownMenu as Menu } from "radix-ui";
import { type KeyboardEvent, useLayoutEffect, useRef, useState } from "react";
import type { AccountRoute } from "@/features/account/access";
import { startDrag } from "./tab-bar-drag";
import "./tab-bar.css";

// 标签操作只描述意图，权限、未保存的编辑和路由切换由工作区统一处理。
export type TabAction = "refresh" | "close" | "others" | "left" | "right" | "all";

// 标题取自已授权的页面菜单，路由既是页面身份也是面板关联键。
interface Tab {
  route: AccountRoute;
  title: string;
}

// 标签只在落下时提交一次排序，避免拖动过程中更新页面数据。
interface TabBarProps {
  tabs: readonly Tab[];
  active?: AccountRoute;
  onActivate: (route: AccountRoute) => void;
  onReorder: (from: AccountRoute, to: AccountRoute) => void;
  onAction: (action: TabAction, route: AccountRoute) => void;
}

export const tabIcons = {
  "/devices": Cpu,
  "/device-catalog": Package,
  "/device-location": MapPinned,
  "/location-policies": CalendarRange,
  "/firmware": HardDrive,
  "/ota": CloudUpload,
  "/rhythm/versions": AudioLines,
  "/rhythm/library": ListMusic,
  "/platform/dictionaries": BookOpen,
  "/platform/parameters": SlidersHorizontal,
  "/platform/files": FolderLock,
  "/platform/login-audit": LogIn,
  "/platform/operations": ScrollText,
  "/platform/jobs": Clock3,
  "/platform/job-logs": ListChecks,
  "/platform/retention": Archive,
  "/platform/notices": Megaphone,
  "/platform/inbox": Inbox,
  "/platform/services": Activity,
  "/account": CircleUserRound,
  "/account/login-records": History,
  "/identity/users": UserRoundCog,
  "/identity/groups": UsersRound,
  "/identity/roles": ShieldCheck,
  "/identity/permissions": KeyRound,
  "/identity/menus": ListTree,
  "/identity/mini-users": Smartphone,
} satisfies Record<AccountRoute, typeof History>;

const actions = [
  ["refresh", "刷新", RotateCw],
  ["close", "关闭", X],
  ["others", "关闭其他", PanelsTopLeft],
  ["left", "关闭左侧", ArrowLeftToLine],
  ["right", "关闭右侧", ArrowRightToLine],
  ["all", "关闭全部", X],
] as const;

// 无主页权限时第一项仍是普通业务页。
const home = "/account";

// 键盘切换即时激活，排序仅对相邻且可移动的标签生效。
export function TabBar({ tabs, active, onActivate, onAction, onReorder }: TabBarProps) {
  const rail = useRef<HTMLDivElement>(null);
  const ink = useRef<HTMLSpanElement>(null);
  const options = useRef<HTMLButtonElement>(null);
  const origin = useRef<HTMLButtonElement | null>(null);
  const cancel = useRef<(() => void) | undefined>(undefined);
  const [menu, setMenu] = useState<AccountRoute>();
  const index = tabs.findIndex(
    // 右键可作用于后台标签，不先导航。
    (tab) => tab.route === (menu ?? active),
  );
  const first = tabs[0]?.route === home ? 1 : 0;

  // 将当前标签限制在顶栏可视区，避免焦点移动滚动整个页面。
  useLayoutEffect(() => {
    const list = rail.current;
    const line = ink.current;
    if (!list || !line) return;
    // 选中条处在滚动内容内，只需在选择或几何尺寸变化时调整。
    function align() {
      const row = list?.children[
        tabs.findIndex(
          // 使用路由匹配，数量和顺序变化后重新定位。
          (tab) => tab.route === active,
        )
      ] as HTMLElement | undefined;
      if (!list || !line) return;
      line.hidden = !row;
      if (!row) return;
      const start = row.offsetLeft;
      // 为文件夹两侧切口各留 9px，移动时只更新高亮条合成变换。
      line.style.transform = `translateX(${start + 22}px) scaleX(${Math.max(1, row.offsetWidth - 44) / 80})`;
      if (start - 9 < list.scrollLeft) list.scrollLeft = start - 9;
      else if (start + row.offsetWidth + 9 > list.scrollLeft + list.clientWidth)
        list.scrollLeft = start + row.offsetWidth + 9 - list.clientWidth;
    }
    align();
    const observer = new ResizeObserver(align);
    observer.observe(list);
    // 将纵向滚轮映射为水平滚动，原生触控板横滑保持不变。
    function wheel(event: WheelEvent) {
      if (!list || event.ctrlKey || event.shiftKey || event.deltaX || !event.deltaY) return;
      const before = list.scrollLeft;
      list.scrollLeft += event.deltaY * (event.deltaMode === 1 ? 16 : 1);
      if (before !== list.scrollLeft) event.preventDefault();
    }
    list.addEventListener("wheel", wheel, { passive: false });
    // 解除旧标签列表的观察，避免卸载后改动页面。
    return () => {
      observer.disconnect();
      list.removeEventListener("wheel", wheel);
      cancel.current?.();
    };
  }, [active, tabs]);

  // 关闭后仍让键盘停留在保留的标签上。
  function act(action: TabAction, route: AccountRoute) {
    if (action === "close" && route === home) return;
    const focused = rail.current?.contains(document.activeElement);
    onAction(action, route);
    if (focused && action === "close") focusActive();
  }
  // 由上层完成关闭和导航后，聚焦新的活动项。
  function focusActive() {
    requestAnimationFrame(
      // 保留上层可能打开的待确认弹窗焦点。
      () => {
        if (!document.querySelector('[role="dialog"],[role="alertdialog"]'))
          rail.current
            ?.querySelector<HTMLButtonElement>('[aria-selected="true"]')
            ?.focus({ preventScroll: true });
      },
    );
  }
  // 保存发起菜单的实际标签，按 Escape 后恢复焦点。
  function showMenu(button: HTMLButtonElement, route: AccountRoute) {
    origin.current = button;
    setMenu(route);
  }
  // 键盘焦点按显示顺序循环，排序不穿过固定主页。
  function keydown(event: KeyboardEvent<HTMLButtonElement>, i: number) {
    const route = tabs[i]?.route;
    if (!route) return;
    const step = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
    if (step && event.ctrlKey && event.shiftKey) {
      event.preventDefault();
      const dest = tabs[i + step];
      if (i >= first && i + step >= first && dest) {
        onReorder(route, dest.route);
        focusActive();
      }
      return;
    }
    if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) {
      event.preventDefault();
      showMenu(event.currentTarget, route);
      return;
    }
    if (event.ctrlKey || event.altKey || event.metaKey) return;
    if (event.key === "Delete") {
      event.preventDefault();
      act("close", route);
      return;
    }
    const next = step
      ? (i + step + tabs.length) % tabs.length
      : event.key === "Home"
        ? 0
        : event.key === "End"
          ? tabs.length - 1
          : -1;
    const dest = tabs[next];
    if (!dest) return;
    event.preventDefault();
    rail.current
      ?.querySelectorAll<HTMLButtonElement>('[role="tab"]')
      [next]?.focus({ preventScroll: true });
    onActivate(dest.route);
  }
  return (
    <div className="workspace-tabs">
      <div className="tab-rail" ref={rail} role="tablist" aria-label="已打开的页面">
        {tabs.map(
          // 标签和关闭操作保持独立按钮，关闭后台页面不触发激活。
          ({ route, title }, i) => {
            const Icon = tabIcons[route];
            return (
              <div
                role="presentation"
                className="tab-cell"
                key={route}
                data-pinned={route === home || undefined}
              >
                <button
                  type="button"
                  role="tab"
                  id={`tab-${route}`}
                  aria-controls={`panel-${route}`}
                  aria-selected={route === active}
                  aria-label={title}
                  title={title}
                  tabIndex={route === (active ?? tabs[0]?.route) ? 0 : -1}
                  onPointerDown={
                    // 仅跟踪首个主指针，排序按原索引一次提交。
                    (event) => {
                      if (!event.isPrimary || event.button !== 0) return;
                      cancel.current?.();
                      cancel.current = startDrag(
                        event.currentTarget,
                        event.nativeEvent,
                        i,
                        first,
                        // 由受控列表决定最终排序。
                        (to) => {
                          const target = tabs[to];
                          if (target) onReorder(route, target.route);
                        },
                      );
                    }
                  }
                  onClick={
                    // 普通点击直接切换。
                    () => onActivate(route)
                  }
                  onKeyDown={
                    // 传入当前可见顺序。
                    (event) => keydown(event, i)
                  }
                  onMouseDown={
                    // 阻止浏览器中键自动滚屏。
                    (event) => {
                      if (event.button === 1) event.preventDefault();
                    }
                  }
                  onAuxClick={
                    // 中键关闭不抢占活动页面。
                    (event) => {
                      if (event.button === 1) act("close", route);
                    }
                  }
                  onContextMenu={
                    // 仅替换当前标签的浏览器右键菜单。
                    (event) => {
                      event.preventDefault();
                      if ((event.nativeEvent as PointerEvent).pointerType !== "touch")
                        showMenu(event.currentTarget, route);
                    }
                  }
                >
                  <Icon size={16} aria-hidden />
                  <span>{title}</span>
                </button>
                {route !== home && (
                  <button
                    type="button"
                    className="tab-close"
                    tabIndex={-1}
                    aria-label={`关闭${title}`}
                    onClick={
                      // 点击叉号只关闭该标签。
                      () => act("close", route)
                    }
                  >
                    <X size={13} />
                  </button>
                )}
              </div>
            );
          },
        )}
        <span className="tab-ink" ref={ink} aria-hidden />
      </div>
      <Menu.Root
        open={menu !== undefined && index >= 0}
        onOpenChange={
          // 右侧入口始终针对当前激活页。
          (open) => setMenu(open ? (active ?? tabs[0]?.route) : undefined)
        }
      >
        <Menu.Trigger asChild>
          <button
            type="button"
            ref={options}
            aria-label="标签页操作"
            title="标签页操作"
            className="tab-options"
          >
            <ChevronDown size={16} />
          </button>
        </Menu.Trigger>
        <Menu.Portal>
          <Menu.Content
            className="popover tab-popover"
            sticky="always"
            align={origin.current ? "start" : "end"}
            alignOffset={
              origin.current && options.current
                ? origin.current.getBoundingClientRect().left -
                  options.current.getBoundingClientRect().left
                : 0
            }
            sideOffset={6}
            onCloseAutoFocus={
              // 快捷键打开的菜单还原原标签焦点，原项已关则选活动页。
              (event) => {
                const button = origin.current;
                origin.current = null;
                if (button) {
                  event.preventDefault();
                  if (button.isConnected) button.focus({ preventScroll: true });
                  else focusActive();
                }
              }
            }
          >
            {actions.map(
              // 目标范围中没有可关闭项时禁用相应操作。
              ([action, label, Icon]) => (
                <Menu.Item
                  key={action}
                  disabled={
                    action === "close"
                      ? index < first
                      : action === "left"
                        ? index <= first
                        : action === "right"
                          ? index >= tabs.length - 1
                          : action === "all"
                            ? tabs.length === first
                            : action === "others"
                              ? tabs.length - first <= Number(index >= first)
                              : false
                  }
                  onSelect={
                    // 路由是服务端授权列表中的稳定身份。
                    () => {
                      if (menu) act(action, menu);
                    }
                  }
                >
                  <Icon size={15} />
                  {label}
                </Menu.Item>
              ),
            )}
          </Menu.Content>
        </Menu.Portal>
      </Menu.Root>
    </div>
  );
}
