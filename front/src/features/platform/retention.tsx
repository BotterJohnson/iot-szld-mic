import { Archive, CalendarRange, Eye, Trash2 } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/jobs";
import { useRead } from "../shared/data";
import {
  Button,
  CheckField,
  Choice,
  Editor,
  Entry,
  Line,
  Loading,
  Notice,
  Page,
} from "../shared/ui";
import "./platform.css";

const kinds: Record<string, string> = { login: "登录日志", operation: "操作日志", job: "任务日志" };

// 预览范围和单批上限共同冻结，过期与未设期限分别核对。
interface Scope {
  kind: string;
  days: number;
  limit: number;
  at: number;
}
// 每次用户确认只处理一个批次。
interface Batch {
  scope: Scope;
  counts: api.RetentionCounts;
  purge: boolean;
}

// 清理不可撤销，确认之前按类别、批次和是否到期逐项核对。
function ConfirmBatch({
  batch,
  done,
  close,
}: {
  batch: Batch;
  done: (n: number) => void;
  close: () => void;
}) {
  const [accepted, confirm] = useState(false);
  const {
    scope: { kind, days, limit },
    counts,
    purge,
  } = batch;
  return (
    <Editor
      title={purge ? "清理已到期记录" : "设置保留期限"}
      danger={purge}
      submit={purge ? "确认清理" : "确认设置"}
      disabled={!accepted}
      onClose={close}
      onSave={
        // 仅对已预览的范围发送一次，不自动清理下一批。
        async () => {
          const input = { kind, limit, confirmed: true };
          const result = purge
            ? await api.purgePlatformLogs(input)
            : await api.applyPlatformRetention({ ...input, days });
          done(result.affected);
        }
      }
    >
      <div className="biz-block">
        <Line label="类别">{kinds[kind]}</Line>
        <Line label="匹配数量">{purge ? counts.expired : counts.unset} 条</Line>
        {!purge && <Line label="保留天数">{days} 天</Line>}
        <Line label="批次上限">{limit} 条</Line>
      </div>
      <Notice tone="warning">
        {purge
          ? "只清理已明确到期的记录，无法通过接口撤销。请核对备份和保留要求。"
          : "仅补齐未设期限的记录。按整个预览范围计算，其中 " +
            counts.wouldExpire +
            " 条可能立即到期。本次不会删除记录。"}
        实际数量以数据库执行结果为准。
      </Notice>
      <CheckField
        label={purge ? "已确认备份和范围，了解删除不可撤销" : "已核对保留要求和批次范围"}
        checked={accepted}
        onChange={
          // 确认框默认关闭，必须由用户主动勾选。
          (e) => confirm(e.target.checked)
        }
      />
    </Editor>
  );
}

// 保留期无业务默认值，只有明确输入类别和天数后才读取影响范围。
export function Retention() {
  const [kind, setKind] = useState("");
  const [days, setDays] = useState("");
  const [limit, setLimit] = useState("");
  const [scope, select] = useState<Scope>();
  const [batch, prepare] = useState<Batch>();
  const [affected, finish] = useState<number>();
  const query = useRead(
    ["platform-retention", scope],
    // 不给预览携带不在契约中的批次上限。
    (signal) => api.previewPlatformRetention({ kind: scope?.kind, days: scope?.days }, signal),
    !!scope,
  );
  const counts = scope ? query.data : undefined;
  return (
    <Page title="日志保留">
      <div className="id-stack">
        <Notice>
          保留期限按日志发生时间或任务结束时间计算。未设置期限的日志不会被清理。每次只处理一批。
        </Notice>
        <form
          className="pf-inline"
          onChange={
            // 包括上限在内的任一输入变化都会撤销旧预览。
            () => {
              select(undefined);
              finish(undefined);
            }
          }
          onSubmit={
            // 主动读取数据库此刻的范围，禁止复用上次提交前的预览。
            (e) => {
              e.preventDefault();
              finish(undefined);
              select({ kind, days: Number(days), limit: Number(limit), at: Date.now() });
            }
          }
        >
          <Choice
            label="日志类别"
            required
            value={kind}
            items={[["", "请选择类别"], ...Object.entries(kinds)]}
            onChange={
              // 切换范围后重新预览。
              (e) => setKind(e.target.value)
            }
          />
          <Entry
            label="保留天数"
            type="number"
            min={1}
            max={36500}
            required
            placeholder="1 至 36500"
            value={days}
            onChange={
              // 由管理员明确指定期限。
              (e) => setDays(e.target.value)
            }
          />
          <Entry
            label="批次上限"
            type="number"
            min={1}
            max={1000}
            required
            placeholder="1 至 1000"
            value={limit}
            onChange={
              // 上限只影响单次处理量。
              (e) => setLimit(e.target.value)
            }
          />
          <Button type="submit" variant="primary" busy={query.isFetching}>
            <Eye />
            预览影响
          </Button>
        </form>
        {affected !== undefined && (
          <Notice tone="success">本批实际处理 {affected} 条。再次处理前请重新预览。</Notice>
        )}
        {scope ? (
          <Loading query={query} />
        ) : (
          <div className="biz-empty">选择类别并填写期限和批次上限后，即可核对影响范围</div>
        )}
        {scope && counts && (
          <>
            <div className="biz-row">
              <div className="id-row">
                <Archive size={17} />
                <h2 className="pf-focus">{kinds[scope.kind]}</h2>
              </div>
              <span className="biz-caption">
                {scope.days} 天 · 单批最多 {scope.limit} 条
              </span>
            </div>
            <div className="pf-metrics">
              <section>
                <span>未设期限</span>
                <strong>{counts.unset}</strong>
                <small>可补齐到期时间</small>
              </section>
              <section>
                <span>设置后即到期</span>
                <strong>{counts.wouldExpire}</strong>
                <small>包含在未设期限的记录中</small>
              </section>
              <section>
                <span>已经到期</span>
                <strong>{counts.expired}</strong>
                <small>仅这些记录可清理</small>
              </section>
            </div>
            <div className="biz-row">
              <Button
                disabled={!counts.unset || query.isFetching}
                onClick={
                  // 设置保留期限不会直接执行清理。
                  () => prepare({ scope, counts, purge: false })
                }
              >
                <CalendarRange />
                设置期限
              </Button>
              <Button
                disabled={!counts.expired || query.isFetching}
                onClick={
                  // 删除已到期数据采用单独确认面板。
                  () => prepare({ scope, counts, purge: true })
                }
              >
                <Trash2 />
                清理已到期记录
              </Button>
            </div>
          </>
        )}
        {batch && (
          <ConfirmBatch
            batch={batch}
            close={
              // 取消或完成后都需重新勾选确认。
              () => prepare(undefined)
            }
            done={
              // 清掉过期计数，防止误用旧范围再次提交。
              (n) => {
                finish(n);
                select(undefined);
              }
            }
          />
        )}
      </div>
    </Page>
  );
}
