// 对照 iot-mic/api/desc/rhythm/media.api 的管理端契约，保留每个动作独立的输入与结果。
import { integer, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// RhythmMediaSaved 显示可供目录引用的文件主键和核验结果。
export interface RhythmMediaSaved {
  id: string;
  mime: string;
  size: number;
  sha256: string;
}

// 按网关契约核对RhythmMediaSaved响应。
export const isRhythmMediaSaved = shape<RhythmMediaSaved>({
  id: stringValue,
  mime: stringValue,
  size: integer,
  sha256: stringValue,
});

// RhythmMediaContent 按权限返回文件原文和类型。
export interface RhythmMediaContent {
  mime: string;
  contentBase64: string;
}

// 按网关契约核对RhythmMediaContent响应。
export const isRhythmMediaContent = shape<RhythmMediaContent>({
  mime: stringValue,
  contentBase64: stringValue,
});

// RhythmMediaUpload 提交文件名称和标准 Base64。
export interface RhythmMediaUpload {
  name: string;
  contentBase64: string;
}

// RhythmMediaTarget 按主键查询已验证文件。
export interface RhythmMediaTarget {
  id: string;
}

// 上传律动媒体。需要 rhythm_media.write。
export async function uploadRhythmMedia(input: RhythmMediaUpload): Promise<RhythmMediaSaved> {
  return protectedRequest(
    "/api/v1/rhythm/media",
    { method: "POST", body: { name: input.name, contentBase64: input.contentBase64 } },
    isRhythmMediaSaved,
  );
}

// 读取律动媒体。需要 rhythm_media.read。
export async function getRhythmMedia(
  input: RhythmMediaTarget,
  signal?: AbortSignal,
): Promise<RhythmMediaContent> {
  return protectedRequest(
    `/api/v1/rhythm/media/${target(input.id)}`,
    { method: "GET", signal },
    isRhythmMediaContent,
  );
}
