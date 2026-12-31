import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { session } from "../../api/session";
import {
  deleteRole,
  directIds,
  filterRoles,
  listRoles,
  readBindings,
  replaceDirectRoles,
  saveRole,
  setRoleEnabled,
} from "./roles-api";

const http = vi.fn<typeof fetch>();
// 只模拟网关响应，真实执行会话检查和业务校验。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    data,
    traceId: "1234567890abcdef1234567890abcdef",
  });
}

// 通过本地虚构资料恢复管理会话。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1800000000000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "2",
          username: "admin",
          displayName: "管理员",
          roles: [],
          permissions: ["role.read", "role.assign"],
          menus: [],
        },
        accessToken: "test.token",
        accessExpiresAt: 1800000900,
        sessionExpiresAt: 1800003600,
      }),
    ),
  );
  await session.restore();
  http.mockClear();
});

// 清除定时器和请求替身，避免不同用例共用响应。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 生成覆盖正常编号、零和有符号长编号的角色。
function role(id: string, enabled = true) {
  return {
    id,
    client: "web",
    code: `op_${id}`,
    name: `运维 ${id}`,
    enabled,
    deviceScope: "none",
  } as const;
}

const archived = role("-9223372036854775808", false);

// 服务端不支持筛选，必须读取完整分页再按名称、编码和状态筛选。
test("跨页查找停用角色，保持有符号编号精度", async () => {
  const items = [];
  for (let i = 0; i < 100; i++) items.push(role(String(i)));
  http
    .mockResolvedValueOnce(ok({ items, total: 101 }))
    .mockResolvedValueOnce(ok({ items: [archived], total: 101 }));
  const roles = await listRoles("web", new AbortController().signal);
  expect(http.mock.calls[1]?.[0]).toBe("/api/v1/identity/roles?client=web&page=2&pageSize=100");
  expect(filterRoles(roles, " OP_-922 ", "disabled")).toEqual([archived]);
  expect(filterRoles(roles, "运维 -", "enabled")).toEqual([]);
});

const target = { client: "web", target: "user", targetId: "-8" } as const;
const groups = [{ groupId: "0", groupName: "维护组", enabled: false }];
const current = {
  items: [
    { role: archived, direct: true, groups: [] },
    { role: role("2"), direct: true, groups },
    { role: role("3"), direct: false, groups },
  ],
};

// 用户可移除有组来源的直接角色，未触动的停用角色必须保留。
test("仅回填与提交直接角色，移除直授后保留组来源", async () => {
  http
    .mockResolvedValueOnce(ok(current))
    .mockResolvedValueOnce(ok(current))
    .mockResolvedValueOnce(ok({ id: "-8" }))
    .mockRejectedValueOnce(new Error("权限复核失败"));
  const bindings = await readBindings(target);
  const initial = directIds(bindings);
  expect([...initial]).toEqual(["-9223372036854775808", "2"]);
  expect(bindings[1]?.groups).toEqual(groups);
  const selected = new Set(initial);
  selected.delete("2");
  selected.add("0");
  await replaceDirectRoles(target, initial, selected);
  expect(http.mock.calls[3]?.[0]).toBe("/api/v1/account/me");
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/users/-8/roles",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "web", roleIds: ["-9223372036854775808", "0"] }),
    }),
  );
});
// 在弹窗打开后他人替换组内直授，应要求刷新核对，避免覆盖。
test("并发修改后不提交原先的清空方案", async () => {
  const group = { target: "group", targetId: "0", client: "mini" } as const;
  http.mockResolvedValueOnce(
    ok({ items: [{ role: { ...role("5"), client: "mini" }, direct: true, groups: [] }] }),
  );
  await expect(replaceDirectRoles(group, new Set(["2"]), new Set())).rejects.toMatchObject({
    status: 409,
  });
  expect(http.mock.calls).toHaveLength(1);
  expect(http.mock.calls[0]?.[0]).toBe("/api/v1/identity/groups/0/roles?client=mini");
});

// 停用角色可能影响当前管理者，更新成功后复核权限，复核异常不能判定写入失败。
test("Web 角色变更成功后单独刷新权限", async () => {
  http.mockResolvedValueOnce(ok({ id: "0" })).mockRejectedValueOnce(new Error("权限复核失败"));
  await expect(setRoleEnabled("web", "0", false)).resolves.toEqual({ id: "0" });
  expect(http.mock.calls[1]?.[0]).toBe("/api/v1/account/me");
});

// 角色更新允许清空说明，状态保持由专门的动作修改，删除只传入口。
test("创建、编辑、启用和删除角色按契约分开发送", async () => {
  const fields = { code: "log", name: "查看日志", description: "" };
  for (let i = 0; i < 4; i++) http.mockResolvedValueOnce(ok({ id: "-9" }));
  await saveRole("mini", fields, { enabled: false });
  await saveRole("mini", fields, { id: "-9" });
  await setRoleEnabled("mini", "-9", true);
  await deleteRole("mini", "-9");
  const calls = [];
  for (const [path, options] of http.mock.calls)
    calls.push([
      path,
      options?.method,
      options?.body ? JSON.parse(String(options.body)) : undefined,
    ]);
  expect(calls).toEqual([
    ["/api/v1/identity/roles", "POST", { client: "mini", ...fields, enabled: false }],
    ["/api/v1/identity/roles/-9", "PUT", { client: "mini", ...fields }],
    ["/api/v1/identity/roles/-9/status", "PUT", { client: "mini", enabled: true }],
    ["/api/v1/identity/roles/-9?client=mini", "DELETE", undefined],
  ]);
});
