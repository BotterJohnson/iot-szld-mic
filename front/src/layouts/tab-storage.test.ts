import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { type Menu, type Profile, session } from "@/api/session";
import {
  clearFilters,
  loadCollapsed,
  loadTabs,
  navGroup,
  readFilters,
  saveCollapsed,
  saveTabs,
  watchTabSession,
  writeFilters,
} from "./tab-storage";

const http = vi.fn<typeof fetch>();
const storage = new Map<string, string>();
const users = "/identity/users";
const roles = "/identity/roles";
const mini = "/identity/mini-users";
const groups = "/identity/groups";
const records = "/account/login-records";

// 构造只允许出现在界面的标题，检查存储中不含原菜单资料。
function menu(route: string): Menu {
  return {
    route,
    code: route,
    title: "private-title",
    parentCode: "",
    kind: "page",
    icon: "",
    sortOrder: 1,
  };
}

const profile: Profile = {
  userId: "42",
  username: "private-username",
  displayName: "private-name",
  roles: ["private-role"],
  permissions: ["user.read", "group.read", "role.read", "mini.manage", "login_log.view"],
  menus: [menu(users), menu(roles), menu(mini), menu(groups), menu(records), menu("/account")],
};

// 模拟 HTTP 边界，保留真实会话发布、撤权与退出流程。
function success(data: unknown) {
  return Response.json({
    code: 0,
    data,
    message: "OK",
    traceId: "1234567890abcdef1234567890abcdef",
  });
}

// 用固定账号和会话期限模拟浏览器刷新后的恢复结果。
async function restore(userId = profile.userId, sessionExpiresAt = 1_800_028_800) {
  http.mockResolvedValueOnce(
    success({
      profile: { ...profile, userId },
      accessToken: "private-token",
      accessExpiresAt: 1_800_000_900,
      sessionExpiresAt,
    }),
  );
  await session.restore();
}

// 隔离当前浏览器页的存储、网络与时间，避免真实请求。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal("fetch", http.mockReset());
  storage.clear();
  vi.stubGlobal("sessionStorage", {
    getItem: storage.get.bind(storage),
    setItem: storage.set.bind(storage),
    removeItem: storage.delete.bind(storage),
  });
  await restore();
});

// 每个测试结束都恢复浏览器环境。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 授权按菜单与动作交集计算，存储不能绕过权限或恢复同账号的上一会话。
test("刷新后只有同账号同会话可以恢复去重后的获准标签顺序", async () => {
  saveTabs([roles, "/account", users, users, "/identity/menus", mini]);
  await restore();
  expect(loadTabs()).toEqual([roles, users, mini]);
  expect(storage.size).toBe(1);
  expect([...storage.values()].join("")).not.toContain("private");
  await restore("43");
  expect(loadTabs()).toEqual([]);
  saveTabs([roles]);
  await restore("43", 1_800_029_000);
  expect(loadTabs()).toEqual([]);
});

// 同步保存互不覆盖，禁止把任意文本、来源开关、用户编号或表单写入浏览器。
test("只恢复各页面允许的普通筛选，显式 false 不丢失，关闭后拒收迟到的筛选", async () => {
  saveTabs([roles, users, mini, groups, records]);
  const value = {
    client: "mini",
    page: 2,
    enabled: false,
    status: "enabled",
    keyword: "private-keyword",
    id: "private-id",
    draft: "private-draft",
    sources: true,
  } as const;
  for (const route of [roles, users, mini, groups, records] as const) writeFilters(route, value);
  await restore();
  expect(readFilters(users)).toEqual({ page: 2, enabled: false });
  expect(readFilters(roles)).toEqual({ client: "mini", page: 2, status: "enabled" });
  expect(readFilters(groups)).toEqual({ client: "mini" });
  expect(readFilters(records)).toEqual({});
  expect([...storage.values()].join("")).not.toMatch(/private|sources/);
  saveTabs([users, roles]);
  writeFilters(mini, value);
  saveTabs([users, roles, mini]);
  expect(readFilters(mini)).toEqual({});
  clearFilters(roles);
  expect(readFilters(roles)).toEqual({});
  expect(readFilters(users)).toEqual({ page: 2, enabled: false });
  expect(loadTabs()).toEqual([users, roles, mini]);
});

// 页码与每页条数共同定位结果，旧记录没有条数时仍使用原来的每页 20 条。
test("两个用户列表独立恢复页码和合法条数，其他页面不保存每页条数", async () => {
  saveTabs([users, mini, roles]);
  writeFilters(users, { page: 2, pageSize: 10, enabled: false });
  writeFilters(mini, { page: 3, pageSize: 50 });
  writeFilters(roles, { page: 4, pageSize: 10 });
  await restore();
  expect(readFilters(users)).toEqual({ page: 2, pageSize: 10, enabled: false });
  expect(readFilters(mini)).toEqual({ page: 3, pageSize: 50 });
  expect(readFilters(roles)).toEqual({ page: 4 });
  writeFilters(mini, { page: 1, pageSize: 20 });
  writeFilters(users, { page: 2 });
  expect(readFilters(mini)).toEqual({ page: 1, pageSize: 20 });
  expect(readFilters(users)).toEqual({ page: 2 });
});

// 被篡改的条数不应隐式转为数字或与默认条数混用原页码。
test("非法每页条数和不再匹配的页码一并丢弃，保留合法启停筛选", () => {
  saveTabs([users]);
  const [key, raw] = [...storage.entries()][0] ?? ["", "{}"];
  for (const pageSize of [0, 30, 100, "10", null]) {
    storage.set(
      key,
      JSON.stringify({
        ...JSON.parse(raw),
        filters: { [users]: { page: 2, pageSize, enabled: true } },
      }),
    );
    expect(readFilters(users)).toEqual({ enabled: true });
  }
});

