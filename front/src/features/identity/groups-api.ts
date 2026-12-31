import { validId } from "../../api/id";
import { protectedRequest } from "../../api/session";

// 组和账号必须属于同一个入口。
export type Client = "web" | "mini";

// 变更结果只包含目标组编号。
interface Result {
  id: string;
}

// 直属成员清单不分页。
interface Membership {
  userIds: string[];
}

const groups = "/api/v1/identity/groups";

// 缺失清单或非法编号不得按空组处理。
function isMembership(data: unknown): data is Membership {
  const ids = (data as Partial<Membership> | null)?.userIds;
  return Array.isArray(ids) && ids.every(validId);
}

// 写入后校验返回的目标编号。
function isResult(data: unknown): data is Result {
  return validId((data as Partial<Result> | null)?.id);
}

// 加载全量直属成员，禁止从搜索页推算。
export async function listMembers(client: Client, id: string, signal: AbortSignal) {
  const { userIds } = await protectedRequest(
    `${groups}/${id}/members`,
    { method: "GET", query: { client }, signal },
    isMembership,
  );
  return userIds;
}

// 以完整勾选集合替换成员，允许显式清空。
export function replaceMembers(client: Client, id: string, selected: ReadonlySet<string>) {
  return protectedRequest(
    `${groups}/${id}/members`,
    { method: "PUT", body: { client, userIds: [...selected] } },
    isResult,
  );
}

// 创建和修改共用的基础信息。
interface Details {
  parentId: string;
  code: string;
  name: string;
}

// 组树节点仅包含直属人数。
export interface Group extends Details, Result {
  client: Client;
  enabled: boolean;
  memberCount: number;
}

// 拒绝错端、损坏或重复的节点，防止误操作。
function validGroup(data: unknown, client: Client): data is Group {
  const node = data as Partial<Group> | null;
  return (
    !!node &&
    node.client === client &&
    validId(node.id) &&
    (node.parentId === "" || validId(node.parentId)) &&
    typeof node.code === "string" &&
    typeof node.name === "string" &&
    typeof node.enabled === "boolean" &&
    typeof node.memberCount === "number" &&
    Number.isSafeInteger(node.memberCount) &&
    node.memberCount >= 0
  );
}

// 按原顺序展开组树，省略待移动节点及其后代，避免循环挂载。
export function groupRows(nodes: Group[], exclude?: string) {
  const branches = new Map<string, Group[]>();
  for (const node of nodes) {
    const siblings = branches.get(node.parentId) ?? [];
    siblings.push(node);
    branches.set(node.parentId, siblings);
  }
  const queue: (Group & { depth: number })[] = [];
  const rows: typeof queue = [];
  const seen = new Set<string>();
  // 反向入栈以保持同级节点的顺序。
  function enqueue(parent: string, depth: number) {
    const children = branches.get(parent) ?? [];
    for (const node of children.toReversed()) {
      if (node.id !== exclude) queue.push({ ...node, depth });
    }
  }
  enqueue("", 0);
  while (queue.length) {
    const node = queue.pop();
    if (!node || seen.has(node.id)) continue;
    seen.add(node.id);
    rows.push(node);
    enqueue(node.id, node.depth + 1);
  }
  return rows;
}

// 树必须能完整展开，禁止悄悄隐藏孤立组或环。
export async function listGroups(client: Client, signal: AbortSignal) {
  // 校验本次查询入口与返回节点一致。
  function validList(data: unknown): data is { items: Group[] } {
    const items = (data as { items?: unknown } | null)?.items;
    if (!Array.isArray(items)) return false;
    for (const item of items) if (!validGroup(item, client)) return false;
    return groupRows(items).length === items.length;
  }
  const { items } = await protectedRequest(
    groups,
    { method: "GET", query: { client }, signal },
    validList,
  );
  return items;
}

// 修改时仅传基本信息，启停使用独立接口。
export function saveGroup(client: Client, details: Details, id?: string, enabled = false) {
  if (id)
    return protectedRequest(
      `${groups}/${id}`,
      { method: "PUT", body: { client, ...details } },
      isResult,
    );
  return protectedRequest(
    groups,
    { method: "POST", body: { client, ...details, enabled } },
    isResult,
  );
}

// 显式提交目标启停状态。
export function setGroupStatus(client: Client, id: string, enabled: boolean) {
  return protectedRequest(
    `${groups}/${id}/status`,
    { method: "PUT", body: { client, enabled } },
    isResult,
  );
}

// 以完整原始快照为基准核对增减，避免把当前候选页误当作提交范围。
export function memberChanges(original: string[], selected: ReadonlySet<string>) {
  const previous = new Set(original);
  const added: string[] = [];
  const removed: string[] = [];
  for (const id of selected) if (!previous.has(id)) added.push(id);
  for (const id of previous) if (!selected.has(id)) removed.push(id);
  return { added, removed };
}
