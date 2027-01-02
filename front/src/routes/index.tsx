import {
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  lazyRouteComponent,
  Navigate,
  useLocation,
} from "@tanstack/react-router";
import { LoaderCircle, ShieldX } from "lucide-react";
import { type ComponentType, lazy, Suspense, useMemo, useSyncExternalStore } from "react";
import { session } from "@/api/session";
import { Brand } from "@/components/common/brand";
import { ThemeMenu } from "@/components/common/theme";
import { Button } from "@/components/ui/button";
import { type AccountRoute, accountAccess } from "@/features/account/access";

const LoginForm = lazy(
  // 已恢复会话时无需下载登录表单和点选验证界面。
  async () => ({ default: (await import("@/features/account/login")).LoginForm }),
);
const RegisterForm = lazy(
  // 仅访问注册入口时加载自助申请表单。
  async () => ({ default: (await import("@/features/account/register")).RegisterForm }),
);

const Workspace = lazy(
  // 登录后再加载折叠布局、抽屉及动效依赖。
  () => import("@/layouts/workspace"),
);

// 先判会话再渲染受保护路由，避免恢复和退出期间闪现上一账号的页面。
function Root() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const { pathname } = useLocation();
  const profile = state.status === "authenticated" ? state.profile : undefined;
  const links = useMemo(
    // 同一授权快照下切换地址时复用导航列表。
    () => (profile ? accountAccess(profile).links : []),
    [profile],
  );
  if (state.status === "loading")
    return (
      <main className="busy">
        <LoaderCircle className="animate-spin" aria-hidden />
        <span role="status">正在确认会话…</span>
      </main>
    );
  if (state.status !== "authenticated") {
    const registering = pathname === "/register";
    if (!registering && pathname !== "/login") return <Navigate to="/login" replace />;
    return (
      <main className="login">
        <div className="visual">
          <Brand />
          <div className="visual-caption">
            <strong>{registering ? "申请管理端账号" : "设备与权限，统一管理"}</strong>
            <p>
              {registering
                ? "账号启用后，可在个人首页查看访问权限。"
                : "按角色分配设备范围和操作权限，随时核对登录记录。"}
            </p>
          </div>
        </div>
        <div className="login-panel">
          <div className="theme-spot">
            <ThemeMenu />
          </div>
          <div className="form-wrap">
            <Suspense fallback={<p role="status">正在加载表单…</p>}>
              {registering ? <RegisterForm /> : <LoginForm error={state.error} />}
            </Suspense>
            {!registering && state.status === "error" && (
              <Button variant="outline" className="mt-4" onClick={session.restore}>
                重新检查会话
              </Button>
            )}
            <div className="auth-links">
              {registering ? (
                <Link to="/login">返回登录</Link>
              ) : (
                <>
                  还没有账号？<Link to="/register">注册账号</Link>
                </>
              )}
            </div>
          </div>
        </div>
      </main>
    );
  }
  // 默认进入首个已授权入口。直达被隐藏的页面时仍明确提示无权访问。
  const first = links[0];
  if (first && (pathname === "/" || pathname === "/login" || pathname === "/register")) {
    return <Navigate to={first.route} replace />;
  }
  const current = links.find(
    // 直达链接与菜单使用完全相同的授权条件。
    (item) => item.route === pathname,
  );
  return (
    <Suspense
      fallback={
        <p className="busy" role="status">
          正在打开工作台…
        </p>
      }
    >
      <Workspace
        key={`${state.profile.userId}:${state.expiresAt}`}
        profile={state.profile}
        links={links}
        pages={pages}
        title={current?.title ?? "访问受限"}
        route={current?.route}
      >
        {!current && (
          <div className="denied">
            <ShieldX size={46} aria-hidden />
            <h1>无权访问此页面</h1>
            {first && <Link to={first.route}>返回{first.title}</Link>}
          </div>
        )}
      </Workspace>
    </Suspense>
  );
}

