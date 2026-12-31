import { validId } from "./id";
import { ApiError } from "./request";
import { protectedRequest } from "./session";

// 设备服务维护的三类独立目录。
export type CatalogResource = "products" | "models" | "hardware";

// 通用目录项，编码以文本保留硬件码前导零。
export interface CatalogItem {
  id: string;
  code: string;
  name: string;
  enabled: boolean;
}

// 型号额外返回所属产品与其当前启用状态。
export interface CatalogModelItem extends CatalogItem {
  productId: string;
  productEnabled: boolean;
}

// 目录列表可按状态过滤，只有型号列表支持所属产品筛选。
export interface CatalogQuery {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
  productId?: string;
}

// 目录分页保留过滤后的总数和当前页数据。
export interface CatalogList<T = CatalogItem> {
  total: number;
  items: T[];
}

// 型号新增或编辑时须指定所属产品。
export interface CatalogUpdateInput {
  name: string;
  productId?: string;
}

// 新增须提交稳定编码和显式的启用状态。
export interface CatalogCreateInput extends CatalogUpdateInput {
  code: string;
  enabled: boolean;
}

// 新增、编辑和启停均返回受影响目录项的主键。
export interface CatalogWriteResult {
  id: string;
}

// 校验目录项身份及基本字段，不将编码解释为数字。
function isCatalogItem(value: unknown): value is CatalogItem {
  const item = value as Partial<CatalogItem> | null;
  return (
    item != null &&
    validId(item.id) &&
    typeof item.code === "string" &&
    typeof item.name === "string" &&
    typeof item.enabled === "boolean"
  );
}

// 核验型号在公共字段之外具备产品主键和独立状态。
function isCatalogModelItem(value: unknown): value is CatalogModelItem {
  if (!isCatalogItem(value)) return false;
  const model = value as Partial<CatalogModelItem>;
  return validId(model.productId) && typeof model.productEnabled === "boolean";
}

// 按目录类型选择行校验器，越过末页时仍接受网关返回的总数。
function isCatalogList(value: unknown, resource: CatalogResource): value is CatalogList {
  const list = value as Partial<CatalogList> | null;
  return (
    typeof list?.total === "number" &&
    Number.isSafeInteger(list.total) &&
    list.total >= 0 &&
    Array.isArray(list.items) &&
    list.items.every(resource === "models" ? isCatalogModelItem : isCatalogItem)
  );
}

// 查询型号时暴露已核验的产品字段。
export function getCatalog(
  resource: "models",
  query: CatalogQuery,
  signal?: AbortSignal,
): Promise<CatalogList<CatalogModelItem>>;
// 查询运行时选择的任意目录。
export function getCatalog(
  resource: CatalogResource,
  query: CatalogQuery,
  signal?: AbortSignal,
): Promise<CatalogList>;
// 通过统一鉴权层分页查目录，并只对型号发送产品筛选条件。
export async function getCatalog(
  resource: CatalogResource,
  query: CatalogQuery,
  signal?: AbortSignal,
) {
  const { keyword, enabled, page, pageSize } = query;
  const productId = resource === "models" ? query.productId : undefined;
  if (productId !== undefined && !validId(productId)) throw new ApiError("invalid", "产品主键无效");

  // 以当前目录资源决定响应行必须具备的字段。
  function matchesCatalog(value: unknown): value is CatalogList {
    return isCatalogList(value, resource);
  }

  return protectedRequest(
    `/api/v1/device-catalog/${resource}`,
    { method: "GET", query: { keyword, enabled, page, pageSize, productId }, signal },
    matchesCatalog,
  );
}

// 写入确认必须是有效主键，编辑或启停时还须匹配目标项。
function isWriteResult(value: unknown, id?: string): value is CatalogWriteResult {
  const result = value as Partial<CatalogWriteResult> | null;
  return validId(result?.id) && (id === undefined || id === result?.id);
}

// 新增目录项，只有型号的正文包含所属产品。
export async function createCatalogItem(resource: CatalogResource, input: CatalogCreateInput) {
  const { code, name, enabled, productId } = input;
  if (resource === "models" && !validId(productId)) throw new ApiError("invalid", "产品主键无效");
  const body = resource === "models" ? { code, name, enabled, productId } : { code, name, enabled };
  return protectedRequest(
    `/api/v1/device-catalog/${resource}`,
    { method: "POST", body },
    isWriteResult,
  );
}

// 目录编辑只修改名称，型号还允许修改所属产品。
export async function updateCatalogItem(
  resource: CatalogResource,
  id: string,
  input: CatalogUpdateInput,
) {
  const { name, productId } = input;
  if (!validId(id)) throw new ApiError("invalid", "目录主键无效");
  if (resource === "models" && !validId(productId)) throw new ApiError("invalid", "产品主键无效");
  const body = resource === "models" ? { name, productId } : { name };

  // 只接受针对本次目标目录项的编辑确认。
  function matchesTarget(value: unknown): value is CatalogWriteResult {
    return isWriteResult(value, id);
  }

  return protectedRequest(
    `/api/v1/device-catalog/${resource}/${id}`,
    { method: "PUT", body },
    matchesTarget,
  );
}

// 显式启用或停用目录项，写入由会话层发送一次。
export async function setCatalogItemStatus(
  resource: CatalogResource,
  id: string,
  enabled: boolean,
) {
  if (!validId(id)) throw new ApiError("invalid", "目录主键无效");

  // 只接受针对本次目标目录项的启停确认。
  function matchesTarget(value: unknown): value is CatalogWriteResult {
    return isWriteResult(value, id);
  }

  return protectedRequest(
    `/api/v1/device-catalog/${resource}/${id}/status`,
    { method: "PUT", body: { enabled } },
    matchesTarget,
  );
}
