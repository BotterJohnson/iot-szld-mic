import { Bell, CheckCheck, Mail, MailOpen, Megaphone, Plus, Send } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/notices";
import { time, useAccess, useFilter, useRead, useTask } from "../shared/data";
import {
  Badge,
  Button,
  Choice,
  Editor,
  Entry,
  Feedback,
  Field,
  InputError,
  Line,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import { beijingMillis } from "./clock";
import "./platform.css";
import "./notices.css";

const audiences: Record<string, string> = { web: "管理端", mini: "小程序", all: "全体入口" };

// 按后端生命周期和可见时间区分待生效、有效与过期，不将过期视为撤回。
function phase(item: api.PlatformNotice) {
  if (item.status === "draft") return "草稿";
  if (item.status === "withdrawn") return "已撤回";
  if (item.status !== "published") return "状态待核实";
  if (item.expiresAtMs !== undefined && item.expiresAtMs <= Date.now()) return "已过期";
  if (item.publishedAtMs !== undefined && item.publishedAtMs > Date.now()) return "待生效";
  return "已发布";
}

// 公告和本人收件箱使用同一个纯文本排版，换行保留，不解释任何 HTML。
function Letter({
  title,
  content,
  recipient,
  at,
}: {
  title: string;
  content: string;
  recipient: string;
  at?: number;
}) {
  return (
    <article className="pf-letter">
      <div className="biz-row">
        <span className="id-row">
          <Megaphone size={16} />
          {recipient}
        </span>
        {at !== undefined && <time>{time(at)}</time>}
      </div>
      <h2>{title || "公告标题"}</h2>
      <p>{content || "在这里预览公告正文"}</p>
    </article>
  );
}

// 实时预览仅在本地更新，草稿保存不附带发布时间或发布操作。
function Compose({ item, close }: { item?: api.PlatformNotice; close: () => void }) {
  const [title, name] = useState(item?.title ?? "");
  const [content, type] = useState(item?.content ?? "");
  const [audience, pick] = useState(item?.audience ?? "web");
  return (
    <Editor
      title={item ? "编辑公告" : "新增公告"}
      submit="保存草稿"
      onClose={close}
      refresh="platform-notices"
      disabled={!title.trim() || !content.trim()}
      onSave={
        // 标题按单行处理，正文保留换行与缩进。
        async () => {
          const input = { title: title.trim(), content, audience };
          return item
            ? api.updatePlatformNotice({ ...input, id: item.id })
            : api.createPlatformNotice(input);
        }
      }
    >
      <div className="biz-wide pf-compose">
        <div className="id-stack">
          <Choice
            label="受众"
            items={Object.entries(audiences)}
            value={audience}
            onChange={
              // 预览随受众变化，不触发后端。
              (e) => pick(e.target.value)
            }
          />
          <Entry
            label="标题"
            required
            maxLength={200}
            value={title}
            onChange={
              // 同步预览单行标题。
              (e) => name(e.target.value)
            }
          />
          <Field label="正文" hint={`${content.length} / 8000 字`}>
            <textarea
              value={content}
              rows={10}
              maxLength={8000}
              required
              onChange={
                // 保留文本原貌，禁止插入可执行标记。
                (e) => type(e.target.value)
              }
            />
          </Field>
        </div>
        <div className="biz-section">
          <span className="biz-overline">实时预览</span>
          <Letter title={title} content={content} recipient={audiences[audience] ?? audience} />
        </div>
      </div>
    </Editor>
  );
}

// 状态改动只允许对打开时选中的公告执行，使用北京时间指定生效区间。
function Delivery({ item, close }: { item: api.PlatformNotice; close: () => void }) {
  const releasing = item.status === "draft";
  const [start, setStart] = useState("");
  const [end, setEnd] = useState("");
  const publishedAtMs = beijingMillis(start),
    expiresAtMs = beijingMillis(end);
  const invalid =
    expiresAtMs !== undefined && expiresAtMs <= Math.max(Date.now(), publishedAtMs ?? 0);
  return (
    <Editor
      title={releasing ? "发布公告" : "撤回公告"}
      submit={releasing ? "确认发布" : "确认撤回"}
      danger={!releasing}
      disabled={invalid}
      onClose={close}
      refresh={["platform-notices", "platform-inbox"]}
      onSave={
        // 预约与长期发布对应同一契约，空日期不转换为零。
        async () => {
          if (!releasing) return api.withdrawPlatformNotice({ id: item.id });
          if (expiresAtMs !== undefined && expiresAtMs <= Math.max(Date.now(), publishedAtMs ?? 0))
            throw new InputError("截止时间必须晚于当前时间和生效时间");
          return api.publishPlatformNotice({ id: item.id, publishedAtMs, expiresAtMs });
        }
      }
    >
      <div className="biz-block">
        <Line label="公告">{item.title}</Line>
        <Line label="受众">{audiences[item.audience]}</Line>
      </div>
      {releasing ? (
        <>
          <Notice>
            时间按北京时间填写。生效时间留空表示立即发布，截止时间留空表示长期有效。发布后不能再编辑正文。
          </Notice>
          <Entry
            label="生效时间"
            type="datetime-local"
            value={start}
            onChange={
              // 预约生效时刻进入确认摘要。
              (e) => setStart(e.target.value)
            }
          />
          <Entry
            label="截止时间"
            type="datetime-local"
            value={end}
            onChange={
              // 截止时间不包含在公告可见区间。
              (e) => setEnd(e.target.value)
            }
          />
          {invalid ? (
            <Notice tone="warning">截止时间必须晚于当前时间和生效时间</Notice>
          ) : (
            <p className="biz-caption">
              {publishedAtMs ? time(publishedAtMs) : "即刻生效"} 至{" "}
              {expiresAtMs ? time(expiresAtMs) : "长期有效"}
            </p>
          )}
        </>
      ) : (
        <Notice tone="warning">
          撤回后，用户将无法再从消息中心查看这条公告。已有的 {item.readCount} 条阅读记录将保留。
        </Notice>
      )}
    </Editor>
  );
}

// 公告工具栏分别检查草稿维护和发布权限，撤回不删除阅读记录。
export function Notices() {
  const { can } = useAccess();
  const filter = useFilter();
  const [audience, pick] = useState("");
  const [status, set] = useState("");
  const [selected, select] = useState("");
  const [editor, edit] = useState<{ item?: api.PlatformNotice }>();
  const [delivery, change] = useState<api.PlatformNotice>();
  const params = { ...filter.params, audience: audience || undefined, status: status || undefined };
  const query = useRead(
    ["platform-notices", params],
    // 入口和状态按严格值匹配，关键字只匹配标题。
    (signal) => api.listPlatformNotices(params, signal),
  );
  const item =
    query.data?.items.find(
      // 当前公告在新筛选下不可见时使用结果首条。
      (row) => row.id === selected,
    ) ?? query.data?.items[0];
  const write = can("platform_notice.write"),
    publish = can("platform_notice.publish");
  return (
    <Page
      title="公告管理"
      actions={
        <>
          <Refresh query={query} />
          {write && (
            <Button
              variant="primary"
              onClick={
                // 从空白草稿开始。
                () => edit({})
              }
            >
              <Plus />
              新增公告
            </Button>
          )}
        </>
      }
    >
      <div className="biz-tools">
        <SearchBar label="搜索标题" maxLength={200} onSearch={filter.search} />
        <select
          className="id-control"
          aria-label="筛选受众"
          value={audience}
          onChange={
            // 全体入口的公告与不限受众为不同条件。
            (e) => {
              pick(e.target.value);
              filter.reset();
            }
          }
        >
          <option value="">不限受众</option>
          {Object.entries(audiences).map(
            // 受众显示中文，查询发送固定编码。
            ([key, label]) => (
              <option key={key} value={key}>
                {label}
              </option>
            ),
          )}
        </select>
        <Switcher
          label="公告状态"
          items={[
            ["", "全部"],
            ["draft", "草稿"],
            ["published", "已发布"],
            ["withdrawn", "已撤回"],
          ]}
          value={status}
          onChange={
            // 预约和过期都在服务端已发布集合中。
            (v) => {
              set(v);
              filter.reset();
            }
          }
        />
      </div>
      <Loading query={query} empty={query.data?.total === 0 && "暂无匹配公告"} />
      {item && (
        <div className="biz-split pf-mailbox">
          <div className="biz-rail">
            {query.data?.items.map(
              // 公告标题与生命周期状态同时展示。
              (row) => (
                <button
                  type="button"
                  key={row.id}
                  className="biz-option"
                  aria-pressed={item.id === row.id}
                  onClick={
                    // 选择时展示查询快照，不触发阅读登记。
                    () => select(row.id)
                  }
                >
                  <span>
                    <strong>{row.title}</strong>
                    <small>
                      {audiences[row.audience]} · {phase(row)}
                    </small>
                  </span>
                </button>
              ),
            )}
          </div>
          <div className="id-stack">
            <div className="biz-row">
              <div className="id-row">
                <Badge tone={phase(item) === "已发布" ? "success" : "neutral"}>{phase(item)}</Badge>
                <span className="biz-caption">{item.readCount} 条阅读记录</span>
              </div>
              <div className="id-row">
                {write && item.status === "draft" && (
                  <Button
                    onClick={
                      // 只修改草稿，发布不隐含写权限。
                      () => edit({ item })
                    }
                  >
                    编辑公告
                  </Button>
                )}
                {publish && item.status !== "withdrawn" && (
                  <Button
                    variant={item.status === "draft" ? "primary" : "default"}
                    onClick={
                      // 展示即将影响的受众和时间窗口。
                      () => change(item)
                    }
                  >
                    <Send />
                    {item.status === "draft" ? "发布公告" : "撤回公告"}
                  </Button>
                )}
              </div>
            </div>
            <Letter
              title={item.title}
              content={item.content}
              recipient={audiences[item.audience] ?? item.audience}
              at={item.publishedAtMs}
            />
            {item.status !== "draft" && (
              <p className="biz-caption">
                截止时间 · {item.expiresAtMs === undefined ? "未指定" : time(item.expiresAtMs)}
              </p>
            )}
          </div>
        </div>
      )}
      {query.data && <Pagination {...filter.pagination} total={query.data.total} />}
      {editor && write && (
        <Compose
          item={editor.item}
          close={
            // 退出草稿编辑后回到列表。
            () => edit(undefined)
          }
        />
      )}
      {delivery && publish && (
        <Delivery
          item={delivery}
          close={
            // 提交结果以重新查询的公告状态为准。
            () => change(undefined)
          }
        />
      )}
    </Page>
  );
}

// 本人收件箱只读查询与登记已读分开，选中消息或切换筛选都没有写入副作用。
export function InboxPage() {
  const { can } = useAccess();
  const [view, switchView] = useState("all");
  const [selected, select] = useState("");
  const filter = useFilter();
  const action = useTask();
  const params = {
    unreadOnly: view === "unread" ? true : undefined,
    page: filter.page,
    pageSize: filter.pageSize,
  };
  const query = useRead(
    ["platform-inbox", params],
    // 用户和入口都由登录会话决定。
    (signal) => api.listPlatformInbox(params, signal),
  );
  const item =
    query.data?.items.find(
      // 在未读筛选下，登记后自动聚焦新的首条。
      (row) => row.id === selected,
    ) ?? query.data?.items[0];
  return (
    <Page
      title="消息中心"
      actions={
        <>
          <Badge tone="info">
            <Bell size={14} />
            {query.data ? `${query.data.unread} 条未读` : "未读数待查询"}
          </Badge>
          <Refresh query={query} />
        </>
      }
    >
      <div className="biz-tools">
        <Switcher
          value={view}
          label="消息范围"
          items={[
            ["all", "全部消息"],
            ["unread", "只看未读"],
          ]}
          onChange={
            // 只筛选，不自动标记阅读。
            (value) => {
              switchView(value);
              filter.reset();
              select("");
              action.clear();
            }
          }
        />
      </div>
      <Feedback error={action.error} write />
      <Loading
        query={query}
        empty={query.data?.total === 0 && (view === "unread" ? "没有未读消息" : "暂无消息")}
      />
      {item && (
        <div className="biz-split pf-mailbox">
          <div className="biz-rail">
            {query.data?.items.map(
              // 已读标记根据真实首次阅读时间判断。
              (row) => (
                <button
                  className="biz-option"
                  type="button"
                  key={row.id}
                  aria-pressed={item.id === row.id}
                  onClick={
                    // 选中后展示正文，不写入用户状态。
                    () => select(row.id)
                  }
                >
                  {row.readAtMs === undefined ? <Mail size={16} /> : <MailOpen size={16} />}
                  <span>
                    <strong>{row.title}</strong>
                    <small>
                      {row.readAtMs === undefined ? "未读" : "已读"} · {time(row.publishedAtMs)}
                    </small>
                  </span>
                </button>
              ),
            )}
          </div>
          <div className="id-stack">
            <div className="biz-row">
              {item.readAtMs !== undefined ? (
                <Badge tone="success">首次阅读 · {time(item.readAtMs)}</Badge>
              ) : (
                <Badge tone="info">未读</Badge>
              )}
              {item.readAtMs === undefined && can("platform_inbox.mark") && (
                <Button
                  busy={action.busy}
                  disabled={action.uncertain}
                  onClick={
                    // 仅明确点击后登记一次，刷新所有已读和未读列表。
                    () =>
                      void action.run(
                        // 不允许指定其他登录用户或入口。
                        () => api.markPlatformNoticeRead({ id: item.id }),
                        // 末页最后一条移除后回到上一页。
                        () => {
                          if (
                            view === "unread" &&
                            query.data?.items.length === 1 &&
                            filter.page > 1
                          )
                            filter.setPage(filter.page - 1);
                        },
                        ["platform-inbox", "platform-notices"],
                      )
                  }
                >
                  <CheckCheck />
                  标为已读
                </Button>
              )}
            </div>
            <Letter
              title={item.title}
              content={item.content}
              recipient="系统公告"
              at={item.publishedAtMs}
            />
            {item.expiresAtMs !== undefined && (
              <p className="biz-caption">截止时间 · {time(item.expiresAtMs)}</p>
            )}
          </div>
        </div>
      )}
      {query.data && (
        <Pagination {...filter.pagination} total={query.data.total} disabled={action.busy} />
      )}
    </Page>
  );
}
