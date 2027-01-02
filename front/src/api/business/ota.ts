// 对照 iot-mic/api/desc/device/ota.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// OtaFirmware 固件版本及实际适配硬件。
export interface OtaFirmware {
  id: string;
  hardwareId: string;
  hardwareCode: string;
  version: string;
  fileId: string;
  sha256: string;
  releaseNotes: string;
  enabled: boolean;
}

// 按网关契约核对OtaFirmware响应。
export const isOtaFirmware = shape<OtaFirmware>({
  id: stringValue,
  hardwareId: stringValue,
  hardwareCode: stringValue,
  version: stringValue,
  fileId: stringValue,
  sha256: stringValue,
  releaseNotes: stringValue,
  enabled: bool,
});

// OtaFirmwares 查询固件清单。
export interface OtaFirmwares {
  total: number;
  items: OtaFirmware[];
}

// 按网关契约核对OtaFirmwares响应。
export const isOtaFirmwares = shape<OtaFirmwares>({
  total: integer,
  items: list(isOtaFirmware),
});

// OtaSaved 返回业务主键。
export interface OtaSaved {
  id: string;
}

// 按网关契约核对OtaSaved响应。
export const isOtaSaved = shape<OtaSaved>({
  id: stringValue,
});

// OtaPreference 返回自动或手动偏好及可选固件。
export interface OtaPreference {
  mode: string;
  firmwareId?: string;
}

// 按网关契约核对OtaPreference响应。
export const isOtaPreference = shape<OtaPreference>({
  mode: stringValue,
  firmwareId: optional(stringValue),
});

// OtaTargetView 逐台展示传输和后续心跳的独立证据。
export interface OtaTargetView {
  id: string;
  deviceId: string;
  batchId?: string;
  sequenceNo: number;
  batchStatus: string;
  status: string;
  reason: string;
  progress: number;
  confirmation: string;
  transferredAt?: number;
  protectedUntil?: number;
  reportedAt?: number;
  reportedVersion?: string;
  originalVersion?: string;
  reviewedAt?: number;
}

// 按网关契约核对OtaTargetView响应。
export const isOtaTargetView = shape<OtaTargetView>({
  id: stringValue,
  deviceId: stringValue,
  batchId: optional(stringValue),
  sequenceNo: integer,
  batchStatus: stringValue,
  status: stringValue,
  reason: stringValue,
  progress: integer,
  confirmation: stringValue,
  transferredAt: optional(integer),
  protectedUntil: optional(integer),
  reportedAt: optional(integer),
  reportedVersion: optional(stringValue),
  originalVersion: optional(stringValue),
  reviewedAt: optional(integer),
});

// OtaTaskView 返回任务版本及获准查看的逐台结果。
export interface OtaTaskView {
  id: string;
  version: string;
  status: string;
  items: OtaTargetView[];
}

// 按网关契约核对OtaTaskView响应。
export const isOtaTaskView = shape<OtaTaskView>({
  id: stringValue,
  version: stringValue,
  status: stringValue,
  items: list(isOtaTargetView),
});

// OtaTaskSummary 显示当前可见目标数量和未复核失败数量。
export interface OtaTaskSummary {
  id: string;
  version: string;
  status: string;
  total: number;
  pendingReview: number;
  createdAt: number;
}

// 按网关契约核对OtaTaskSummary响应。
export const isOtaTaskSummary = shape<OtaTaskSummary>({
  id: stringValue,
  version: stringValue,
  status: stringValue,
  total: integer,
  pendingReview: integer,
  createdAt: integer,
});

// OtaTasks 分页回查当前可见的任务。
export interface OtaTasks {
  total: number;
  items: OtaTaskSummary[];
}

// 按网关契约核对OtaTasks响应。
export const isOtaTasks = shape<OtaTasks>({
  total: integer,
  items: list(isOtaTaskSummary),
});

// OtaStoredFile 返回校验后可绑定的文件元数据。
export interface OtaStoredFile {
  id: string;
  sha256: string;
  size: number;
  mime: string;
}

// 按网关契约核对OtaStoredFile响应。
export const isOtaStoredFile = shape<OtaStoredFile>({
  id: stringValue,
  sha256: stringValue,
  size: integer,
  mime: stringValue,
});

// OtaImageData 返回受控图片内容及媒体类型。
export interface OtaImageData {
  contentBase64: string;
  mime: string;
}

// 按网关契约核对OtaImageData响应。
export const isOtaImageData = shape<OtaImageData>({
  contentBase64: stringValue,
  mime: stringValue,
});

// OtaPage 查询分页和可选的关键词。
export interface OtaPage {
  keyword?: string;
  page?: number;
  pageSize?: number;
}

// OtaNewFirmware 按硬件和文件主键登记固件。
export interface OtaNewFirmware {
  hardwareId: string;
  version: string;
  fileId: string;
  releaseNotes: string;
  enabled: boolean;
}

// OtaEditFirmware 更新说明和开关，使用前可换文件。
export interface OtaEditFirmware {
  id: string;
  fileId: string;
  releaseNotes: string;
  enabled: boolean;
}

// OtaDevice 按设备主键查询升级偏好。
export interface OtaDevice {
  id: string;
}

// OtaSetPreference 保存单机偏好，自动模式下不指定固件。
export interface OtaSetPreference {
  id: string;
  mode: string;
  firmwareId?: string;
}

// OtaPreview 预览去重后的逐台适配结果并建立待放行批次。
export interface OtaPreview {
  firmwareId: string;
  deviceIds: string[];
  batchSize: number;
}

// OtaTaskQuery 查看任务及逐台结果，可仅查待复核失败项。
export interface OtaTaskQuery {
  id: string;
  pendingOnly?: boolean;
}

