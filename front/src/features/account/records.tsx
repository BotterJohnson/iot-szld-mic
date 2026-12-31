import { useQuery } from "@tanstack/react-query";
import { Eye, EyeOff, RefreshCw } from "lucide-react";
import { useState, useSyncExternalStore } from "react";
import { ApiError, accessKey, session } from "@/api/session";
import { usePaneActive } from "@/components/common/workspace-layer";
import { Badge, Button, Table } from "../identity/ui";
import { accountAccess } from "./access";
import { formatTime } from "./labels";
import "./account-work.css";

const results = {
  success: { label: "成功", tone: "success" },
  failure: { label: "失败", tone: "danger" },
  denied: { label: "拒绝", tone: "warning" },
} as const;

// 身份或权限变化时重建列表，重置来源可见性；无权时不触发数据查询。
export default function Records() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { profile } = state;
  const { sources } = accountAccess(profile);
  return <RecordList key={accessKey(profile)} userId={profile.userId} allowed={sources} />;
}

// 普通记录和来源分开查询。主动切换或刷新时先隐藏旧数据，避免发生错误后展示过期网段。
function RecordList({ userId, allowed }: { userId: string; allowed: boolean }) {
  const active = usePaneActive();
  const [sources, setSources] = useState(false);
  const { data, error, isFetching, refetch } = useQuery({
    queryKey: ["login-records", userId, allowed, sources],
    // 切到后台不刷新网段，短时切回保持位置，显式刷新仍使用原权限。
    enabled: active,
    staleTime: 5_000,
    refetchOnMount: "always",
    // 将组件切换对应的取消信号传给 Fetch。
    queryFn: ({ signal }) => session.records(sources, signal),
  });
  const occurrences = new Map<string, number>();
  return (
    <div className="account-work account-records id-page">
      <div className="id-panel">
        <header className="id-page-heading">
          <h1>我的登录记录</h1>
          <div className="id-actions">
            {allowed && (
              <Button
                aria-pressed={sources}
                onClick={
                  // 只有主动操作才调用含来源字段的接口。
                  () => setSources(!sources)
                }
              >
                {sources ? (
                  <>
                    <EyeOff />
                    隐藏来源网段
                  </>
                ) : (
                  <>
                    <Eye />
                    显示来源网段
                  </>
                )}
              </Button>
            )}
            <Button
              aria-label="刷新"
              title="刷新"
              disabled={isFetching}
              onClick={
                // 用户主动刷新，不自动重放任何写入。
                () => void refetch()
              }
            >
              <RefreshCw className={isFetching ? "animate-spin" : ""} />
            </Button>
          </div>
        </header>
        {isFetching ? (
          <p role="status">正在读取登录记录…</p>
        ) : error ? (
          <div role="alert" className="notice">
            {error instanceof ApiError ? error.message : "读取失败，请稍后再试"}
            {error instanceof ApiError && error.traceId && <small>追踪号 {error.traceId}</small>}
          </div>
        ) : (
          <Table
            label="我的登录记录"
            headers={[
              <span key="time">
                登录时间<span className="whitespace-nowrap">（北京时间）</span>
              </span>,
              "结果",
              ...(sources ? ["来源网段"] : []),
            ]}
            empty="暂无登录记录"
          >
            {data?.map(
              // 同秒记录可能重复，只给内容相同的行追加出现次数作为区分。
              (item) => {
                const identity = JSON.stringify(item);
                const occurrence = (occurrences.get(identity) ?? 0) + 1;
                occurrences.set(identity, occurrence);
                const result = results[item.result];
                return (
                  <tr key={`${identity}-${occurrence}`}>
                    <td>{formatTime(item.occurredAt * 1000)}</td>
                    <td>
                      <Badge tone={result.tone}>{result.label}</Badge>
                    </td>
                    {sources && <td>{item.sourceNetwork || "未记录"}</td>}
                  </tr>
                );
              },
            )}
          </Table>
        )}
      </div>
    </div>
  );
}
