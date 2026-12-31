import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { session } from "../../api/session";
import { listFields, loadScope, saveScope, scopeRights, searchDevices } from "./role-scope-api";

const http = vi.fn<typeof fetch>();
const longId = "-9223372036854775808";

// 仅模拟网关边界，保留真实的会话和响应校验。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    traceId: "1234567890abcdef1234567890abcdef",
    data,
  });
}

// 通过测试会话恢复临时授权，避免真实网络请求。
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
          permissions: [
            "device_scope.read",
            "field_scope.read",
            "device_scope.update",
            "field_scope.update",
            "mini.manage",
          ],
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

// 恢复计时器与原始请求，隔离后续用例。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 两个目录不携带目标端，长编号和前导零须原样保留，敏感字段可全部缺省。
test("授权选项检索尊重可见字段且不丢失编号精度", async () => {
  const devices = { total: 21, items: [{ id: longId }] };
  const fields = { items: [{ code: "name", name: "设备名称", writable: true }] };
  http.mockResolvedValueOnce(ok(devices)).mockResolvedValueOnce(ok(fields));
  expect(await searchDevices("001&2", 2, 20)).toEqual(devices);
  expect(http.mock.calls[0]?.[0]).toBe(
    "/api/v1/identity/device-options?keyword=001%262&page=2&pageSize=20",
  );
  expect(await listFields()).toEqual(fields);
  expect(http.mock.calls[1]?.[0]).toBe("/api/v1/identity/field-options");
});

const deviceTarget = { roleId: "-7", client: "web", kind: "devices" } as const;
const selected = { deviceScope: "selected", deviceIds: [longId, "0"] };

// 候选分页和筛选不会改变角色已选范围，保存前再次核对完整清单。
test("保存指定设备时保留未展示的关联并去重", async () => {
  http
    .mockResolvedValueOnce(ok(selected))
    .mockResolvedValueOnce(ok(selected))
    .mockResolvedValueOnce(ok({ ...selected, deviceIds: [longId, "0", "7"] }));
  const initial = await loadScope(deviceTarget);
  if (initial.kind !== "devices") throw Error("未回填设备");
  expect(http.mock.calls[0]?.[0]).toBe("/api/v1/identity/roles/-7/device-scope?client=web");
  const draft = { ...initial, ids: new Set(initial.ids).add("7").add("0") };
  await saveScope(deviceTarget, initial, draft);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/roles/-7/device-scope",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({
        client: "web",
        deviceScope: "selected",
        deviceIds: [longId, "0", "7"],
      }),
    }),
  );
});

const fieldTarget = { roleId: "0", client: "mini", kind: "fields" } as const;
const catalog = {
  items: [
    { code: "name", name: "设备名称", writable: true },
    { code: "device_no", name: "通信编号", writable: false },
    { code: "sn", name: "序列号", writable: false },
  ],
};
const history = { code: "old_version", accessLevel: "read" };
const rules = { fields: [{ code: "macno", accessLevel: "read" }, history] };

// 网关回传历史编码时，明确映射的编码必须按当前目录提交，未映射项交由服务端保留。
test("字段回填兼容历史映射，提交完整目录内规则", async () => {
  const saved = [
    { code: "device_no", accessLevel: "read" },
    { code: "name", accessLevel: "write" },
  ];
  http
    .mockResolvedValueOnce(ok(rules))
    .mockResolvedValueOnce(ok(catalog))
    .mockResolvedValueOnce(ok(rules))
    .mockResolvedValueOnce(ok(catalog))
    .mockResolvedValueOnce(ok({ fields: [...saved, history] }));
  const initial = await loadScope(fieldTarget);
  if (initial.kind !== "fields") throw Error("未回填字段");
  expect(http.mock.calls[0]?.[0]).toBe("/api/v1/identity/roles/0/fields?client=mini");
  expect(initial.levels.get("device_no")).toBe("read");
  expect(initial.levels.has("sn")).toBe(false);
  expect(initial.legacy).toEqual([history]);
  await saveScope(fieldTarget, initial, {
    ...initial,
    levels: new Map(initial.levels).set("name", "write"),
  });
  expect(http).toHaveBeenCalledWith(
    "/api/v1/identity/roles/0/fields",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "mini", fields: saved }),
    }),
  );
});

// 读取、调整、放开全量是三项权限，小程序还需独立管理动作。
test("缺失全部设备或小程序权限时禁止发起越权写入", async () => {
  const initial = { kind: "devices", mode: "selected", ids: new Set([longId, "0"]) } as const;
  http.mockResolvedValueOnce(ok(selected));
  await expect(saveScope(deviceTarget, initial, { ...initial, mode: "all" })).rejects.toMatchObject(
    { status: 403 },
  );
  for (const [, request] of http.mock.calls) expect(request?.method).not.toBe("PUT");
  expect(
    scopeRights({ ...deviceTarget, client: "mini" }, [
      "device_scope.read",
      "device_scope.update",
      "device_scope.all",
    ]),
  ).toEqual({ read: false, update: false, all: false });
  expect(scopeRights(deviceTarget, ["device_scope.read", "device_scope.all"])).toEqual({
    read: true,
    update: false,
    all: false,
  });
});

// 超时后不重试，手工回查发现别人已经变更时也不再提交。
test("不重放结果未知的写入，也不覆盖已变化的授权", async () => {
  const initial = { kind: "devices", mode: "selected", ids: new Set([longId, "0"]) } as const;
  const draft = { ...initial, mode: "none" } as const;
  http.mockResolvedValueOnce(ok(selected)).mockRejectedValueOnce(new Error("断网"));
  await expect(saveScope(deviceTarget, initial, draft)).rejects.toMatchObject({ kind: "network" });
  expect(http).toHaveBeenCalledTimes(2);
  expect(http.mock.calls[1]?.[1]?.body).toBe(
    JSON.stringify({ client: "web", deviceScope: "none", deviceIds: [] }),
  );
  http.mockResolvedValueOnce(ok({ deviceScope: "selected", deviceIds: [] }));
  await expect(saveScope(deviceTarget, initial, draft)).rejects.toMatchObject({ status: 409 });
  expect(http).toHaveBeenCalledTimes(3);
});

// 选中清单缺失和重复字段均不应被解释成空授权。
test("拒绝不完整的设备范围或有歧义的字段规则", async () => {
  http
    .mockResolvedValueOnce(ok({ deviceScope: "selected" }))
    .mockResolvedValueOnce(ok({ fields: [history, history] }))
    .mockResolvedValueOnce(ok(catalog));
  await expect(loadScope(deviceTarget)).rejects.toMatchObject({ kind: "invalid" });
  await expect(loadScope(fieldTarget)).rejects.toMatchObject({ kind: "invalid" });
});

// 提交前的只读复核失败时保留追踪号，区分尚未提交与写入结果不确定。
test("提交前复核异常时明确未发起写入", async () => {
  const initial = { kind: "devices", mode: "selected", ids: new Set([longId, "0"]) } as const;
  http.mockResolvedValueOnce(ok({ deviceScope: "selected" }));
  await expect(
    saveScope(deviceTarget, initial, { ...initial, mode: "none" }),
  ).rejects.toMatchObject({
    message: expect.stringContaining("未提交"),
    traceId: "1234567890abcdef1234567890abcdef",
  });
  expect(http).toHaveBeenCalledTimes(1);
  expect(http.mock.calls[0]?.[1]?.method).toBe("GET");
});
