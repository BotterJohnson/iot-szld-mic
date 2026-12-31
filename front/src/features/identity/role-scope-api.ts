import { validId } from "../../api/id";
import { ApiError, protectedRequest, session } from "../../api/session";

// 设备标识按当前操作者可见性返回，编号保持十进制字符串。
export interface DeviceOption {
  id: string;
  deviceNo?: string;
  sn?: string;
  name?: string;
}

// 可授权的当前字段目录，写权限另受管理端限制。
export interface FieldOption {
  code: string;
  name: string;
  writable: boolean;
}

// 搜索结果仅包含当前操作者可见范围内的一页。
interface DevicePage {
  total: number;
  items: DeviceOption[];
}

// 允许所有描述字段缺省，拒绝不完整或重复的主键。
function isPage(value: unknown): value is DevicePage {
  const page = value as Partial<DevicePage> | null;
  if (
    !page ||
    !Array.isArray(page.items) ||
    page.total === undefined ||
    !Number.isSafeInteger(page.total) ||
    page.total < page.items.length
  )
    return false;
  const ids = new Set<string>();
  for (const option of page.items) {
    if (!option || !validId(option.id) || ids.has(option.id)) return false;
    ids.add(option.id);
    for (const text of [option.name, option.sn, option.deviceNo]) {
      if (text !== undefined && typeof text !== "string") return false;
    }
  }
  return true;
}

// 字段编码唯一，可写性缺失时拒绝回填。
function isCatalog(value: unknown): value is { items: FieldOption[] } {
  const items = (value as { items?: FieldOption[] } | null)?.items;
  if (!Array.isArray(items)) return false;
  const seen = new Set<string>();
  for (const item of items) {
    if (
      !item ||
      typeof item.code !== "string" ||
      !item.code ||
      seen.has(item.code) ||
      typeof item.name !== "string" ||
      typeof item.writable !== "boolean"
    )
      return false;
    seen.add(item.code);
  }
  return true;
}

// 保留检索词前导零，切换查询时取消过期请求。
export function searchDevices(
  keyword: string,
  page: number,
  pageSize: number,
  signal?: AbortSignal,
) {
  return protectedRequest(
    "/api/v1/identity/device-options",
    { method: "GET", query: { keyword, page, pageSize }, signal },
    isPage,
  );
}

// 两端使用同一目录，禁止向选项查询传入目标端或用户。
export function listFields(signal?: AbortSignal) {
  return protectedRequest("/api/v1/identity/field-options", { method: "GET", signal }, isCatalog);
}

// 由角色管理页明确指定授权入口和目标。
export interface ScopeTarget {
  client: "mini" | "web";
  roleId: string;
  kind: "devices" | "fields";
}

// 设备草稿跨页保存选择，切换选项可恢复原清单。
export interface DeviceScope {
  kind: "devices";
  mode: "selected" | "all" | "none";
  ids: Set<string>;
}

// 角色范围接口始终返回完整设备数组。
interface DeviceData {
  deviceScope: DeviceScope["mode"];
  deviceIds: string[];
}

// 缺失清单不能等同清空，也不接受矛盾的范围。
function isScope(value: unknown): value is DeviceData {
  const data = value as Partial<DeviceData> | null;
  return (
    !!data &&
    Array.isArray(data.deviceIds) &&
    data.deviceIds.every(validId) &&
    new Set(data.deviceIds).size === data.deviceIds.length &&
    (data.deviceScope === "selected" ||
      ((data.deviceScope === "none" || data.deviceScope === "all") && !data.deviceIds.length))
  );
}

// 缺省规则即隐藏，写授权包含读取。
type Level = "read" | "write";

// 后端按编码下发显式授权，包括历史规则。
interface Rule {
  code: string;
  accessLevel: Level;
}

// 可编辑规则与交由服务端原样保留的规则分开，筛选列表不修改任何授权。
export interface FieldScope {
  kind: "fields";
  catalog: FieldOption[];
  levels: Map<string, Level>;
  legacy: Rule[];
}

// 单次编辑只处理一种授权。
export type Scope = DeviceScope | FieldScope;

// 明确校验每条授权，拒绝缺失、重复或不能识别的级别。
function isRules(value: unknown): value is { fields: Rule[] } {
  const fields = (value as { fields?: Rule[] } | null)?.fields;
  if (!Array.isArray(fields)) return false;
  const seen = new Set<string>();
  for (const field of fields) {
    if (
      !field ||
      typeof field.code !== "string" ||
      !field.code ||
      seen.has(field.code) ||
      (field.accessLevel !== "read" && field.accessLevel !== "write")
    )
      return false;
    seen.add(field.code);
  }
  return true;
}

// 对齐后端 grantfields.Canonical 和 grantLevels，兼容两种旧名称并取较高权限。
function fieldScope(catalog: FieldOption[], fields: Rule[]): FieldScope {
  const levels = new Map<string, Level>();
  const legacy: Rule[] = [];
  const known = new Set<string>();
  for (const option of catalog) known.add(option.code);
  for (const field of fields) {
    let code = field.code;
    if (code === "macno") code = "device_no";
    if (code === "version") code = "firmware_version";
    if (!known.has(code)) legacy.push(field);
    else if (levels.get(code) !== "write") levels.set(code, field.accessLevel);
  }
  return { kind: "fields", catalog, levels, legacy };
}

