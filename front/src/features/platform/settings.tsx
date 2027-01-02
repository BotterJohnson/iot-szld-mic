import { CheckCheck, Plus, Search } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/settings";
import { field, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Choice,
  Editor,
  Enabled,
  Entry,
  Field,
  InputError,
  Loading,
  Notice,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
  Table,
} from "../shared/ui";
import { type Group, GroupPage } from "./groups";

// 色值只接受六位格式，图标编码按普通文本展示，避免渲染外部资源。
function DictLabel({ item }: { item: api.SettingDictItem }) {
  return (
    <span className="pf-label">
      {item.color && /^#[a-f0-9]{6}$/i.test(item.color) && (
        <i style={{ backgroundColor: item.color }} />
      )}
      {item.label}
    </span>
  );
}

// 字典值和类型仅在新增时提交，停用类型的历史条目不能被重新启用。
function DictEditor({
  group,
  item,
  close,
}: {
  group: Group;
  item?: api.SettingDictItem;
  close: () => void;
}) {
  const [color, change] = useState(item?.color ?? "");
  return (
    <Editor
      title={item ? "编辑条目" : "新增条目"}
      description={group.name}
      refresh="platform-dict"
      onClose={close}
      onSave={
        // 字典值按原始文本处理，去除用户无意输入的首尾空白会改变历史语义，因此直接提示。
        async (data) => {
          const value = field(data, "value");
          if (!item && value !== data.get("value")) throw new InputError("字典值首尾不能有空白");
          const input = {
            label: field(data, "label"),
            color: color || undefined,
            icon: field(data, "icon") || undefined,
            enabled: data.has("enabled"),
            sortOrder: Number(field(data, "sortOrder")),
          };
          return item
            ? api.updateDictItem({ id: item.id, ...input })
            : api.createDictItem({ typeId: group.id, value, ...input });
        }
      }
    >
      <Entry label="标签" name="label" required maxLength={128} defaultValue={item?.label} />
      <Entry
        label="字典值"
        name="value"
        required
        readOnly={!!item}
        maxLength={128}
        defaultValue={item?.value}
      />
      <div className="id-grid">
        <Entry
          label="颜色"
          pattern="#[a-fA-F0-9]{6}"
          maxLength={7}
          value={color}
          placeholder="#2A78F5"
          onChange={
            // 颜色为空表示不指定标签颜色。
            (e) => change(e.target.value)
          }
        />
        <Entry
          label="内置图标编码"
          name="icon"
          defaultValue={item?.icon}
          pattern="[a-z](?:[a-z0-9]|-)*"
          maxLength={64}
        />
      </div>
      <Entry
        label="顺序"
        name="sortOrder"
        type="number"
        required
        min={-2147483648}
        max={2147483647}
        defaultValue={item?.sortOrder ?? 0}
      />
      <CheckField
        label="启用条目"
        name="enabled"
        defaultChecked={item?.enabled ?? true}
        disabled={!group.enabled && !item?.enabled}
      />
    </Editor>
  );
}

