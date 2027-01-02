import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState, useSyncExternalStore } from "react";
import { ApiError, accessKey, session } from "@/api/session";
import { usePaneActive } from "@/components/common/workspace-layer";
import { useTabGuard } from "@/layouts/tab-guard";
import { formatTime } from "../account/labels";

// 动作授权直接取当前会话，菜单可见性由路由另行检查。
export function useAccess() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, session.getSnapshot);
  const profile = state.status === "authenticated" ? state.profile : undefined;
  // 精确匹配授权码，不以角色名或相近动作推断权限。
  function can(action: string) {
    return profile?.permissions.includes(action) === true;
  }
  return { can, scope: profile ? accessKey(profile) : "" };
}

// 等当前提交阶段结束，同步卸载的查询不出网，进行中的查询仍由网关信号取消。
export async function beforeRead(signal: AbortSignal) {
  await Promise.resolve();
  signal.throwIfAborted();
}

// 读取按权限、资源和完整条件隔离，页面隐藏时暂停轮询，错误时不继续展示旧权限数据。
export function useRead<T>(
  key: readonly unknown[],
  load: (signal: AbortSignal) => Promise<T>,
  enabled = true,
  interval?: number,
) {
  const active = usePaneActive();
  const { scope } = useAccess();
  const query = useQuery({
    queryKey: [...key, scope],
    enabled: !!scope && active && enabled,
    retry: false,
    refetchInterval: active && enabled && interval ? interval : false,
    // 只为仍在观察的页面发送请求。
    queryFn: async ({ signal }) => {
      await beforeRead(signal);
      return load(signal);
    },
  });
  return { ...query, data: query.isError ? undefined : query.data };
}

// 仅在网关明确拒绝请求时允许用户修正，冲突、超时和未知响应需保留请求号回查。
export function rejectedBeforeDispatch(error: unknown) {
  return (
    error instanceof ApiError &&
    error.kind === "http" &&
    [400, 401, 403, 404, 429].includes(error.status)
  );
}

// 只提交一次，组件卸载不重放写入，异常留在原表单供核查。
export function useTask() {
  const client = useQueryClient();
  const lock = useRef(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  useTabGuard(false, busy);
  // 同步锁拦截同一帧的连击，只有成功才通知页面并刷新相关查询。
  async function run<T>(
    work: () => Promise<T>,
    done?: (value: T) => void,
    refresh?: string | string[],
  ) {
    if (lock.current) return;
    lock.current = true;
    setBusy(true);
    setError(undefined);
    try {
      const value = await work();
      if (refresh)
        for (const key of typeof refresh === "string" ? [refresh] : refresh)
          void client.invalidateQueries({ queryKey: [key] });
      done?.(value);
    } catch (failure) {
      setError(failure);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  }
  // 输入变化后允许清除旧提示，不会触发重试。
  function clear() {
    setError(undefined);
  }
  const uncertain =
    !!error &&
    (!(error instanceof ApiError) ||
      error.status >= 500 ||
      ["network", "timeout", "invalid"].includes(error.kind));
  return { busy, error, run, clear, uncertain };
}

// 分页只使用已提交的检索词，避免输入中发出请求。
export function useFilter(size = 20) {
  const [page, setPage] = useState(1);
  const [pageSize, setSize] = useState(size);
  const [keyword, setKeyword] = useState("");
  // 换条件或页容量后回到首屏。
  function reset() {
    setPage(1);
  }
  // 搜索关键词只保留在当前标签的内存中。
  function search(value: string) {
    setKeyword(value.trim());
    reset();
  }
  // 切换每页条数后从新起点取数。
  function resize(value: number) {
    setSize(value);
    reset();
  }
  return {
    page,
    pageSize,
    keyword,
    search,
    reset,
    setPage,
    params: { keyword: keyword || undefined, page, pageSize },
    pagination: { page, pageSize, onChange: setPage, onPageSizeChange: resize },
  };
}

// 仅在读取普通文本值时去掉首尾空白。
export function field(data: FormData, key: string) {
  return String(data.get(key) ?? "").trim();
}
// 管理端按北京时间展示毫秒时间，缺失时间不推测。
export function time(ms?: number) {
  return ms == null ? "—" : formatTime(ms);
}
// 设备生命周期、定位、固件等接口使用 Unix 秒。
export function seconds(at?: number) {
  return time(at === undefined ? undefined : at * 1000);
}
// 时长按证据精度展示，短于一秒的间隔保留毫秒。
export function duration(ms: number) {
  if (ms < 1000) return `${ms} 毫秒`;
  const s = Math.floor(ms / 1000),
    m = Math.floor(s / 60),
    h = Math.floor(m / 60);
  return [h ? `${h} 小时` : "", m % 60 ? `${m % 60} 分` : "", s % 60 ? `${s % 60} 秒` : ""]
    .filter(Boolean)
    .join(" ");
}
// 只拆分明确的编号或编码列表，保持顺序和文本精度。
export function terms(raw: string) {
  return [
    ...new Set(
      raw
        .trim()
        .split(/[\s,，、]+/)
        .filter(Boolean),
    ),
  ];
}