// 通过原始角色编号读取全量关系，查询取消后不回填旧数据。
export async function loadScope(
  { client, roleId, kind }: ScopeTarget,
  signal?: AbortSignal,
): Promise<Scope> {
  if (kind === "fields") {
    const [rules, catalog] = await Promise.all([
      protectedRequest(
        `/api/v1/identity/roles/${roleId}/fields`,
        { method: "GET", query: { client }, signal },
        isRules,
      ),
      listFields(signal),
    ]);
    return fieldScope(catalog.items, rules.fields);
  }
  const data = await protectedRequest(
    `/api/v1/identity/roles/${roleId}/device-scope`,
    { method: "GET", query: { client }, signal },
    isScope,
  );
  return { kind: "devices", mode: data.deviceScope, ids: new Set(data.deviceIds) };
}

// 比较实际生效范围，不把分页、勾选顺序或暂存清单当作变更。
export function sameScope(a: Scope, b: Scope) {
  if (a.kind === "fields" || b.kind === "fields") {
    if (a.kind !== "fields" || b.kind !== "fields" || a.levels.size !== b.levels.size) return false;
    for (const [code, level] of a.levels) if (b.levels.get(code) !== level) return false;
    return (
      JSON.stringify(a.catalog) === JSON.stringify(b.catalog) &&
      JSON.stringify(a.legacy) === JSON.stringify(b.legacy)
    );
  }
  if (a.mode !== b.mode) return false;
  if (a.mode !== "selected") return true;
  if (a.ids.size !== b.ids.size) return false;
  for (const id of a.ids) if (!b.ids.has(id)) return false;
  return true;
}

// 目标端和目录同时允许时才展示或提交写授权。
export function canWrite(client: ScopeTarget["client"], field: FieldOption) {
  return (
    field.writable && (client === "web" || field.code === "name" || field.code === "is_wifi_config")
  );
}

// 读取、编辑和开放全部设备分开控制；无法回填时绝不开放编辑。
export function scopeRights({ client, kind }: ScopeTarget, permissions: string[]) {
  const resource = kind === "devices" ? "device_scope" : "field_scope";
  const read =
    (client === "web" || permissions.includes("mini.manage")) &&
    permissions.includes(`${resource}.read`);
  const update = read && permissions.includes(`${resource}.update`);
  return {
    read,
    update,
    all: update && kind === "devices" && permissions.includes("device_scope.all"),
  };
}

// 仅复核失败时可明确告知用户没有写入，并保留原始追踪号。
export class ScopeCheckError extends ApiError {
  // 继续使用统一的脱敏提示，不回显异常详情。
  constructor(failure: ApiError) {
    super(
      failure.kind,
      `授权复核失败，未提交修改。${failure.message}`,
      failure.status,
      failure.code,
      failure.traceId,
    );
  }
}

// 全量替换前复核基线，避免覆盖已知的并发改动。服务端无版本号，复核与写入并非原子操作。
export async function saveScope(target: ScopeTarget, initial: Scope, draft: Scope) {
  const state = session.getSnapshot();
  const rights = scopeRights(
    target,
    state.status === "authenticated" ? state.profile.permissions : [],
  );
  if (
    !rights.update ||
    target.kind !== draft.kind ||
    (draft.kind === "devices" && draft.mode === "all" && !rights.all)
  )
    throw new ApiError("http", "没有授权权限", 403);
  let current: Scope;
  try {
    current = await loadScope(target);
  } catch (error) {
    if (error instanceof ApiError) throw new ScopeCheckError(error);
    throw error;
  }
  if (!sameScope(current, initial)) throw new ApiError("http", "授权已变更，请刷新后重新核对", 409);
  const { client, roleId } = target;
  if (draft.kind === "fields") {
    const fields: Rule[] = [];
    for (const [code, accessLevel] of draft.levels) {
      const option =
        initial.kind === "fields" &&
        initial.catalog.find(
          // 只允许提交目录中仍可授权的字段。
          (item) => item.code === code,
        );
      if (!option || (accessLevel === "write" && !canWrite(client, option)))
        throw new ApiError("http", "请核对字段的读写权限", 400);
      fields.push({ code, accessLevel });
    }
    // 回执需包含全部新规则和未映射的存量规则。
    const confirmed = (value: unknown): value is { fields: Rule[] } =>
      isRules(value) && sameScope(draft, fieldScope(draft.catalog, value.fields));
    await protectedRequest(
      `/api/v1/identity/roles/${roleId}/fields`,
      { method: "PUT", body: { client, fields } },
      confirmed,
    );
    return;
  }
  const body = {
    client,
    deviceScope: draft.mode,
    deviceIds: draft.mode === "selected" ? [...draft.ids] : [],
  };
  // 校验回执中的实际设备集合，禁止在异常回执后自动重放。
  function confirmed(value: unknown): value is DeviceData {
    return (
      isScope(value) &&
      sameScope(draft, { kind: "devices", mode: value.deviceScope, ids: new Set(value.deviceIds) })
    );
  }
  await protectedRequest(
    `/api/v1/identity/roles/${roleId}/device-scope`,
    { method: "PUT", body },
    confirmed,
  );
}
