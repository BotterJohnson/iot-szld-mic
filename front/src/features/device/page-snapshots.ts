import { type DeviceSnapshot, getDeviceSnapshot } from "@/api/device";
import { ApiError } from "@/api/session";

// 只请求当前页的快照，避免一次翻页同时发出数十个单机查询。
export async function readPageSnapshots(ids: string[], signal: AbortSignal) {
  const snapshots = new Map<string, DeviceSnapshot>();
  let cursor = 0;
  let failed = 0;
  let error: unknown;
  let stopped = false;
  // 共享单调递增游标，等待前领取任务，撤权后停止分发。
  async function worker() {
    while (!stopped && cursor < ids.length) {
      signal.throwIfAborted();
      const id = ids[cursor++];
      if (id === undefined) return;
      try {
        const snapshot = await getDeviceSnapshot(id, signal);
        if (!stopped) snapshots.set(id, snapshot);
      } catch (failure) {
        signal.throwIfAborted();
        failed++;
        error ??= failure;
        if (
          failure instanceof ApiError &&
          (failure.status === 401 || failure.status === 403 || failure.kind === "cancelled")
        ) {
          stopped = true;
          snapshots.clear();
          error = failure;
        }
      }
    }
  }
  await Promise.all([worker(), worker(), worker()]);
  signal.throwIfAborted();
  return { snapshots, failed: stopped ? ids.length : failed, error };
}

// 无记录和未知连接分别显示，绝不依据请求失败或心跳年龄判断离线。
export function connection(snapshot?: DeviceSnapshot) {
  if (!snapshot) return undefined;
  return snapshot.reported ? snapshot.connectivity : "unreported";
}
