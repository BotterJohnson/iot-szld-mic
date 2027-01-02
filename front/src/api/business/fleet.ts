// 对照 iot-mic/api/desc/device/fleet.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// FleetDevice 返回当前角色可见的档案，字段无权或未填写时省略。
export interface FleetDevice {
  id: string;
  deviceNo?: string;
  sn?: string;
  name?: string;
  modelId?: string;
  clientType?: string;
  languageCode?: string;
  bluetoothMac?: string;
  sensorMac?: string;
  iccid?: string;
  status?: string;
}

// 按网关契约核对FleetDevice响应。
export const isFleetDevice = shape<FleetDevice>({
  id: stringValue,
  deviceNo: optional(stringValue),
  sn: optional(stringValue),
  name: optional(stringValue),
  modelId: optional(stringValue),
  clientType: optional(stringValue),
  languageCode: optional(stringValue),
  bluetoothMac: optional(stringValue),
  sensorMac: optional(stringValue),
  iccid: optional(stringValue),
  status: optional(stringValue),
});

// FleetResult 返回成功写入的业务主键。
export interface FleetResult {
  id: string;
}

// 按网关契约核对FleetResult响应。
export const isFleetResult = shape<FleetResult>({
  id: stringValue,
});

// FleetDelta 预览归类前后每项能力与单机例外的实际值。
export interface FleetDelta {
  id: string;
  code: string;
  name: string;
  before: boolean;
  after: boolean;
  override?: boolean;
}

// 按网关契约核对FleetDelta响应。
export const isFleetDelta = shape<FleetDelta>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  before: bool,
  after: bool,
  override: optional(bool),
});

// FleetPreview 返回可用于一次确认的档案和能力配置快照摘要。
export interface FleetPreview {
  confirmation: string;
  items: FleetDelta[];
}

// 按网关契约核对FleetPreview响应。
export const isFleetPreview = shape<FleetPreview>({
  confirmation: stringValue,
  items: list(isFleetDelta),
});

// FleetCode 仅按可见标识生成扫码载荷和 PNG。
export interface FleetCode {
  payload: string;
  pngBase64: string;
}

// 按网关契约核对FleetCode响应。
export const isFleetCode = shape<FleetCode>({
  payload: stringValue,
  pngBase64: stringValue,
});

// FleetImportRow 返回导入行号、成功主键或稳定失败代码。
export interface FleetImportRow {
  row: number;
  id?: string;
  error?: string;
}

// 按网关契约核对FleetImportRow响应。
export const isFleetImportRow = shape<FleetImportRow>({
  row: integer,
  id: optional(stringValue),
  error: optional(stringValue),
});

// FleetImportData 按输入顺序保留导入成功和失败行。
export interface FleetImportData {
  rows: FleetImportRow[];
}

// 按网关契约核对FleetImportData响应。
export const isFleetImportData = shape<FleetImportData>({
  rows: list(isFleetImportRow),
});

// FleetExportData 返回授权档案导出总数和当前页的 CSV 文本。
export interface FleetExportData {
  total: number;
  csv: string;
}

// 按网关契约核对FleetExportData响应。
export const isFleetExportData = shape<FleetExportData>({
  total: integer,
  csv: stringValue,
});

// FleetCapability 展示能力总开关、型号默认值、单机覆盖和最终效果。
export interface FleetCapability {
  id: string;
  code: string;
  name: string;
  enabled: boolean;
  modelDefault: boolean;
  override?: boolean;
  reason?: string;
  effective: boolean;
}

// 按网关契约核对FleetCapability响应。
export const isFleetCapability = shape<FleetCapability>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  enabled: bool,
  modelDefault: bool,
  override: optional(bool),
  reason: optional(stringValue),
  effective: bool,
});

// FleetCapabilities 列出能力字典或型号及单机的实际配置。
export interface FleetCapabilities {
  items: FleetCapability[];
}

// 按网关契约核对FleetCapabilities响应。
export const isFleetCapabilities = shape<FleetCapabilities>({
  items: list(isFleetCapability),
});

// FleetImpact 统计型号默认值变更对未被覆盖设备的实际影响。
export interface FleetImpact {
  affected: number;
  confirmation: string;
}

// 按网关契约核对FleetImpact响应。
export const isFleetImpact = shape<FleetImpact>({
  affected: integer,
  confirmation: stringValue,
});

