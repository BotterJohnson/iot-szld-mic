// 对照 iot-mic/api/desc/rhythm/drafts.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// RhythmVersionSummary 版本信息，未发布时省略首次发布时间。
export interface RhythmVersionSummary {
  id: string;
  version: string;
  name: string;
  status: string;
  isDefault: boolean;
  publishedAt?: number;
}

// 按网关契约核对RhythmVersionSummary响应。
export const isRhythmVersionSummary = shape<RhythmVersionSummary>({
  id: stringValue,
  version: stringValue,
  name: stringValue,
  status: stringValue,
  isDefault: bool,
  publishedAt: optional(integer),
});

// RhythmVersionList 分页版本列表。
export interface RhythmVersionList {
  total: number;
  items: RhythmVersionSummary[];
}

// 按网关契约核对RhythmVersionList响应。
export const isRhythmVersionList = shape<RhythmVersionList>({
  total: integer,
  items: list(isRhythmVersionSummary),
});

// RhythmSegment 分段频率单位为 0.1 Hz，位置从 1 开始。
export interface RhythmSegment {
  position: number;
  rateTenths: number;
  durationMinutes: number;
}

// 按网关契约核对RhythmSegment响应。
export const isRhythmSegment = shape<RhythmSegment>({
  position: integer,
  rateTenths: integer,
  durationMinutes: integer,
});

// RhythmLevelView 档位保留旧静态值及视图生成的数据区，未构成完整分段时数据区为空。
export interface RhythmLevelView {
  id: string;
  code: string;
  name: string;
  nameEn: string;
  staticRate: number;
  sortOrder: number;
  segments: RhythmSegment[];
  totalMinutes: number;
  prescriptionNo: number;
  payloadHex: string;
}

// 按网关契约核对RhythmLevelView响应。
export const isRhythmLevelView = shape<RhythmLevelView>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  nameEn: stringValue,
  staticRate: integer,
  sortOrder: integer,
  segments: list(isRhythmSegment),
  totalMinutes: integer,
  prescriptionNo: integer,
  payloadHex: stringValue,
});

// RhythmModeView 显示模式、适配条件和有序档位。
export interface RhythmModeView {
  id: string;
  code: string;
  name: string;
  nameEn: string;
  icon: string;
  background: string;
  sortOrder: number;
  modelIds: string[];
  capabilities: string[];
  levels: RhythmLevelView[];
}

// 按网关契约核对RhythmModeView响应。
export const isRhythmModeView = shape<RhythmModeView>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  nameEn: stringValue,
  icon: stringValue,
  background: stringValue,
  sortOrder: integer,
  modelIds: list(stringValue),
  capabilities: list(stringValue),
  levels: list(isRhythmLevelView),
});

// RhythmCategoryView 版本中的分类修订，包含冻结状态和当前顺序。
export interface RhythmCategoryView {
  id: string;
  code: string;
  revision: number;
  frozen: boolean;
  name: string;
  nameEn: string;
  icon: string;
  sortOrder: number;
  modes: RhythmModeView[];
}

// 按网关契约核对RhythmCategoryView响应。
export const isRhythmCategoryView = shape<RhythmCategoryView>({
  id: stringValue,
  code: stringValue,
  revision: integer,
  frozen: bool,
  name: stringValue,
  nameEn: stringValue,
  icon: stringValue,
  sortOrder: integer,
  modes: list(isRhythmModeView),
});

// RhythmVersionDetail 有序版本目录和分类修订。
export interface RhythmVersionDetail {
  id: string;
  version: string;
  name: string;
  status: string;
  isDefault: boolean;
  publishedAt?: number;
  categories: RhythmCategoryView[];
}

// 按网关契约核对RhythmVersionDetail响应。
export const isRhythmVersionDetail = shape<RhythmVersionDetail>({
  id: stringValue,
  version: stringValue,
  name: stringValue,
  status: stringValue,
  isDefault: bool,
  publishedAt: optional(integer),
  categories: list(isRhythmCategoryView),
});

// RhythmDraftResult 返回操作对象和版本主键。
export interface RhythmDraftResult {
  id: string;
  versionId: string;
}

// 按网关契约核对RhythmDraftResult响应。
export const isRhythmDraftResult = shape<RhythmDraftResult>({
  id: stringValue,
  versionId: stringValue,
});

// RhythmSegmentIssue 指明第几条输入及字段，序号 0 表示档位整体错误。
export interface RhythmSegmentIssue {
  index: number;
  field: string;
  reason: string;
}

