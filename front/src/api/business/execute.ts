// 对照 iot-mic/api/desc/rhythm/execute.api 的管理端契约，保留每个动作独立的输入与结果。
import { integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// RhythmCatalogLevel 设备可用的静态参数或动态数据区。
export interface RhythmCatalogLevel {
  id: string;
  name: string;
  nameEn: string;
  totalMinutes: number;
  staticRate?: number;
  prescriptionNo?: number;
  payloadHex?: string;
}

// 按网关契约核对RhythmCatalogLevel响应。
export const isRhythmCatalogLevel = shape<RhythmCatalogLevel>({
  id: stringValue,
  name: stringValue,
  nameEn: stringValue,
  totalMinutes: integer,
  staticRate: optional(integer),
  prescriptionNo: optional(integer),
  payloadHex: optional(stringValue),
});

// RhythmCatalogMode 经适配筛选的模式。
export interface RhythmCatalogMode {
  id: string;
  name: string;
  nameEn: string;
  icon: string;
  background: string;
  levels: RhythmCatalogLevel[];
}

// 按网关契约核对RhythmCatalogMode响应。
export const isRhythmCatalogMode = shape<RhythmCatalogMode>({
  id: stringValue,
  name: stringValue,
  nameEn: stringValue,
  icon: stringValue,
  background: stringValue,
  levels: list(isRhythmCatalogLevel),
});

// RhythmCatalogCategory 包含可用模式的分类。
export interface RhythmCatalogCategory {
  id: string;
  name: string;
  nameEn: string;
  icon: string;
  modes: RhythmCatalogMode[];
}

// 按网关契约核对RhythmCatalogCategory响应。
export const isRhythmCatalogCategory = shape<RhythmCatalogCategory>({
  id: stringValue,
  name: stringValue,
  nameEn: stringValue,
  icon: stringValue,
  modes: list(isRhythmCatalogMode),
});

// RhythmCatalog 返回版本和协议，不产生执行状态。
export interface RhythmCatalog {
  versionId: string;
  version: string;
  protocol: string;
  categories: RhythmCatalogCategory[];
}

// 按网关契约核对RhythmCatalog响应。
export const isRhythmCatalog = shape<RhythmCatalog>({
  versionId: stringValue,
  version: stringValue,
  protocol: stringValue,
  categories: list(isRhythmCatalogCategory),
});

// RhythmCommand 显示设备命令流水和应答状态。
export interface RhythmCommand {
  id: string;
  requestId: string;
  status: string;
  protocol: string;
}

// 按网关契约核对RhythmCommand响应。
export const isRhythmCommand = shape<RhythmCommand>({
  id: stringValue,
  requestId: stringValue,
  status: stringValue,
  protocol: stringValue,
});

// RhythmCatalogQuery 按设备和客户端数据版本查询目录。
export interface RhythmCatalogQuery {
  id: string;
  dataVersion?: string;
}

// RhythmSendRequest 通过请求号关联已发布版本和档位。
export interface RhythmSendRequest {
  id: string;
  dataVersion?: string;
  versionId: string;
  levelId: string;
  requestId: string;
}

// 查询指定设备的可用律动目录。需要 rhythm_device.read。
export async function getRhythmCatalog(
  input: RhythmCatalogQuery,
  signal?: AbortSignal,
): Promise<RhythmCatalog> {
  return protectedRequest(
    `/api/v1/rhythm/devices/${target(input.id)}/catalog`,
    { method: "GET", query: { dataVersion: input.dataVersion }, signal },
    isRhythmCatalog,
  );
}

// 按档位生成并分派律动命令。需要 rhythm_device.send。
export async function sendRhythmLevel(input: RhythmSendRequest): Promise<RhythmCommand> {
  return protectedRequest(
    `/api/v1/rhythm/devices/${target(input.id)}/dispatch`,
    {
      method: "POST",
      body: {
        dataVersion: input.dataVersion,
        versionId: input.versionId,
        levelId: input.levelId,
        requestId: input.requestId,
      },
    },
    isRhythmCommand,
  );
}
