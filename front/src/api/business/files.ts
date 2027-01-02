// 对照 iot-mic/api/desc/platform/files.api 的管理端契约，保留每个动作独立的输入与结果。
import {
  bool,
  integer,
  list,
  optional,
  shape,
  stringValue,
  target,
  ticketPart,
} from "../business-guards";
import { protectedRequest } from "../session";

// FileCategoryInfo 展示分类状态及属性。
export interface FileCategoryInfo {
  id: string;
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// 按网关契约核对FileCategoryInfo响应。
export const isFileCategoryInfo = shape<FileCategoryInfo>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  description: optional(stringValue),
  sortOrder: integer,
  enabled: bool,
});

// FileCategoryList 按顺序返回分类清单。
export interface FileCategoryList {
  total: number;
  items: FileCategoryInfo[];
}

// 按网关契约核对FileCategoryList响应。
export const isFileCategoryList = shape<FileCategoryList>({
  total: integer,
  items: list(isFileCategoryInfo),
});

// FileCategorySaved 返回已保存的分类主键。
export interface FileCategorySaved {
  id: string;
}

// 按网关契约核对FileCategorySaved响应。
export const isFileCategorySaved = shape<FileCategorySaved>({
  id: stringValue,
});

// PrivateFileInfo 查看文件状态与校验摘要，不返回存储位置。
export interface PrivateFileInfo {
  id: string;
  categoryId: string;
  name: string;
  size: number;
  mime: string;
  sha256: string;
  status: string;
  uploadedBy?: string;
  createdAt: number;
  verifiedAt?: number;
  deletedAt?: number;
}

// 按网关契约核对PrivateFileInfo响应。
export const isPrivateFileInfo = shape<PrivateFileInfo>({
  id: stringValue,
  categoryId: stringValue,
  name: stringValue,
  size: integer,
  mime: stringValue,
  sha256: stringValue,
  status: stringValue,
  uploadedBy: optional(stringValue),
  createdAt: integer,
  verifiedAt: optional(integer),
  deletedAt: optional(integer),
});

// PrivateFileList 返回授权范围内的文件元数据。
export interface PrivateFileList {
  total: number;
  items: PrivateFileInfo[];
}

// 按网关契约核对PrivateFileList响应。
export const isPrivateFileList = shape<PrivateFileList>({
  total: integer,
  items: list(isPrivateFileInfo),
});

// PrivateFileLink 返回绑定用户与文件的短时地址。
export interface PrivateFileLink {
  url: string;
  expiresAt: number;
}

// 按网关契约核对PrivateFileLink响应。
export const isPrivateFileLink = shape<PrivateFileLink>({
  url: stringValue,
  expiresAt: integer,
});

// PrivateFileContent 返回复核通过的文件及摘要。
export interface PrivateFileContent {
  name: string;
  mime: string;
  sha256: string;
  contentBase64: string;
}

// 按网关契约核对PrivateFileContent响应。
export const isPrivateFileContent = shape<PrivateFileContent>({
  name: stringValue,
  mime: stringValue,
  sha256: stringValue,
  contentBase64: stringValue,
});

// FileCategoryFilter 筛选私有文件分类。
export interface FileCategoryFilter {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
}

// NewFileCategory 创建分类，编码不可重复。
export interface NewFileCategory {
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// EditFileCategory 更新名称、说明、顺序及启用状态。
export interface EditFileCategory {
  id: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// PrivateFileFilter 筛选授权范围内的文件。
export interface PrivateFileFilter {
  keyword?: string;
  categoryId?: string;
  status?: string;
  page?: number;
  pageSize?: number;
}

// PrivateFileUpload 上传后核验文件内容及摘要。
export interface PrivateFileUpload {
  categoryId: string;
  name: string;
  contentBase64: string;
  sha256: string;
}

// PrivateFileTarget 按文件主键操作。
export interface PrivateFileTarget {
  id: string;
}

// PrivateFileDownload 按已签发的临时链接读取文件。
export interface PrivateFileDownload {
  id: string;
  ticket: string;
}

// 分页查看私有文件分类。需要 platform_file.read。
export async function listFileCategories(
  input: FileCategoryFilter = {},
  signal?: AbortSignal,
): Promise<FileCategoryList> {
  return protectedRequest(
    "/api/v1/platform/file-categories",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        enabled: input.enabled,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isFileCategoryList,
  );
}

// 创建私有文件分类。需要 platform_file.category。
export async function createFileCategory(input: NewFileCategory): Promise<FileCategorySaved> {
  return protectedRequest(
    "/api/v1/platform/file-categories",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isFileCategorySaved,
  );
}

// 修改或启停私有文件分类。需要 platform_file.category。
export async function updateFileCategory(input: EditFileCategory): Promise<FileCategorySaved> {
  return protectedRequest(
    `/api/v1/platform/file-categories/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isFileCategorySaved,
  );
}

// 分页查询私有文件。需要 platform_file.read。
export async function listPrivateFiles(
  input: PrivateFileFilter = {},
  signal?: AbortSignal,
): Promise<PrivateFileList> {
  return protectedRequest(
    "/api/v1/platform/files",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        categoryId: input.categoryId,
        status: input.status,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isPrivateFileList,
  );
}

// 上传并核验私有文件。需要 platform_file.upload。
export async function uploadPrivateFile(input: PrivateFileUpload): Promise<PrivateFileInfo> {
  return protectedRequest(
    "/api/v1/platform/files",
    {
      method: "POST",
      body: {
        categoryId: input.categoryId,
        name: input.name,
        contentBase64: input.contentBase64,
        sha256: input.sha256,
      },
    },
    isPrivateFileInfo,
  );
}

// 核对私有文件状态。需要 platform_file.read。
export async function getPrivateFile(
  input: PrivateFileTarget,
  signal?: AbortSignal,
): Promise<PrivateFileInfo> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is PrivateFileInfo {
    return isPrivateFileInfo(value) && value.id === input.id;
  }
  return protectedRequest(
    `/api/v1/platform/files/${target(input.id)}`,
    { method: "GET", signal },
    matches,
  );
}

// 签发仅限当前用户的短期下载链接。需要 platform_file.download。
export async function issuePrivateFileLink(input: PrivateFileTarget): Promise<PrivateFileLink> {
  return protectedRequest(
    `/api/v1/platform/files/${target(input.id)}/link`,
    { method: "POST", body: {} },
    isPrivateFileLink,
  );
}

// 校验链接并回读私有文件。需要 platform_file.download。
export async function downloadPrivateFile(
  input: PrivateFileDownload,
  signal?: AbortSignal,
): Promise<PrivateFileContent> {
  return protectedRequest(
    `/api/v1/platform/files/${target(input.id)}/content/${ticketPart(input.ticket)}`,
    { method: "GET", signal },
    isPrivateFileContent,
  );
}

// 标记删除并返回删除时间。需要 platform_file.delete。
export async function deletePrivateFile(input: PrivateFileTarget): Promise<PrivateFileInfo> {
  return protectedRequest(
    `/api/v1/platform/files/${target(input.id)}`,
    { method: "DELETE" },
    isPrivateFileInfo,
  );
}