// 按网关契约核对RhythmSegmentIssue响应。
export const isRhythmSegmentIssue = shape<RhythmSegmentIssue>({
  index: integer,
  field: stringValue,
  reason: stringValue,
});

// RhythmLevelCheck 预检通过时返回总分钟数，失败时返回所有字段问题。
export interface RhythmLevelCheck {
  valid: boolean;
  totalMinutes: number;
  issues: RhythmSegmentIssue[];
}

// 按网关契约核对RhythmLevelCheck响应。
export const isRhythmLevelCheck = shape<RhythmLevelCheck>({
  valid: bool,
  totalMinutes: integer,
  issues: list(isRhythmSegmentIssue),
});

// RhythmFitResult 模拟结果包含型号是否命中及缺失能力。
export interface RhythmFitResult {
  matched: boolean;
  modelMatched: boolean;
  missingCapabilities: string[];
}

// 按网关契约核对RhythmFitResult响应。
export const isRhythmFitResult = shape<RhythmFitResult>({
  matched: bool,
  modelMatched: bool,
  missingCapabilities: list(stringValue),
});

// RhythmVersionQuery 分页检索版本号、名称及状态。
export interface RhythmVersionQuery {
  keyword?: string;
  status?: string;
  page?: number;
  pageSize?: number;
}

// RhythmVersionTarget 读取指定版本的完整目录。
export interface RhythmVersionTarget {
  id: string;
}

// RhythmDraftCreate 创建版本草稿，按需复制某个来源版本。
export interface RhythmDraftCreate {
  version: string;
  name: string;
  sourceId?: string;
}

// RhythmDraftUpdate 编辑草稿版本号和名称。
export interface RhythmDraftUpdate {
  id: string;
  version: string;
  name: string;
}

// RhythmCategoryCreate 在草稿末端或指定顺序新增分类修订。
export interface RhythmCategoryCreate {
  id: string;
  code: string;
  name: string;
  nameEn: string;
  icon: string;
  sortOrder: number;
}

// RhythmCategoryTarget 选择当前版本中的分类。
export interface RhythmCategoryTarget {
  id: string;
  categoryId: string;
}

// RhythmCategoryContent 完整分类文案及可选图标，空串清除英文名或图标。
export interface RhythmCategoryContent {
  name: string;
  nameEn: string;
  icon: string;
}

// RhythmCategoryUpdate 调整目录顺序，可选替换未冻结修订的名称和图标。
export interface RhythmCategoryUpdate {
  id: string;
  categoryId: string;
  sortOrder: number;
  content?: RhythmCategoryContent;
}

// RhythmModeInput 新增或完整编辑一个模式，新增时省略模式主键。
export interface RhythmModeInput {
  id: string;
  categoryId: string;
  modeId?: string;
  code: string;
  name: string;
  nameEn: string;
  icon: string;
  background: string;
  sortOrder: number;
}

// RhythmModeTarget 选择当前版本中的模式。
export interface RhythmModeTarget {
  id: string;
  modeId: string;
}

// RhythmLevelInput 新增或完整编辑档位和连续分段，新增时省略档位主键。
export interface RhythmLevelInput {
  id: string;
  modeId: string;
  levelId?: string;
  code: string;
  name: string;
  nameEn: string;
  staticRate: number;
  sortOrder: number;
  segments: RhythmSegment[];
}

// RhythmLevelTarget 选择当前版本中的档位。
export interface RhythmLevelTarget {
  id: string;
  levelId: string;
}

// RhythmLevelPreview 预检静态频率及有序分段，按原顺序返回问题。
export interface RhythmLevelPreview {
  staticRate: number;
  segments: RhythmSegment[];
}

// RhythmFitInput 完整替换模式的型号清单及必需能力，空数组表示不限制。
export interface RhythmFitInput {
  id: string;
  modeId: string;
  modelIds: string[];
  capabilities: string[];
}

// RhythmFitPreview 以模拟型号与能力预览模式适配结果，省略型号表示未知。
export interface RhythmFitPreview {
  id: string;
  modeId: string;
  modelId?: string;
  capabilities: string[];
}

// 分页查看律动版本。需要 rhythm.read。
export async function listRhythmVersions(
  input: RhythmVersionQuery = {},
  signal?: AbortSignal,
): Promise<RhythmVersionList> {
  return protectedRequest(
    "/api/v1/rhythm/versions",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        status: input.status,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isRhythmVersionList,
  );
}

