import { useNavigate } from "@tanstack/react-router";
import {
  ChevronsUpDown,
  LogOut,
  Menu as MenuIcon,
  PanelLeftClose,
  PanelLeftOpen,
  X,
} from "lucide-react";
import { motion, useReducedMotion } from "motion/react";
import { Dialog, DropdownMenu as Menu } from "radix-ui";
import {
  type ComponentType,
  memo,
  type ReactNode,
  Suspense,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { accessKey, type Profile, session } from "@/api/session";
import { Brand } from "@/components/common/brand";
import { preference, ThemeMenu } from "@/components/common/theme";
import { WorkspacePane } from "@/components/common/workspace-layer";
import { Button } from "@/components/ui/button";
import type { AccountRoute, accountAccess } from "@/features/account/access";
import { SelfAvatar } from "@/features/account/avatar";
import { Navigation, useNavSections } from "./nav-sections";
import { TabBar } from "./tab-bar";
import { TabGuardScope, type TabGuardState } from "./tab-guard";
import { navGroup } from "./tab-storage";
import { useWorkspaceTabs } from "./workspace-tabs";

// 桌面侧栏和移动抽屉共享同一份已获准的入口。
type Links = ReturnType<typeof accountAccess>["links"];

// 每个已访问的入口保留独立实例，仅刷新和关闭才主动销毁。
interface PageProps {
  access?: string;
  route: AccountRoute;
  title: string;
  active: boolean;
  Page: ComponentType;
  onGuardChange: (route: AccountRoute, state: TabGuardState) => void;
}

// 页面内容只在身份或业务状态改变时自行更新，不随标签排序重新渲染。
const PageBody = memo(function PageBody({ Page }: { Page: ComponentType }) {
  return <Page />;
});

// 切换时仅更新前后台标识，单独处理每个分包的加载状态。
const RetainedPage = memo(function RetainedPage({
  access,
  route,
  title,
  active,
  Page,
  onGuardChange,
}: PageProps) {
  const report = useCallback(
    // 独立汇总本标签内的提交与编辑状态。
    (state: TabGuardState) => onGuardChange(route, state),
    [onGuardChange, route],
  );
  return (
    <TabGuardScope onChange={report}>
      <WorkspacePane route={route} active={active} title={title}>
        <Suspense
          fallback={
            <p className="busy" role="status">
              正在打开{title}…
            </p>
          }
        >
          <PageBody key={access} Page={Page} />
        </Suspense>
      </WorkspacePane>
    </TabGuardScope>
  );
});

// 焦点限制在抽屉内，关闭后由 Radix 还原到打开按钮。
function MobileMenu({
  profile,
  confirmLeave,
  links,
  sections,
}: {
  links: Links;
  sections: ReturnType<typeof useNavSections>;
  profile: Profile;
  confirmLeave: () => boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <Button variant="ghost" size="icon" className="open-nav" aria-label="打开导航">
          <MenuIcon className="size-5" />
        </Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="backdrop" />
        <Dialog.Content
          className="drawer"
          aria-describedby={undefined}
          onEscapeKeyDown={
            // 首次 Esc 清除搜索内容，再按才关闭抽屉。
            (event) => {
              const input = document.activeElement;
              if (input instanceof HTMLInputElement && input.type === "search" && input.value)
                event.preventDefault();
            }
          }
        >
          <Dialog.Title className="sr-only">导航</Dialog.Title>
          <div className="flex items-center justify-between">
            <Brand />
            <Dialog.Close asChild>
              <Button variant="ghost" size="icon" aria-label="关闭导航">
                <X />
              </Button>
            </Dialog.Close>
          </div>
          <Navigation
            links={links}
            sections={sections}
            close={
              // 单击入口后退出抽屉，不拦截原生链接。
              () => setOpen(false)
            }
          />
          <UserMenu profile={profile} confirmLeave={confirmLeave} />
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

// 菜单只显示当前账号；退出操作由会话层清除身份并向服务端注销。
function UserMenu({ profile, confirmLeave }: { profile: Profile; confirmLeave: () => boolean }) {
  const name = profile.displayName || profile.username;
  const roles = profile.roles.join("、") || profile.username;
  return (
    <Menu.Root>
      <Menu.Trigger asChild>
        <Button aria-label="用户菜单" variant="ghost" className="account-trigger">
          <SelfAvatar name={name} />
          <span className="account-label">
            <strong className="truncate">{name}</strong>
            <small className="truncate" title={roles}>
              {roles}
            </small>
          </span>
          <ChevronsUpDown className="account-switch" />
        </Button>
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Content className="popover" side="top" align="start" sideOffset={7}>
          <Menu.Label className="px-2.5 py-2 text-sm text-muted-foreground truncate max-w-60">
            {profile.username}
          </Menu.Label>
          <Menu.Separator className="border-t border-border my-1" />
          <Menu.Item
            onSelect={
              // 主动退出前确认所有页面的编辑状态，撤权和会话失效仍立即清理。
              () => {
                if (confirmLeave()) void session.logout();
              }
            }
          >
            <LogOut size={16} />
            退出登录
          </Menu.Item>
        </Menu.Content>
      </Menu.Portal>
    </Menu.Root>
  );
}

// 按账号保存折叠状态，窄屏切换独立的导航抽屉。
export default function Workspace({
  profile,
  links,
  route,
  pages,
  children,
}: {
  profile: Profile;
  links: Links;
  title: string;
  route?: AccountRoute;
  pages: Record<AccountRoute, ComponentType>;
  children: ReactNode;
}) {
  const key = `ui.sidebar.${profile.userId}`;
  const sections = useNavSections(links);
  const access = useMemo(
    // 业务页按权限隔离表单与证据，撤权后保留可访问标签并销毁旧动作窗口。
    () => accessKey(profile),
    [profile],
  );
  const navigate = useNavigate();
  const open = useCallback(
    // URL 是当前标签的唯一来源，使浏览器前进后退与侧栏保持一致。
    (target: AccountRoute) => {
      void navigate({ to: target });
    },
    [navigate],
  );
  const { tabs, onActivate, onAction, onReorder, onGuardChange, confirmLeave } = useWorkspaceTabs(
    links,
    route,
    open,
  );
  const [compact, setCompact] = useState(
    // 不同用户在本机独立保存偏好。
    () => preference(key) === "compact",
  );
  const reduce = useReducedMotion();
  const sidebar = useRef<HTMLElement>(null);
  useEffect(
    // 弹窗内保留原有快捷键，不抢走表单焦点。
    () => {
      // 从折叠状态打开筛选时等输入框挂载再聚焦。
      function search(event: KeyboardEvent) {
        if (
          !(event.ctrlKey || event.metaKey) ||
          event.key.toLowerCase() !== "k" ||
          event.isComposing ||
          event.defaultPrevented ||
          !sidebar.current?.offsetWidth ||
          (event.target instanceof Element &&
            event.target.closest('dialog[open], [role="dialog"], [role="alertdialog"]'))
        )
          return;
        event.preventDefault();
        setCompact(false);
        preference(key, "expanded");
        requestAnimationFrame(
          // 用户可能已经退出，此时侧栏引用为空。
          () => sidebar.current?.querySelector("input")?.select(),
        );
      }
      window.addEventListener("keydown", search);
      // 账号切换后释放旧工作区快捷键。
      return () => window.removeEventListener("keydown", search);
    },
    [key],
  );
  // 仅改变布局偏好，不改变当前路由。
  function toggle() {
    setCompact(!compact);
    preference(key, !compact ? "compact" : "expanded");
  }
  return (
    <div className="shell">
      <a className="skip" href="#content">
        跳至正文
      </a>
      <motion.aside
        ref={sidebar}
        initial={false}
        animate={{ width: compact ? 66 : 216 }}
        transition={{ duration: reduce ? 0 : 0.18, ease: "easeOut" }}
        className={compact ? "rail compact" : "rail"}
      >
        <Brand compact={compact} />
        <Navigation key={String(compact)} links={links} sections={sections} compact={compact} />
        <UserMenu profile={profile} confirmLeave={confirmLeave} />
      </motion.aside>
      <div className="work">
        <header className="toolbar">
          <Button
            variant="ghost"
            size="icon"
            className="collapse-nav"
            onClick={toggle}
            aria-label={compact ? "展开侧栏" : "收起侧栏"}
          >
            {compact ? (
              <PanelLeftOpen className="size-[18px]" />
            ) : (
              <PanelLeftClose className="size-[18px]" />
            )}
          </Button>
          <MobileMenu
            links={links}
            sections={sections}
            profile={profile}
            confirmLeave={confirmLeave}
          />
          <TabBar
            tabs={tabs}
            active={route}
            onActivate={onActivate}
            onReorder={onReorder}
            onAction={onAction}
          />
          <ThemeMenu owner={profile.userId} />
          <UserMenu profile={profile} confirmLeave={confirmLeave} />
        </header>
        <div className="workspace-pages">
          {tabs.map(
            // 恢复的后台标签只展示标题，首次访问后才挂载业务组件。
            (tab) =>
              tab.visited && (
                <RetainedPage
                  key={`${tab.route}:${tab.revision}`}
                  access={
                    ["device", "rhythm", "platform"].includes(navGroup(tab.route))
                      ? access
                      : undefined
                  }
                  route={tab.route}
                  title={tab.title}
                  active={tab.route === route}
                  Page={pages[tab.route]}
                  onGuardChange={onGuardChange}
                />
              ),
          )}
          {!route && (
            <main id="content" tabIndex={-1} className="content">
              {children}
            </main>
          )}
        </div>
      </div>
    </div>
  );
}
