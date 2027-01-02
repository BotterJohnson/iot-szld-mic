import { ArrowUpRight, Plus } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/legacy";
import { field, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Choice,
  Editor,
  Enabled,
  Entry,
  InputError,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
  Table,
} from "../shared/ui";
import { MediaField, MediaLink } from "./media";
import "./rhythm.css";

const names = { mode: "设备模式", group: "处方分类", rx: "处方" };
// 三种独立资源的查询和修改分别调用对应契约。
type Kind = keyof typeof names;
// 列表共享基础文案，协议值和上级编号通过实际字段区分。
type Row = api.LegacyMode | api.LegacyGroup | api.LegacyRx;

// 按页选择一级分类，保留当前选中的历史分类，避免加载不完整时清掉旧值。
function GroupPicker({
  value,
  onChange,
  editing,
  original,
}: {
  value: string;
  onChange: (value: string) => void;
  editing?: boolean;
  original?: string;
}) {
  const [page, set] = useState(1);
  const query = useRead(
    ["rhythm-legacy", "groups", page],
    // 可在所有分页中依次查找，不用猜测分类主键。
    (signal) => api.listPrescriptionGroups({ page, pageSize: 100 }, signal),
  );
  const rows = query.data?.items ?? [];
  return (
    <div className="biz-section">
      <Choice
        label={editing ? "所属分类" : "筛选分类"}
        name="groupId"
        value={value}
        required={editing}
        onChange={
          // 编号 0 和负数均按原文传回。
          (e) => onChange(e.target.value)
        }
      >
        <option value="">{editing ? "请选择一级分类" : "全部分类"}</option>
        {value &&
          !rows.some(
            // 非本页的已选值仍需保留。
            (g) => g.id === value,
          ) && <option value={value}>分类编号 {value}</option>}
        {rows.map(
          // 新增或换组时只能选择启用的目标。
          (g) => (
            <option key={g.id} value={g.id} disabled={editing && !g.enabled && original !== g.id}>
              {g.name} · {g.code}
              {!g.enabled && "（已停用）"}
            </option>
          ),
        )}
      </Choice>
      {query.error != null && <Loading query={query} />}
      {query.data && query.data.total > 100 && (
        <div className="id-row">
          <Button
            disabled={page <= 1}
            onClick={
              // 切换候选分类，不更改处方查询。
              () => set(page - 1)
            }
          >
            上一组
          </Button>
          <span>
            {page} / {Math.ceil(query.data.total / 100)}
          </span>
          <Button
            disabled={page * 100 >= query.data.total}
            onClick={
              // 按服务端顺序读取下一百项。
              () => set(page + 1)
            }
          >
            下一组
          </Button>
        </div>
      )}
    </div>
  );
}

