import { validId } from "../../api/id";
import { ApiError, protectedRequest, session } from "../../api/session";

// 角色只在所属入口内有效。
export type Client = "web" | "mini";

// 角色基本信息保留后端有符号十进制编号。
export interface Role {
  id: string;
  client: Client;
  code: string;
  name: string;
  enabled: boolean;
  description?: string;
  deviceScope: "none" | "selected" | "all";
}

// 单页结果的总数用于核验完整性。
interface RolePage {
  items: Role[];
  total: number;
}

const path = "/api/v1/identity/roles";

// 响应只能包含当前入口的角色，缺字段时拒绝展示和提交。
function isRole(data: unknown, client: Client): data is Role {
  const role = data as Partial<Role> | null;
  return (
    !!role &&
    role.client === client &&
    validId(role.id) &&
    typeof role.name === "string" &&
    typeof role.code === "string" &&
    typeof role.enabled === "boolean" &&
    (role.description === undefined || typeof role.description === "string") &&
    (role.deviceScope === "all" || role.deviceScope === "selected" || role.deviceScope === "none")
  );
}

// 列表没有关键字和状态参数，读齐角色才能跨页筛选和分配。
export async function listRoles(client: Client, signal: AbortSignal): Promise<Role[]> {
  const pageSize = 100;
  const items = new Map<string, Role>();
  let total: number | undefined;
  // 拒绝总数漂移、跨页重复和不完整的返回数据。
  function valid(data: unknown): data is RolePage {
    const result = data as Partial<RolePage> | null;
    if (
      !result ||
      !Number.isSafeInteger(result.total) ||
      result.total === undefined ||
      result.total < 0 ||
      (total !== undefined && total !== result.total) ||
      !Array.isArray(result.items) ||
      result.items.length !== Math.min(pageSize, result.total - items.size)
    )
      return false;
    const ids = new Set<string>();
    for (const item of result.items) {
      if (!isRole(item, client) || items.has(item.id) || ids.has(item.id)) return false;
      ids.add(item.id);
    }
    return true;
  }
  for (let page = 1; total === undefined || items.size < total; page++) {
    const result = await protectedRequest(
      path,
      { method: "GET", query: { client, page, pageSize }, signal },
      valid,
    );
    total = result.total;
    for (const role of result.items) items.set(role.id, role);
  }
  return [...items.values()];
}

// 同一套筛选规则供角色管理和分配界面使用。
export function filterRoles(roles: Role[], keyword: string, status = "") {
  const search = keyword.trim().toLowerCase();
  return roles.filter(
    // 名称或编码包含查询词，并符合指定状态。
    (role) =>
      (!status || role.enabled === (status === "enabled")) &&
      (role.name.toLowerCase().includes(search) || role.code.toLowerCase().includes(search)),
  );
}

// 指定待编辑的用户或用户组。
export interface Assignment {
  client: Client;
  target: "user" | "group";
  targetId: string;
}

// 用户组来源的状态与角色状态相互独立。
interface GroupSource {
  groupId: string;
  groupName: string;
  enabled: boolean;
}

// 每个角色可能同时拥有直接绑定和多个用户组来源。
export interface Binding {
  role: Role;
  direct: boolean;
  groups: GroupSource[];
}

// 组停用后仍需展示来源。
function isGroup(data: unknown): data is GroupSource {
  const group = data as Partial<GroupSource> | null;
  return (
    !!group &&
    validId(group.groupId) &&
    typeof group.groupName === "string" &&
    typeof group.enabled === "boolean"
  );
}

// 用户与组分别走独立的直授接口。
function assignmentPath({ target, targetId }: Assignment) {
  return target === "user"
    ? (`/api/v1/identity/users/${targetId}/roles` as const)
    : (`/api/v1/identity/groups/${targetId}/roles` as const);
}

