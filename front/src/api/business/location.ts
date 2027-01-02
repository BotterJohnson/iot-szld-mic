// 对照 iot-mic/api/desc/device/location.api 的管理端契约，保留每个动作独立的输入与结果。
import {
  bool,
  decimal,
  integer,
  list,
  optional,
  shape,
  stringValue,
  target,
} from "../business-guards";
import { protectedRequest } from "../session";

// LocationPolicy 定位策略及北京时间当月已发起调用数。
export interface LocationPolicy {
  id: string;
  name: string;
  enabled: boolean;
  queryMode: string;
  intervalDays: number;
  maxIntervalDays: number;
  monthlyLimit: number;
  monthlyUsed: number;
}

// 按网关契约核对LocationPolicy响应。
export const isLocationPolicy = shape<LocationPolicy>({
  id: stringValue,
  name: stringValue,
  enabled: bool,
  queryMode: stringValue,
  intervalDays: integer,
  maxIntervalDays: integer,
  monthlyLimit: integer,
  monthlyUsed: integer,
});

// LocationPolicies 策略分页。
export interface LocationPolicies {
  total: number;
  items: LocationPolicy[];
}

// 按网关契约核对LocationPolicies响应。
export const isLocationPolicies = shape<LocationPolicies>({
  total: integer,
  items: list(isLocationPolicy),
});

// LocationSaved 操作目标主键。
export interface LocationSaved {
  id: string;
}

// 按网关契约核对LocationSaved响应。
export const isLocationSaved = shape<LocationSaved>({
  id: stringValue,
});

// LocationSetting 单机策略与开关，未配置时无策略主键。
export interface LocationSetting {
  deviceId: string;
  policyId?: string;
  enabled: boolean;
  policyEnabled: boolean;
  nextAt?: number;
}

// 按网关契约核对LocationSetting响应。
export const isLocationSetting = shape<LocationSetting>({
  deviceId: stringValue,
  policyId: optional(stringValue),
  enabled: bool,
  policyEnabled: bool,
  nextAt: optional(integer),
});

// LocationTask 手动或自动任务的进度、失败原因及时间。
export interface LocationTask {
  id: string;
  deviceId: string;
  requestId: string;
  source: string;
  policyId?: string;
  scheduledAt: number;
  startedAt?: number;
  finishedAt?: number;
  status: string;
  reason: string;
}

// 按网关契约核对LocationTask响应。
export const isLocationTask = shape<LocationTask>({
  id: stringValue,
  deviceId: stringValue,
  requestId: stringValue,
  source: stringValue,
  policyId: optional(stringValue),
  scheduledAt: integer,
  startedAt: optional(integer),
  finishedAt: optional(integer),
  status: stringValue,
  reason: stringValue,
});

// LocationTasks 任务分页。
export interface LocationTasks {
  total: number;
  items: LocationTask[];
}

// 按网关契约核对LocationTasks响应。
export const isLocationTasks = shape<LocationTasks>({
  total: integer,
  items: list(isLocationTask),
});

// LocationDay 北京时间自然日实际成功数、失败数、待确认数与计划数。
export interface LocationDay {
  date: string;
  success: number;
  failed: number;
  pending: number;
  planned: number;
}

// 按网关契约核对LocationDay响应。
export const isLocationDay = shape<LocationDay>({
  date: stringValue,
  success: integer,
  failed: integer,
  pending: integer,
  planned: integer,
});

// LocationCalendar 今天前四十五天到后四十四天。
export interface LocationCalendar {
  today: string;
  days: LocationDay[];
}

// 按网关契约核对LocationCalendar响应。
export const isLocationCalendar = shape<LocationCalendar>({
  today: stringValue,
  days: list(isLocationDay),
});

// LocationPoint 实际定位的坐标、精度和时间。
export interface LocationPoint {
  id: string;
  longitude: number;
  latitude: number;
  coordinateSystem: string;
  accuracyM: number;
  locatedAt: number;
  province: string;
  city: string;
  district: string;
  address: string;
}

