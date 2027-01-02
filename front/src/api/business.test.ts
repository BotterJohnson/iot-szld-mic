import { readFileSync } from "node:fs";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { listLocationTasks } from "./business/location";
import { listDeviceCommands } from "./business/ops";
import { session } from "./session";

const modules = import.meta.glob<Record<string, unknown>>("./business/*.ts", { eager: true });
const http = vi.fn<typeof fetch>();
const traceId = "e80c6807cd98dad7a1ac7de84ba7cbc4";

// 请求通过真实会话层，只有网关返回使用隔离数据。
function success(data: unknown) {
  return Response.json({ code: 0, message: "OK", data, traceId });
}

// 使用虚构身份，确保所有契约都携带当前内存令牌。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      success({
        profile: {
          userId: "42",
          username: "test",
          displayName: "",
          roles: [],
          permissions: [],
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

// 还原浏览器时钟和网络接口。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 按网关定义独立枚举路由，防止漏接接口或把 JSON 字段送进查询参数。
const contracts = [
  "device/fleet",
  "device/ops",
  "device/location",
  "device/ota",
  "rhythm/drafts",
  "rhythm/releases",
  "rhythm/legacy",
  "rhythm/media",
  "rhythm/execute",
  "platform/settings",
  "platform/files",
  "platform/jobs",
  "platform/observe",
  "platform/notices",
];
for (const file of contracts) {
  const source = readFileSync(`../iot-mic/api/desc/${file}.api`, "utf8");
  for (const [, handler, method, path, requestType] of source.matchAll(
    /@handler (\w+)\s+(get|post|put|delete) (\S+) (?:\((\w+)\) )?returns /g,
  )) {
    if (
      !handler ||
      !method ||
      !path ||
      handler === "SearchFleetDevices" ||
      handler === "GetDeviceSnapshot"
    )
      continue;
    const name = handler.charAt(0).toLowerCase() + handler.slice(1);
    // 逐动作检查真实生成的 URL、HTTP 方法、鉴权、字段边界和异常响应。
    test(`${file} · ${handler}`, async () => {
      const call = modules[`./business/${file.split("/")[1]}.ts`]?.[name];
      expect(call).toBeTypeOf("function");
      if (typeof call !== "function") return;
      const input: Record<string, unknown> = {};
      const query = new URLSearchParams();
      const body: Record<string, unknown> = {};
      let expected = path;
      const shape = requestType ? source.split(`type ${requestType} {`)[1]?.split("}")[0] : "";
      for (const [, kind, where, key] of shape?.matchAll(/(\S+) `(path|json|form):"([^",]+)/g) ??
        []) {
        if (!key || !kind) continue;
        const type = kind.replace("*", "");
        const value =
          where === "path"
            ? key === "ticket"
              ? "abc-DEF_123"
              : "-8"
            : type === "string"
              ? "0001&a"
              : type === "bool"
                ? false
                : type.startsWith("int")
                  ? 0
                  : type.startsWith("[]")
                    ? []
                    : {};
        input[key] = value;
        if (where === "path") expected = expected.replace(`:${key}`, String(value));
        else if (where === "form") query.set(key, String(value));
        else body[key] = value;
      }
      http.mockResolvedValueOnce(success(null));
      // 无业务参数的列表仅接受可选取消信号。
      await expect(
        requestType ? call({ ...input, notInContract: "private" }) : call(),
      ).rejects.toMatchObject({
        kind: "invalid",
        traceId,
      });
      expect(http).toHaveBeenCalledTimes(1);
      const [url, options] = http.mock.calls[0] ?? [];
      expect(String(url).split("?")[0]).toBe(expected);
      expect(Object.fromEntries(new URL(String(url), "http://localhost").searchParams)).toEqual(
        Object.fromEntries(query),
      );
      expect(options?.method).toBe(method.toUpperCase());
      expect(options?.headers).toMatchObject({ Authorization: "Bearer fake.token" });
      expect(options?.body ? JSON.parse(String(options.body)) : undefined).toEqual(
        method === "post" || method === "put" ? body : undefined,
      );
    });
  }
}

// 查询某台设备的定位任务时，混入其他设备或其他请求的记录会使整个列表无效。
test("按设备和原请求号同时校验任务归属", async () => {
  const filter = { id: "0", requestId: "ref-01" };
  const task = {
    id: "4",
    deviceId: "0",
    requestId: "ref-01",
    source: "manual",
    scheduledAt: 1799999999,
    status: "success",
    reason: "",
  };
  for (const other of [
    { ...task, deviceId: "-1" },
    { ...task, requestId: "ref-02" },
  ]) {
    http.mockResolvedValueOnce(success({ total: 2, items: [task, other] }));
    await expect(listLocationTasks(filter)).rejects.toMatchObject({ kind: "invalid", traceId });
  }
  http.mockResolvedValueOnce(success({ total: 1, items: [task] }));
  await expect(listLocationTasks(filter)).resolves.toEqual({ total: 1, items: [task] });
});

// 确认应答需要精确匹配回查编号，未指定请求号的普通记录页仍可列出多条。
test("指令回查拒绝非目标流水", async () => {
  const log = {
    id: "2",
    requestId: "trace-2",
    command: "start",
    status: "ack",
    createdAtMs: 1799999999000,
  };
  http.mockResolvedValueOnce(success({ total: 1, items: [log] }));
  await expect(listDeviceCommands({ id: "-8", requestId: "trace-1" })).rejects.toMatchObject({
    kind: "invalid",
    traceId,
  });
  http.mockResolvedValueOnce(success({ total: 1, items: [log] }));
  await expect(listDeviceCommands({ id: "-8" })).resolves.toMatchObject({ items: [log] });
});
