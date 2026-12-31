import { expect, test, vi } from "vitest";
import { getDeviceSnapshot } from "@/api/device";
import { ApiError } from "@/api/session";
import { connection, readPageSnapshots } from "./page-snapshots";

// 只替代单机查询，不访问开发网关。
vi.mock("@/api/device", () => ({ getDeviceSnapshot: vi.fn() }));

// 未获得字段、缺报和明确离线不能合并统计。
test("区分无结果、未上报、未知和离线", () => {
  expect(connection()).toBeUndefined();
  expect(connection({ reported: false, connectivity: "unknown" })).toBe("unreported");
  expect(connection({ reported: true, connectivity: "unknown" })).toBe("unknown");
  expect(connection({ reported: true, connectivity: "offline" })).toBe("offline");
});

// 请求按有限并发执行，单台读取失败不影响其他设备。
test("当页快照限制并发并单独计入失败", async () => {
  let count = 0,
    max = 0;
  vi.mocked(getDeviceSnapshot).mockImplementation(
    // 异步边界前记录同时在途的请求。
    async (id) => {
      max = Math.max(max, ++count);
      await Promise.resolve();
      count--;
      if (id === "3") throw new Error("失败");
      return { reported: true, connectivity: "online" };
    },
  );
  const result = await readPageSnapshots(["1", "2", "3", "4", "5"], new AbortController().signal);
  expect(max).toBe(3);
  expect(result.failed).toBe(1);
  expect(result.snapshots.size).toBe(4);
  expect(result.snapshots.has("3")).toBe(false);
});

// 撤权后清空本轮已取到的快照，停止领取新任务。
test("撤权停止后续快照查询", async () => {
  const fetch = vi
    .mocked(getDeviceSnapshot)
    .mockReset()
    .mockRejectedValueOnce(new ApiError("http", "已撤权", 403))
    .mockResolvedValue({ reported: true, connectivity: "online" });
  const result = await readPageSnapshots(["1", "2", "3", "4"], new AbortController().signal);
  expect(fetch).toHaveBeenCalledTimes(3);
  expect(result.snapshots.size).toBe(0);
});
