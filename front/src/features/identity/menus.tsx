import { FileText, Folder } from "lucide-react";
import { useState } from "react";
import { tabIcons } from "../../layouts/tab-bar";
import type { AccountRoute } from "../account/access";
import { type Client, listMenus, type Menu, saveMenu } from "./menus-api";
import { Catalog } from "./menus-catalog";
import { menuRows, parentOptions } from "./menus-tree";
import { Field } from "./ui";

// 逐层标记哪些分支仍有后续兄弟节点，末项的竖线仅画到当前行中心。
async function load(client: Client, signal: AbortSignal) {
  const rows = menuRows(await listMenus(client, signal));
  const last = new Map<string, string>();
  for (const row of rows) if (row.parentId && !row.invalid) last.set(row.parentId, row.id);
  const trail: string[] = [];
  return rows.map(
    // 沿用树的深度优先顺序，深层目录只画最近的四级，另保留完整路径。
    (row) => {
      trail.length = row.depth;
      if (row.parentId && row.depth) trail[row.depth - 1] = row.parentId;
      return {
        ...row,
        branches: trail.slice(-4).map(
          // 上级仍有同级节点时，子孙所在行延续上级竖线。
          (parent, index, parents) => ({
            parent,
            direct: index === parents.length - 1,
            continues: last.get(parent) !== (parents[index + 1] ?? row.id),
          }),
        ),
      };
    },
  );
}

// 标题、编码和路由均可单独定位页面。
function matches(row: Menu, keyword: string) {
  return `${row.title} ${row.code} ${row.route}`.toLowerCase().includes(keyword);
}

// 只使用已知管理页面的本地图标，未接入路由统一展示页面图标。
function cells(row: Awaited<ReturnType<typeof load>>[number], filtered: boolean) {
  const directory = row.kind === "directory";
  const Icon = directory
    ? Folder
    : Object.hasOwn(tabIcons, row.route)
      ? tabIcons[row.route as AccountRoute]
      : FileText;
  return (
    <>
      <td className="catalog-name" data-kind={row.kind}>
        <div className="catalog-node" title={row.path}>
          {!filtered &&
            row.branches.map(
              // 连接线独立于文本，筛选收窄时改用路径指明上级。
              (branch) => (
                <span
                  key={branch.parent}
                  className="catalog-branch"
                  aria-hidden
                  data-continues={branch.continues}
                  data-direct={branch.direct}
                />
              ),
            )}
          <span className="catalog-icon">
            <Icon size={17} aria-hidden />
          </span>
          <div className="catalog-label">
            {!filtered && row.depth > 0 && (
              <span className="sr-only">{row.path.slice(0, -row.title.length)}</span>
            )}
            <span>{filtered ? row.path : row.title}</span>
            {row.invalid && <span className="catalog-invalid">上级目录异常</span>}
          </div>
        </div>
      </td>
      <td>
        <code className="id-code">{row.code}</code>
      </td>
      <td className="catalog-kind">{directory ? "目录" : "页面"}</td>
      <td>
        {row.route ? (
          <code className="id-code">{row.route}</code>
        ) : (
          <span className="id-muted">—</span>
        )}
      </td>
      <td>{row.sortOrder}</td>
    </>
  );
}

// 按服务端路径规则排除外链、双斜杠和路径穿越。
function save(client: Client, form: FormData, item?: Menu) {
  const kind = item?.kind ?? (form.get("kind") === "directory" ? "directory" : "page");
  const route = kind === "page" ? String(form.get("route") ?? "").trim() : "";
  const title = String(form.get("title") ?? "").trim();
  const code = item?.code ?? String(form.get("code") ?? "").trim();
  if (!title || !code) return "请填写菜单标题和编码。";
  if (
    kind === "page" &&
    (!/^\/[a-zA-Z0-9_/.:-]*$/.test(route) ||
      route.includes("//") ||
      /\/\.{1,2}(?:\/|$)/.test(route))
  )
    return "请输入以 / 开头的站内路径，不能包含双斜杠或相对目录。";
  return saveMenu(
    client,
    {
      title,
      code,
      kind,
      route,
      parentId: form.get("parentId") === "root" ? "" : String(form.get("parentId") ?? ""),
      icon: String(form.get("icon") ?? ""),
      sortOrder: Number(form.get("sortOrder")),
    },
    item?.id,
  );
}

// 切换类型立即收起无效路由字段，编辑保持原有类型和编码。
export function MenuFields({ item, items }: { item?: Menu; items: Menu[] }) {
  const [kind, setKind] = useState(item?.kind ?? "page");
  const options = parentOptions(items, item?.id);
  const missing =
    item?.parentId &&
    !options.some(
      // 断开的目录不能自动移至根节点，必须重新选择。
      (option) => option.id === item.parentId,
    );
  return (
    <>
      <div className="id-grid">
        <Field label="菜单类型">
          {item ? (
            <input readOnly value={kind === "directory" ? "目录" : "页面"} />
          ) : (
            <select
              name="kind"
              value={kind}
              onChange={
                // 仅创建时允许改变类型。
                (event) => setKind(event.target.value === "page" ? "page" : "directory")
              }
            >
              <option value="page">页面</option>
              <option value="directory">目录</option>
            </select>
          )}
        </Field>
        <Field label="菜单编码" hint={item ? "创建后不可修改" : undefined}>
          {item ? (
            <input readOnly value={item.code} />
          ) : (
            <input name="code" maxLength={64} placeholder="例如 device.list" required />
          )}
        </Field>
      </div>
      <Field label="菜单标题">
        <input name="title" defaultValue={item?.title} maxLength={100} required />
      </Field>
      <Field label="上级目录">
        <select
          name="parentId"
          defaultValue={missing ? "" : (item?.parentId ?? "")}
          required={!!missing}
        >
          {missing && (
            <option disabled value="">
              原目录异常，请重新选择
            </option>
          )}
          <option value={missing ? "root" : ""}>顶层菜单</option>
          {options.map(
            // 相同标题以路径和编码区分。
            (row) => (
              <option key={row.id} value={row.id}>
                {row.path} · {row.code}
                {row.enabled ? "" : "（停用）"}
              </option>
            ),
          )}
        </select>
      </Field>
      {kind === "page" && (
        <Field label="页面路由" hint="填写已接入的站内路径，例如 /account。">
          <input name="route" defaultValue={item?.route} required maxLength={255} placeholder="/" />
        </Field>
      )}
      <div className="id-grid">
        <Field label="图标">
          <input name="icon" maxLength={100} defaultValue={item?.icon} placeholder="选填" />
        </Field>
        <Field label="排序值" hint="同级按数值从小到大排列">
          <input
            type="number"
            name="sortOrder"
            min={-2147483648}
            max={2147483647}
            required
            step={1}
            defaultValue={item?.sortOrder ?? 0}
          />
        </Field>
      </div>
    </>
  );
}

// 菜单管理与自助导航使用不同接口，管理列表包含停用项。
export default function Menus() {
  return (
    <Catalog
      resource="menu"
      title="菜单管理"
      label="菜单"
      placeholder="搜索标题、编码或路由"
      headers={["菜单名称", "菜单编码", "类型", "页面路由", "排序"]}
      load={load}
      matches={matches}
      cells={cells}
      Fields={MenuFields}
      save={save}
    />
  );
}
