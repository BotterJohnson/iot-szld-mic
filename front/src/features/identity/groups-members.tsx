import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { validId } from "../../api/id";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabGuard } from "../../layouts/tab-guard";
import { type Group, listMembers, memberChanges, replaceMembers } from "./groups-api";
import { Badge, Button, Drawer, Feedback, Notice, Pagination, SearchInput } from "./ui";
import { listUsers } from "./users-api";

// 只在组面板存活期间保留未提交的完整勾选集合。
interface Props {
  group: Group;
  permissions: string[];
  close: () => void;
  done: (message: string) => void;
}

// 直属成员使用独立快照，只有完整读取后才提供维护操作。
export function Members({ group, permissions, close, done }: Props) {
  const active = usePaneActive();
  const { client, id } = group;
  const editable = permissions.includes("group.members");
  const canSearch = permissions.includes("user.read");
  const [draft, setDraft] = useState<Set<string>>();
  const [review, setReview] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [manual, setManual] = useState("");
  const {
    data,
    error: readError,
    refetch,
  } = useQuery({
    queryKey: ["group-members", client, id],
    enabled: active,
    refetchOnWindowFocus: false,
    // 避免在管理员核对过程中被窗口聚焦刷新替换基线。
    staleTime: Infinity,
    // 关闭面板时撤销读取。
    queryFn: ({ signal }) => listMembers(client, id, signal),
  });
  const selected = draft ?? new Set(data);
  const { added, removed } = memberChanges(data ?? [], selected);
  const changed = added.length + removed.length > 0;
  // 手输待添加的编号也是草稿，搜索条件不参与判断。
  useTabGuard(editable && (changed || !!manual), false);
  // 在完整勾选集合上增删单个编号，切换搜索结果时不覆盖。
  function toggle(userId: string) {
    const next = new Set(selected);
    if (!next.delete(userId)) next.add(userId);
    setDraft(next);
  }
  // 只允许用户在核对变更后明确提交一次。
  async function submit() {
    if (!editable || !data || !review || !changed || busy) return;
    setBusy(true);
    try {
      await replaceMembers(client, id, selected);
      done("直属成员已更新");
    } catch (reason) {
      setError(reason);
      setBusy(false);
    }
  }
  return (
    <Drawer
      title={review ? "核对成员变更" : "直属成员"}
      description={`${client === "web" ? "Web" : "小程序"} · ${group.name}`}
      onClose={close}
      busy={busy}
      footer={
        <>
          <Button
            disabled={busy}
            onClick={
              review
                ? // 返回勾选时保留完整选择。
                  () => setReview(false)
                : close
            }
          >
            {review ? "返回修改" : editable ? "取消" : "关闭"}
          </Button>
          {editable &&
            data &&
            (review ? (
              <Button variant={selected.size ? "primary" : "danger"} busy={busy} onClick={submit}>
                确认保存
              </Button>
            ) : (
              <Button
                variant="primary"
                disabled={!changed}
                onClick={
                  // 只切换预览，确认前不提交。
                  () => setReview(true)
                }
              >
                核对变更
              </Button>
            ))}
        </>
      }
    >
      <div className="id-stack">
        <Feedback error={error} write />
        {readError ? (
          <>
            <Feedback error={readError} />
            <Button
              onClick={
                // 查询失败后由用户手动重新获取全量清单。
                () => void refetch()
              }
            >
              重新读取
            </Button>
          </>
        ) : !data ? (
          <p role="status">正在读取成员…</p>
        ) : review ? (
          <>
            <Notice tone={selected.size ? "info" : "warning"}>
              {selected.size
                ? `保存后将有 ${selected.size} 名直属成员，成员通过组角色获得的权限可能改变。`
                : "保存后将移除全部直属成员。"}
            </Notice>
            <div>
              <strong>新增 {added.length} 人</strong>
              <p className="id-code break-all">{added.join("、") || "无"}</p>
            </div>
            <div>
              <strong>移除 {removed.length} 人</strong>
              <p className="id-code break-all">{removed.join("、") || "无"}</p>
            </div>
          </>
        ) : (
          <>
            <div className="id-row">
              <strong>
                {editable ? "已选" : "直属成员"} {selected.size} 人
              </strong>
              {changed && (
                <Badge tone="info">
                  新增 {added.length} · 移除 {removed.length}
                </Badge>
              )}
            </div>
            {selected.size ? (
              <div className="gr-members">
                {[...selected].map(
                  // 可以移除不在当前搜索页或已停用的原有成员。
                  (userId) =>
                    editable ? (
                      <Button
                        key={userId}
                        aria-label={`移除成员 ${userId}`}
                        onClick={
                          // 移除只影响本地草稿。
                          () => toggle(userId)
                        }
                      >
                        {userId} ×
                      </Button>
                    ) : (
                      <span key={userId} className="id-code">
                        {userId}
                      </span>
                    ),
                )}
              </div>
            ) : (
              <p className="id-muted">暂无成员</p>
            )}
            {editable &&
              (canSearch ? (
                <Candidates group={group} selected={selected} toggle={toggle} />
              ) : (
                <form
                  className="id-row"
                  onSubmit={
                    // 无账号读取权限时只提交已知编号，不发起账号查询。
                    (event) => {
                      event.preventDefault();
                      if (validId(manual) && !selected.has(manual)) {
                        toggle(manual);
                        setManual("");
                      }
                    }
                  }
                >
                  <input
                    className="id-control"
                    placeholder="输入账号 ID"
                    aria-label="账号 ID"
                    value={manual}
                    required
                    aria-invalid={!!manual && !validId(manual)}
                    maxLength={20}
                    onChange={
                      // 保留有符号编号的完整字符串。
                      (event) => setManual(event.target.value)
                    }
                  />
                  <Button type="submit" disabled={!validId(manual) || selected.has(manual)}>
                    添加
                  </Button>
                </form>
              ))}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 搜索结果只提供当前页的可选账号，选中状态由外层完整集合控制。
interface CandidateProps {
  group: Group;
  selected: ReadonlySet<string>;
  toggle: (id: string) => void;
}

// 仅在拥有账号读取与成员编辑权限时挂载。
function Candidates({ group, selected, toggle }: CandidateProps) {
  const active = usePaneActive();
  const [input, setInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [page, setPage] = useState(1);
  const pageSize = 10;
  const { data, error, isFetching } = useQuery({
    queryKey: ["group-candidates", group.client, keyword, page],
    enabled: active,
    refetchOnWindowFocus: false,
    // 快速翻页或重新搜索时撤销旧查询。
    queryFn: ({ signal }) => listUsers({ client: group.client, keyword, page, pageSize }, signal),
  });
  return (
    <>
      <form
        className="id-row"
        onSubmit={
          // 回车发起检索并回到第一页。
          (event) => {
            event.preventDefault();
            setKeyword(input.trim());
            setPage(1);
          }
        }
      >
        <SearchInput
          placeholder="搜索账号或姓名"
          value={input}
          onChange={
            // 清空搜索后恢复未筛选结果。
            (event) => {
              setInput(event.target.value);
              if (!event.target.value) {
                setKeyword("");
                setPage(1);
              }
            }
          }
        />
        <Button type="submit">搜索</Button>
      </form>
      <Feedback error={error} />
      {isFetching ? (
        <p role="status">正在查询账号…</p>
      ) : (
        !error &&
        data && (
          <>
            {data.items.length ? (
              data.items.map(
                // 选择停用账号时仍然标明状态，避免误判。
                (item) => (
                  <label key={item.id} className="id-choice gr-pick">
                    <input
                      type="checkbox"
                      checked={selected.has(item.id)}
                      aria-label={`${item.displayName} ${item.id}`}
                      onChange={
                        // 只改变该账号。
                        () => toggle(item.id)
                      }
                    />
                    <span className="gr-label">
                      {item.displayName}{" "}
                      <span className="id-muted block">
                        {item.username && `${item.username} · `}
                        {item.id}
                      </span>
                    </span>
                    {!item.enabled && <Badge>停用</Badge>}
                  </label>
                ),
              )
            ) : (
              <span className="id-muted">没有匹配的账号</span>
            )}
            <Pagination page={page} pageSize={pageSize} total={data.total} onChange={setPage} />
          </>
        )
      )}
    </>
  );
}