// 历史查询需要稳定的类型编码和值，即使已经停用仍可核对过去的显示标签。
function History({ code }: { code: string }) {
  const [value, set] = useState("");
  const query = useRead(
    ["platform-dict", "history", code, value],
    // 历史回显独立读取，不从当前选项中推断。
    (signal) => api.resolveDictHistory({ code, value }, signal),
    !!value,
  );
  const item = query.data;
  return (
    <div className="id-stack">
      <form
        className="pf-inline"
        onSubmit={
          // 只有明确提交后才开始查历史。
          (e) => {
            e.preventDefault();
            const next = field(new FormData(e.currentTarget), "value");
            if (next === value && value) void query.refetch();
            else set(next);
          }
        }
      >
        <Entry
          label="历史值"
          name="value"
          maxLength={128}
          required
          onChange={
            // 编辑时撤下旧回显。
            () => set("")
          }
        />
        <Button type="submit" busy={query.isFetching}>
          <Search />
          查找标签
        </Button>
      </form>
      {value && (
        <>
          <Loading query={query} />
          {item && (
            <div className="biz-block biz-section">
              <div className="biz-row">
                <DictLabel item={item} />
                <span className="pf-code">{item.value}</span>
              </div>
              <div className="id-row">
                <Badge>类型{item.typeEnabled ? "启用" : "停用"}</Badge>
                <Badge>条目{item.enabled ? "启用" : "停用"}</Badge>
                {item.color} {item.icon}
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}

// 管理列表与业务候选项使用不同接口和查询键，避免混入停用条目。
function DictItems({ group }: { group: Group }) {
  const { can } = useAccess();
  const [view, switchView] = useState("list");
  const [state, change] = useState("");
  const [editor, edit] = useState<{ item?: api.SettingDictItem }>();
  const filter = useFilter();
  const options = view === "options";
  const write = can("platform_dict.write") && view === "list";
  const query = useRead(
    ["platform-dict", view, group.id, group.code, state, filter.params],
    // 可选项按稳定编码，有效条目列表采用类型主键。
    (signal) =>
      options
        ? api.listDictOptions(
            { code: group.code, page: filter.page, pageSize: filter.pageSize },
            signal,
          )
        : api.listDictItems(
            { typeId: group.id, ...filter.params, enabled: state ? state === "on" : undefined },
            signal,
          ),
    view !== "history",
  );
  return (
    <>
      <div className="biz-row">
        <Switcher
          label="字典视图"
          items={[
            ["list", "管理条目"],
            ["options", "可用选项"],
            ["history", "历史回显"],
          ]}
          value={view}
          onChange={
            // 视图切换清空不适用的筛选条件。
            (v) => {
              if (v !== view) {
                filter.search("");
                change("");
                switchView(v);
              }
            }
          }
        />
        {write && group.enabled && (
          <Button
            onClick={
              // 新条目绑定当前类型。
              () => edit({})
            }
          >
            <Plus />
            新增条目
          </Button>
        )}
      </div>
      {view === "history" ? (
        <History code={group.code} />
      ) : (
        <>
          {!options && (
            <div className="id-row">
              <SearchBar label="条目值或标签" onSearch={filter.search} />
              <Switcher
                label="条目状态"
                items={[
                  ["", "全部"],
                  ["on", "启用"],
                  ["off", "停用"],
                ]}
                value={state}
                onChange={
                  // 类型停用与条目状态相互独立。
                  (v) => {
                    change(v);
                    filter.reset();
                  }
                }
              />
              <Refresh query={query} />
            </div>
          )}
          {query.error != null ? (
            <Loading query={query} />
          ) : (
            <Table
              label="字典条目"
              loading={query.isLoading}
              headers={["标签", "值", "图标", "顺序", "条目状态", ...(write ? ["操作"] : [])]}
              empty={options ? "暂无可用选项" : "暂无条目"}
            >
              {query.data?.items.map(
                // 回显经校验的颜色，保留图标名称供核对。
                (item) => (
                  <tr key={item.id}>
                    <td>
                      <DictLabel item={item} />
                    </td>
                    <td className="id-code">{item.value}</td>
                    <td>{item.icon || "—"}</td>
                    <td>{item.sortOrder}</td>
                    <td>
                      <Enabled value={item.enabled} />
                    </td>
                    {write && (
                      <td>
                        <Button
                          variant="link"
                          onClick={
                            // 编辑时锁定已有字典值。
                            () => edit({ item })
                          }
                        >
                          编辑条目
                        </Button>
                      </td>
                    )}
                  </tr>
                ),
              )}
            </Table>
          )}
          {query.data && <Pagination total={query.data.total} {...filter.pagination} />}
        </>
      )}
      {editor && write && (
        <DictEditor
          group={group}
          item={editor.item}
          close={
            // 分栏选择保持不变。
            () => edit(undefined)
          }
        />
      )}
    </>
  );
}

// 数据字典按类型展示当前值、选项和历史回显。
export function Dictionaries() {
  return (
    <GroupPage kind="dict">
      {
        // 下级查询跟随左侧类型切换。
        (group) => <DictItems group={group} />
      }
    </GroupPage>
  );
}

const keys = [
  ["display.size", "每页条数 · display.size"],
  ["display.compact", "紧凑显示 · display.compact"],
  ["display.theme", "主题 · display.theme"],
] as const;
const themes: Record<string, string> = { system: "跟随系统", light: "浅色", dark: "深色" };

// 显式分辨布尔值与未提供的字段，保留 false 的语义。
function displayValue(item: api.SettingParameter) {
  if (item.booleanValue !== undefined) return item.booleanValue ? "开启" : "关闭";
  if (item.stringValue !== undefined) return themes[item.stringValue] ?? item.stringValue;
  return item.numberValue ?? "—";
}

// 参数编辑只开放已登记的三种键，值类型由键决定。
function ParameterEditor({
  group,
  item,
  close,
}: {
  group: Group;
  item?: api.SettingParameter;
  close: () => void;
}) {
  const [key, change] = useState(item?.configKey ?? "display.size");
  const [page, next] = useState(1);
  const [target, set] = useState(group.id);
  const list = useRead(
    ["platform-config", "choices", page],
    // 切换分组时仅允许启用的目标；当前原分组单独保留。
    (signal) => api.listConfigGroups({ enabled: true, page, pageSize: 100 }, signal),
    !!item,
  );
  const [enabled, toggle] = useState(item?.enabled ?? true);
  return (
    <Editor
      title={item ? "编辑参数" : "新增参数"}
      onClose={close}
      refresh="platform-config"
      onSave={
        // 一次提交一个类型字段，修改现有键时只发送目标编号。
        async (data) => {
          if (target === group.id && !group.enabled && enabled && !item?.enabled)
            throw new InputError("重新启用参数前请先启用所属分组");
          const raw = field(data, "value");
          const value =
            key === "display.compact"
              ? { booleanValue: raw === "true" }
              : key === "display.size"
                ? { numberValue: Number(raw) }
                : { stringValue: raw };
          const input = {
            name: field(data, "name"),
            groupId: target,
            description: field(data, "description") || undefined,
            enabled,
            ...value,
          };
          return item
            ? api.updateParameter({ id: item.id, ...input })
            : api.createParameter({ configKey: key, ...input });
        }
      }
    >
      <Notice>仅维护已登记的展示参数。名称和说明中请勿填写登录凭据或服务密钥。</Notice>
      <Choice
        label="参数键"
        items={keys}
        value={key}
        disabled={!!item}
        onChange={
          // 参数类型随注册键切换。
          (e) => change(e.target.value)
        }
      />
      <Entry label="参数名称" name="name" defaultValue={item?.name} maxLength={100} required />
      {item && (
        <>
          <Choice
            label="所属分组"
            value={target}
            onChange={
              // 换组只是修改归属，保留原编码。
              (e) => set(e.target.value)
            }
          >
            <option value={group.id}>
              {group.name}
              {!group.enabled && "（已停用）"}
            </option>
            {target !== group.id &&
              !list.data?.items.some(
                // 不在当前候选页的已选分组保留原编号。
                (g) => g.id === target,
              ) && <option value={target}>分组编号 {target}</option>}
            {list.data?.items.map(
              // 当前分组独立置顶，避免重复选项。
              (g) =>
                g.id !== group.id &&
                g.enabled && (
                  <option key={g.id} value={g.id}>
                    {g.name} · {g.code}
                  </option>
                ),
            )}
          </Choice>
          <Loading query={list} />
          {list.data && list.data.total > 100 && (
            <div className="id-row">
              <Button
                disabled={page === 1}
                onClick={
                  // 不改动已选分组。
                  () => next(page - 1)
                }
              >
                上一组
              </Button>
              <Button
                disabled={page * 100 >= list.data.total}
                onClick={
                  // 遍历其余可用分组。
                  () => next(page + 1)
                }
              >
                下一组
              </Button>
            </div>
          )}
        </>
      )}
      {key === "display.compact" ? (
        <Choice
          key={key}
          label="参数值"
          name="value"
          defaultValue={String(item?.booleanValue ?? false)}
          items={[
            ["true", "开启"],
            ["false", "关闭"],
          ]}
        />
      ) : key === "display.theme" ? (
        <Choice
          key={key}
          label="参数值"
          name="value"
          defaultValue={item?.stringValue ?? "system"}
          items={Object.entries(themes)}
        />
      ) : (
        <Entry
          key={key}
          label="参数值"
          required
          name="value"
          type="number"
          min={1}
          max={100}
          defaultValue={item?.numberValue}
        />
      )}
      <Field label="说明">
        <textarea rows={3} maxLength={500} name="description" defaultValue={item?.description} />
      </Field>
      <CheckField
        label="启用参数"
        checked={enabled}
        onChange={
          // 布尔配置值和参数启停独立维护。
          (e) => toggle(e.target.checked)
        }
      />
    </Editor>
  );
}

// 单独按键复核网关生效值，管理列表中的保存值不作为已生效证据。
function ParametersList({ group }: { group: Group }) {
  const { can } = useAccess();
  const write = can("platform_config.write");
  const filter = useFilter();
  const [editor, edit] = useState<{ item?: api.SettingParameter }>();
  const [key, select] = useState("");
  const [status, change] = useState("");
  const params = {
    groupId: group.id,
    ...filter.params,
    enabled: status ? status === "on" : undefined,
  };
  const query = useRead(
    ["platform-config", "values", params],
    // 分组检索限定在当前目录。
    (signal) => api.listParameters(params, signal),
  );
  const effective = useRead(
    ["platform-config", "effective", key],
    // 只有显式选择参数后才核对生效值。
    (signal) => api.getEffectiveParameter({ configKey: key }, signal),
    !!key,
  );
  return (
    <>
      <div className="biz-row">
        <Switcher
          label="参数状态"
          items={[
            ["", "全部"],
            ["on", "启用"],
            ["off", "停用"],
          ]}
          value={status}
          onChange={
            // 新条件撤下旧参数的查询结果。
            (v) => {
              change(v);
              select("");
              filter.reset();
            }
          }
        />
        {write && group.enabled && (
          <Button
            onClick={
              // 可新增的键由注册表约束。
              () => edit({})
            }
          >
            <Plus />
            新增参数
          </Button>
        )}
      </div>
      <SearchBar
        label="参数键或名称"
        onSearch={
          // 搜索不改变上级分组。
          (v) => {
            select("");
            filter.search(v);
          }
        }
      >
        <Refresh query={query} />
      </SearchBar>
      {key && (
        <>
          <Loading query={effective} />
          {effective.data && (
            <div className="biz-inset biz-row">
              <span className="pf-code">{effective.data.configKey}</span>
              <b>生效值 · {displayValue(effective.data)}</b>
            </div>
          )}
        </>
      )}
      <Loading query={query} empty={query.data?.total === 0 && "该分组下暂无匹配参数"} />
      {query.data?.items.map(
        // 清晰分隔数据库值和独立核验动作。
        (item) => (
          <article className="biz-block biz-section" key={item.id}>
            <div className="biz-row">
              <h3>{item.name}</h3>
              <span className="pf-value">{displayValue(item)}</span>
            </div>
            <div className="pf-code">
              {item.configKey} · {item.valueType}
            </div>
            {item.description && <p className="biz-caption">{item.description}</p>}
            <div className="biz-row">
              <Enabled value={item.enabled} />
              <div className="id-row">
                <Button
                  onClick={
                    // 重复核验使用新的 GET 请求。
                    () => {
                      if (key === item.configKey) void effective.refetch();
                      else select(item.configKey);
                    }
                  }
                >
                  <CheckCheck />
                  核对生效值
                </Button>
                {write && (
                  <Button
                    onClick={
                      // 修改值和启停状态时锁定参数键。
                      () => edit({ item })
                    }
                  >
                    编辑参数
                  </Button>
                )}
              </div>
            </div>
          </article>
        ),
      )}
      {query.data && <Pagination {...filter.pagination} total={query.data.total} />}
      {editor && write && (
        <ParameterEditor
          group={group}
          item={editor.item}
          close={
            // 新值需重新核对，不保留上一份生效提示。
            () => {
              select("");
              edit(undefined);
            }
          }
        />
      )}
    </>
  );
}

// 参数分组的启停不覆盖组内参数的原始状态。
export function Parameters() {
  return (
    <GroupPage kind="config">
      {
        // 只读取获准查看的系统参数。
        (group) => <ParametersList group={group} />
      }
    </GroupPage>
  );
}