// FleetGroup 返回分组的直接父级及本身状态。
export interface FleetGroup {
  id: string;
  code: string;
  name: string;
  parentId?: string;
  enabled: boolean;
}

// 按网关契约核对FleetGroup响应。
export const isFleetGroup = shape<FleetGroup>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  parentId: optional(stringValue),
  enabled: bool,
});

// FleetGroups 列出设备分组或设备的直接所属组。
export interface FleetGroups {
  items: FleetGroup[];
}

// 按网关契约核对FleetGroups响应。
export const isFleetGroups = shape<FleetGroups>({
  items: list(isFleetGroup),
});

// FleetEvent 记录创建、首次激活、禁用和恢复的来源与原因。
export interface FleetEvent {
  eventId: string;
  fromStatus?: string;
  toStatus: string;
  operatorId?: string;
  reason: string;
  occurredAt: number;
}

// 按网关契约核对FleetEvent响应。
export const isFleetEvent = shape<FleetEvent>({
  eventId: stringValue,
  fromStatus: optional(stringValue),
  toStatus: stringValue,
  operatorId: optional(stringValue),
  reason: stringValue,
  occurredAt: integer,
});

// FleetEvents 按时间倒序分页展示设备生命周期记录。
export interface FleetEvents {
  total: number;
  items: FleetEvent[];
}

// 按网关契约核对FleetEvents响应。
export const isFleetEvents = shape<FleetEvents>({
  total: integer,
  items: list(isFleetEvent),
});

// FleetTargetRequest 指定设备、型号或目录主键。
export interface FleetTargetRequest {
  id: string;
}

// FleetFields 按字段提交档案，空字符串清空非必填项，空型号表示解除绑定。
export interface FleetFields {
  deviceNo?: string;
  sn?: string;
  name?: string;
  modelId?: string;
  clientType?: string;
  languageCode?: string;
  bluetoothMac?: string;
  sensorMac?: string;
  iccid?: string;
}

// FleetCreateRequest 按提交字段建档并生成初始事件。
export interface FleetCreateRequest {
  fields: FleetFields;
}

// FleetUpdateRequest 修改一台设备的指定字段，涉及型号变更时须传预览确认值。
export interface FleetUpdateRequest {
  id: string;
  fields: FleetFields;
  confirmation?: string;
}

// FleetPreviewRequest 预览切换到目标型号或解除绑定的效果。
export interface FleetPreviewRequest {
  id: string;
  modelId: string;
}

// FleetCodeRequest 选择二维码使用的可见标识 sn 或 device_no。
export interface FleetCodeRequest {
  id: string;
  field: string;
}

// FleetScanRequest 按二维码文本精确查找可见设备。
export interface FleetScanRequest {
  payload: string;
}

// FleetImportRequest 一次导入最多 200 行，按行隔离业务错误，成功行统一提交。
export interface FleetImportRequest {
  rows: FleetFields[];
}

// FleetSearchRequest 按可读编号、状态、型号和分组筛选，可显式包含下级。
export interface FleetSearchRequest {
  keyword?: string;
  status?: string;
  modelId?: string;
  groupIds?: string[];
  includeChildren?: boolean;
  page?: number;
  pageSize?: number;
}

// FleetCapabilityCreateRequest 登记新的全局能力字典。
export interface FleetCapabilityCreateRequest {
  code: string;
  name: string;
  enabled: boolean;
}

// FleetCapabilityUpdateRequest 更新能力名称和总开关。
export interface FleetCapabilityUpdateRequest {
  id: string;
  name: string;
  enabled: boolean;
}

// FleetDefaultRequest 预览型号默认开关变更。
export interface FleetDefaultRequest {
  id: string;
  capabilityId: string;
  enabled: boolean;
}

// FleetConfirmDefaultRequest 确认并保存型号默认开关变更。
export interface FleetConfirmDefaultRequest {
  id: string;
  capabilityId: string;
  enabled: boolean;
  confirmation: string;
}

// FleetOverrideRequest 按设备覆盖能力，必须注明依据。
export interface FleetOverrideRequest {
  id: string;
  capabilityId: string;
  enabled: boolean;
  reason: string;
}

// FleetResetRequest 移除指定单机例外，恢复当前型号默认值。
export interface FleetResetRequest {
  id: string;
  capabilityId: string;
}

// FleetGroupCreateRequest 新增分组，根组的 parentId 传空字符串。
export interface FleetGroupCreateRequest {
  parentId: string;
  code: string;
  name: string;
  enabled: boolean;
}

