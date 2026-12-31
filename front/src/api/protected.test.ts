import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { accessKey, protectedRequest, session } from "./session";

const traceId = "12b078d967668b929089571ceaa742b2";
const http = vi.fn<typeof fetch>();
const profile = {
  userId: "42",
  username: "operator",
  displayName: "管理员",
  roles: ["manager"],
  permissions: ["user.view"],
  menus: [],
};
const grant = {
  profile,
  accessToken: "fake.token",
  accessExpiresAt: 1_800_000_900,
  sessionExpiresAt: 1_800_028_800,
};
const home = {
  code: "home",
  title: "个人",
  route: "/account",
  parentCode: "",
  kind: "page",
  icon: "",
  sortOrder: 0,
};

// 按网关成功响应格式构造独立正文。
function success(data: unknown) {
  return Response.json({ code: 0, message: "OK", data, traceId });
}

// 只模拟网关边界，每个场景通过恢复会话获取一次内存令牌。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal("fetch", http.mockReset().mockResolvedValueOnce(success(grant)));
  await session.restore();
  http.mockClear();
});

// 避免令牌续期影响下一条用例。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 本组分页用例仅接受空页，响应缺少列表时应被请求层拒绝。
function isEmptyPage(data: unknown): data is { items: []; total: 0 } {
  const page = data as { items?: unknown; total?: unknown } | null;
  return page?.total === 0 && Array.isArray(page.items) && page.items.length === 0;
}

// 修改个人展示资料时，后台标签仍可继续接收同一授权范围内的查询结果。
test("仅本人名称变化时更新界面而不中断已发出的读取", async () => {
  let release!: (response: Response) => void;
  // 让权限复核先返回，让此前发出的业务读取后返回。
  const delayed = new Promise<Response>((finish) => {
    release = finish;
  });
  const renamed = { ...profile, displayName: "新显示名称", username: "renamed" };
  http.mockReturnValueOnce(delayed).mockResolvedValueOnce(success(renamed));
  const pending = protectedRequest("/api/v1/identity/users", { method: "GET" }, isEmptyPage);
  await session.refresh();
  release(success({ items: [], total: 0 }));
  await expect(pending).resolves.toEqual({ items: [], total: 0 });
  expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile: renamed });
});

// 入口展示信息要同步到导航和标签，其他页面的编辑草稿仍绑定原来的授权。
test("菜单改名、换图标和调整顺序保留草稿，入口结构变化重建页面", async () => {
  const users = { ...home, code: "users", title: "用户", route: "/identity/users", sortOrder: 1 };
  const initial = { ...profile, permissions: ["account.view", "user.read"], menus: [home, users] };
  const renamed = { ...home, title: "个人主页", icon: "account", sortOrder: 2 };
  const updated = { ...initial, menus: [users, renamed] };
  http.mockResolvedValueOnce(success(initial)).mockResolvedValueOnce(success(updated));
  await session.refresh();
  const clear = vi.fn();
  const stop = session.subscribeAccess(clear);
  try {
    await session.refresh();
    expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile: updated });
    expect(clear).not.toHaveBeenCalled();
    expect(accessKey(updated)).toBe(accessKey(initial));
    for (const change of [
      { code: "other" },
      { kind: "directory" },
      { parentCode: "group" },
      { route: "/account/login-records" },
    ]) {
      const changed = { ...updated, menus: [users, { ...renamed, ...change }] };
      expect(accessKey(changed)).not.toBe(accessKey(updated));
    }
  } finally {
    stop();
  }
});

// 同一会话的界面更名不应清空查询，角色、授权动作、菜单增减或主体变化必须重建。
test("展示资料更新保留授权缓存，权限改变和退出立即触发清理", async () => {
  const clear = vi.fn();
  const stop = session.subscribeAccess(clear);
  try {
    const renamed = { ...profile, displayName: "新显示名称" };
    expect(accessKey(renamed)).toBe(accessKey(profile));
    const restricted = { ...renamed, permissions: [] };
    for (const change of [
      restricted,
      { ...profile, roles: [] },
      { ...profile, userId: "43" },
      { ...profile, menus: [home] },
    ])
      expect(accessKey(change)).not.toBe(accessKey(profile));
    http
      .mockResolvedValueOnce(success(renamed))
      .mockResolvedValueOnce(success(restricted))
      .mockResolvedValueOnce(success({ loggedOut: true }));
    await session.refresh();
    expect(clear).not.toHaveBeenCalled();
    await session.refresh();
    expect(clear).toHaveBeenCalledTimes(1);
    const logout = session.logout();
    expect(clear).toHaveBeenCalledTimes(2);
    await logout;
  } finally {
    stop();
  }
});

// 搜索词需要编码，显式停用条件不能因值为假而丢失。
test("查询保留 false 并省略未传字段，令牌仅放在请求头", async () => {
  http.mockResolvedValueOnce(success({ items: [], total: 0 }));
  const query = { client: "web", keyword: "张&+0", enabled: false, page: 1, pageSize: undefined };
  const data = await protectedRequest(
    "/api/v1/identity/users",
    { method: "GET", query },
    isEmptyPage,
  );
  expect(data).toEqual({ items: [], total: 0 });
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/users?client=web&keyword=%E5%BC%A0%26%2B0&enabled=false&page=1",
    expect.objectContaining({
      method: "GET",
      headers: { Authorization: "Bearer fake.token" },
      body: undefined,
    }),
  );
});