// OtaTargetAction 指定目标或批次主键。
export interface OtaTargetAction {
  id: string;
}

// OtaUpload 上传固件原文及 SHA-256 校验值。
export interface OtaUpload {
  name: string;
  contentBase64: string;
  sha256: string;
}

// OtaImageUpload 为设备故障上传一张私有图片。
export interface OtaImageUpload {
  id: string;
  name: string;
  contentBase64: string;
}

// OtaImageQuery 按设备和已绑定的文件主键读取故障图。
export interface OtaImageQuery {
  id: string;
  fileId: string;
}

// 查询固件版本。需要 firmware.read。
export async function listFirmware(
  input: OtaPage = {},
  signal?: AbortSignal,
): Promise<OtaFirmwares> {
  return protectedRequest(
    "/api/v1/ota/firmware",
    {
      method: "GET",
      query: { keyword: input.keyword, page: input.page, pageSize: input.pageSize },
      signal,
    },
    isOtaFirmwares,
  );
}

// 登记已验证的固件。需要 firmware.write。
export async function createFirmware(input: OtaNewFirmware): Promise<OtaSaved> {
  return protectedRequest(
    "/api/v1/ota/firmware",
    {
      method: "POST",
      body: {
        hardwareId: input.hardwareId,
        version: input.version,
        fileId: input.fileId,
        releaseNotes: input.releaseNotes,
        enabled: input.enabled,
      },
    },
    isOtaSaved,
  );
}

// 维护固件及启用状态。需要 firmware.write。
export async function updateFirmware(input: OtaEditFirmware): Promise<OtaSaved> {
  return protectedRequest(
    `/api/v1/ota/firmware/${target(input.id)}`,
    {
      method: "PUT",
      body: { fileId: input.fileId, releaseNotes: input.releaseNotes, enabled: input.enabled },
    },
    isOtaSaved,
  );
}

// 读取升级偏好。需要 ota.read。
export async function getOtaSetting(
  input: OtaDevice,
  signal?: AbortSignal,
): Promise<OtaPreference> {
  return protectedRequest(
    `/api/v1/ota/settings/${target(input.id)}`,
    { method: "GET", signal },
    isOtaPreference,
  );
}

// 设置升级偏好。需要 ota.configure。
export async function setOtaSetting(input: OtaSetPreference): Promise<OtaSaved> {
  return protectedRequest(
    `/api/v1/ota/settings/${target(input.id)}`,
    { method: "PUT", body: { mode: input.mode, firmwareId: input.firmwareId } },
    isOtaSaved,
  );
}

// 预览升级目标并保存待放行批次。需要 firmware.upgrade。
export async function previewOta(input: OtaPreview): Promise<OtaTaskView> {
  return protectedRequest(
    "/api/v1/ota/tasks",
    {
      method: "POST",
      body: {
        firmwareId: input.firmwareId,
        deviceIds: input.deviceIds,
        batchSize: input.batchSize,
      },
    },
    isOtaTaskView,
  );
}

// 查询有权查看的升级任务。需要 ota.read。
export async function listOtaTasks(input: OtaPage = {}, signal?: AbortSignal): Promise<OtaTasks> {
  return protectedRequest(
    "/api/v1/ota/tasks",
    {
      method: "GET",
      query: { keyword: input.keyword, page: input.page, pageSize: input.pageSize },
      signal,
    },
    isOtaTasks,
  );
}

// 查看传输进度和心跳证据。需要 ota.read。
export async function getOtaTask(input: OtaTaskQuery, signal?: AbortSignal): Promise<OtaTaskView> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is OtaTaskView {
    return isOtaTaskView(value) && value.id === input.id;
  }
  return protectedRequest(
    `/api/v1/ota/tasks/${target(input.id)}`,
    { method: "GET", query: { pendingOnly: input.pendingOnly }, signal },
    matches,
  );
}

// 放行或继续灰度批次。需要 firmware.upgrade。
export async function releaseOtaBatch(input: OtaTargetAction): Promise<OtaSaved> {
  return protectedRequest(
    `/api/v1/ota/batches/${target(input.id)}/release`,
    { method: "POST", body: {} },
    isOtaSaved,
  );
}

// 暂停后续领取。需要 firmware.upgrade。
export async function pauseOtaBatch(input: OtaTargetAction): Promise<OtaSaved> {
  return protectedRequest(
    `/api/v1/ota/batches/${target(input.id)}/pause`,
    { method: "POST", body: {} },
    isOtaSaved,
  );
}

// 复核失败或版本不符的目标。需要 ota.review。
export async function reviewOtaTarget(input: OtaTargetAction): Promise<OtaSaved> {
  return protectedRequest(
    `/api/v1/ota/targets/${target(input.id)}/review`,
    { method: "POST", body: {} },
    isOtaSaved,
  );
}

// 上传私有固件文件。需要 firmware.write。
export async function uploadFirmware(input: OtaUpload): Promise<OtaStoredFile> {
  return protectedRequest(
    "/api/v1/ota/files",
    {
      method: "POST",
      body: { name: input.name, contentBase64: input.contentBase64, sha256: input.sha256 },
    },
    isOtaStoredFile,
  );
}

// 上传私有故障图片。需要 device_fault.report。
export async function uploadFaultImage(input: OtaImageUpload): Promise<OtaStoredFile> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/fault-images`,
    { method: "POST", body: { name: input.name, contentBase64: input.contentBase64 } },
    isOtaStoredFile,
  );
}

// 查看已绑定的故障图片。需要 device_fault.read。
export async function getFaultImage(
  input: OtaImageQuery,
  signal?: AbortSignal,
): Promise<OtaImageData> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/fault-images/${target(input.fileId)}`,
    { method: "GET", signal },
    isOtaImageData,
  );
}
