import { validId } from "./id";
import { ApiError } from "./request";
import { protectedRequest } from "./session";

// 仅按可读编号搜索，页码和页容量使用网关默认值时可省略。
export interface DeviceListQuery {
  keyword?: string;
  page?: number;
  pageSize?: number;
}

// 主键始终使用十进制文本，设备标识按字段权限返回。
export interface DeviceSummary {
  id: string;
  deviceNo?: string;
  sn?: string;
  name?: string;
}

// 设备列表按授权范围分页，总数由网关过滤后返回。
export interface DeviceList {
  items: DeviceSummary[];
  total: number;
}

// 心跳为 Unix 秒，缺键表示无字段权，空值表示尚未上报。
export interface DeviceDetail extends DeviceSummary {
  lastHeartbeatAt?: number | null;
  firmwareVersion?: string | null;
}

// 设备档案按首次激活、启用或停用区分生命周期状态。
export type DeviceStatus = "inactive" | "enabled" | "disabled";

// 组合查询按可读设备编号、状态、型号和分组筛选，再应用分页。
export interface DeviceSearchQuery extends DeviceListQuery {
  status?: DeviceStatus;
  modelId?: string;
  groupIds?: readonly string[];
  includeChildren?: boolean;
}

// 设备档案字段由网关逐设备裁剪，无权限或未填写时均省略。
export interface DeviceAsset extends DeviceSummary {
  modelId?: string;
  clientType?: string;
  languageCode?: string;
  bluetoothMac?: string;
  sensorMac?: string;
  iccid?: string;
  status?: DeviceStatus;
}

// 档案搜索结果提供经过权限和筛选条件计算的总数。
export interface DeviceSearchResult {
  items: DeviceAsset[];
  total: number;
}

// 连接状态采用服务端判定，缺少证据时表示未知。
export type DeviceConnectivity = "online" | "offline" | "unknown";

// 运行状态保留设备上报的使用、空闲或未知状态。
export type DeviceUsageState = "using" | "idle" | "unknown";

// 运行快照中的时间均为 Unix 毫秒，未上报的可选字段省略。
export interface DeviceSnapshot {
  reported: boolean;
  connectivity: DeviceConnectivity;
  lastHeartbeatAtMs?: number;
  lastReportedAtMs?: number;
  stateEventAtMs?: number;
  hardwareCode?: string;
  firmwareVersion?: string;
  usageState?: DeviceUsageState;
  rawRunStatus?: number;
  modeValue?: number;
  frequencyHz?: number;
  reportedSeconds?: number;
  light?: number;
  sound?: number;
}

// 核验主键和可选标识，保持历史负主键以及标识的前导零。
function isDeviceSummary(value: unknown): value is DeviceSummary {
  const item = value as Partial<DeviceSummary> | null;
  return (
    validId(item?.id) &&
    (item.deviceNo === undefined || typeof item.deviceNo === "string") &&
    (item.sn === undefined || typeof item.sn === "string") &&
    (item.name === undefined || typeof item.name === "string")
  );
}

// 接受越过末页时的空列表及仍然保留的总数。
function isDeviceList(value: unknown): value is DeviceList {
  const list = value as Partial<DeviceList> | null;
  return (
    typeof list?.total === "number" &&
    Number.isSafeInteger(list.total) &&
    list.total >= 0 &&
    Array.isArray(list.items) &&
    list.items.every(isDeviceSummary)
  );
}

// 校验快照字段的契约类型，同时保留缺键和未上报的差异。
function isDeviceDetail(value: unknown): value is DeviceDetail {
  if (!isDeviceSummary(value)) return false;
  const { lastHeartbeatAt, firmwareVersion } = value as DeviceDetail;
  return (
    (lastHeartbeatAt == null || Number.isSafeInteger(lastHeartbeatAt)) &&
    (firmwareVersion == null || typeof firmwareVersion === "string")
  );
}