// 按网关契约核对LocationPoint响应。
export const isLocationPoint = shape<LocationPoint>({
  id: stringValue,
  longitude: decimal,
  latitude: decimal,
  coordinateSystem: stringValue,
  accuracyM: decimal,
  locatedAt: integer,
  province: stringValue,
  city: stringValue,
  district: stringValue,
  address: stringValue,
});

// LocationLatest 单机最新定位，未定位时不返回定位点。
export interface LocationLatest {
  deviceId: string;
  point?: LocationPoint;
}

// 按网关契约核对LocationLatest响应。
export const isLocationLatest = shape<LocationLatest>({
  deviceId: stringValue,
  point: optional(isLocationPoint),
});

// LocationMap 按设备分页的定位结果。
export interface LocationMap {
  total: number;
  items: LocationLatest[];
}

// 按网关契约核对LocationMap响应。
export const isLocationMap = shape<LocationMap>({
  total: integer,
  items: list(isLocationLatest),
});

// LocationReview 两次定位的距离、精度与人工复核结论。
export interface LocationReview {
  id: string;
  deviceId: string;
  previous: LocationPoint;
  current: LocationPoint;
  distanceM: number;
  status: string;
  reviewedAt?: number;
  note: string;
}

// 按网关契约核对LocationReview响应。
export const isLocationReview = shape<LocationReview>({
  id: stringValue,
  deviceId: stringValue,
  previous: isLocationPoint,
  current: isLocationPoint,
  distanceM: decimal,
  status: stringValue,
  reviewedAt: optional(integer),
  note: stringValue,
});

// LocationReviews 位置复核分页。
export interface LocationReviews {
  total: number;
  items: LocationReview[];
}

// 按网关契约核对LocationReviews响应。
export const isLocationReviews = shape<LocationReviews>({
  total: integer,
  items: list(isLocationReview),
});

// LocationPage 查询分页。
export interface LocationPage {
  page?: number;
  pageSize?: number;
}

// LocationNewPolicy 新建策略。
export interface LocationNewPolicy {
  name: string;
  enabled: boolean;
  queryMode: string;
  intervalDays: number;
  maxIntervalDays: number;
  monthlyLimit: number;
}

// LocationEditPolicy 更新全局策略。
export interface LocationEditPolicy {
  id: string;
  name: string;
  enabled: boolean;
  queryMode: string;
  intervalDays: number;
  maxIntervalDays: number;
  monthlyLimit: number;
}

// LocationDevice 按设备查询。
export interface LocationDevice {
  id: string;
}

// LocationSet 配置单机策略和下次执行时间。
export interface LocationSet {
  id: string;
  policyId: string;
  enabled: boolean;
  nextAt?: number;
}

// LocationManual 为设备发起手动定位。
export interface LocationManual {
  id: string;
  requestId: string;
}

// LocationTaskQuery 按设备查询任务进度。
export interface LocationTaskQuery {
  id: string;
  requestId?: string;
  page?: number;
  pageSize?: number;
}

// LocationMapQuery 分页查询可见设备最新定位。
export interface LocationMapQuery {
  deviceId?: string;
  page?: number;
  pageSize?: number;
}

// LocationReviewQuery 查询位置变化复核记录。
export interface LocationReviewQuery {
  deviceId?: string;
  status?: string;
  page?: number;
  pageSize?: number;
}

// LocationDecision 提交位置变化人工结论。
export interface LocationDecision {
  id: string;
  status: string;
  note: string;
}

// 分页查询定位策略与当月用量。需要 location_policy.read。
export async function listLocationPolicies(
  input: LocationPage = {},
  signal?: AbortSignal,
): Promise<LocationPolicies> {
  return protectedRequest(
    "/api/v1/device-location/policies",
    { method: "GET", query: { page: input.page, pageSize: input.pageSize }, signal },
    isLocationPolicies,
  );
}

// 新建定位策略。需要 location_policy.write。
export async function createLocationPolicy(input: LocationNewPolicy): Promise<LocationSaved> {
  return protectedRequest(
    "/api/v1/device-location/policies",
    {
      method: "POST",
      body: {
        name: input.name,
        enabled: input.enabled,
        queryMode: input.queryMode,
        intervalDays: input.intervalDays,
        maxIntervalDays: input.maxIntervalDays,
        monthlyLimit: input.monthlyLimit,
      },
    },
    isLocationSaved,
  );
}

