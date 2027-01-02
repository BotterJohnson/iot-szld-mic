import { ChevronLeft, ChevronRight, Folder, Plus } from "lucide-react";
import { type ReactNode, useState } from "react";
import * as files from "@/api/business/files";
import * as api from "@/api/business/settings";
import { field, useAccess, useFilter, useRead } from "../shared/data";
import {
  Button,
  CheckField,
  Editor,
  Enabled,
  Entry,
  Field,
  Loading,
  Notice,
  Page,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import "./platform.css";

const resources = {
  dict: {
    title: "数据字典",
    unit: "类型",
    permission: "platform_dict.write",
    effect: "停用类型后，将从可用选项中隐藏所有条目，历史标签仍可查询。",
  },
  config: {
    title: "系统参数",
    unit: "分组",
    permission: "platform_config.write",
    effect: "停用分组后，组内参数将不再作为有效配置返回。",
  },
  files: {
    title: "私有文件",
    unit: "分类",
    permission: "platform_file.category",
    effect: "停用分类将暂停该分类下所有用户的上传和下载，文件记录仍可查阅。",
  },
};
// 分栏页面仅共享目录结构，各自使用对应的查询和写入权限。
type Resource = keyof typeof resources;
// 三类目录均有独立契约，展示字段相同。
export type Group = api.SettingDictType | api.SettingConfigGroup | files.FileCategoryInfo;

// 编辑分类类资源保留业务编码，按定义支持负顺序和显式停用。
function GroupEditor({ kind, item, close }: { kind: Resource; item?: Group; close: () => void }) {
  const { unit, effect } = resources[kind];
  const [enabled, set] = useState(item?.enabled ?? true);
  return (
    <Editor
      title={(item ? "编辑" : "新增") + unit}
      refresh={`platform-${kind}`}
      onClose={close}
      onSave={
        // 完整更新时不提交编码，说明留空表示清除。
        async (data) => {
          const values = {
            name: field(data, "name"),
            description: field(data, "description") || undefined,
            enabled,
            sortOrder: Number(field(data, "sortOrder")),
          };
          const create = { ...values, code: field(data, "code") };
          switch (kind) {
            case "dict":
              return item
                ? api.updateDictType({ ...values, id: item.id })
                : api.createDictType(create);
            case "config":
              return item
                ? api.updateConfigGroup({ ...values, id: item.id })
                : api.createConfigGroup(create);
            case "files":
              return item
                ? files.updateFileCategory({ ...values, id: item.id })
                : files.createFileCategory(create);
          }
        }
      }
    >
      <Entry label={`${unit}名称`} name="name" required maxLength={100} defaultValue={item?.name} />
      <Entry
        label="编码"
        name="code"
        readOnly={!!item}
        required
        maxLength={kind === "files" ? 56 : 64}
        pattern="[a-z](?:[a-z0-9._]|-)*"
        defaultValue={item?.code}
        hint="以小写字母开头，可含数字、点、下划线和连字符。保存后不可修改。"
      />
      <Field label="说明">
        <textarea name="description" maxLength={500} rows={3} defaultValue={item?.description} />
      </Field>
      <Entry
        label="顺序"
        required
        type="number"
        name="sortOrder"
        min={-2147483648}
        max={2147483647}
        defaultValue={item?.sortOrder ?? 0}
      />
      <CheckField
        label={`启用此${unit}`}
        checked={enabled}
        onChange={
          // 在保存前明确提示停用对下级对象的影响。
          (e) => set(e.target.checked)
        }
      />
      {item?.enabled && !enabled && <Notice tone="warning">{effect}</Notice>}
    </Editor>
  );
}

// 目录和明细分页独立，父级筛选变更时重新定位到本页首条。
export function GroupPage({
  kind,
  children,
}: {
  kind: Resource;
  children: (group: Group) => ReactNode;
}) {
  const { permission, title, unit } = resources[kind];
  const { can } = useAccess();
  const write = can(permission);
  const filter = useFilter();
  const [status, set] = useState("");
  const [selected, select] = useState("");
  const [editor, edit] = useState<{ item?: Group }>();
  const params = { ...filter.params, enabled: status ? status === "on" : undefined };
  const query = useRead<{ total: number; items: Group[] }>(
    [`platform-${kind}`, "groups", params],
    // 入口由调用页面固定，查询不借用另一个模块的权限。
    (signal) =>
      kind === "dict"
        ? api.listDictTypes(params, signal)
        : kind === "config"
          ? api.listConfigGroups(params, signal)
          : files.listFileCategories(params, signal),
  );
  const current =
    query.data?.items.find(
      // 只在这一页结果内匹配选中项。
      (row) => row.id === selected,
    ) ?? query.data?.items[0];
  const pages = Math.ceil((query.data?.total ?? 0) / filter.pageSize);
  return (
    <Page
      title={title}
      actions={
        <>
          <Refresh query={query} label={`刷新${unit}`} />
          {write && (
            <Button
              variant="primary"
              onClick={
                // 分类维护和下级写入分别控制。
                () => edit({})
              }
            >
              <Plus />
              新增{unit}
            </Button>
          )}
        </>
      }
    >
      <div className="biz-tools">
        <SearchBar
          label={`${unit}名称或编码`}
          onSearch={
            // 搜索后从匹配结果重新选择。
            (value) => {
              select("");
              filter.search(value);
            }
          }
        />
        <Switcher
          label={`${unit}状态`}
          items={[
            ["", `全部${unit}`],
            ["on", "启用"],
            ["off", "停用"],
          ]}
          value={status}
          onChange={
            // 分页游标和当前目录一起复位。
            (v) => {
              set(v);
              select("");
              filter.reset();
            }
          }
        />
      </div>
      <Loading query={query} empty={query.data?.total === 0 && `没有符合条件的${unit}`} />
      {query.data && query.data.total > 0 && (
        <div className="biz-split">
          <div className="biz-section">
            <div className="biz-rail">
              {query.data.items.map(
                // 目录在窄屏以横向标签保留，主键不受重名影响。
                (row) => (
                  <button
                    key={row.id}
                    type="button"
                    className="biz-option"
                    aria-pressed={current?.id === row.id}
                    onClick={
                      // 切换明细时保留目录搜索与翻页上下文。
                      () => select(row.id)
                    }
                  >
                    <Folder size={16} />
                    <span>
                      <strong>{row.name}</strong>
                      <small>
                        {row.code}
                        {!row.enabled && " · 停用"}
                      </small>
                    </span>
                  </button>
                ),
              )}
            </div>
            {(pages > 1 || filter.page > 1) && (
              <div className="biz-row">
                <Button
                  aria-label={`上一页${unit}`}
                  disabled={filter.page <= 1}
                  onClick={
                    // 分类列表独立向前翻页。
                    () => {
                      select("");
                      filter.setPage(filter.page - 1);
                    }
                  }
                >
                  <ChevronLeft />
                </Button>
                <span className="biz-caption">
                  {filter.page} / {pages}
                </span>
                <Button
                  aria-label={`下一页${unit}`}
                  disabled={filter.page >= pages}
                  onClick={
                    // 翻页后自动定位首条分类。
                    () => {
                      select("");
                      filter.setPage(filter.page + 1);
                    }
                  }
                >
                  <ChevronRight />
                </Button>
              </div>
            )}
          </div>
          {current && (
            <div className="id-stack" key={current.id}>
              <div className="pf-group">
                <div className="biz-row">
                  <div className="id-row">
                    <h2>{current.name}</h2>
                    <Enabled value={current.enabled} />
                  </div>
                  {write && (
                    <Button
                      onClick={
                        // 携带主键和当前值打开编辑面板。
                        () => edit({ item: current })
                      }
                    >
                      编辑{unit}
                    </Button>
                  )}
                </div>
                <p className="biz-caption">
                  {current.code} · 顺序 {current.sortOrder}
                  {current.description && ` · ${current.description}`}
                </p>
              </div>
              {children(current)}
            </div>
          )}
        </div>
      )}
      {editor && write && (
        <GroupEditor
          kind={kind}
          item={editor.item}
          close={
            // 关窗后由当前查询刷新确认新状态。
            () => edit(undefined)
          }
        />
      )}
    </Page>
  );
}
