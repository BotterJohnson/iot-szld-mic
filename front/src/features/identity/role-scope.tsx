import { useQuery } from "@tanstack/react-query";
import { useEffect, useState, useSyncExternalStore } from "react";
import { accessKey, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabGuard } from "../../layouts/tab-guard";
import {
  canWrite,
  type DeviceOption,
  type DeviceScope,
  type FieldScope,
  loadScope,
  type Scope,
  ScopeCheckError,
  type ScopeTarget,
  sameScope,
  saveScope,
  scopeRights,
  searchDevices,
} from "./role-scope-api";
import { Badge, Button, Drawer, Feedback, Notice, Pagination, SearchInput } from "./ui";
import "./role-scope-style.css";

const modes = { none: "无设备", selected: "指定设备", all: "全部设备" };
const labels = { read: "只读", write: "读写", hidden: "隐藏" };
const pageSize = 10;

// 地址栏、授权记录和搜索结果均使用原始字符串编号。
interface ScopeProps extends ScopeTarget {
  onClose: () => void;
}

// 权限、账号或角色变化后重建编辑状态，未授权时不请求数据。
export function RoleScope({ onClose, ...target }: ScopeProps) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const rights = scopeRights(target, state.profile.permissions);
  if (!rights.read)
    return (
      <Drawer title="角色授权" onClose={onClose}>
        <Notice tone="warning">没有查看此授权的权限。</Notice>
      </Drawer>
    );
  return (
    <ScopeDialog
      key={JSON.stringify([accessKey(state.profile), target])}
      target={target}
      rights={rights}
      onClose={onClose}
    />
  );
}

// 完整回填后才能编辑。核对期间锁住草稿，写失败必须先回查实际关系。
function ScopeDialog({
  target,
  rights,
  onClose,
}: {
  target: ScopeTarget;
  rights: ReturnType<typeof scopeRights>;
  onClose: () => void;
}) {
  const [revision, setRevision] = useState(0);
  const active = usePaneActive();
  const [changes, setChanges] = useState<Scope>();
  const [review, setReview] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState<unknown>();
  const [saved, setSaved] = useState(false);
  const [discard, setDiscard] = useState(false);
  const { data: initial, error } = useQuery({
    queryKey: ["role-scope", target, revision],
    enabled: active,
    refetchOnWindowFocus: false,
    // 编辑时保持初始快照稳定，提交前主动回查。
    queryFn: ({ signal }) => loadScope(target, signal),
    staleTime: Infinity,
  });
  const draft = changes ?? initial;
  const dirty = !!initial && !!draft && !sameScope(initial, draft);
  useTabGuard(dirty && !saved, false);
  const title = target.kind === "devices" ? "设备范围" : "字段授权";

  // 重新读取服务端结果，不把失败前的草稿再写入。
  function reload() {
    setFailed(undefined);
    setReview(false);
    setChanges(undefined);
    setRevision(revision + 1);
  }

  // 关闭前保留放弃未提交修改的选择。
  function close() {
    if (busy) return;
    if (dirty && !failed && !saved) setDiscard(true);
    else onClose();
  }

  // 保存按钮只在已核对时触发一次，响应不确定时锁住提交。
  async function submit() {
    if (!initial || !draft || !dirty || !rights.update || !review || busy || failed || saved)
      return;
    setBusy(true);
    try {
      await saveScope(target, initial, draft);
      setSaved(true);
    } catch (error) {
      setFailed(error);
      return;
    } finally {
      setBusy(false);
    }
    // 已成功的写入与本人资料复核分开，撤权或复核异常由统一会话处理。
    if (target.client === "web") await session.refresh();
  }

  // 从预览或放弃提示返回，保留选择。
  function edit() {
    setReview(false);
    setDiscard(false);
  }

  // 分离核对与写入按钮，防止连点直接提交。
  function check() {
    setReview(true);
  }

  let footer = <Button onClick={close}>关闭</Button>;
  if (error || failed)
    footer = (
      <>
        <Button onClick={close}>关闭</Button>
        <Button variant="primary" onClick={reload}>
          刷新核对
        </Button>
      </>
    );
  else if (discard)
    footer = (
      <>
        <Button onClick={edit}>继续编辑</Button>
        <Button variant="danger" onClick={onClose}>
          放弃修改
        </Button>
      </>
    );
  else if (initial && rights.update && !saved)
    footer = review ? (
      <>
        <Button variant="primary" onClick={submit} busy={busy}>
          确认保存
        </Button>
        <Button disabled={busy} onClick={edit}>
          返回编辑
        </Button>
      </>
    ) : (
      <>
        <Button onClick={close}>取消</Button>
        <Button variant="primary" onClick={check} disabled={!dirty}>
          核对变更
        </Button>
      </>
    );

  return (
    <Drawer
      title={title}
      description={
        <>
          {target.client === "web" ? "Web 后台" : "小程序"} · 角色 ID{" "}
          <span className="id-code">{target.roleId}</span>
          {!rights.update && " · 仅查看"}
        </>
      }
      onClose={close}
      busy={busy}
      footer={footer}
    >
      <div className="id-stack">
        {error ? (
          <Feedback error={error} />
        ) : failed ? (
          <Feedback error={failed} write={!(failed instanceof ScopeCheckError)} />
        ) : saved ? (
          <Notice tone="success">{title}已保存。</Notice>
        ) : discard ? (
          <Notice tone="warning">修改尚未保存，放弃后将恢复原有授权。</Notice>
        ) : !initial || !draft ? (
          <div role="status">正在读取{title}…</div>
        ) : review ? (
          <ScopeReview initial={initial} draft={draft} />
        ) : draft.kind === "devices" ? (
          <DeviceEditor
            draft={draft}
            all={rights.all}
            onChange={rights.update ? setChanges : undefined}
          />
        ) : (
          <FieldEditor
            draft={draft}
            client={target.client}
            onChange={rights.update ? setChanges : undefined}
          />
        )}
      </div>
    </Drawer>
  );
}

