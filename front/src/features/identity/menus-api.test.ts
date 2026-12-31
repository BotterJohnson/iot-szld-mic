import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { session } from "../../api/session";
import { listMenus, listPermissions } from "./menus-api";

const http = vi.fn<typeof fetch>();
const menu = {
  id: "-9223372036854775807",
  client: "web",
  code: "ops",
  title: "设备",
  kind: "directory",
  route: "",
  icon: "",
  sortOrder: 0,
  enabled: true,
} as const;
const action = {
  id: "8",
  client: "mini",
  name: "查看设备",
  resource: "device",
  action: "read",
  code: "device.read",
  enabled: false,
} as const;

// 只替代 HTTP，保留真实鉴权和数据校验。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    data,
    traceId: "12b078d967668b929089571ceaa742b2",
  });
}

// 为两个管理入口恢复同一个 Web 会话。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "4",
          username: "test",
          displayName: "管理员",
          roles: [],
          permissions: ["menu.read", "permission.read", "mini.manage"],
          menus: [],
        },
        accessToken: "fake.token",
        accessExpiresAt: 1_800_000_900,
        sessionExpiresAt: 1_800_028_800,
      }),
    ),
  );
  await session.restore();
  http.mockClear();
});

// 清理会话计时器和模拟请求。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 列表提供给授权面板使用，错误入口或损坏编号不可混入可选范围。
test("按入口读取菜单与动作，保留长编号和禁用项，拒绝跨端或缺字段的数据", async () => {
  http
    .mockResolvedValueOnce(ok({ items: [menu] }))
    .mockResolvedValueOnce(ok({ items: [action] }))
    .mockResolvedValueOnce(ok({ items: [menu] }))
    .mockResolvedValueOnce(ok({ items: [{ ...action, id: 8 }] }));
  expect(await listMenus("web")).toEqual([menu]);
  expect(await listPermissions("mini")).toEqual([action]);
  expect(http.mock.calls[0]?.[0]).toBe("/api/v1/identity/menus?client=web");
  expect(http.mock.calls[1]?.[0]).toBe("/api/v1/identity/permissions?client=mini");
  await expect(listMenus("mini")).rejects.toMatchObject({ kind: "invalid" });
  await expect(listPermissions("mini")).rejects.toMatchObject({ kind: "invalid" });
});

// 校对新建、编辑和状态切换的完整请求，防止修改不可变字段。
test("目录不送路由，编辑不改编码与类型，动作编辑只提交名称，启停独立", async () => {
  const { saveMenu, savePermission, setMenuStatus, setPermissionStatus } = await import(
    "./menus-api"
  );
  const id = menu.id;
  for (const value of [id, id, id, "8", "8", "8"]) http.mockResolvedValueOnce(ok({ id: value }));
  const fields = { title: menu.title, parentId: "", route: "", icon: "", sortOrder: 0 };
  const data = { ...menu, parentId: "", route: "/old" };
  await saveMenu("web", data);
  await saveMenu("web", { ...data, parentId: "4" }, id);
  await setMenuStatus("web", id, false);
  await savePermission("mini", action);
  await savePermission("mini", action, "8");
  await setPermissionStatus("mini", "8", true);
  // 对照 JSON 文档核实实际网关调用。
  function check(index: number, method: string, path: string, body: object) {
    const call = http.mock.calls[index];
    expect(call?.[0]).toBe(`/api/v1/identity/${path}`);
    expect(call?.[1]?.method).toBe(method);
    expect(JSON.parse(String(call?.[1]?.body))).toEqual(body);
  }
  check(0, "POST", "menus", { client: "web", code: "ops", kind: "directory", ...fields });
  check(1, "PUT", `menus/${id}`, { client: "web", ...fields, parentId: "4" });
  check(2, "PUT", `menus/${id}/status`, { client: "web", enabled: false });
  check(3, "POST", "permissions", {
    client: "mini",
    name: "查看设备",
    resource: "device",
    action: "read",
  });
  check(4, "PUT", "permissions/8", { client: "mini", name: "查看设备" });
  check(5, "PUT", "permissions/8/status", { client: "mini", enabled: true });
});

// 即使父级出现在后面也按树展示，移动目录时全部后代都不得选作上级。
test("目录选择排除自身、子孙、页面与断开的循环，保留其他目录的路径", async () => {
  const { menuRows, parentOptions } = await import("./menus-tree");
  const items = [
    { ...menu, id: "3", parentId: "2", title: "深层" },
    { ...menu, id: "2", parentId: "1", title: "子目录" },
    { ...menu, id: "1" },
    { ...menu, id: "4", kind: "page" as const, parentId: "1", route: "/test" },
    { ...menu, id: "5", parentId: "1", title: "其他" },
    { ...menu, id: "6", parentId: "7" },
    { ...menu, id: "7", parentId: "6" },
  ];
  expect(menuRows(items)).toMatchObject([
    { id: "1", depth: 0 },
    { id: "2", depth: 1 },
    { id: "3", depth: 2 },
    { id: "4", depth: 1 },
    { id: "5", depth: 1 },
    { id: "6", invalid: true },
    { id: "7", invalid: true },
  ]);
  expect(parentOptions(items, "2")).toMatchObject([
    { id: "1", path: "设备" },
    { id: "5", path: "设备 / 其他" },
  ]);
});
