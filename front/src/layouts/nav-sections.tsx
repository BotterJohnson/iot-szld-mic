import { Link, useLocation } from "@tanstack/react-router";
import { ChevronRight, Search } from "lucide-react";
import { useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import type { accountAccess } from "@/features/account/access";
import { tabIcons } from "./tab-bar";
import { loadCollapsed, navGroup, saveCollapsed } from "./tab-storage";
import "./nav-sections.css";

// 只消费授权过滤后的路由和标题，不从分组推断额外权限。
type NavLink = ReturnType<typeof accountAccess>["links"][number];

// 与会话中保存的组编号保持一致。
type GroupId = ReturnType<typeof navGroup>;

// 同组路由即使被其他入口隔开，也只出现一个标题。
interface NavGroup {
  id: GroupId;
  links: NavLink[];
}

// 按首个获准页面的顺序建组，搜索不会打乱剩余组序。
export function groupNavigation(links: readonly NavLink[], query: string) {
  const needle = query.trim().toLocaleLowerCase();
  const groups = new Map<GroupId, NavGroup>();
  for (const link of links) {
    const id = navGroup(link.route);
    const group: NavGroup = groups.get(id) ?? { id, links: [] };
    groups.set(id, group);
    if (link.title.toLocaleLowerCase().includes(needle)) group.links.push(link);
  }
  return [...groups.values()].filter(
    // 没有匹配项时隐藏整组。
    (group) => group.links.length > 0,
  );
}

const titles = {
  device: "设备管理",
  rhythm: "律动管理",
  platform: "系统管理",
  account: "个人中心",
  identity: "用户与权限",
  mini: "小程序",
} satisfies Record<GroupId, string>;

// 状态只保存收起的分组，未记录的组默认展开。
function toggleGroup(collapsed: string[], id: GroupId) {
  const next = new Set(collapsed);
  if (!next.delete(id)) next.add(id);
  return [...next];
}

// 桌面与移动抽屉共用一次会话读取；整栏收放不会重置各组。
export function useNavSections(links: readonly NavLink[]) {
  const [collapsed, setCollapsed] = useState(loadCollapsed);
  useEffect(
    // 撤权后丢弃不再可见的组，避免重新获权时带回旧偏好。
    () => {
      const available = new Set<string>();
      for (const link of links) available.add(navGroup(link.route));
      const kept = collapsed.filter(
        // 会话允许的组取自最新授权菜单。
        (id) => available.has(id),
      );
      if (kept.length !== collapsed.length) {
        setCollapsed(kept);
        saveCollapsed(kept);
      }
    },
    [links, collapsed],
  );
  // 只保存用户明确更改的组，不写入搜索产生的临时状态。
  function toggle(id: GroupId) {
    const next = toggleGroup(collapsed, id);
    setCollapsed(next);
    saveCollapsed(next);
  }
  return { collapsed, toggle };
}

// 两套导航使用同一份已授权入口，移动端在选中链接后关闭抽屉。
interface NavigationProps {
  links: readonly NavLink[];
  compact?: boolean;
  close?: () => void;
  sections: ReturnType<typeof useNavSections>;
}

// 搜索只暂时展开命中的组；清空、取消或选中后还原原有状态。
export function Navigation({ links, compact = false, close, sections }: NavigationProps) {
  const prefix = useId();
  const { pathname } = useLocation();
  const navigation = useRef<HTMLDivElement>(null);
  const [query, setQuery] = useState("");
  const [searchCollapsed, setSearchCollapsed] = useState<string[]>([]);
  const searching = !!query.trim();
  const groups = groupNavigation(links, query);
  useLayoutEffect(
    // 长菜单直达和快捷搜索结束时定位当前页，尊重用户手动收起的分组。
    () => {
      const nav = navigation.current;
      if (!nav?.offsetHeight) return;
      if (searching) {
        nav.scrollTop = 0;
        return;
      }
      const visible = nav.querySelectorAll<HTMLAnchorElement>(".nav-section-body:not([inert]) a");
      for (const link of visible) {
        if (link.pathname === pathname) {
          link.scrollIntoView({ block: "nearest", inline: "nearest" });
          break;
        }
      }
    },
    [pathname, searching],
  );
  // 每次修改搜索词都显示全部新结果。
  function search(value: string) {
    setQuery(value);
    setSearchCollapsed([]);
  }
  // 选中后保留原路由的链接行为和窄屏关闭动作。
  function selectPage() {
    search("");
    close?.();
  }
  return (
    <nav aria-label="主导航" className="menu-links" data-dense={links.length > 9}>
      {!compact && (
        <label className="nav-filter">
          <Search size={17} aria-hidden />
          <input
            type="search"
            aria-label="搜索页面"
            placeholder="搜索页面"
            value={query}
            onChange={
              // 入口较少，无需防抖延迟。
              (event) => search(event.target.value)
            }
            onKeyDown={
              // 输入法选词时保留回车；导航只定位到可见结果。
              (event) => {
                if (event.nativeEvent.isComposing) return;
                if (event.key === "Escape" && query) {
                  event.preventDefault();
                  search("");
                }
                if (event.key === "Enter") {
                  event.currentTarget
                    .closest("nav")
                    ?.querySelector<HTMLAnchorElement>(".nav-section-body:not([inert]) a")
                    ?.click();
                }
              }
            }
          />
          {!query && !close && <kbd>{navigator.platform.includes("Mac") ? "⌘" : "Ctrl "}K</kbd>}
        </label>
      )}
      <div className="nav-groups" ref={navigation}>
        {!groups.length && searching && <p role="status">未找到匹配页面</p>}
        {groups.map(
          // 紧凑状态只显示图标，所有已获准入口仍可操作。
          ({ id, links: items }) => {
            const hidden =
              !compact && (searching ? searchCollapsed : sections.collapsed).includes(id);
            const region = `${prefix}-${id}`;
            return (
              <div className="nav-section" key={id}>
                {!compact && (
                  <button
                    type="button"
                    className="nav-section-toggle"
                    aria-expanded={!hidden}
                    aria-controls={region}
                    onClick={
                      // 标题和箭头共用同一个原生按钮，搜索时只切换临时状态。
                      () => {
                        if (searching) setSearchCollapsed(toggleGroup(searchCollapsed, id));
                        else sections.toggle(id);
                      }
                    }
                  >
                    <span>{titles[id]}</span>
                    <ChevronRight size={13} aria-hidden />
                  </button>
                )}
                <div id={region} className="nav-section-body" inert={hidden} aria-hidden={hidden}>
                  <div className="nav-section-items">
                    {items.map(
                      // 图标取自工作区白名单，不加载外部资源。
                      ({ route, title }) => {
                        const Icon = tabIcons[route];
                        return (
                          <Link
                            key={route}
                            to={route}
                            preload="intent"
                            activeOptions={{ exact: true }}
                            aria-label={title}
                            title={compact ? title : undefined}
                            onClick={selectPage}
                          >
                            <Icon size={17} aria-hidden />
                            {!compact && <span className="truncate">{title}</span>}
                          </Link>
                        );
                      },
                    )}
                  </div>
                </div>
              </div>
            );
          },
        )}
      </div>
    </nav>
  );
}
