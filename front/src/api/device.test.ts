import { afterEach, beforeEach, expect, test, vi } from "vitest";
import {
  type CatalogResource,
  createCatalogItem,
  getCatalog,
  setCatalogItemStatus,
  updateCatalogItem,
} from "./catalog";
import { getDevice, getDeviceSnapshot, getDevices, searchDevices } from "./device";
import { session } from "./session";

const http = vi.fn<typeof fetch>();
const traceId = "e80c6807cd98dad7a1ac7de84ba7cbc4";
const grant = {
  profile: {
    userId: "42",
    username: "operator",
    displayName: "测试用户",
    roles: ["operator"],
    permissions: ["device.read", "device_catalog.read", "device_catalog.write"],
    menus: [],
  },
  accessToken: "fake.token",
  accessExpiresAt: 1_800_000_900,
  sessionExpiresAt: 1_800_028_800,
};

// 构造网关成功响应，业务请求继续经过真实的前端会话和请求层。
function success(data: unknown) {
  return Response.json({ code: 0, message: "OK", traceId, data });
}

// 每条用例通过模拟网关恢复有效会话并固定时间。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal("fetch", http.mockReset().mockResolvedValueOnce(success(grant)));
  await session.restore();
  http.mockClear();
});

// 还原全局时钟和 Fetch，隔离其他测试文件。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 设备标识和主键均按文本处理，并保留过滤后的分页总数。
test("通过设备业务接口按编号搜索并保留前导零", async () => {
  const page = { total: 9, items: [{ id: "-9223372036854775808", sn: "000&01" }] };
  http.mockResolvedValueOnce(success(page));

  await expect(getDevices({ keyword: "000&01", page: 2, pageSize: 3 })).resolves.toEqual(page);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/devices?keyword=000%2601&page=2&pageSize=3",
    expect.objectContaining({ method: "GET", headers: { Authorization: "Bearer fake.token" } }),
  );
});

// 缺键代表无字段权，空值代表有权但尚未上报。
test("设备详情保留缺键、未上报和当前实际版本的差异", async () => {
  const absent = { id: "0" };
  const unreported = { id: "0", lastHeartbeatAt: null, firmwareVersion: null };
  const reported = { id: "-8", lastHeartbeatAt: 1_750_000_000, firmwareVersion: "001.02" };
  http
    .mockResolvedValueOnce(success(absent))
    .mockResolvedValueOnce(success(unreported))
    .mockResolvedValueOnce(success(reported));

  await expect(getDevice("0")).resolves.toStrictEqual(absent);
  await expect(getDevice("0")).resolves.toStrictEqual(unreported);
  await expect(getDevice("-8")).resolves.toStrictEqual(reported);
  expect(http).toHaveBeenLastCalledWith(
    "/api/v1/devices/-8",
    expect.objectContaining({ method: "GET" }),
  );
});

// 数据必须属于所请求的设备，形状错误继续保留追踪号。
test("拒绝其他设备的详情及非整数心跳时间", async () => {
  http
    .mockResolvedValueOnce(success({ id: "-8" }))
    .mockResolvedValueOnce(success({ id: "0", lastHeartbeatAt: 1.5 }));

  await expect(getDevice("0")).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(getDevice("0")).rejects.toMatchObject({ kind: "invalid", traceId });
});

// 取消已发出的读取时，即使网关返回成功也不得透出旧详情。
test("取消设备详情读取后丢弃迟到结果", async () => {
  let release!: (response: Response) => void;
  // 模拟不理会取消信号的网络替身，核对请求层仍会丢弃结果。
  http.mockReturnValueOnce(
    new Promise<Response>(
      // 收到取消通知后再交付已排队的模拟响应。
      (resolve) => {
        release = resolve;
      },
    ),
  );
  const controller = new AbortController();
  const pending = getDevice("0", controller.signal);
  expect(http.mock.calls[0]?.[1]?.signal?.aborted).toBe(false);

  controller.abort();
  release(success({ id: "0" }));
  await expect(pending).rejects.toMatchObject({ kind: "cancelled" });
});

// 型号可以自身启用，同时仍归属已停用的产品，查询须保留关联筛选。
test("型号列表送出产品主键和 false 状态并保留两种状态", async () => {
  const page = {
    total: 1,
    items: [
      {
        id: "2",
        code: "model",
        name: "测试型号",
        enabled: false,
        productId: "-7",
        productEnabled: true,
      },
    ],
  };
  http.mockResolvedValueOnce(success(page));

  await expect(getCatalog("models", { productId: "-7", enabled: false })).resolves.toEqual(page);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/device-catalog/models?enabled=false&productId=-7",
    expect.objectContaining({ method: "GET", headers: { Authorization: "Bearer fake.token" } }),
  );
});