// 搜索只决定候选页。已选页从完整集合取值，允许核对未出现在候选中的设备。
function DevicePicker({
  draft,
  onChange,
}: {
  draft: DeviceScope;
  onChange?: (draft: DeviceScope) => void;
}) {
  const [selected, setSelected] = useState(!onChange);
  const active = usePaneActive();
  const [input, setInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [page, setPage] = useState(1);
  const waiting = input.trim() !== keyword;
  // 连续输入期间暂停搜索，避免迟到响应覆盖当前结果。
  useEffect(() => {
    if (!active || !waiting) return;
    // 输入稳定后再发出一次请求。
    const timer = setTimeout(() => setKeyword(input.trim()), 220);
    // 新输入或关闭面板时撤销待发请求。
    return () => clearTimeout(timer);
  }, [active, input, waiting]);

  const { data, error, refetch, isFetching } = useQuery({
    queryKey: ["role-scope-devices", input.trim(), page],
    enabled: active && !selected && !waiting,
    refetchOnWindowFocus: false,
    // 检索只使用后端允许搜索的字段，翻页时取消旧查询。
    queryFn: ({ signal }) => searchDevices(input.trim(), page, pageSize, signal),
  });

  const ids = selected ? [...draft.ids] : [];
  const total = selected ? ids.length : (data?.total ?? 0);
  const current = selected ? Math.min(page, Math.max(1, Math.ceil(total / pageSize))) : page;
  const loading = !selected && (waiting || isFetching);
  const items: DeviceOption[] = selected
    ? ids.slice((current - 1) * pageSize, current * pageSize).map(
        // 角色接口只下发 ID，不能推测受限的设备标识。
        (id) => ({ id }),
      )
    : loading
      ? []
      : (data?.items ?? []);

  // 在两类列表间切换时从第一页开始。
  function switchList() {
    setSelected(!selected);
    setPage(1);
  }

  // 每次只修改指定设备的选择，跨页清单保留。
  function toggle(id: string) {
    const ids = new Set(draft.ids);
    if (ids.has(id)) ids.delete(id);
    else ids.add(id);
    onChange?.({ ...draft, ids });
  }

  return (
    <div className="id-stack">
      {onChange && (
        <div className="id-tabs">
          <button type="button" aria-pressed={!selected} disabled={!selected} onClick={switchList}>
            可选设备
          </button>
          <button type="button" aria-pressed={selected} disabled={selected} onClick={switchList}>
            已选 {draft.ids.size} 台
          </button>
        </div>
      )}
      {selected ? (
        <p className="id-muted">按设备 ID 列出完整清单，包含当前检索范围外的关联。</p>
      ) : (
        <div className="id-toolbar">
          <SearchInput
            placeholder="搜索通信编号、SN 或名称"
            maxLength={128}
            value={input}
            onChange={
              // 输入变化时立即回到第一页，保留原始检索文本。
              (event) => {
                setInput(event.currentTarget.value);
                setPage(1);
              }
            }
          />
        </div>
      )}
      {!selected && error ? (
        <>
          <Feedback error={error} />
          <Button
            onClick={
              // 重试只重新读取当前候选页。
              () => void refetch()
            }
          >
            重新查询
          </Button>
        </>
      ) : (
        <div className="id-panel scope-list">
          {items.map(
            // 文本字段可全部缺省，主键始终可用于区分选项。
            (device) => {
              const checked = draft.ids.has(device.id);
              const info = (
                <span key={device.id}>
                  <strong>{device.name || device.deviceNo || device.sn || "设备"}</strong>
                  <span className="id-muted id-code">
                    ID {device.id}
                    {device.name && device.deviceNo && ` · 编号 ${device.deviceNo}`}
                    {(device.name || device.deviceNo) && device.sn && ` · SN ${device.sn}`}
                  </span>
                </span>
              );
              return onChange ? (
                <label key={device.id} className="scope-item id-choice" data-checked={checked}>
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={
                      // 整行可点击，键盘空格同样生效。
                      () => toggle(device.id)
                    }
                  />
                  {info}
                </label>
              ) : (
                <div className="scope-item" key={device.id}>
                  {info}
                </div>
              );
            },
          )}
          {!items.length && (
            <div className="id-empty" role="status">
              {loading
                ? "正在查询设备…"
                : selected
                  ? "尚未选择设备"
                  : keyword
                    ? "没有匹配的设备"
                    : "暂无可选设备"}
            </div>
          )}
          {total > pageSize && (
            <Pagination
              page={current}
              total={total}
              pageSize={pageSize}
              onChange={setPage}
              disabled={loading}
            />
          )}
        </div>
      )}
    </div>
  );
}

// 三种设备范围互斥。切换时保留草稿，只有确认保存才清空原清单。
export function DeviceEditor({
  draft,
  all,
  onChange,
}: {
  draft: DeviceScope;
  all: boolean;
  onChange?: (draft: DeviceScope) => void;
}) {
  return (
    <>
      {onChange ? (
        <fieldset className="scope-modes">
          <legend className="sr-only">设备范围</legend>
          {(["none", "selected", "all"] as const).map(
            // 不能授予全部时只允许查看已有状态或缩小范围。
            (mode) =>
              mode === "all" && !all && draft.mode !== "all" ? null : (
                <label key={mode} className="id-choice" data-checked={draft.mode === mode}>
                  <input
                    type="radio"
                    name="device-scope"
                    value={mode}
                    checked={mode === draft.mode}
                    disabled={mode === "all" && !all}
                    onChange={
                      // 只改模式，不立即丢弃已选设备。
                      () => onChange({ ...draft, mode })
                    }
                  />
                  {modes[mode]}
                </label>
              ),
          )}
        </fieldset>
      ) : (
        <div>
          <Badge>{modes[draft.mode]}</Badge>
        </div>
      )}
      {draft.mode === "selected" ? (
        <DevicePicker draft={draft} onChange={onChange} />
      ) : draft.mode === "all" ? (
        <Notice tone="warning">此角色的设备动作将适用于全部设备。</Notice>
      ) : (
        <Notice tone="neutral">此角色无设备可用，普通系统操作不受影响。</Notice>
      )}
    </>
  );
}

// 从全量规则派生筛选视图，隐藏选项直接移除对应的显式授权。
export function FieldEditor({
  draft,
  client,
  onChange,
}: {
  draft: FieldScope;
  client: ScopeTarget["client"];
  onChange?: (draft: FieldScope) => void;
}) {
  const [input, setInput] = useState("");
  const keyword = input.trim().toLowerCase();
  const items = draft.catalog.filter(
    // 目录支持本地名称、编码即时搜索。
    (field) =>
      field.name.toLowerCase().includes(keyword) || field.code.toLowerCase().includes(keyword),
  );
  // 保留筛选范围外的全部规则。
  function update(code: string, value: string) {
    const levels = new Map(draft.levels);
    if (value === "read" || value === "write") levels.set(code, value);
    else if (!value) levels.delete(code);
    onChange?.({ ...draft, levels });
  }
  return (
    <>
      <div className="id-toolbar">
        <SearchInput
          placeholder="搜索字段名称或编码"
          value={input}
          onChange={
            // 仅修改当前筛选，不影响已配置的权限。
            (event) => setInput(event.currentTarget.value)
          }
        />
        <div className="id-actions">
          <Badge tone="info">
            已授权 {draft.levels.size} / {draft.catalog.length}
          </Badge>
        </div>
      </div>
      <div className="id-panel scope-list">
        {items.map(
          // 目录未开放或目标端禁止写入时，保留对历史异常值的可见性。
          (field) => {
            const value = draft.levels.get(field.code);
            const writable = canWrite(client, field);
            return (
              <div className="scope-item" key={field.code}>
                <span>
                  <strong>{field.name}</strong>
                  <span className="id-muted id-code">{field.code}</span>
                </span>
                {onChange ? (
                  <select
                    className="id-control"
                    aria-label={field.name}
                    value={value ?? ""}
                    onChange={
                      // 当前字段的更改立即反映在已授权计数中。
                      (event) => update(field.code, event.currentTarget.value)
                    }
                  >
                    <option value="">隐藏</option>
                    <option value="read">只读</option>
                    {writable ? (
                      <option value="write">读写</option>
                    ) : (
                      value === "write" && (
                        <option disabled value="write">
                          读写（需调整）
                        </option>
                      )
                    )}
                  </select>
                ) : (
                  <Badge tone={value ? "info" : "neutral"}>{labels[value ?? "hidden"]}</Badge>
                )}
              </div>
            );
          },
        )}
        {!items.length && (
          <div role="status" className="id-empty">
            {keyword ? "没有匹配的字段" : "暂无可配置字段"}
          </div>
        )}
      </div>
      <p className="id-muted">未授权的字段默认隐藏。读写权限包含读取权限。</p>
      {draft.legacy.length > 0 && (
        <Notice tone="neutral">
          以下历史规则由服务端保留
          {draft.legacy.map(
            // 旧规则只显示服务端回填的编码和级别。
            (field) => (
              <div key={field.code}>
                {field.code} · {labels[field.accessLevel]}
              </div>
            ),
          )}
        </Notice>
      )}
    </>
  );
}

// 核对阶段展示最终范围与原有范围的差异，包含检索结果以外的移除项。
export function ScopeReview({ initial, draft }: { initial: Scope; draft: Scope }) {
  if (initial.kind === "devices" && draft.kind === "devices") {
    const ids = draft.mode === "selected" ? draft.ids : new Set<string>();
    const added: string[] = [];
    const removed: string[] = [];
    for (const id of ids) if (!initial.ids.has(id)) added.push(id);
    for (const id of initial.ids) if (!ids.has(id)) removed.push(id);
    return (
      <>
        <h3 className="id-title">核对设备范围</h3>
        <div className="id-row">
          <Badge>{modes[initial.mode]}</Badge>→<Badge tone="info">{modes[draft.mode]}</Badge>
        </div>
        {draft.mode === "all" ? (
          <Notice tone="warning">此角色将获得全部设备的访问范围。</Notice>
        ) : ids.size ? (
          <Notice>保存后仅限指定的 {ids.size} 台设备。</Notice>
        ) : (
          <Notice tone="warning">保存后此角色无设备可用。</Notice>
        )}
        {added.length > 0 && (
          <div>
            清单新增 {added.length} 台<div className="id-code id-muted">{added.join("、")}</div>
          </div>
        )}
        {removed.length > 0 && (
          <div>
            清单移除 {removed.length} 台<div className="id-code id-muted">{removed.join("、")}</div>
          </div>
        )}
      </>
    );
  }
  if (initial.kind === "fields" && draft.kind === "fields") {
    return (
      <>
        <h3 className="id-title">核对字段变更</h3>
        {!draft.levels.size && <Notice tone="warning">将清除当前目录内的所有字段授权。</Notice>}
        <div className="id-panel scope-list">
          {draft.catalog.map(
            // 比较完整目录，包含筛选范围外的改动。
            (field) => {
              const before = initial.levels.get(field.code) ?? "hidden";
              const after = draft.levels.get(field.code) ?? "hidden";
              return before === after ? null : (
                <div key={field.code} className="scope-item">
                  <strong>{field.name}</strong>
                  <span>
                    {labels[before]} → {labels[after]}
                  </span>
                </div>
              );
            },
          )}
        </div>
        <p className="id-muted">
          保存后共授权 {draft.levels.size} 个目录字段。未映射的历史规则保持不变。
        </p>
      </>
    );
  }
  return null;
}
