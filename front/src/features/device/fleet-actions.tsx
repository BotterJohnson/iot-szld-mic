import { Download, Filter, Plus, ScanLine, Upload } from "lucide-react";
import { useMemo, useRef, useState } from "react";
import {
  exportFleetDevices,
  type FleetImportData,
  type FleetSearchRequest,
  importFleetDevices,
  listFleetGroups,
} from "@/api/business/fleet";
import { validId } from "@/api/id";
import { useTabGuard } from "@/layouts/tab-guard";
import { terms, useAccess, useRead, useTask } from "../shared/data";
import { download } from "../shared/files";
import {
  ActionError,
  Badge,
  Button,
  CheckField,
  Drawer,
  Editor,
  Field,
  InputError,
  Line,
  Loading,
  Notice,
  Table,
} from "../shared/ui";
import { AssetEditor, ModelField, ScanDevice } from "./asset-editor";
import { fieldKeys, fieldLabels, mergeCsv, parseImport } from "./fleet-tools";

// 生命周期由主列表单独持有，型号和组条件只在用户应用后进入查询。
export type ExtraFilters = Pick<FleetSearchRequest, "modelId" | "groupIds" | "includeChildren">;

// 搜索、跨页导出和实际范围共用同一份授权条件。
interface FleetActionsProps {
  query: FleetSearchRequest;
  onApply: (filter: ExtraFilters) => void;
  local: boolean;
}

// 只对有动作权限的用户显示对应入口。
export function FleetActions({ query, onApply, local }: FleetActionsProps) {
  const { can } = useAccess();
  const [panel, setPanel] = useState("");
  // 收起后丢弃尚未应用的筛选。
  function close() {
    setPanel("");
  }
  return (
    <>
      <Button
        onClick={
          // 输入二维码或扫码枪文本。
          () => setPanel("scan")
        }
      >
        <ScanLine />
        扫码查档
      </Button>
      <Button
        aria-pressed={!!(query.modelId || query.groupIds?.length)}
        onClick={
          // 展示服务端可用的组合条件。
          () => setPanel("filters")
        }
      >
        <Filter />
        筛选{query.modelId || query.groupIds?.length ? " · 已应用" : ""}
      </Button>
      {can("device.export") && (
        <Button
          onClick={
            // 先由服务端计算导出范围。
            () => setPanel("export")
          }
        >
          <Download />
          导出
        </Button>
      )}
      {can("device.import") && (
        <Button
          onClick={
            // 先在本地解析，确认前不发送档案。
            () => setPanel("import")
          }
        >
          <Upload />
          批量导入
        </Button>
      )}
      {can("device.create") && (
        <Button
          variant="primary"
          onClick={
            // 新建设备不依赖当前选中行。
            () => setPanel("create")
          }
        >
          <Plus />
          新建设备
        </Button>
      )}
      {panel === "create" && can("device.create") && <AssetEditor close={close} />}
      {panel === "scan" && <ScanDevice close={close} />}
      {panel === "filters" && (
        <FleetFilters query={query} local={local} onApply={onApply} close={close} />
      )}
      {panel === "import" && can("device.import") && <ImportSheet close={close} />}
      {panel === "export" && can("device.export") && (
        <ExportSheet query={query} local={local} close={close} />
      )}
    </>
  );
}

// 型号和分组以稳定主键筛选，目录不可用时仍支持精确输入。
function FleetFilters({ query, onApply, close }: FleetActionsProps & { close: () => void }) {
  const { can } = useAccess();
  const [model, setModel] = useState(query.modelId ?? "");
  const [ids, setIds] = useState(query.groupIds?.join(", ") ?? "");
  const groups = useRead(["fleet", "groups"], listFleetGroups, can("device_catalog.read"));
  const selected = terms(ids);
  return (
    <Editor
      title="组合筛选"
      submit="应用筛选"
      onClose={close}
      dirty={false}
      onSave={
        // 主键保留零与负数，禁止提交无效条件时回落到全量。
        async (data) => {
          if (
            (model.trim() && !validId(model.trim())) ||
            !selected.every(validId) ||
            selected.length > 200
          )
            throw new InputError("请核对型号及设备组编号，每次最多选择 200 个组");
          onApply({
            modelId: model.trim() || undefined,
            groupIds: selected.length ? selected : undefined,
            includeChildren: selected.length ? data.has("children") : undefined,
          });
        }
      }
    >
      <ModelField value={model} onChange={setModel} />
      <Field label="设备组编号" hint="多个编号用逗号分隔，命中多个组的设备只计一次。">
        <input
          value={ids}
          onChange={
            // 保留用户手动输入的合法文本主键。
            (e) => setIds(e.target.value)
          }
        />
      </Field>
      <Loading query={groups} />
      {!!groups.data?.items.length && (
        <div className="biz-scroll biz-inset">
          {groups.data.items.map(
            // 多选列表与手动输入保持一致。
            (group) => (
              <CheckField
                key={group.id}
                checked={selected.includes(group.id)}
                label={`${group.name} · ${group.code}`}
                onChange={
                  // 单个成员切换不会清空其余候选。
                  (e) => {
                    const next = new Set(selected);
                    if (e.target.checked) next.add(group.id);
                    else next.delete(group.id);
                    setIds([...next].join(", "));
                  }
                }
              />
            ),
          )}
        </div>
      )}
      <CheckField
        name="children"
        label="包含下级分组"
        defaultChecked={query.includeChildren}
        disabled={!selected.length}
      />
    </Editor>
  );
}

