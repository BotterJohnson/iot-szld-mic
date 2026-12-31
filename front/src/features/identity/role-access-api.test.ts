import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { session } from "../../api/session";
import { loadAccess, readLinks, replaceLinks } from "./role-access-api";

const http = vi.fn<typeof fetch>();
const traceId = "0123456789abcdef0123456789abcdef";

// 模拟网关的授权响应，正常经过请求层校验。
function ok(data: unknown) {
  return Response.json({ code: 0, message: "OK", data, traceId });
}

// 通过真实的会话恢复流程注入一次性测试凭据。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1800000000000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "1",
          username: "editor",
          displayName: "管理员",
          menus: [],
          roles: [],
          permissions: [
            "menu.read",
            "menu.grant",
            "mini.manage",
            "permission.read",
            "permission.grant",
          ],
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

// 清除网络替身和续期计时器。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const target = { client: "mini", id: "-9223372036854775808", kind: "menus" } as const;
const roleMenus = "/api/v1/identity/roles/-9223372036854775808/menus";

// 验证小程序角色的长编号不失真，添加菜单时不丢失未改动的关联。
test("读取并完整替换角色菜单，按集合核对乱序返回", async () => {
  http
    .mockResolvedValueOnce(ok({ menuIds: ["-19", "22"] }))
    .mockResolvedValueOnce(ok({ menuIds: ["-19", "2", "22"] }));
  const before = await readLinks(target, new AbortController().signal);
  expect(http).toHaveBeenCalledWith(
    `${roleMenus}?client=mini`,
    expect.objectContaining({ method: "GET" }),
  );
  await replaceLinks(target, new Set([...before, "2"]));
  expect(http).toHaveBeenCalledWith(
    roleMenus,
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "mini", menuIds: ["-19", "22", "2"] }),
    }),
  );
});

// 同名的动作数组在角色和页面下必须分开读写。
test("分别清空 Web 角色动作和页面要求，提交空数组", async () => {
  for (const [kind, path] of [
    ["permissions", "/api/v1/identity/roles/0/permissions"],
    ["requirements", "/api/v1/identity/menus/0/permissions"],
  ] as const) {
    const owner = { client: "web", id: "0", kind } as const;
    http
      .mockResolvedValueOnce(ok({ permissionIds: ["-7"] }))
      .mockResolvedValueOnce(ok({ permissionIds: [] }));
    expect(await readLinks(owner, new AbortController().signal)).toEqual(new Set(["-7"]));
    expect(http).toHaveBeenCalledWith(
      `${path}?client=web`,
      expect.objectContaining({ method: "GET" }),
    );
    await replaceLinks(owner, new Set());
    expect(http).toHaveBeenCalledWith(
      path,
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify({ client: "web", permissionIds: [] }),
      }),
    );
  }
});

// 拒绝把异常读取当空数据，也拒绝确认错写或少写的结果。
test("关系列表不完整、重复或回执不符时携带追踪号，写入只发一次", async () => {
  for (const invalid of [{}, { menuIds: null }, { menuIds: [1] }, { menuIds: ["2", "2"] }]) {
    http.mockResolvedValueOnce(ok(invalid));
    await expect(readLinks(target, new AbortController().signal)).rejects.toMatchObject({
      kind: "invalid",
      traceId,
    });
  }
  http.mockClear();
  http.mockResolvedValueOnce(ok({ menuIds: ["-3"] }));
  await expect(replaceLinks(target, new Set(["3"]))).rejects.toMatchObject({
    kind: "invalid",
    traceId,
  });
  expect(http).toHaveBeenCalledTimes(1);
});

// 页面要求的动作字典额外需要 permission.read，缺少该权限只能查已绑编号。
test("页面要求缺少动作字典时仅展示绑定编号，缺项不能当作未选项提交", async () => {
  const page = { client: "web", id: "4", kind: "requirements" } as const;
  const signal = new AbortController().signal;

  http.mockResolvedValueOnce(ok({ permissionIds: ["25"] }));
  const data = await loadAccess(page, false, signal);
  expect(data.before).toEqual(new Set(["25"]));
  expect(data.items).toBeNull();
  expect(http).toHaveBeenCalledTimes(1);
  http
    .mockResolvedValueOnce(ok({ permissionIds: ["25"] }))
    .mockResolvedValueOnce(ok({ items: [] }));
  await expect(loadAccess(page, true, signal)).rejects.toThrow(/关联/);
});