// FleetGroupUpdateRequest 变更直接父组、名称和启用状态。
export interface FleetGroupUpdateRequest {
  id: string;
  parentId: string;
  name: string;
  enabled: boolean;
}

// FleetMembersRequest 替换设备直接所属组，空数组表示移出全部组。
export interface FleetMembersRequest {
  id: string;
  groupIds: string[];
}

// FleetActivateRequest 使用唯一事件号首次激活设备。
export interface FleetActivateRequest {
  id: string;
  eventId: string;
  reason: string;
}

// FleetStatusRequest 禁用或恢复设备，事件号用于核对重复请求。
export interface FleetStatusRequest {
  id: string;
  eventId: string;
  enabled: boolean;
  reason: string;
}

// FleetHistoryRequest 分页查询生命周期记录。
export interface FleetHistoryRequest {
  id: string;
  page?: number;
  pageSize?: number;
}

// 读取有权查看的设备档案。需要 device.read。
export async function getFleetDevice(
  input: FleetTargetRequest,
  signal?: AbortSignal,
): Promise<FleetDevice> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is FleetDevice {
    return isFleetDevice(value) && value.id === input.id;
  }
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}`,
    { method: "GET", signal },
    matches,
  );
}

// 新建设备档案。需要 device.create。
export async function createFleetDevice(input: FleetCreateRequest): Promise<FleetResult> {
  return protectedRequest(
    "/api/v1/fleet/devices",
    { method: "POST", body: { fields: input.fields } },
    isFleetResult,
  );
}

// 修改设备档案。需要 device.update。
export async function updateFleetDevice(input: FleetUpdateRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}`,
    { method: "PUT", body: { fields: input.fields, confirmation: input.confirmation } },
    isFleetResult,
  );
}

// 预览改型号后的能力。需要 device.update。
export async function previewFleetModel(
  input: FleetPreviewRequest,
  signal?: AbortSignal,
): Promise<FleetPreview> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/model-preview`,
    { method: "POST", body: { modelId: input.modelId }, signal },
    isFleetPreview,
  );
}

// 生成设备二维码。需要 device.read。
export async function getFleetCode(
  input: FleetCodeRequest,
  signal?: AbortSignal,
): Promise<FleetCode> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/qr`,
    { method: "GET", query: { field: input.field }, signal },
    isFleetCode,
  );
}

// 扫码回查原档案。需要 device.read。
export async function scanFleetCode(
  input: FleetScanRequest,
  signal?: AbortSignal,
): Promise<FleetDevice> {
  return protectedRequest(
    "/api/v1/fleet/scan",
    { method: "POST", body: { payload: input.payload }, signal },
    isFleetDevice,
  );
}

// 逐行导入设备并生成建档事件。需要 device.import。
export async function importFleetDevices(input: FleetImportRequest): Promise<FleetImportData> {
  return protectedRequest(
    "/api/v1/fleet/import",
    { method: "POST", body: { rows: input.rows } },
    isFleetImportData,
  );
}

// 按范围和字段导出档案。需要 device.export。
export async function exportFleetDevices(
  input: FleetSearchRequest = {},
  signal?: AbortSignal,
): Promise<FleetExportData> {
  return protectedRequest(
    "/api/v1/fleet/export",
    {
      method: "POST",
      body: {
        keyword: input.keyword,
        status: input.status,
        modelId: input.modelId,
        groupIds: input.groupIds,
        includeChildren: input.includeChildren,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isFleetExportData,
  );
}

// 查询全局能力字典。需要 device_catalog.read。
export async function listFleetCapabilities(signal?: AbortSignal): Promise<FleetCapabilities> {
  return protectedRequest(
    "/api/v1/fleet/capabilities",
    { method: "GET", signal },
    isFleetCapabilities,
  );
}

// 新增能力。需要 device_catalog.write。
export async function createFleetCapability(
  input: FleetCapabilityCreateRequest,
): Promise<FleetResult> {
  return protectedRequest(
    "/api/v1/fleet/capabilities",
    { method: "POST", body: { code: input.code, name: input.name, enabled: input.enabled } },
    isFleetResult,
  );
}

// 维护能力总开关。需要 device_catalog.write。
export async function updateFleetCapability(
  input: FleetCapabilityUpdateRequest,
): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/capabilities/${target(input.id)}`,
    { method: "PUT", body: { name: input.name, enabled: input.enabled } },
    isFleetResult,
  );
}

// 查询型号能力默认配置。需要 device_catalog.read。
export async function getFleetDefaults(
  input: FleetTargetRequest,
  signal?: AbortSignal,
): Promise<FleetCapabilities> {
  return protectedRequest(
    `/api/v1/fleet/models/${target(input.id)}/capabilities`,
    { method: "GET", signal },
    isFleetCapabilities,
  );
}

// 预览型号能力变更影响。需要 device_catalog.write。
export async function previewFleetDefault(
  input: FleetDefaultRequest,
  signal?: AbortSignal,
): Promise<FleetImpact> {
  return protectedRequest(
    `/api/v1/fleet/models/${target(input.id)}/capability-preview`,
    { method: "POST", body: { capabilityId: input.capabilityId, enabled: input.enabled }, signal },
    isFleetImpact,
  );
}

// 确认型号能力默认设置。需要 device_catalog.write。
export async function setFleetDefault(input: FleetConfirmDefaultRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/models/${target(input.id)}/capabilities`,
    {
      method: "PUT",
      body: {
        capabilityId: input.capabilityId,
        enabled: input.enabled,
        confirmation: input.confirmation,
      },
    },
    isFleetResult,
  );
}