// 读取目标的完整绑定关系，禁止将缺失的 direct 当作 false。
export async function readBindings(subject: Assignment, signal?: AbortSignal) {
  // 角色来源由后端按编号合并，重复时拒绝继续覆盖。
  function valid(data: unknown): data is { items: Binding[] } {
    const items = (data as { items?: unknown[] } | null)?.items;
    if (!Array.isArray(items)) return false;
    const ids = new Set<string>();
    for (const value of items) {
      const item = value as Partial<Binding> | null;
      if (
        !item ||
        !isRole(item.role, subject.client) ||
        typeof item.direct !== "boolean" ||
        !Array.isArray(item.groups) ||
        !item.groups.every(isGroup) ||
        ids.has(item.role.id)
      )
        return false;
      ids.add(item.role.id);
    }
    return true;
  }
  const response = await protectedRequest(
    assignmentPath(subject),
    { method: "GET", query: { client: subject.client }, signal },
    valid,
  );
  return response.items;
}

// 勾选数据只取直授，组授权展示在独立区域。
export function directIds(bindings: Binding[]) {
  const direct = new Set<string>();
  for (const item of bindings) if (item.direct) direct.add(item.role.id);
  return direct;
}

// 变更成功后返回目标编号。
interface Result {
  id: string;
}

// 仅在 Web 写入成功后复核当前资料，复核失败由会话层处理，不能据此重放写入。
async function confirmChange(client: Client, request: Promise<Result>) {
  const result = await request;
  if (client === "web") void session.refresh();
  return result;
}

// 所有角色写入都要求响应带有有效目标编号。
function isResult(data: unknown): data is Result {
  return validId((data as { id?: unknown } | null)?.id);
}

// 核对写入结果对应当前用户或组。
function resultFor(id: string) {
  // 避免错误的目标编号触发成功提示。
  return (data: unknown): data is Result => isResult(data) && data.id === id;
}

// 检测回填后发生的直授变更，不依赖响应数组的排序。
export function sameRoles(first: Set<string>, second: Set<string>) {
  if (first.size !== second.size) return false;
  for (const id of first) if (!second.has(id)) return false;
  return true;
}

// 网关没有版本参数，写入前再读一次以减少并发覆盖，仍须由服务端保障原子性。
export async function replaceDirectRoles(
  subject: Assignment,
  initial: Set<string>,
  selected: Set<string>,
  signal?: AbortSignal,
) {
  if (selected.size > 100) throw new ApiError("business", "最多直接分配 100 个角色", 400);
  const current = directIds(await readBindings(subject, signal));
  if (!sameRoles(initial, current))
    throw new ApiError("business", "其他管理员已修改直接角色，请刷新核对。", 409);
  return confirmChange(
    subject.client,
    protectedRequest(
      assignmentPath(subject),
      { method: "PUT", body: { client: subject.client, roleIds: [...selected] } },
      resultFor(subject.targetId),
    ),
  );
}

// 创建必须声明启用状态，修改不允许顺带变更状态。
type SaveMode = { enabled: boolean } | { id: string };

// 空串表示清除说明，省略时保留原值。
export function saveRole(
  client: Client,
  fields: Pick<Role, "code" | "name" | "description">,
  mode: SaveMode,
) {
  const body = { client, code: fields.code, name: fields.name, description: fields.description };
  if ("id" in mode)
    return confirmChange(
      client,
      protectedRequest(`${path}/${mode.id}`, { method: "PUT", body }, resultFor(mode.id)),
    );
  return confirmChange(
    client,
    protectedRequest(path, { method: "POST", body: { ...body, enabled: mode.enabled } }, isResult),
  );
}

// 单独切换角色状态，服务端负责核验影响范围。
export function setRoleEnabled(client: Client, id: string, enabled: boolean) {
  return confirmChange(
    client,
    protectedRequest(
      `${path}/${id}/status`,
      { method: "PUT", body: { client, enabled } },
      resultFor(id),
    ),
  );
}

// 仅允许删除无关联角色，入口放在查询参数中。
export function deleteRole(client: Client, id: string) {
  return confirmChange(
    client,
    protectedRequest(`${path}/${id}`, { method: "DELETE", query: { client } }, resultFor(id)),
  );
}