// 更新策略、总开关与月预算。需要 location_policy.write。
export async function updateLocationPolicy(input: LocationEditPolicy): Promise<LocationSaved> {
  return protectedRequest(
    `/api/v1/device-location/policies/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        enabled: input.enabled,
        queryMode: input.queryMode,
        intervalDays: input.intervalDays,
        maxIntervalDays: input.maxIntervalDays,
        monthlyLimit: input.monthlyLimit,
      },
    },
    isLocationSaved,
  );
}

// 查询设备定位设置。需要 location.read。
export async function getLocationSetting(
  input: LocationDevice,
  signal?: AbortSignal,
): Promise<LocationSetting> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is LocationSetting {
    return isLocationSetting(value) && value.deviceId === input.id;
  }
  return protectedRequest(
    `/api/v1/device-location/devices/${target(input.id)}/setting`,
    { method: "GET", signal },
    matches,
  );
}

// 设置单机自动定位。需要 location.configure。
export async function setLocationSetting(input: LocationSet): Promise<LocationSaved> {
  return protectedRequest(
    `/api/v1/device-location/devices/${target(input.id)}/setting`,
    {
      method: "PUT",
      body: { policyId: input.policyId, enabled: input.enabled, nextAt: input.nextAt },
    },
    isLocationSaved,
  );
}

// 按请求号发起手动定位。需要 location.request。
export async function requestLocation(input: LocationManual): Promise<LocationTask> {
  return protectedRequest(
    `/api/v1/device-location/devices/${target(input.id)}/tasks`,
    { method: "POST", body: { requestId: input.requestId } },
    isLocationTask,
  );
}

// 查询设备定位任务。需要 location.read。
export async function listLocationTasks(
  input: LocationTaskQuery,
  signal?: AbortSignal,
): Promise<LocationTasks> {
  // 单机任务列表及原请求回查均须符合请求范围，不展示混入的其他任务。
  function matches(value: unknown): value is LocationTasks {
    return (
      isLocationTasks(value) &&
      value.items.every(
        // 只在精确请求号非空时收窄到该次定位。
        (item) =>
          item.deviceId === input.id && (!input.requestId || item.requestId === input.requestId),
      )
    );
  }
  return protectedRequest(
    `/api/v1/device-location/devices/${target(input.id)}/tasks`,
    {
      method: "GET",
      query: { requestId: input.requestId, page: input.page, pageSize: input.pageSize },
      signal,
    },
    matches,
  );
}

// 查询九十天定位日历。需要 location.read。
export async function getLocationCalendar(
  input: LocationDevice,
  signal?: AbortSignal,
): Promise<LocationCalendar> {
  return protectedRequest(
    `/api/v1/device-location/devices/${target(input.id)}/calendar`,
    { method: "GET", signal },
    isLocationCalendar,
  );
}

// 分页查询设备最新位置。需要 location.read。
export async function listLatestLocations(
  input: LocationMapQuery = {},
  signal?: AbortSignal,
): Promise<LocationMap> {
  return protectedRequest(
    "/api/v1/device-location/latest",
    {
      method: "GET",
      query: { deviceId: input.deviceId, page: input.page, pageSize: input.pageSize },
      signal,
    },
    isLocationMap,
  );
}

// 查询疑似位置变化。需要 location.read。
export async function listLocationReviews(
  input: LocationReviewQuery = {},
  signal?: AbortSignal,
): Promise<LocationReviews> {
  return protectedRequest(
    "/api/v1/device-location/reviews",
    {
      method: "GET",
      query: {
        deviceId: input.deviceId,
        status: input.status,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isLocationReviews,
  );
}

// 确认迁移或位置未变。需要 location.review。
export async function decideLocationReview(input: LocationDecision): Promise<LocationSaved> {
  return protectedRequest(
    `/api/v1/device-location/reviews/${target(input.id)}`,
    { method: "PUT", body: { status: input.status, note: input.note } },
    isLocationSaved,
  );
}