// 管理端应展示业务相关的固定文案，不使用登录限流文案或未经校验的错误正文。
test.each([
  [404, "目标不存在，请刷新后核对"],
  [409, "操作冲突，请刷新后核对"],
  [429, "请求过于频繁，请稍后再试"],
] as const)("角色操作遇到 %i 时保留追踪号且不重试", async (status, message) => {
  http.mockResolvedValueOnce(
    Response.json({ code: status, data: null, message: "private", traceId }, { status }),
  );
  await expect(
    protectedRequest(role, { method: "DELETE", query: { client: "web" } }, isTarget),
  ).rejects.toMatchObject({ kind: "http", code: status, status, traceId, message });
  expect(http).toHaveBeenCalledTimes(1);
});

// 网络中断和响应不完整都不能确认写入成功，也不能自动重放操作。
test("写入结果未知时拒绝成功提示且不重放", async () => {
  const body = { client: "web", enabled: false };
  http.mockRejectedValueOnce(new TypeError("private")).mockResolvedValueOnce(success({}));
  await expect(
    protectedRequest(`${role}/status`, { method: "PUT", body }, isTarget),
  ).rejects.toMatchObject({ kind: "network" });
  await expect(
    protectedRequest(`${role}/status`, { method: "PUT", body }, isTarget),
  ).rejects.toMatchObject({ kind: "invalid", traceId });
  expect(http).toHaveBeenCalledTimes(2);
});

// 已发出的写入不可撤销，换账号后丢弃返回值；预览则应中止底层请求。
test("取消权限预览并在会话切换时隔离未完成的写入", async () => {
  const cancel = new AbortController();
  const body = { client: "web", userId: "42", action: "user.view", writeFields: [] };
  http
    .mockResolvedValueOnce(
      success({
        allowed: false,
        reasonCode: "denied",
        roles: [],
        readableFields: [],
        writableFields: [],
      }),
    )
    .mockResolvedValueOnce(success({ id: "-9" }))
    .mockResolvedValueOnce(success({ ...grant, profile: { ...profile, userId: "43" } }));
  // 本例只检查取消前的预览结果是否会泄露给调用者。
  function isPreview(data: unknown): data is { allowed: boolean } {
    return typeof (data as { allowed?: unknown } | null)?.allowed === "boolean";
  }
  const preview = protectedRequest(
    "/api/v1/identity/permission-preview",
    { method: "POST", body, signal: cancel.signal },
    isPreview,
  );
  cancel.abort();
  await expect(preview).rejects.toMatchObject({ kind: "cancelled" });
  expect(http.mock.calls[0]?.[1]?.signal?.aborted).toBe(true);
  const writing = protectedRequest(role, { method: "DELETE", query: { client: "web" } }, isTarget);
  const restoring = session.restore();
  await expect(writing).rejects.toMatchObject({ kind: "cancelled" });
  await restoring;
  expect(http.mock.calls[1]?.[1]?.signal?.aborted).toBe(false);
  expect(session.getSnapshot()).toMatchObject({ profile: { userId: "43" } });
});

const roles = "/api/v1/identity/roles";
const role = "/api/v1/identity/roles/-9";

// 在第一次 403 已触发权限复核后切换账号，不能再向新界面交付旧账号的拒绝提示。
test("权限复核期间切换账号时丢弃原请求的 403", async () => {
  let started!: () => void;
  // 等待复核真正发出，避免用定时器猜测请求次序。
  const checking = new Promise<void>((resolve) => {
    started = resolve;
  });
  http
    .mockResolvedValueOnce(
      Response.json({ code: 403, message: "权限不足", data: null, traceId }, { status: 403 }),
    )
    // 让测试先切换账号，再读取旧的复核响应。
    .mockImplementationOnce(async () => {
      started();
      return success(profile);
    })
    .mockResolvedValueOnce(success({ ...grant, profile: { ...profile, userId: "43" } }));
  const pending = protectedRequest(roles, { method: "GET", query: { client: "web" } }, isEmptyPage);
  await checking;
  expect(http.mock.calls[1]?.[0]).toBe("/api/v1/account/me");
  await session.restore();
  await expect(pending).rejects.toMatchObject({ kind: "cancelled" });
  expect(session.getSnapshot()).toMatchObject({ profile: { userId: "43" } });
  expect(http).toHaveBeenCalledTimes(3);
});

// 校验角色创建、变更、删除共同返回的目标编号。
function isTarget(data: unknown): data is { id: string } {
  return typeof (data as { id?: unknown } | null)?.id === "string";
}

// 覆盖同一资源的完整写入流程，删除仅传查询条件。
test("创建和更新发送 JSON，删除在查询串中指定入口且不发正文", async () => {
  const result = { id: "-9" };
  const body = { client: "mini", code: "report", name: "查看报表", enabled: false };
  const change = { client: "mini", enabled: true };
  http
    .mockResolvedValueOnce(success(result))
    .mockResolvedValueOnce(success(result))
    .mockResolvedValueOnce(success(result));
  expect(await protectedRequest(roles, { method: "POST", body }, isTarget)).toEqual(result);
  await protectedRequest(`${role}/status`, { method: "PUT", body: change }, isTarget);
  await protectedRequest(role, { method: "DELETE", query: { client: "mini" } }, isTarget);
  const headers = { Authorization: "Bearer fake.token", "Content-Type": "application/json" };
  expect(http).toHaveBeenNthCalledWith(
    1,
    roles,
    expect.objectContaining({ method: "POST", body: JSON.stringify(body), headers }),
  );
  expect(http).toHaveBeenNthCalledWith(
    2,
    `${role}/status`,
    expect.objectContaining({ method: "PUT", body: JSON.stringify(change), headers }),
  );
  expect(http).toHaveBeenNthCalledWith(
    3,
    `${role}?client=mini`,
    expect.objectContaining({
      method: "DELETE",
      body: undefined,
      headers: { Authorization: "Bearer fake.token" },
    }),
  );
});
