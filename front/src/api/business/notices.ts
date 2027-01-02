// 对照 iot-mic/api/desc/platform/notices.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// PlatformNotice 公告管理详情。
export interface PlatformNotice {
  id: string;
  title: string;
  content: string;
  audience: string;
  status: string;
  publishedAtMs?: number;
  expiresAtMs?: number;
  readCount: number;
}

// 按网关契约核对PlatformNotice响应。
export const isPlatformNotice = shape<PlatformNotice>({
  id: stringValue,
  title: stringValue,
  content: stringValue,
  audience: stringValue,
  status: stringValue,
  publishedAtMs: optional(integer),
  expiresAtMs: optional(integer),
  readCount: integer,
});

// PlatformNoticeList 公告管理列表。
export interface PlatformNoticeList {
  total: number;
  items: PlatformNotice[];
}

// 按网关契约核对PlatformNoticeList响应。
export const isPlatformNoticeList = shape<PlatformNoticeList>({
  total: integer,
  items: list(isPlatformNotice),
});

// PlatformNoticeSaved 公告写入回执。
export interface PlatformNoticeSaved {
  id: string;
  status: string;
}

// 按网关契约核对PlatformNoticeSaved响应。
export const isPlatformNoticeSaved = shape<PlatformNoticeSaved>({
  id: stringValue,
  status: stringValue,
});

// PlatformInboxItem 本人可见的公告和首次阅读时间。
export interface PlatformInboxItem {
  id: string;
  title: string;
  content: string;
  publishedAtMs?: number;
  expiresAtMs?: number;
  readAtMs?: number;
}

// 按网关契约核对PlatformInboxItem响应。
export const isPlatformInboxItem = shape<PlatformInboxItem>({
  id: stringValue,
  title: stringValue,
  content: stringValue,
  publishedAtMs: optional(integer),
  expiresAtMs: optional(integer),
  readAtMs: optional(integer),
});

// PlatformInboxList 本人消息列表及当前未读数。
export interface PlatformInboxList {
  total: number;
  unread: number;
  items: PlatformInboxItem[];
}

// 按网关契约核对PlatformInboxList响应。
export const isPlatformInboxList = shape<PlatformInboxList>({
  total: integer,
  unread: integer,
  items: list(isPlatformInboxItem),
});

// PlatformFirstRead 首次阅读回执。
export interface PlatformFirstRead {
  id: string;
  readAtMs: number;
  created: boolean;
}

// 按网关契约核对PlatformFirstRead响应。
export const isPlatformFirstRead = shape<PlatformFirstRead>({
  id: stringValue,
  readAtMs: integer,
  created: bool,
});

// PlatformNoticeQuery 公告管理分页筛选。
export interface PlatformNoticeQuery {
  page?: number;
  pageSize?: number;
  audience?: string;
  status?: string;
  keyword?: string;
}

// PlatformNoticeCreate 创建纯文本草稿。
export interface PlatformNoticeCreate {
  title: string;
  content: string;
  audience: string;
}

// PlatformNoticeEdit 修改未发布草稿。
export interface PlatformNoticeEdit {
  id: string;
  title: string;
  content: string;
  audience: string;
}

// PlatformNoticePublish 按北京时间对应的 Unix 毫秒安排发布时间与截止时间。
export interface PlatformNoticePublish {
  id: string;
  publishedAtMs?: number;
  expiresAtMs?: number;
}

// PlatformNoticeTarget 按公告主键撤回并保留已读记录。
export interface PlatformNoticeTarget {
  id: string;
}

// PlatformInboxQuery 按本人和当前入口读取有效公告。
export interface PlatformInboxQuery {
  page?: number;
  pageSize?: number;
  unreadOnly?: boolean;
}

// PlatformInboxTarget 记录当前用户对可见公告的首次阅读。
export interface PlatformInboxTarget {
  id: string;
}

// 查询公告管理列表。需要 platform_notice.read。
export async function listPlatformNotices(
  input: PlatformNoticeQuery = {},
  signal?: AbortSignal,
): Promise<PlatformNoticeList> {
  return protectedRequest(
    "/api/v1/platform/notices",
    {
      method: "GET",
      query: {
        page: input.page,
        pageSize: input.pageSize,
        audience: input.audience,
        status: input.status,
        keyword: input.keyword,
      },
      signal,
    },
    isPlatformNoticeList,
  );
}

// 创建公告草稿。需要 platform_notice.write。
export async function createPlatformNotice(
  input: PlatformNoticeCreate,
): Promise<PlatformNoticeSaved> {
  return protectedRequest(
    "/api/v1/platform/notices",
    {
      method: "POST",
      body: { title: input.title, content: input.content, audience: input.audience },
    },
    isPlatformNoticeSaved,
  );
}

// 修改公告草稿。需要 platform_notice.write。
export async function updatePlatformNotice(
  input: PlatformNoticeEdit,
): Promise<PlatformNoticeSaved> {
  return protectedRequest(
    `/api/v1/platform/notices/${target(input.id)}`,
    {
      method: "PUT",
      body: { title: input.title, content: input.content, audience: input.audience },
    },
    isPlatformNoticeSaved,
  );
}

// 发布公告。需要 platform_notice.publish。
export async function publishPlatformNotice(
  input: PlatformNoticePublish,
): Promise<PlatformNoticeSaved> {
  return protectedRequest(
    `/api/v1/platform/notices/${target(input.id)}/publish`,
    {
      method: "POST",
      body: { publishedAtMs: input.publishedAtMs, expiresAtMs: input.expiresAtMs },
    },
    isPlatformNoticeSaved,
  );
}

// 撤回公告。需要 platform_notice.publish。
export async function withdrawPlatformNotice(
  input: PlatformNoticeTarget,
): Promise<PlatformNoticeSaved> {
  return protectedRequest(
    `/api/v1/platform/notices/${target(input.id)}/withdraw`,
    { method: "POST", body: {} },
    isPlatformNoticeSaved,
  );
}

// 读取本人消息。需要 platform_inbox.read。
export async function listPlatformInbox(
  input: PlatformInboxQuery = {},
  signal?: AbortSignal,
): Promise<PlatformInboxList> {
  return protectedRequest(
    "/api/v1/platform/inbox",
    {
      method: "GET",
      query: { page: input.page, pageSize: input.pageSize, unreadOnly: input.unreadOnly },
      signal,
    },
    isPlatformInboxList,
  );
}

// 登记本人首次阅读。需要 platform_inbox.mark。
export async function markPlatformNoticeRead(
  input: PlatformInboxTarget,
): Promise<PlatformFirstRead> {
  return protectedRequest(
    `/api/v1/platform/inbox/${target(input.id)}/read`,
    { method: "POST", body: {} },
    isPlatformFirstRead,
  );
}