// 根路由统一处理入口重定向与未知路径，不展示未确认的菜单。
const root = createRootRoute({ component: Root, notFoundComponent: Root });
const index = createRoute({
  // 默认入口由会话状态决定。
  getParentRoute: () => root,
  path: "/",
});
const login = createRoute({
  // 登录路线不接受任何凭证参数。
  getParentRoute: () => root,
  path: "/login",
});
const register = createRoute({
  // 注册入口只允许未登录用户使用，角色和启用状态由管理员设置。
  getParentRoute: () => root,
  path: "/register",
});
const Users = lazy(
  // 两类账号共用页面，路由明确决定操作的客户端。
  () => import("@/features/identity/users"),
);
// 路由和标签共用同一组稳定的组件，避免一个 Outlet 在切页时替换所有缓存实例。
const pages = {
  "/platform/notices": lazyRouteComponent(
    // 仅在获准进入公告管理时加载对应模块。
    () => import("@/features/platform/notices"),
    "Notices",
  ),
  "/platform/inbox": lazyRouteComponent(
    // 仅在获准进入消息中心时加载对应模块。
    () => import("@/features/platform/notices"),
    "InboxPage",
  ),
  "/platform/retention": lazyRouteComponent(
    // 仅在获准进入日志保留时加载对应模块。
    () => import("@/features/platform/retention"),
    "Retention",
  ),
  "/platform/jobs": lazyRouteComponent(
    // 仅在获准进入定时任务时加载对应模块。
    () => import("@/features/platform/jobs"),
    "Jobs",
  ),
  "/platform/job-logs": lazyRouteComponent(
    // 仅在获准进入任务日志时加载对应模块。
    () => import("@/features/platform/jobs"),
    "JobLogs",
  ),
  "/platform/services": lazyRouteComponent(
    // 仅在获准进入服务监控时加载对应模块。
    () => import("@/features/platform/services"),
    "Services",
  ),
  "/platform/login-audit": lazyRouteComponent(
    // 仅在获准进入登录审计时加载对应模块。
    () => import("@/features/platform/audit"),
    "LoginAudit",
  ),
  "/platform/operations": lazyRouteComponent(
    // 仅在获准进入操作审计时加载对应模块。
    () => import("@/features/platform/audit"),
    "Operations",
  ),
  "/platform/files": lazyRouteComponent(
    // 仅在获准进入私有文件时加载对应模块。
    () => import("@/features/platform/files"),
    "Files",
  ),
  "/platform/dictionaries": lazyRouteComponent(
    // 仅在获准进入数据字典时加载对应模块。
    () => import("@/features/platform/settings"),
    "Dictionaries",
  ),
  "/platform/parameters": lazyRouteComponent(
    // 仅在获准进入系统参数时加载对应模块。
    () => import("@/features/platform/settings"),
    "Parameters",
  ),
  "/rhythm/library": lazyRouteComponent(
    // 仅在获准进入模式与处方时加载对应模块。
    () => import("@/features/rhythm/library"),
    "Library",
  ),
  "/rhythm/versions": lazyRouteComponent(
    // 仅在获准进入律动编排时加载对应模块。
    () => import("@/features/rhythm/versions"),
    "Versions",
  ),
  "/firmware": lazyRouteComponent(
    // 仅在获准进入固件库时加载对应模块。
    () => import("@/features/device/ota"),
    "Firmware",
  ),
  "/ota": lazyRouteComponent(
    // 仅在获准进入升级任务时加载对应模块。
    () => import("@/features/device/ota"),
    "Upgrades",
  ),
  "/device-location": lazyRouteComponent(
    // 仅在获准进入定位复核时加载对应模块。
    () => import("@/features/device/location"),
    "Locations",
  ),
  "/location-policies": lazyRouteComponent(
    // 仅在获准进入定位策略时加载对应模块。
    () => import("@/features/device/location"),
    "Policies",
  ),
  "/devices": lazyRouteComponent(
    // 设备查询独立加载，不预取任何设备数据。
    () => import("@/features/device/devices"),
  ),
  "/device-catalog": lazyRouteComponent(
    // 产品目录使用独立的读写权限。
    () => import("@/features/device/catalog"),
  ),
  "/account": lazyRouteComponent(
    // 仅在进入个人主页时加载资料、头像编辑和权限说明。
    () => import("@/features/account/home"),
    "Home",
  ),
  "/account/login-records": lazyRouteComponent(
    // 登录页无需预取记录列表和受限动作。
    () => import("@/features/account/records"),
  ),
  "/identity/groups": lazyRouteComponent(
    // 按需加载用户组管理页面。
    () => import("@/features/identity/groups"),
  ),
  "/identity/roles": lazyRouteComponent(
    // 按需加载角色管理页面。
    () => import("@/features/identity/roles"),
  ),
  // 管理端账号独立挂载，不能复用另一入口的查询条件。
  "/identity/users": () => <Users key="web" />,
  // 小程序账号独立挂载，不能复用另一入口的查询条件。
  "/identity/mini-users": () => <Users key="mini" mini />,
  "/identity/menus": lazyRouteComponent(
    // 按需加载菜单管理页面。
    () => import("@/features/identity/menus"),
  ),
  "/identity/permissions": lazyRouteComponent(
    // 按需加载权限管理页面。
    () => import("@/features/identity/permissions"),
  ),
} satisfies Record<AccountRoute, ComponentType>;

