import { validId } from "../../api/id";
import { protectedRequest } from "../../api/session";

// 权限预览以动作编码明确核验对象，设备编号保留符号与精度。
export interface PreviewRequest {
  client: "web" | "mini";
  userId: string;
  action: string;
  deviceId?: string;
  writeFields: string[];
}
// 角色附带所有有效授权来源和该角色独立的判定依据。
interface PreviewRole {
  roleId: string;
  roleCode: string;
  sources: ({ kind: "direct" } | { kind: "group"; groupId: string; groupName: string })[];
  deviceScope: "all" | "none" | "selected";
  actionMatched: boolean;
  scopeMatched: boolean;
  fields: { code: string; accessLevel: "read" | "write" }[];
  matched: boolean;
}
// 服务端给出的最终结论与通过角色的设备字段汇总。
export interface PreviewResult {
  allowed: boolean;
  reasonCode: string;
  roles: PreviewRole[];
  readableFields: string[];
  writableFields: string[];
}
// 字段只允许展示编码，不接受值或任意日志正文。
function codes(value: unknown): value is string[] {
  return (
    Array.isArray(value) &&
    value.every(
      // 过滤非字段编码。
      (code) => typeof code === "string" && /^[a-zA-Z_][a-zA-Z0-9_.-]*$/.test(code),
    )
  );
}
// 判定依据必须完整，避免将缺失值误判为无权限。
function validRole(data: unknown): data is PreviewRole {
  const role = data as Partial<PreviewRole> | null;
  return (
    validId(role?.roleId) &&
    typeof role.roleCode === "string" &&
    (role.deviceScope === "all" ||
      role.deviceScope === "none" ||
      role.deviceScope === "selected") &&
    typeof role.actionMatched === "boolean" &&
    typeof role.scopeMatched === "boolean" &&
    typeof role.matched === "boolean" &&
    Array.isArray(role.sources) &&
    role.sources.every(
      // 组授权同时保留组名和编号。
      (source) =>
        source?.kind === "direct" ||
        (source?.kind === "group" &&
          validId(source.groupId) &&
          typeof source.groupName === "string"),
    ) &&
    Array.isArray(role.fields) &&
    role.fields.every(
      // 未知等级不得当作可写展示。
      (field) =>
        codes([field?.code]) && (field.accessLevel === "read" || field.accessLevel === "write"),
    )
  );
}
// 只检查结构，目标用户被拒绝仍是一次成功的预览。
function validPreview(data: unknown): data is PreviewResult {
  const item = data as Partial<PreviewResult> | null;
  return (
    typeof item?.allowed === "boolean" &&
    typeof item.reasonCode === "string" &&
    Array.isArray(item.roles) &&
    item.roles.every(validRole) &&
    codes(item.readableFields) &&
    codes(item.writableFields)
  );
}
// 由网关判定全部写入字段能否同时通过。
export function previewPermission(body: PreviewRequest, signal?: AbortSignal) {
  return protectedRequest(
    "/api/v1/identity/permission-preview",
    { method: "POST", body, signal },
    validPreview,
  );
}
// 操作历史至少限定一个目标，两个条件同时提供时取交集。
interface OperationsQuery {
  userId?: string;
  deviceId?: string;
  page: number;
  pageSize: number;
}
// 仅消费审计接口允许展示的操作摘要。
interface Operation {
  id: string;
  userId: string;
  deviceId: string;
  action: string;
  changedFields: string[];
  result: "success" | "failure" | "denied";
  occurredAt: number;
}
// 查询时保留服务端的授权范围和分页统计。
export async function listMiniOperations(query: OperationsQuery, signal?: AbortSignal) {
  if (
    (query.userId === undefined && query.deviceId === undefined) ||
    (query.userId !== undefined && !validId(query.userId)) ||
    (query.deviceId !== undefined && !validId(query.deviceId))
  ) {
    throw new Error("请指定有效的账号或设备 ID");
  }
  // 验证记录与当前目标一致，避免错误响应泄露其他账号的操作历史。
  function validPage(data: unknown): data is { items: Operation[]; total: number } {
    const page = data as { items?: Operation[]; total?: number } | null;
    return (
      !!page &&
      typeof page.total === "number" &&
      Number.isSafeInteger(page.total) &&
      Array.isArray(page.items) &&
      page.total >= page.items.length &&
      page.items.every(
        // 独立设备入口允许多个账号，但每条记录都必须符合已指定的筛选条件。
        (row) =>
          validId(row?.id) &&
          validId(row.userId) &&
          (query.userId === undefined || row.userId === query.userId) &&
          validId(row.deviceId) &&
          (query.deviceId === undefined || row.deviceId === query.deviceId) &&
          codes([row.action]) &&
          codes(row.changedFields) &&
          ["success", "failure", "denied"].includes(row.result) &&
          Number.isSafeInteger(row.occurredAt),
      )
    );
  }
  return protectedRequest(
    "/api/v1/identity/mini/operations",
    { method: "GET", query, signal },
    validPage,
  );
}