// 查看律动版本目录。需要 rhythm.read。
export async function getRhythmVersion(
  input: RhythmVersionTarget,
  signal?: AbortSignal,
): Promise<RhythmVersionDetail> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is RhythmVersionDetail {
    return isRhythmVersionDetail(value) && value.id === input.id;
  }
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}`,
    { method: "GET", signal },
    matches,
  );
}

// 新建律动草稿。需要 rhythm.write。
export async function createRhythmDraft(input: RhythmDraftCreate): Promise<RhythmDraftResult> {
  return protectedRequest(
    "/api/v1/rhythm/versions",
    {
      method: "POST",
      body: { version: input.version, name: input.name, sourceId: input.sourceId },
    },
    isRhythmDraftResult,
  );
}

// 编辑律动草稿。需要 rhythm.write。
export async function updateRhythmDraft(input: RhythmDraftUpdate): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}`,
    { method: "PUT", body: { version: input.version, name: input.name } },
    isRhythmDraftResult,
  );
}

// 新增律动分类。需要 rhythm.write。
export async function createRhythmCategory(
  input: RhythmCategoryCreate,
): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/categories`,
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        sortOrder: input.sortOrder,
      },
    },
    isRhythmDraftResult,
  );
}

// 复制分类为新修订。需要 rhythm.write。
export async function reviseRhythmCategory(
  input: RhythmCategoryTarget,
): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/categories/${target(input.categoryId)}/revise`,
    { method: "POST", body: {} },
    isRhythmDraftResult,
  );
}

// 编辑分类与目录顺序。需要 rhythm.write。
export async function updateRhythmCategory(
  input: RhythmCategoryUpdate,
): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/categories/${target(input.categoryId)}`,
    { method: "PUT", body: { sortOrder: input.sortOrder, content: input.content } },
    isRhythmDraftResult,
  );
}

// 移出律动分类。需要 rhythm.write。
export async function removeRhythmCategory(
  input: RhythmCategoryTarget,
): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/categories/${target(input.categoryId)}`,
    { method: "DELETE" },
    isRhythmDraftResult,
  );
}

// 保存律动模式。需要 rhythm.write。
export async function saveRhythmMode(input: RhythmModeInput): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/categories/${target(input.categoryId)}/modes`,
    {
      method: "PUT",
      body: {
        modeId: input.modeId,
        code: input.code,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        background: input.background,
        sortOrder: input.sortOrder,
      },
    },
    isRhythmDraftResult,
  );
}

// 移除律动模式。需要 rhythm.write。
export async function removeRhythmMode(input: RhythmModeTarget): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/modes/${target(input.modeId)}`,
    { method: "DELETE" },
    isRhythmDraftResult,
  );
}

// 保存档位及分段。需要 rhythm.write。
export async function saveRhythmLevel(input: RhythmLevelInput): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/modes/${target(input.modeId)}/levels`,
    {
      method: "PUT",
      body: {
        levelId: input.levelId,
        code: input.code,
        name: input.name,
        nameEn: input.nameEn,
        staticRate: input.staticRate,
        sortOrder: input.sortOrder,
        segments: input.segments,
      },
    },
    isRhythmDraftResult,
  );
}

// 移除档位及分段。需要 rhythm.write。
export async function removeRhythmLevel(input: RhythmLevelTarget): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/levels/${target(input.levelId)}`,
    { method: "DELETE" },
    isRhythmDraftResult,
  );
}

// 预检档位分段。需要 rhythm.read。
export async function previewRhythmLevel(
  input: RhythmLevelPreview,
  signal?: AbortSignal,
): Promise<RhythmLevelCheck> {
  return protectedRequest(
    "/api/v1/rhythm/level-preview",
    { method: "POST", body: { staticRate: input.staticRate, segments: input.segments }, signal },
    isRhythmLevelCheck,
  );
}

// 设置模式适配条件。需要 rhythm.write。
export async function setRhythmFit(input: RhythmFitInput): Promise<RhythmDraftResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/modes/${target(input.modeId)}/fit`,
    { method: "PUT", body: { modelIds: input.modelIds, capabilities: input.capabilities } },
    isRhythmDraftResult,
  );
}

// 模拟型号与能力适配。需要 rhythm.read。
export async function previewRhythmFit(
  input: RhythmFitPreview,
  signal?: AbortSignal,
): Promise<RhythmFitResult> {
  return protectedRequest(
    `/api/v1/rhythm/versions/${target(input.id)}/modes/${target(input.modeId)}/fit-preview`,
    { method: "POST", body: { modelId: input.modelId, capabilities: input.capabilities }, signal },
    isRhythmFitResult,
  );
}