const devices = createRoute({
  // 设备页由工作区统一核验菜单和读取权限。
  getParentRoute: () => root,
  path: "/devices",
  component: pages["/devices"],
});
const catalog = createRoute({
  // 产品目录入口与设备列表分别授权。
  getParentRoute: () => root,
  path: "/device-catalog",
  component: pages["/device-catalog"],
});
const home = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/account",
  component: pages["/account"],
});
const records = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/account/login-records",
  component: pages["/account/login-records"],
});
const groups = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/groups",
  component: pages["/identity/groups"],
});
const roles = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/roles",
  component: pages["/identity/roles"],
});
const users = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/users",
  component: pages["/identity/users"],
});
const miniUsers = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/mini-users",
  component: pages["/identity/mini-users"],
});
const menus = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/menus",
  component: pages["/identity/menus"],
});
const permissions = createRoute({
  // 由根工作区统一检查页面授权。
  getParentRoute: () => root,
  path: "/identity/permissions",
  component: pages["/identity/permissions"],
});
export const router = createRouter({
  routeTree: root.addChildren([
    index,
    login,
    register,
    createRoute({
      // 公告管理复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/notices",
      component: pages["/platform/notices"],
    }),
    createRoute({
      // 消息中心复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/inbox",
      component: pages["/platform/inbox"],
    }),
    createRoute({
      // 日志保留复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/retention",
      component: pages["/platform/retention"],
    }),
    createRoute({
      // 定时任务复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/jobs",
      component: pages["/platform/jobs"],
    }),
    createRoute({
      // 任务日志复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/job-logs",
      component: pages["/platform/job-logs"],
    }),
    createRoute({
      // 服务监控复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/services",
      component: pages["/platform/services"],
    }),
    createRoute({
      // 登录审计复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/login-audit",
      component: pages["/platform/login-audit"],
    }),
    createRoute({
      // 操作审计复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/operations",
      component: pages["/platform/operations"],
    }),
    createRoute({
      // 私有文件复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/files",
      component: pages["/platform/files"],
    }),
    createRoute({
      // 数据字典复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/dictionaries",
      component: pages["/platform/dictionaries"],
    }),
    createRoute({
      // 系统参数复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/platform/parameters",
      component: pages["/platform/parameters"],
    }),
    createRoute({
      // 模式与处方复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/rhythm/library",
      component: pages["/rhythm/library"],
    }),
    createRoute({
      // 律动编排复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/rhythm/versions",
      component: pages["/rhythm/versions"],
    }),
    createRoute({
      // 固件库复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/firmware",
      component: pages["/firmware"],
    }),
    createRoute({
      // 升级任务复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/ota",
      component: pages["/ota"],
    }),
    createRoute({
      // 定位复核复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/device-location",
      component: pages["/device-location"],
    }),
    createRoute({
      // 定位策略复用工作区的菜单和入口鉴权。
      getParentRoute: () => root,
      path: "/location-policies",
      component: pages["/location-policies"],
    }),
    home,
    records,
    users,
    groups,
    roles,
    menus,
    permissions,
    miniUsers,
    devices,
    catalog,
  ]),
  trailingSlash: "never",
});

// 将本地管理端路由注册到路由库的类型声明中。
declare module "@tanstack/react-router" {
  // 注册本地路由表，以便编译期发现错误路径。
  interface Register {
    router: typeof router;
  }
}