// 编辑完整资源时保留 false 与 0，分类原始频率可单独清空。
function LibraryEditor({
  kind,
  item,
  group,
  close,
}: {
  kind: Kind;
  item?: Row;
  group: string;
  close: () => void;
}) {
  const oldGroup = item && "groupId" in item ? item.groupId : undefined;
  const [groupId, pick] = useState(oldGroup ?? group);
  const timed = item && "protocolValue" in item ? item : undefined;
  return (
    <Editor
      title={(item ? "编辑" : "新增") + names[kind]}
      onClose={close}
      refresh="rhythm-legacy"
      onSave={
        // 编码只在新增时提交，现有主键仅用于地址，协议单位保持原值。
        async (data) => {
          const code = field(data, "code");
          const base = {
            name: field(data, "name"),
            nameEn: field(data, "nameEn") || undefined,
            icon: field(data, "icon") || undefined,
            animation: field(data, "animation") || undefined,
            color: field(data, "color") || undefined,
            sortOrder: Number(field(data, "sortOrder")),
            enabled: data.has("enabled"),
          };
          const rate = field(data, "rate");
          if (kind === "group") {
            const input = { ...base, rate: rate ? Number(rate) : undefined };
            return item
              ? api.updatePrescriptionGroup({ ...input, id: item.id })
              : api.createPrescriptionGroup({ ...input, code });
          }
          const input = {
            ...base,
            rate: Number(rate),
            durationMinutes: Number(field(data, "minutes")),
            protocolValue: Number(field(data, "protocol")),
          };
          if (kind === "rx") {
            if (!groupId) throw new InputError("请选择所属分类");
            if (
              item &&
              "groupEnabled" in item &&
              !item.groupEnabled &&
              !item.enabled &&
              base.enabled &&
              groupId === item.groupId
            )
              throw new InputError("请先启用所属分类或选择启用的分类");
            return item
              ? api.updateLegacyPrescription({ ...input, id: item.id, groupId })
              : api.createLegacyPrescription({ ...input, code, groupId });
          }
          return item
            ? api.updateLegacyMode({ ...input, id: item.id })
            : api.createLegacyMode({ ...input, code });
        }
      }
    >
      {kind === "rx" && <GroupPicker editing value={groupId} onChange={pick} original={oldGroup} />}
      <div className="id-grid">
        <Entry
          label="编码"
          name="code"
          required
          readOnly={!!item}
          maxLength={64}
          defaultValue={item?.code}
        />
        <Entry label="中文名" name="name" required maxLength={128} defaultValue={item?.name} />
        <Entry label="英文名" name="nameEn" maxLength={160} defaultValue={item?.nameEn} />
        <Entry
          label="顺序"
          name="sortOrder"
          required
          type="number"
          min={-2147483648}
          max={2147483647}
          defaultValue={item?.sortOrder ?? 0}
        />
        {kind !== "group" && (
          <Entry
            label="协议值"
            name="protocol"
            type="number"
            min={0}
            max={2147483647}
            required
            defaultValue={timed?.protocolValue}
          />
        )}
        <Entry
          label="原始频率"
          name="rate"
          type="number"
          min={0}
          max={2147483647}
          required={kind !== "group"}
          defaultValue={item?.rate}
          placeholder={kind === "group" ? "可留空" : undefined}
        />
        {kind !== "group" && (
          <Entry
            label="时长（分钟）"
            name="minutes"
            type="number"
            min={1}
            max={2147483647}
            required
            defaultValue={timed?.durationMinutes}
          />
        )}
        <Entry label="颜色" name="color" maxLength={64} defaultValue={item?.color} />
        <MediaField label="图标" name="icon" initial={item?.icon} />
        <MediaField label="动画" name="animation" initial={item?.animation} />
      </div>
      <CheckField
        name="enabled"
        label={`启用该${names[kind]}`}
        defaultChecked={item?.enabled ?? true}
      />
      {kind === "group" && item && (
        <Notice>停用后，该分类下的处方均不可用。重新启用会保留每条处方原有的启停状态。</Notice>
      )}
    </Editor>
  );
}