const importErrors: Record<string, string> = {
  duplicate_device_no: "通信编号重复",
  duplicate_sn: "SN 重复",
  duplicate_identifier: "标识冲突",
  invalid: "字段无效",
  forbidden: "没有建档权限",
  model_unavailable: "型号不可用",
};

// 导入前展示实际行数与每列内容，结束后保留每行成功主键或失败原因。
function ImportSheet({ close }: { close: () => void }) {
  const [text, setText] = useState("");
  const [result, setResult] = useState<FleetImportData>();
  const [readError, setReadError] = useState("");
  const [reading, setReading] = useState(false);
  const [discard, setDiscard] = useState(false);
  const revision = useRef(0);
  const fileInput = useRef<HTMLInputElement>(null);
  const task = useTask();
  const dirty = !result && (reading || !!text.trim());
  useTabGuard(dirty, task.busy);
  // 粘贴或选文件后关闭窗口与关闭标签使用一致的未提交保护。
  function cancel() {
    if (dirty) setDiscard(true);
    else close();
  }
  const parsed = useMemo(
    // 大表只在原始文本改变后解析一次。
    () => {
      try {
        return { rows: parseImport(text) };
      } catch (e) {
        return { rows: [], error: e instanceof Error ? e.message : "表格内容异常" };
      }
    },
    [text],
  );
  const { rows } = parsed;
  const columns = fieldKeys.filter(
    // 预览所有将写入的字段。
    (key) =>
      rows.some(
        // 保留可选列中的任一非空值。
        (row) => row[key] !== undefined,
      ),
  );
  const ok = result?.rows.filter(
    // 只按已返回的成功主键统计。
    (item) => item.id !== undefined,
  ).length;
  return (
    <Drawer
      title="批量导入"
      busy={task.busy}
      onClose={cancel}
      footer={
        discard ? (
          <>
            <span className="biz-push">放弃未导入的表格？</span>
            <Button
              onClick={
                // 保留当前粘贴的数据和预览。
                () => setDiscard(false)
              }
            >
              继续编辑
            </Button>
            <Button variant="danger" onClick={close}>
              放弃修改
            </Button>
          </>
        ) : (
          <>
            <Button onClick={cancel} disabled={task.busy}>
              {result ? "完成" : "取消"}
            </Button>
            {!result && (
              <Button
                variant="primary"
                busy={task.busy}
                disabled={reading || !rows.length || task.uncertain || !!readError}
                onClick={
                  // 只提交目前预览的记录，超时后禁止自动重发。
                  () =>
                    void task.run(
                      // 网关按原行号处理部分成功。
                      () => importFleetDevices({ rows }),
                      setResult,
                      "devices",
                    )
                }
              >
                确认导入 {rows.length} 行
              </Button>
            )}
          </>
        )
      }
    >
      <div className="biz-wide biz-section">
        {!result ? (
          <fieldset disabled={task.busy || task.uncertain} className="id-stack">
            <div className="biz-row">
              <p>可直接粘贴电子表格，或选择 UTF-8 CSV 文件。</p>
              <Button
                onClick={
                  // 模板使用网关字段对应的中文表头。
                  () =>
                    download(
                      "设备导入模板.csv",
                      new Blob([`\uFEFF${Object.values(fieldLabels).join(",")}\r\n`], {
                        type: "text/csv",
                      }),
                    )
                }
              >
                下载模板
              </Button>
            </div>
            <input
              type="file"
              ref={fileInput}
              aria-label="导入文件"
              className="id-control"
              accept=".csv,.tsv,.txt"
              onChange={
                // 文件仅在本地读取，未确认前不上传。
                async (e) => {
                  const file = e.target.files?.[0];
                  if (!file) return;
                  const ticket = ++revision.current;
                  setReading(false);
                  setDiscard(false);
                  task.clear();
                  setText("");
                  setReadError("");
                  if (file.size > 2 * 1024 * 1024) {
                    setReadError("文件过大，请按每批 200 行拆分");
                    return;
                  }
                  setReading(true);
                  try {
                    const content = await file.text();
                    // 本地文件无法取消读取，只有最后一次选择才可更新当前清单。
                    if (ticket === revision.current) setText(content);
                  } catch {
                    if (ticket === revision.current) setReadError("文件无法读取");
                  } finally {
                    if (ticket === revision.current) setReading(false);
                  }
                }
              }
            />
            {reading && <p role="status">正在本地读取表格…</p>}
            <Field label="粘贴表格" hint="首行是表头，必填通信编号和名称。一次最多 200 行。">
              <textarea
                placeholder="通信编号,名称,SN"
                value={text}
                onChange={
                  // 新的手工输入覆盖文件读取提示。
                  (e) => {
                    revision.current++;
                    if (fileInput.current) fileInput.current.value = "";
                    setReading(false);
                    setDiscard(false);
                    task.clear();
                    setText(e.target.value);
                    setReadError("");
                  }
                }
              />
            </Field>
          </fieldset>
        ) : (
          <Notice tone={ok === rows.length ? "success" : "warning"}>
            导入完成，成功 {ok} 行，失败 {rows.length - (ok ?? 0)} 行
          </Notice>
        )}
        {(readError || parsed.error) && <Notice tone="warning">{readError || parsed.error}</Notice>}
        <ActionError error={task.error} />
        {!!rows.length && (
          <Table
            label="导入明细"
            headers={[
              "行",
              ...columns.map(
                // 使用与模板相同的标签。
                (key) => fieldLabels[key],
              ),
              "结果",
            ]}
          >
            {rows.map(
              // 网关按输入顺序从 1 起编号，重复数据也须独立展示。
              (row, index) => {
                const response = result?.rows[index];
                const line = index + 1;
                return (
                  <tr key={line}>
                    <td>{line}</td>
                    {columns.map(
                      // 预览不自动格式化文本。
                      (key) => (
                        <td key={key}>{row[key] || "—"}</td>
                      ),
                    )}
                    <td>
                      {response?.error ? (
                        <Badge tone="danger">
                          {importErrors[response.error] ?? response.error}
                        </Badge>
                      ) : response?.id ? (
                        <Badge tone="success">已建档 #{response.id}</Badge>
                      ) : result ? (
                        "待核对"
                      ) : (
                        "待导入"
                      )}
                    </td>
                  </tr>
                );
              },
            )}
          </Table>
        )}
      </div>
    </Drawer>
  );
}

