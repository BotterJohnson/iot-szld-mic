import { validId } from "../../api/id";
import { protectedRequest } from "../../api/session";

// 管理入口与操作员的 Web 会话分开选择。
export type Client = "web" | "mini";

// 列表及授权共用的菜单节点，根目录可省略父编号。
export interface Menu {
  client: Client;
  id: string;
  parentId?: string;
  code: string;
  title: string;
  kind: "page" | "directory";
  route: string;
  icon: string;
  sortOrder: number;
  enabled: boolean;
}

// 动作字典包含停用项，授权面板可保留原有绑定。
export interface Permission {
  client: Client;
  id: string;
  code: string;
  name: string;
  resource: string;
  action: string;
  enabled: boolean;
}

// 仅接收目标入口的完整菜单，避免授权时混入另一端的节点。
export async function listMenus(client: Client, signal?: AbortSignal): Promise<Menu[]> {
  // 每项都必须包含节点类型和显示字段。
  function validMenu(value: unknown): value is Menu {
    const m = value as Partial<Menu> | null;
    return (
      !!m &&
      m.client === client &&
      validId(m.id) &&
      (m.parentId === undefined || m.parentId === "" || validId(m.parentId)) &&
      typeof m.code === "string" &&
      typeof m.title === "string" &&
      (m.kind === "page" || m.kind === "directory") &&
      typeof m.route === "string" &&
      typeof m.icon === "string" &&
      Number.isInteger(m.sortOrder) &&
      typeof m.enabled === "boolean"
    );
  }
  // 不把错误响应当成空菜单。
  function valid(data: unknown): data is { items: Menu[] } {
    const items = (data as { items?: unknown } | null)?.items;
    return Array.isArray(items) && items.every(validMenu);
  }
  const result = await protectedRequest(
    "/api/v1/identity/menus",
    { method: "GET", query: { client }, signal },
    valid,
  );
  return result.items;
}

// 查询操作目标的完整动作字典。
export async function listPermissions(client: Client, signal?: AbortSignal): Promise<Permission[]> {
  // 验证动作编号与资源字段，保留停用状态。
  function validPermission(value: unknown): value is Permission {
    const p = value as Partial<Permission> | null;
    return (
      !!p &&
      p.client === client &&
      validId(p.id) &&
      typeof p.code === "string" &&
      typeof p.name === "string" &&
      typeof p.resource === "string" &&
      typeof p.action === "string" &&
      typeof p.enabled === "boolean"
    );
  }
  // 缺少列表时禁止继续进行授权。
  function valid(data: unknown): data is { items: Permission[] } {
    const items = (data as { items?: unknown } | null)?.items;
    return Array.isArray(items) && items.every(validPermission);
  }
  const result = await protectedRequest(
    "/api/v1/identity/permissions",
    { method: "GET", query: { client }, signal },
    valid,
  );
  return result.items;
}

// 编辑菜单仅提交可变字段，创建另需编码和类型。
export type MenuInput = Pick<Menu, "code" | "kind" | "title" | "icon" | "route" | "sortOrder"> & {
  parentId: string;
};

// 写入成功必须收到合法编号，编辑和启停还须与目标一致。
function written(id?: string) {
  // 核对网关回执，防止错误响应显示为成功。
  return (data: unknown): data is { id: string } => {
    const value = (data as { id?: unknown } | null)?.id;
    return validId(value) && (id === undefined || id === value);
  };
}

// 切回目录时清除先前页面路径，根节点父级显式传空。
export function saveMenu(client: Client, input: MenuInput, id?: string) {
  const { code, title, kind, parentId, route, icon, sortOrder } = input;
  const body = {
    client,
    title,
    parentId,
    route: kind === "directory" ? "" : route,
    icon,
    sortOrder,
  };
  return id === undefined
    ? protectedRequest(
        "/api/v1/identity/menus",
        { method: "POST", body: { ...body, code, kind } },
        written(),
      )
    : protectedRequest(`/api/v1/identity/menus/${id}`, { method: "PUT", body }, written(id));
}

// 启停只影响导航入口，不能混入动作修改。
export function setMenuStatus(client: Client, id: string, enabled: boolean) {
  return protectedRequest(
    `/api/v1/identity/menus/${id}/status`,
    { method: "PUT", body: { client, enabled } },
    written(id),
  );
}

// 动作创建时指定资源和动作段，编辑只改名称。
export function savePermission(
  client: Client,
  { resource, action, name }: Pick<Permission, "resource" | "action" | "name">,
  id?: string,
) {
  return id === undefined
    ? protectedRequest(
        "/api/v1/identity/permissions",
        { method: "POST", body: { client, resource, action, name } },
        written(),
      )
    : protectedRequest(
        `/api/v1/identity/permissions/${id}`,
        { method: "PUT", body: { client, name } },
        written(id),
      );
}

// 单独提交动作状态，显式保留 false。
export function setPermissionStatus(client: Client, id: string, enabled: boolean) {
  return protectedRequest(
    `/api/v1/identity/permissions/${id}/status`,
    { method: "PUT", body: { client, enabled } },
    written(id),
  );
}
