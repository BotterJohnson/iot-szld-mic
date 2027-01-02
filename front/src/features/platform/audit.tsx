import { Filter, Search } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/observe";
import { field, time, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Choice,
  Drawer,
  Entry,
  Line,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  Table,
} from "../shared/ui";
import { beijingMillis } from "./clock";
import "./platform.css";

// 登录来源和操作摘要互斥，不为未识别用户推测账号。
type EventRow = api.PlatformLoginItem | api.PlatformOperationItem;
const clients: Record<string, string> = { web: "管理端", mini: "小程序" };
const results: Record<string, string> = { success: "成功", failure: "失败", denied: "已拒绝" };

// 来源字段只显示脱敏后的网段，意外返回的完整地址不会出现在界面。
function network(value?: string) {
  if (!value) return "未记录";
  return /^(?:\d{1,3}\.){3}0\/24$/.test(value) || /^[0-9a-f:]+::\/64$/i.test(value)
    ? value
    : "未提供脱敏网段";
}

// 审计结果始终保留文字，用户可按失败与拒绝分别过滤。
function Outcome({ value }: { value: string }) {
  return (
    <Badge tone={value === "success" ? "success" : value === "failure" ? "danger" : "warning"}>
      {results[value] ?? value}
    </Badge>
  );
}

// 详情仅渲染允许展示的业务标识和字段计数，不回显历史差异正文。
function AuditDetail({
  row,
  sources,
  close,
}: {
  row: EventRow;
  sources: boolean;
  close: () => void;
}) {
  return (
    <Drawer title={"action" in row ? "操作详情" : "登录详情"} onClose={close}>
      <div className="id-stack">
        <div className="biz-inset biz-section">
          <div className="biz-row">
            <b>{time(row.occurredAtMs)}</b>
            <Outcome value={row.result} />
          </div>
          <code className="pf-code">{row.requestId || "无可用请求号"}</code>
        </div>
        <div className="biz-block">
          <Line label="入口">{clients[row.client] ?? row.client}</Line>
          <Line label="用户编号">{row.userId ?? "未识别"}</Line>
          {"action" in row ? (
            <>
              <Line label="业务动作">{row.action}</Line>
              <Line label="资源类型">{row.resourceType}</Line>
              <Line label="资源编号">{row.resourceId}</Line>
              <Line label="设备编号">{row.deviceId}</Line>
              <Line label="变更摘要">
                {/^变更字段 \d+ 项$/.test(row.summary) ? row.summary : "暂无字段统计"}
              </Line>
            </>
          ) : (
            sources && <Line label="来源网段">{network(row.sourceNetwork)}</Line>
          )}
          <Line label="日志编号">{row.id}</Line>
          <Line label="保留至">
            {row.expiresAtMs === undefined ? "未设期限" : time(row.expiresAtMs)}
          </Line>
        </div>
      </div>
    </Drawer>
  );
}