// 可省略的文本字段保留原样，拒绝空值和其他错误类型。
function isOptionalString(value: unknown): boolean {
  return value === undefined || typeof value === "string";
}

// 可省略的时间与整数值保留零，拒绝损失浏览器精度的数字。
function isOptionalInteger(value: unknown): boolean {
  return value === undefined || Number.isSafeInteger(value);
}

// 校验有权限返回的档案字段，保持设备和型号主键的文本精度。
function isDeviceAsset(value: unknown): value is DeviceAsset {
  if (!isDeviceSummary(value)) return false;
  const { modelId, clientType, languageCode, bluetoothMac, sensorMac, iccid, status } =
    value as DeviceAsset;
  return (
    (modelId === undefined || validId(modelId)) &&
    [clientType, languageCode, bluetoothMac, sensorMac, iccid].every(isOptionalString) &&
    (status === undefined || status === "inactive" || status === "enabled" || status === "disabled")
  );
}

// 在写入查询缓存前校验搜索结果与每条档案。
function isDeviceSearchResult(value: unknown): value is DeviceSearchResult {
  return isDeviceList(value) && value.items.every(isDeviceAsset);
}

// 逐项检查已知的遥测值，并保留缺键与零值的区别。
function isDeviceSnapshot(value: unknown): value is DeviceSnapshot {
  const item = value as Partial<DeviceSnapshot> | null;
  if (typeof item?.reported !== "boolean") return false;
  const { connectivity, usageState } = item;
  return (
    (connectivity === "online" || connectivity === "offline" || connectivity === "unknown") &&
    (usageState === undefined ||
      usageState === "using" ||
      usageState === "idle" ||
      usageState === "unknown") &&
    [item.hardwareCode, item.firmwareVersion].every(isOptionalString) &&
    [
      item.lastHeartbeatAtMs,
      item.lastReportedAtMs,
      item.stateEventAtMs,
      item.rawRunStatus,
      item.modeValue,
      item.frequencyHz,
      item.reportedSeconds,
      item.light,
      item.sound,
    ].every(isOptionalInteger)
  );
}

// 搜索当前账号可读的 SN 或通信编号，由会话层取消过期请求。
export function getDevices(query: DeviceListQuery, signal?: AbortSignal): Promise<DeviceList> {
  const { keyword, page, pageSize } = query;
  return protectedRequest(
    "/api/v1/devices",
    { method: "GET", query: { keyword, page, pageSize }, signal },
    isDeviceList,
  );
}

// 按列表返回的稳定主键读取详情，确认结果属于同一台设备。
export async function getDevice(id: string, signal?: AbortSignal): Promise<DeviceDetail> {
  if (!validId(id)) throw new ApiError("invalid", "设备主键无效");

  // 用请求中的主键校验详情归属，避免展示错误设备的快照。
  function matchesDevice(value: unknown): value is DeviceDetail {
    return isDeviceDetail(value) && value.id === id;
  }

  return protectedRequest(`/api/v1/devices/${id}`, { method: "GET", signal }, matchesDevice);
}

// 按已授权的条件读取档案列表，搜索采用只读 POST 并支持取消。
export function searchDevices(
  query: DeviceSearchQuery,
  signal?: AbortSignal,
): Promise<DeviceSearchResult> {
  const { keyword, status, modelId, groupIds, includeChildren, page, pageSize } = query;
  return protectedRequest(
    "/api/v1/fleet/search",
    {
      method: "POST",
      body: { keyword, status, modelId, groupIds, includeChildren, page, pageSize },
      signal,
    },
    isDeviceSearchResult,
  );
}

// 设备切换时使用调用方信号取消快照查询，避免显示过期遥测。
export async function getDeviceSnapshot(id: string, signal?: AbortSignal): Promise<DeviceSnapshot> {
  if (!validId(id)) throw new ApiError("invalid", "设备主键无效");
  return protectedRequest(
    `/api/v1/devices/${id}/snapshot`,
    { method: "GET", signal },
    isDeviceSnapshot,
  );
}