// 菜单和动作权限各自保存入口与启停筛选，不能带入角色分页或自由文本。
test("菜单和权限页仅恢复各自的 client 与 status", async () => {
  const menus = "/identity/menus";
  const permissions = "/identity/permissions";
  http.mockResolvedValueOnce(
    success({
      ...profile,
      permissions: [...profile.permissions, "menu.read", "permission.read"],
      menus: [...profile.menus, menu(menus), menu(permissions)],
    }),
  );
  await session.refresh();
  saveTabs([menus, permissions]);
  const value = {
    client: "mini",
    status: "disabled",
    page: 3,
    pageSize: 50,
    keyword: "private",
  } as const;
  writeFilters(menus, value);
  writeFilters(permissions, { client: "web", status: "enabled" });
  expect(readFilters(menus)).toEqual({ client: "mini", status: "disabled" });
  expect(readFilters(permissions)).toEqual({ client: "web", status: "enabled" });
  writeFilters(menus, { client: "web", status: "" });
  expect(readFilters(menus)).toEqual({ client: "web", status: "" });
  expect([...storage.values()].join("")).not.toContain("private");
});

// 允许的分组从授权菜单计算，与标签和条件共用一份最新快照。
test("收起分组只记内建编号，既不收录自定义标题也不覆盖标签参数", async () => {
  saveCollapsed(["mini", "private-custom", "account", "mini"]);
  saveTabs([groups, roles]);
  writeFilters(groups, { client: "web" });
  expect(loadCollapsed()).toEqual(["mini", "account"]);
  expect([navGroup(users), navGroup(records), navGroup(mini)]).toEqual([
    "identity",
    "account",
    "mini",
  ]);
  saveCollapsed(["identity"]);
  expect(loadTabs()).toEqual([groups, roles]);
  expect(readFilters(groups)).toEqual({ client: "web" });
  expect([...storage.values()].join("")).not.toContain("private");
  http.mockResolvedValueOnce(success({ ...profile, permissions: ["login_log.view"] }));
  await session.refresh();
  expect(loadCollapsed()).toEqual([]);
});

// 撤权后立刻移除失效条件，再次授予也不能复活；注销无需等待网络。
test("会话通知同步清除失效状态且不影响其他存储键", async () => {
  const stop = watchTabSession();
  try {
    storage.set("other", "keep");
    saveTabs([mini, roles, users]);
    saveCollapsed(["mini", "identity"]);
    writeFilters(roles, { client: "mini", page: 4 });
    writeFilters(users, { page: 3 });
    http.mockResolvedValueOnce(success({ ...profile, permissions: ["role.read", "user.read"] }));
    await session.refresh();
    http.mockResolvedValueOnce(success(profile));
    await session.refresh();
    expect(loadTabs()).toEqual([roles, users]);
    expect(readFilters(roles)).toEqual({});
    expect(readFilters(users)).toEqual({ page: 3 });
    expect(loadCollapsed()).toEqual(["identity"]);
    http.mockResolvedValueOnce(success({ loggedOut: true }));
    const pending = session.logout();
    expect([...storage.keys()]).toEqual(["other"]);
    await pending;
    saveTabs([roles]);
    expect([...storage.keys()]).toEqual(["other"]);
  } finally {
    stop();
  }
});

// 浏览器刷新会重建 JS 环境，初始 loading 不得误判为退出。
test("初始恢复验证成功才交付标签，过期后立即丢弃", async () => {
  saveTabs([users, groups]);
  vi.resetModules();
  const next = await import("./tab-storage");
  const { session: restored } = await import("@/api/session");
  const stop = next.watchTabSession();
  try {
    http.mockResolvedValueOnce(
      success({
        profile,
        accessToken: "other-token",
        accessExpiresAt: 1_800_001_800,
        sessionExpiresAt: 1_800_028_800,
      }),
    );
    const pending = restored.restore();
    expect(next.loadTabs()).toEqual([]);
    await pending;
    expect(next.loadTabs()).toEqual([users, groups]);
    vi.setSystemTime(1_800_028_800_000);
    expect(next.loadTabs()).toEqual([]);
    expect(storage.size).toBe(0);
  } finally {
    stop();
  }
});

// 只恢复校验过的字段，损坏或不可访问的存储不得阻塞登录后的导航。
test("重新验证被修改的存储内容，并容忍坏 JSON 和浏览器禁止存储", () => {
  saveTabs([roles]);
  const [key, raw] = [...storage.entries()][0] ?? ["", "{}"];
  storage.set(
    key,
    JSON.stringify({
      ...JSON.parse(raw),
      routes: [roles, roles, "/login", "/account", "https://example.invalid/", users],
      collapsed: ["custom", "identity"],
      filters: {
        [roles]: { page: 2.5, status: "private", client: "unknown" },
        [users]: { page: 2_147_483_648, enabled: "false" },
      },
    }),
  );
  expect(loadTabs()).toEqual([roles, users]);
  expect(loadCollapsed()).toEqual(["identity"]);
  expect(readFilters(roles)).toEqual({});
  expect(readFilters(users)).toEqual({});
  storage.set(key, "{");
  expect(loadTabs()).toEqual([]);
  expect(storage.size).toBe(0);
  vi.stubGlobal("sessionStorage", undefined);
  saveTabs([groups]);
  expect(loadTabs()).toEqual([]);
});