// 两种审计共用时间、结果和请求号条件，设备及动作只发送给操作审计。
function Audit({ operations }: { operations: boolean }) {
  const title = operations ? "操作审计" : "登录审计";
  const { can } = useAccess();
  const sources = !operations && can("login_log.view") && can("login_log.source");
  const filter = useFilter();
  const [more, toggle] = useState(false);
  const [criteria, apply] = useState<api.PlatformOperationQuery>({});
  const [warning, warn] = useState("");
  const [selected, select] = useState("");
  const params = { ...criteria, page: filter.page, pageSize: filter.pageSize };
  const query = useRead<{ items: EventRow[]; total: number }>(
    ["platform-audit", operations, params],
    // 行为审计和登录审计在网关独立鉴权。
    (signal) =>
      operations
        ? api.listPlatformOperations(params, signal)
        : api.listPlatformLogins(params, signal),
  );
  const current = query.data?.items.find(
    // 详情从当前查询中选取，过期的搜索结果不再展示。
    (item) => item.id === selected,
  );
  return (
    <Page
      title={title}
      actions={
        <>
          <span className="biz-caption">北京时间</span>
          <Refresh query={query} />
        </>
      }
    >
      <form
        className="id-stack pf-filters"
        onReset={
          // 一次清空原生输入及已应用的筛选。
          () => {
            apply({});
            warn("");
            filter.reset();
            select("");
          }
        }
        onSubmit={
          // 起点包含、终点排除，避免两个连续区间重复统计。
          (e) => {
            e.preventDefault();
            const data = new FormData(e.currentTarget);
            const fromMs = beijingMillis(field(data, "from")),
              untilMs = beijingMillis(field(data, "until"));
            if (fromMs !== undefined && untilMs !== undefined && untilMs <= fromMs) {
              warn("结束时间必须晚于开始时间");
              return;
            }
            warn("");
            select("");
            filter.reset();
            apply({
              requestId: field(data, "requestId") || undefined,
              userId: field(data, "userId") || undefined,
              client: field(data, "client") || undefined,
              result: field(data, "result") || undefined,
              fromMs,
              untilMs,
              ...(operations
                ? {
                    action: field(data, "action") || undefined,
                    deviceId: field(data, "deviceId") || undefined,
                  }
                : {}),
            });
          }
        }
      >
        <div className="pf-inline">
          <Entry
            label="请求号"
            name="requestId"
            maxLength={128}
            placeholder="精确匹配"
            pattern="(?:[a-zA-Z0-9_]|-)+"
          />
          <Choice
            label="入口"
            name="client"
            items={[
              ["", "全部入口"],
              ["web", "管理端"],
              ["mini", "小程序"],
            ]}
          />
          <Choice
            label="结果"
            name="result"
            items={[
              ["", "全部结果"],
              ["success", "成功"],
              ["failure", "失败"],
              ["denied", "已拒绝"],
            ]}
          />
          <Button
            aria-expanded={more}
            onClick={
              // 展开收起只影响布局，保留已输入的值。
              () => toggle(!more)
            }
          >
            <Filter />
            {more ? "收起条件" : "更多条件"}
          </Button>
          <Button variant="primary" type="submit">
            <Search />
            查询
          </Button>
          <Button type="reset" variant="ghost">
            重置
          </Button>
        </div>
        <div hidden={!more}>
          <div className="pf-inline">
            <Entry label="用户编号" name="userId" pattern="-?[0-9]+" maxLength={20} />
            {operations && (
              <>
                <Entry label="设备编号" name="deviceId" pattern="-?[0-9]+" maxLength={20} />
                <Entry
                  label="动作编码"
                  name="action"
                  maxLength={128}
                  pattern="[A-Za-z][A-Za-z0-9_.]*"
                />
              </>
            )}
            <Entry label="开始时间（含）" type="datetime-local" step="1" name="from" />
            <Entry label="结束时间（不含）" type="datetime-local" step="1" name="until" />
          </div>
        </div>
        {warning && <Notice tone="warning">{warning}</Notice>}
        {!more &&
          (criteria.fromMs != null ||
            criteria.untilMs != null ||
            criteria.deviceId ||
            criteria.userId ||
            criteria.action) && (
            <p className="biz-caption">
              已应用更多条件 ·{" "}
              {[
                criteria.userId && `用户 ${criteria.userId}`,
                criteria.deviceId && `设备 ${criteria.deviceId}`,
                criteria.action,
                criteria.fromMs != null && `从 ${time(criteria.fromMs)}`,
                criteria.untilMs != null && `到 ${time(criteria.untilMs)}`,
              ]
                .filter(Boolean)
                .join(" · ")}
            </p>
          )}
      </form>
      {query.error != null ? (
        <Loading query={query} />
      ) : (
        <Table
          label={title}
          loading={query.isLoading}
          headers={[
            "发生时间",
            "入口",
            "用户编号",
            ...(operations ? ["动作", "资源"] : sources ? ["来源网段"] : []),
            "结果",
            "请求号",
          ]}
          empty="没有符合条件的审计记录"
        >
          {query.data?.items.map(
            // 发生时间由服务端给出，按后端时间和主键排序。
            (row) => (
              <tr key={row.id} aria-selected={selected === row.id}>
                <td>{time(row.occurredAtMs)}</td>
                <td>{clients[row.client] ?? row.client}</td>
                <td>{row.userId ?? "未识别"}</td>
                {"action" in row ? (
                  <>
                    <td className="id-code">{row.action || "—"}</td>
                    <td>
                      {row.resourceType} {row.resourceId}
                    </td>
                  </>
                ) : (
                  sources && <td>{network(row.sourceNetwork)}</td>
                )}
                <td>
                  <Outcome value={row.result} />
                </td>
                <td className="id-code">
                  <button
                    type="button"
                    className="pf-link"
                    title="查看审计详情"
                    onClick={
                      // 请求号本身不可用时仍可以按审计行主键查看。
                      () => select(row.id)
                    }
                  >
                    {row.requestId || "查看详情"}
                  </button>
                </td>
              </tr>
            ),
          )}
        </Table>
      )}
      {query.data && <Pagination {...filter.pagination} total={query.data.total} />}
      {current && (
        <AuditDetail
          row={current}
          sources={sources}
          close={
            // 保留列表和所有过滤条件。
            () => select("")
          }
        />
      )}
    </Page>
  );
}

// 全平台登录记录与个人登录记录使用独立权限。
export function LoginAudit() {
  return <Audit operations={false} />;
}
// 操作日志可按设备或动作复核业务变更。
export function Operations() {
  return <Audit operations />;
}