// 查看单机能力。需要 device.read。
export async function getFleetCapabilities(
  input: FleetTargetRequest,
  signal?: AbortSignal,
): Promise<FleetCapabilities> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/capabilities`,
    { method: "GET", signal },
    isFleetCapabilities,
  );
}

// 设置单机例外。需要 device.capability。
export async function setFleetOverride(input: FleetOverrideRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/overrides`,
    {
      method: "PUT",
      body: { capabilityId: input.capabilityId, enabled: input.enabled, reason: input.reason },
    },
    isFleetResult,
  );
}

// 恢复当前型号默认值。需要 device.capability。
export async function removeFleetOverride(input: FleetResetRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/overrides`,
    { method: "DELETE", query: { capabilityId: input.capabilityId } },
    isFleetResult,
  );
}

// 读取设备分组树。需要 device_catalog.read。
export async function listFleetGroups(signal?: AbortSignal): Promise<FleetGroups> {
  return protectedRequest("/api/v1/fleet/groups", { method: "GET", signal }, isFleetGroups);
}

// 创建设备组。需要 device_catalog.write。
export async function createFleetGroup(input: FleetGroupCreateRequest): Promise<FleetResult> {
  return protectedRequest(
    "/api/v1/fleet/groups",
    {
      method: "POST",
      body: {
        parentId: input.parentId,
        code: input.code,
        name: input.name,
        enabled: input.enabled,
      },
    },
    isFleetResult,
  );
}

// 修改设备组或移动父级。需要 device_catalog.write。
export async function updateFleetGroup(input: FleetGroupUpdateRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/groups/${target(input.id)}`,
    { method: "PUT", body: { parentId: input.parentId, name: input.name, enabled: input.enabled } },
    isFleetResult,
  );
}

// 查看设备的直接所属组。需要 device.read。
export async function getFleetGroups(
  input: FleetTargetRequest,
  signal?: AbortSignal,
): Promise<FleetGroups> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/groups`,
    { method: "GET", signal },
    isFleetGroups,
  );
}

// 修改设备分组关系。需要 device.members。
export async function setFleetGroups(input: FleetMembersRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/groups`,
    { method: "PUT", body: { groupIds: input.groupIds } },
    isFleetResult,
  );
}

// 首次激活设备。需要 device.activate。
export async function activateFleetDevice(input: FleetActivateRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/activation`,
    { method: "POST", body: { eventId: input.eventId, reason: input.reason } },
    isFleetResult,
  );
}

// 禁用或恢复设备。需要 device.status。
export async function setFleetStatus(input: FleetStatusRequest): Promise<FleetResult> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/status`,
    {
      method: "PUT",
      body: { eventId: input.eventId, enabled: input.enabled, reason: input.reason },
    },
    isFleetResult,
  );
}

// 查询设备生命周期记录。需要 device.read。
export async function getFleetHistory(
  input: FleetHistoryRequest,
  signal?: AbortSignal,
): Promise<FleetEvents> {
  return protectedRequest(
    `/api/v1/fleet/devices/${target(input.id)}/history`,
    { method: "GET", query: { page: input.page, pageSize: input.pageSize }, signal },
    isFleetEvents,
  );
}
