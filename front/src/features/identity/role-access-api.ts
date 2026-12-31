import { validId } from "../../api/id";
import { ApiError, protectedRequest } from "../../api/session";
import { listMenus, listPermissions } from "./menus-api";

// 授权主体按目标端和编号隔离。
export interface LinkTarget {
  client: "web" | "mini";
  id: string;
  kind: "menus" | "permissions" | "requirements";
}

// 角色菜单接口返回的完整关联。
interface MenuLinks {
  menuIds: string[];
}

// 只接受无重复的有符号十进制编号，空数组是有效的空授权。
function validIds(ids: unknown): ids is string[] {
  if (!Array.isArray(ids)) return false;
  for (const id of ids) {
    if (!validId(id)) return false;
  }
  return new Set(ids).size === ids.length;
}

// 校验菜单列表，拒绝用缺失字段代替空数组。
function isMenuLinks(value: unknown): value is MenuLinks {
  return validIds((value as Partial<MenuLinks> | null)?.menuIds);
}

// 角色动作与页面要求共用动作编号契约。
interface PermissionLinks {
  permissionIds: string[];
}

// 校验动作编号列表，空数组以外的空值都不能用来覆盖关系。
function isPermissionLinks(value: unknown): value is PermissionLinks {
  return validIds((value as Partial<PermissionLinks> | null)?.permissionIds);
}

// 根据授权主体限定动作绑定的两种资源路径。
function actionPath({ kind, id }: LinkTarget) {
  return kind === "requirements"
    ? (`/api/v1/identity/menus/${id}/permissions` as const)
    : (`/api/v1/identity/roles/${id}/permissions` as const);
}

// 读取未经展示筛选的初始关联，切换主体时由调用方取消。
export async function readLinks(target: LinkTarget, signal: AbortSignal) {
  const { client, id, kind } = target;
  const options = { method: "GET", query: { client }, signal } as const;
  if (kind === "menus") {
    const data = await protectedRequest(`/api/v1/identity/roles/${id}/menus`, options, isMenuLinks);
    return new Set(data.menuIds);
  }
  const data = await protectedRequest(actionPath(target), options, isPermissionLinks);
  return new Set(data.permissionIds);
}

// 仅比较集合，服务端可按编号重排回执。
function matches(ids: string[], selected: ReadonlySet<string>) {
  if (ids.length !== selected.size) return false;
  for (const id of ids) if (!selected.has(id)) return false;
  return true;
}

// 发送全部选择，避免只提交当前搜索命中的条目。
export async function replaceLinks(target: LinkTarget, selected: ReadonlySet<string>) {
  const { client, id, kind } = target;
  if (kind === "menus") {
    await protectedRequest(
      `/api/v1/identity/roles/${id}/menus`,
      { method: "PUT", body: { client, menuIds: [...selected] } },
      // 返回值与预期不一致时保留网关追踪号，交由调用方回查。
      (data): data is MenuLinks => isMenuLinks(data) && matches(data.menuIds, selected),
    );
    return;
  }
  await protectedRequest(
    actionPath(target),
    { method: "PUT", body: { client, permissionIds: [...selected] } },
    // 动作授权和页面绑定都须返回完整的目标集合。
    (data): data is PermissionLinks =>
      isPermissionLinks(data) && matches(data.permissionIds, selected),
  );
}

// 同时读取完整关系和可选项。缺少动作字典权限时只返回本就可见的页面绑定编号。
export async function loadAccess(target: LinkTarget, canList: boolean, signal: AbortSignal) {
  const [before, items] = await Promise.all([
    readLinks(target, signal),
    !canList
      ? null
      : target.kind === "menus"
        ? listMenus(target.client, signal)
        : listPermissions(target.client, signal),
  ]);
  if (items) {
    const ids = new Set<string>();
    for (const item of items) ids.add(item.id);
    if (ids.size !== items.length) throw new ApiError("invalid", "候选项重复，请重新读取");
    for (const id of before)
      if (!ids.has(id))
        throw new ApiError("invalid", "已有关联与候选项不一致，无法安全保存，请重新读取");
  }
  return { before, items };
}