// 模式和处方目录单独分页，通过分类跳转时保留真实关联编号。
function Collection({
  kind,
  initial,
  showGroup,
}: {
  kind: Kind;
  initial: string;
  showGroup: (id: string) => void;
}) {
  const { can } = useAccess();
  const [group, pick] = useState(initial);
  const [status, change] = useState("");
  const [editor, edit] = useState<{ item?: Row }>();
  const filter = useFilter();
  const params = { ...filter.params, enabled: status ? status === "on" : undefined };
  const query = useRead<{ total: number; items: Row[] }>(
    ["rhythm-legacy", kind, params, group],
    // 查询使用独立地址，分类筛选只会发送给处方接口。
    (signal) =>
      kind === "mode"
        ? api.listLegacyModes(params, signal)
        : kind === "group"
          ? api.listPrescriptionGroups(params, signal)
          : api.listLegacyPrescriptions({ ...params, groupId: group || undefined }, signal),
  );
  const write = can("rhythm_legacy.write");
  return (
    <div className="id-stack">
      <div className="id-row">
        <SearchBar label="编码、中文名或英文名" onSearch={filter.search} />
        <Switcher
          label="启用状态"
          items={[
            ["", "全部"],
            ["on", "启用"],
            ["off", "停用"],
          ]}
          value={status}
          onChange={
            // 状态切换从第一页重新匹配。
            (v) => {
              change(v);
              filter.setPage(1);
            }
          }
        />
        <Refresh query={query} />
        {write && (
          <Button
            variant="primary"
            onClick={
              // 新处方预选列表当前的分类。
              () => edit({})
            }
          >
            <Plus />
            新增{names[kind]}
          </Button>
        )}
      </div>
      {kind === "rx" && (
        <div className="id-row">
          <GroupPicker
            value={group}
            onChange={
              // 按分类主键筛选而非按展示名称。
              (v) => {
                pick(v);
                filter.setPage(1);
              }
            }
          />
          <p className="biz-caption">处方与所属分类都已启用时可用。</p>
        </div>
      )}
      {query.error != null ? (
        <Loading query={query} />
      ) : (
        <Table
          label={names[kind]}
          headers={[
            "名称与编码",
            "顺序",
            "原始频率",
            ...(kind === "group" ? [] : ["协议值 / 时长"]),
            ...(kind === "rx" ? ["所属分类"] : []),
            "状态",
            "素材",
            ...(write || kind === "group" ? ["操作"] : []),
          ]}
          loading={query.isLoading}
        >
          {query.data?.items.map(
            // 三类记录分别展示自身状态和关联状态，避免误报处方可用。
            (row) => (
              <tr key={row.id}>
                <td>
                  <b>{row.name}</b>
                  <p className="biz-caption">
                    {row.code} · {row.nameEn || row.name}
                  </p>
                </td>
                <td>{row.sortOrder}</td>
                <td>{row.rate ?? "—"}</td>
                {"protocolValue" in row && (
                  <td>
                    {row.protocolValue} / {row.durationMinutes} 分钟
                  </td>
                )}
                {"groupId" in row && (
                  <td>
                    {row.groupId} {!row.groupEnabled && <Badge tone="warning">分类停用</Badge>}
                  </td>
                )}
                <td>
                  <Enabled value={row.enabled} />
                </td>
                <td>
                  <div className="id-row">
                    {row.color && <span>{row.color}</span>}
                    <MediaLink label="图标" id={row.icon} />
                    <MediaLink label="动画" id={row.animation} />
                    {!row.color && !row.icon && !row.animation && "—"}
                  </div>
                </td>
                {(write || kind === "group") && (
                  <td>
                    <div className="id-row">
                      {kind === "group" && (
                        <Button
                          variant="link"
                          onClick={
                            // 这里只改变目录视图，不变更处方归属。
                            () => showGroup(row.id)
                          }
                        >
                          查看处方
                          <ArrowUpRight />
                        </Button>
                      )}
                      {write && (
                        <Button
                          onClick={
                            // 按当前行完整载入表单。
                            () => edit({ item: row })
                          }
                        >
                          编辑
                        </Button>
                      )}
                    </div>
                  </td>
                )}
              </tr>
            ),
          )}
        </Table>
      )}
      {query.data && <Pagination total={query.data.total} {...filter.pagination} />}
      {write && editor && (
        <LibraryEditor
          kind={kind}
          item={editor.item}
          group={group}
          close={
            // 仅关闭编辑器，不重置当前列表。
            () => edit(undefined)
          }
        />
      )}
    </div>
  );
}

// 独立设备模式、处方分类、二级处方和发布版分开维护。
export function Library() {
  const [kind, select] = useState<Kind>("mode");
  const [initial, set] = useState("");
  return (
    <Page
      title="模式与处方"
      actions={
        <Switcher<Kind>
          label="目录类型"
          value={kind}
          items={[
            ["mode", "设备模式"],
            ["group", "一级分类"],
            ["rx", "二级处方"],
          ]}
          onChange={
            // 直接切换类型时不携带旧分类筛选。
            (v) => {
              select(v);
              set("");
            }
          }
        />
      }
    >
      <Collection
        key={kind}
        kind={kind}
        initial={initial}
        showGroup={
          // 从父级跳转时显式限定下级处方的范围。
          (id) => {
            set(id);
            select("rx");
          }
        }
      />
    </Page>
  );
}