// 组合筛选只发送网关字段，保留文本编号、false 和权限过滤后的总数。
test("读取组合筛选列表并剔除请求中额外的字段", async () => {
  const page = {
    total: 27,
    items: [
      { id: "-8", sn: "00001", modelId: "9007199254740993", name: "设备 01", status: "enabled" },
    ],
  };
  const filters = {
    keyword: "000&01",
    status: "enabled" as const,
    modelId: "9007199254740993",
    groupIds: ["-7", "9"],
    includeChildren: false,
    page: 2,
    pageSize: 10,
  };
  http.mockResolvedValueOnce(success(page));

  await expect(searchDevices({ ...filters, ...{ extra: "local-only" } })).resolves.toEqual(page);
  expect(http).toHaveBeenCalledWith(
    "/api/v1/fleet/search",
    expect.objectContaining({
      method: "POST",
      headers: { Authorization: "Bearer fake.token", "Content-Type": "application/json" },
      body: JSON.stringify(filters),
      signal: expect.any(AbortSignal),
    }),
  );
});

// POST 搜索没有写入副作用，调用方可在视图和筛选变化时取消读取。
test("取消 POST 搜索并丢弃迟到的列表", async () => {
  let release!: (response: Response) => void;
  http.mockReturnValueOnce(
    new Promise<Response>(
      // 模拟已经收到请求但响应晚于取消通知的网关。
      (resolve) => {
        release = resolve;
      },
    ),
  );
  const controller = new AbortController();
  const pending = searchDevices({ keyword: "旧筛选" }, controller.signal);
  const signal = http.mock.calls[0]?.[1]?.signal;
  expect(signal?.aborted).toBe(false);

  controller.abort();
  expect(signal?.aborted).toBe(true);
  release(success({ total: 0, items: [] }));
  await expect(pending).rejects.toMatchObject({ kind: "cancelled" });
});

// 快照只携带后端已知字段，false 和零值都是有效上报证据。
test("读取设备快照并保留状态、毫秒时间和零值", async () => {
  const unknown = { reported: false, connectivity: "unknown" };
  const reported = {
    reported: true,
    connectivity: "online",
    lastHeartbeatAtMs: 1_750_000_000_123,
    firmwareVersion: "001.02",
    usageState: "using",
    rawRunStatus: 0,
    light: 0,
  };
  http.mockResolvedValueOnce(success(unknown)).mockResolvedValueOnce(success(reported));

  await expect(getDeviceSnapshot("-8")).resolves.toStrictEqual(unknown);
  await expect(getDeviceSnapshot("-8")).resolves.toStrictEqual(reported);
  expect(http).toHaveBeenLastCalledWith(
    "/api/v1/devices/-8/snapshot",
    expect.objectContaining({ method: "GET", headers: { Authorization: "Bearer fake.token" } }),
  );
});

// 拒绝已知字段类型与契约不符的数据，保留网关追踪号。
test("拒绝错误的档案主键与快照字段", async () => {
  http
    .mockResolvedValueOnce(success({ total: 1, items: [{ id: "1", modelId: 42 }] }))
    .mockResolvedValueOnce(
      success({ reported: true, connectivity: "online", lastHeartbeatAtMs: "42" }),
    );

  await expect(searchDevices({})).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(getDeviceSnapshot("1")).rejects.toMatchObject({ kind: "invalid", traceId });
});

const resources: CatalogResource[] = ["products", "models", "hardware"];

// 三类目录分别映射四个独立动作，修改名称和状态时各自只发契约字段。
test.each(resources)("%s 查询、新增、编辑和启停使用各自契约", async (resource) => {
  const path = `/api/v1/device-catalog/${resource}`;
  const model = resource === "models" ? { productId: "-7" } : {};
  const added = {
    code: resource === "hardware" ? "00AF" : "code",
    name: "新增",
    enabled: false,
    ...model,
  };
  const edited = { name: "已更新", ...model };
  const result = { id: "-8" };
  const list = {
    total: 1,
    items: [{ ...result, ...added, ...(resource === "models" ? { productEnabled: true } : {}) }],
  };
  http.mockResolvedValueOnce(success(list));
  for (let call = 0; call < 3; call++) http.mockResolvedValueOnce(success(result));

  await expect(getCatalog(resource, {})).resolves.toEqual(list);
  await expect(createCatalogItem(resource, added)).resolves.toEqual(result);
  await expect(updateCatalogItem(resource, "-8", edited)).resolves.toEqual(result);
  await expect(setCatalogItemStatus(resource, "-8", false)).resolves.toEqual(result);

  expect(
    http.mock.calls.map(
      // 按调用顺序核对目录路径、方法与正文。
      ([url, init]) => [url, init?.method, init?.body],
    ),
  ).toEqual([
    [path, "GET", undefined],
    [path, "POST", JSON.stringify(added)],
    [`${path}/-8`, "PUT", JSON.stringify(edited)],
    [`${path}/-8/status`, "PUT", JSON.stringify({ enabled: false })],
  ]);
});

// 型号响应须携带产品当前状态，更新确认只接受同一个目录主键。
test("拒绝缺少产品状态的型号响应和错误的更新确认", async () => {
  http
    .mockResolvedValueOnce(
      success({
        total: 1,
        items: [{ id: "2", code: "code", name: "型号", enabled: true, productId: "-7" }],
      }),
    )
    .mockResolvedValueOnce(success({ id: "2" }));

  await expect(getCatalog("models", {})).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(updateCatalogItem("products", "1", { name: "已更新" })).rejects.toMatchObject({
    kind: "invalid",
    traceId,
  });
});