// 导出权限与查询权限可以不同，使用导出接口的实际总数，分页变化时停止下载。
function ExportSheet({
  query,
  local,
  close,
}: {
  query: FleetSearchRequest;
  local: boolean;
  close: () => void;
}) {
  const first = useRead(
    ["fleet", "export", query],
    // 首次查询只取总数，不保留其他页的导出内容。
    async (signal) => (await exportFleetDevices({ ...query, page: 1, pageSize: 1 }, signal)).total,
  );
  const count = first.data;
  const task = useTask();
  const [progress, setProgress] = useState(0);
  // 每次最多 100 行，逐页串行获取并检测权限或总数变化。
  async function collect() {
    if (!count) return;
    const pages: string[] = [];
    for (let page = 1; page <= Math.ceil(count / 100); page++) {
      const part = await exportFleetDevices({ ...query, page, pageSize: 100 });
      if (part.total !== count) throw new InputError("记录数已变化，请关闭后重新核对导出范围");
      pages.push(part.csv);
      setProgress(Math.min(page * 100, count));
    }
    let csv: string;
    try {
      csv = mergeCsv(pages);
    } catch {
      throw new InputError("可导出字段已变化，请重新核对权限");
    }
    download("设备档案.csv", new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" }));
  }
  return (
    <Drawer
      title="导出设备档案"
      busy={task.busy}
      onClose={close}
      footer={
        <Button
          variant="primary"
          busy={task.busy}
          disabled={!count}
          onClick={
            // 点击确认前不生成下载。
            () => void task.run(collect, close)
          }
        >
          导出 {count ?? "—"} 条
        </Button>
      }
    >
      <div className="id-stack">
        <Loading query={first} />
        <div className="biz-block">
          <Line label="SN 或编号">{query.keyword || "全部"}</Line>
          <Line label="生命周期">
            {query.status
              ? (
                  { enabled: "已启用", disabled: "已禁用", inactive: "未激活" } as Record<
                    string,
                    string
                  >
                )[query.status]
              : "全部"}
          </Line>
          <Line label="型号">{query.modelId || "不限"}</Line>
          <Line label="分组">
            {query.groupIds?.join("、") || "不限"}
            {query.includeChildren ? "（含下级）" : ""}
          </Line>
          <Line label="可导出范围">{count ?? "—"} 条 · 跨全部页</Line>
        </div>
        <Notice tone={local ? "warning" : "info"}>
          仅导出有权限的字段。连接和使用状态只筛选当前页，不参与导出。跨页读取期间数据可能变化。
        </Notice>
        {task.busy && <progress className="w-full" value={progress} max={count} />}
        <ActionError error={task.error} />
      </div>
    </Drawer>
  );
}
