import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { validId } from "../../api/id";
import { session } from "../../api/session";
import { listMiniOperations, previewPermission } from "./user-insights-api";

const http = vi.fn<typeof fetch>();
// 用模拟网关返回的标准响应覆盖会话和业务请求。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    data,
    traceId: "0123456789abcdef0123456789abcdef",
  });
}
// 建立内存会话，隔离后台续期。
beforeEach(async () => {
  vi.useFakeTimers();
  const now = Math.floor(Date.now() / 1000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "42",
          username: "tester",
          displayName: "管理员",
          menus: [],
          roles: [],
          permissions: [
            "permission.preview",
            "mini.manage",
            "device_scope.read",
            "mini.operations",
          ],
        },
        accessToken: "test.token",
        accessExpiresAt: now + 300,
        sessionExpiresAt: now + 600,
      }),
    ),
  );
  await session.restore();
  http.mockClear();
});
// 恢复计时器与浏览器请求实现。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});
// 保留有符号编号和完整字段组合，区分目标用户无权与网关异常。
it("预览完整写入请求，保留拒绝原因，拒绝不完整的角色依据", async () => {
  const body = {
    client: "mini" as const,
    userId: "-9007199254740995",
    action: "device.update",
    deviceId: "0",
    writeFields: ["name", "is_wifi_config"],
  };
  const denied = {
    allowed: false,
    reasonCode: "fields_denied",
    roles: [],
    readableFields: [],
    writableFields: ["name"],
  };
  http.mockResolvedValueOnce(ok(denied)).mockResolvedValueOnce(ok({ ...denied, roles: [{}] }));
  await expect(previewPermission(body)).resolves.toEqual(denied);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/permission-preview",
    expect.objectContaining({ method: "POST", body: JSON.stringify(body) }),
  );
  await expect(previewPermission(body)).rejects.toMatchObject({ kind: "invalid" });
});

// 页码与设备过滤使用同一用户，拒绝混入其他用户、设备或字段值。
it("操作记录按用户和设备取交集，只展示授权字段编码", async () => {
  const row = {
    id: "-1",
    userId: "-9007199254740995",
    deviceId: "0",
    changedFields: ["name"],
    result: "success",
    action: "device.update",
    occurredAt: 1780000000,
  };
  const query = { userId: row.userId, deviceId: "0", page: 2, pageSize: 20 };
  for (const item of [
    row,
    { ...row, userId: "1" },
    { ...row, deviceId: "-2" },
    { ...row, changedFields: ["name=value"] },
  ]) {
    http.mockResolvedValueOnce(ok({ items: [item], total: 21 }));
  }
  expect((await listMiniOperations(query)).items).toEqual([row]);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/mini/operations?page=2&pageSize=20&userId=-9007199254740995&deviceId=0",
    expect.objectContaining({ method: "GET" }),
  );
  for (let i = 0; i < 3; i++)
    await expect(listMiniOperations(query)).rejects.toMatchObject({ kind: "invalid" });
});

// 与网关十进制有符号 64 位解析和重新格式化校验一致。
it("只接受规范的十进制 int64 编号字符串", () => {
  for (const id of ["0", "-1", "9223372036854775807", "-9223372036854775808"])
    expect(validId(id)).toBe(true);
  for (const id of [
    "",
    "-0",
    "00",
    "-01",
    "1.0",
    "1e2",
    " 1",
    "1\n",
    "+1",
    "9223372036854775808",
    "-9223372036854775809",
    0,
    undefined,
    null,
  ])
    expect(validId(id)).toBe(false);
});

// 独立入口禁止无条件查询，选定设备后允许同一设备的不同用户，拒绝跨设备记录。
it("按单台设备查询，不依赖账号选择或用户资料权限", async () => {
  const page = { page: 1, pageSize: 20 };
  for (const filters of [
    {},
    { deviceId: "" },
    { deviceId: "01" },
    { userId: "-0", deviceId: "0" },
  ]) {
    await expect(listMiniOperations({ ...page, ...filters })).rejects.toThrow();
  }
  expect(http).not.toHaveBeenCalled();
  const row = {
    id: "1",
    userId: "-1",
    deviceId: "0",
    action: "device.update",
    changedFields: [],
    result: "success",
    occurredAt: 1780000000,
  };
  const items = [row, { ...row, userId: "2", id: "2" }];
  http
    .mockResolvedValueOnce(ok({ items, total: 2 }))
    .mockResolvedValueOnce(ok({ items: [{ ...row, deviceId: "3" }], total: 1 }));
  const query = { ...page, deviceId: "0" };
  expect((await listMiniOperations(query)).items).toEqual(items);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/mini/operations?page=1&pageSize=20&deviceId=0",
    expect.objectContaining({ method: "GET" }),
  );
  await expect(listMiniOperations(query)).rejects.toMatchObject({ kind: "invalid" });
});
