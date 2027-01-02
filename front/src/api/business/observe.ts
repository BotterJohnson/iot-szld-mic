// 对照 iot-mic/api/desc/platform/observe.api 的管理端契约，保留每个动作独立的输入与结果。
import { integer, list, optional, shape, stringValue } from "../business-guards";
import { protectedRequest } from "../session";

// PlatformLoginItem 仅展示已识别账号与获准的脱敏网段。
export interface PlatformLoginItem {
  id: string;
  client: string;
  requestId: string;
  result: string;
  occurredAtMs: number;
  expiresAtMs?: number;
  userId?: string;
  sourceNetwork?: string;
}

// 按网关契约核对PlatformLoginItem响应。
export const isPlatformLoginItem = shape<PlatformLoginItem>({
  id: stringValue,
  client: stringValue,
  requestId: stringValue,
  result: stringValue,
  occurredAtMs: integer,
  expiresAtMs: optional(integer),
  userId: optional(stringValue),
  sourceNetwork: optional(stringValue),
});

// PlatformLoginList 登录审计分页。
export interface PlatformLoginList {
  total: number;
  items: PlatformLoginItem[];
}

// 按网关契约核对PlatformLoginList响应。
export const isPlatformLoginList = shape<PlatformLoginList>({
  total: integer,
  items: list(isPlatformLoginItem),
});

// PlatformOperationItem 展示操作对象和重建的安全摘要。
export interface PlatformOperationItem {
  id: string;
  client: string;
  requestId: string;
  result: string;
  occurredAtMs: number;
  expiresAtMs?: number;
  userId: string;
  action: string;
  resourceType: string;
  resourceId?: string;
  deviceId?: string;
  summary: string;
}

// 按网关契约核对PlatformOperationItem响应。
export const isPlatformOperationItem = shape<PlatformOperationItem>({
  id: stringValue,
  client: stringValue,
  requestId: stringValue,
  result: stringValue,
  occurredAtMs: integer,
  expiresAtMs: optional(integer),
  userId: stringValue,
  action: stringValue,
  resourceType: stringValue,
  resourceId: optional(stringValue),
  deviceId: optional(stringValue),
  summary: stringValue,
});

// PlatformOperationList 操作审计分页。
export interface PlatformOperationList {
  total: number;
  items: PlatformOperationItem[];
}

// 按网关契约核对PlatformOperationList响应。
export const isPlatformOperationList = shape<PlatformOperationList>({
  total: integer,
  items: list(isPlatformOperationItem),
});

// PlatformServiceItem 服务最近采集状态。
export interface PlatformServiceItem {
  service: string;
  state: string;
  sampledAtMs?: number;
}

// 按网关契约核对PlatformServiceItem响应。
export const isPlatformServiceItem = shape<PlatformServiceItem>({
  service: stringValue,
  state: stringValue,
  sampledAtMs: optional(integer),
});

// PlatformServiceList 固定六个监控目标的状态。
export interface PlatformServiceList {
  queriedAtMs: number;
  items: PlatformServiceItem[];
}

// 按网关契约核对PlatformServiceList响应。
export const isPlatformServiceList = shape<PlatformServiceList>({
  queriedAtMs: integer,
  items: list(isPlatformServiceItem),
});

// PlatformLoginQuery 筛选登录审计。
export interface PlatformLoginQuery {
  page?: number;
  pageSize?: number;
  client?: string;
  userId?: string;
  requestId?: string;
  result?: string;
  fromMs?: number;
  untilMs?: number;
}

// PlatformOperationQuery 筛选操作审计。
export interface PlatformOperationQuery {
  page?: number;
  pageSize?: number;
  client?: string;
  userId?: string;
  requestId?: string;
  result?: string;
  fromMs?: number;
  untilMs?: number;
  deviceId?: string;
  action?: string;
}

// 检索登录审计。需要 platform_login.read。
export async function listPlatformLogins(
  input: PlatformLoginQuery = {},
  signal?: AbortSignal,
): Promise<PlatformLoginList> {
  return protectedRequest(
    "/api/v1/platform/audit/logins",
    {
      method: "GET",
      query: {
        page: input.page,
        pageSize: input.pageSize,
        client: input.client,
        userId: input.userId,
        requestId: input.requestId,
        result: input.result,
        fromMs: input.fromMs,
        untilMs: input.untilMs,
      },
      signal,
    },
    isPlatformLoginList,
  );
}

// 检索操作审计。需要 platform_operation.read。
export async function listPlatformOperations(
  input: PlatformOperationQuery = {},
  signal?: AbortSignal,
): Promise<PlatformOperationList> {
  return protectedRequest(
    "/api/v1/platform/audit/operations",
    {
      method: "GET",
      query: {
        page: input.page,
        pageSize: input.pageSize,
        client: input.client,
        userId: input.userId,
        requestId: input.requestId,
        result: input.result,
        fromMs: input.fromMs,
        untilMs: input.untilMs,
        deviceId: input.deviceId,
        action: input.action,
      },
      signal,
    },
    isPlatformOperationList,
  );
}

// 查看服务采集状态。需要 platform_monitor.read。
export async function getPlatformServices(signal?: AbortSignal): Promise<PlatformServiceList> {
  return protectedRequest(
    "/api/v1/platform/services",
    { method: "GET", signal },
    isPlatformServiceList,
  );
}
