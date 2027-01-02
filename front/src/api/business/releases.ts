// 对照 iot-mic/api/desc/rhythm/releases.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";
import { isRhythmVersionDetail, type RhythmVersionDetail } from "./drafts";

// RhythmReleaseResult 返回操作后的状态及受影响的其他版本主键。
export interface RhythmReleaseResult {
  id: string;
  version: string;
  status: string;
  isDefault: boolean;
  previousDefaultId?: string;
  disabledId?: string;
}

// 按网关契约核对RhythmReleaseResult响应。
export const isRhythmReleaseResult = shape<RhythmReleaseResult>({
  id: stringValue,
  version: stringValue,
  status: stringValue,
  isDefault: bool,
  previousDefaultId: optional(stringValue),
  disabledId: optional(stringValue),
});

// RhythmReleaseTarget 仅从路径接收版本主键。
export interface RhythmReleaseTarget {
  id: string;
}

// RhythmRollbackTarget 指定回退目标和可选的待停用版本。
export interface RhythmRollbackTarget {
  id: string;
  disableId?: string;
}

// RhythmSelectionQuery 透传客户端数据版本，缺失或格式异常时使用已发布默认版。
export interface RhythmSelectionQuery {
  dataVersion?: string;
}

// 发布草稿或重新启用版本。需要 rhythm.publish。
export async function publishRhythmRelease(
  input: RhythmReleaseTarget,
): Promise<RhythmReleaseResult> {
  return protectedRequest(
    `/api/v1/rhythm/releases/${target(input.id)}/publish`,
    { method: "POST", body: {} },
    isRhythmReleaseResult,
  );
}

// 停用已发布版本。需要 rhythm.publish。
export async function disableRhythmRelease(
  input: RhythmReleaseTarget,
): Promise<RhythmReleaseResult> {
  return protectedRequest(
    `/api/v1/rhythm/releases/${target(input.id)}/disable`,
    { method: "POST", body: {} },
    isRhythmReleaseResult,
  );
}

// 切换已发布默认版。需要 rhythm.publish。
export async function setRhythmDefault(input: RhythmReleaseTarget): Promise<RhythmReleaseResult> {
  return protectedRequest(
    `/api/v1/rhythm/releases/${target(input.id)}/default`,
    { method: "POST", body: {} },
    isRhythmReleaseResult,
  );
}

// 将默认版回退至历史版本。需要 rhythm.publish。
export async function rollbackRhythmRelease(
  input: RhythmRollbackTarget,
): Promise<RhythmReleaseResult> {
  return protectedRequest(
    `/api/v1/rhythm/releases/${target(input.id)}/rollback`,
    { method: "POST", body: { disableId: input.disableId } },
    isRhythmReleaseResult,
  );
}

// 手动重建已发布目录缓存。需要 rhythm.refresh。
export async function refreshRhythmRelease(
  input: RhythmReleaseTarget,
): Promise<RhythmReleaseResult> {
  return protectedRequest(
    `/api/v1/rhythm/releases/${target(input.id)}/refresh`,
    { method: "POST", body: {} },
    isRhythmReleaseResult,
  );
}

// 按客户端版本预览已发布目录。需要 rhythm.read。
export async function selectRhythmRelease(
  input: RhythmSelectionQuery = {},
  signal?: AbortSignal,
): Promise<RhythmVersionDetail> {
  return protectedRequest(
    "/api/v1/rhythm/selection",
    { method: "GET", query: { dataVersion: input.dataVersion }, signal },
    isRhythmVersionDetail,
  );
}
