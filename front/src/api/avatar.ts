import { validId } from "./id";
import { ApiError, protectedRequest } from "./session";

// 本人身份由网关会话确认，管理其他账号时必须明确入口和目标编号。
export type AvatarTarget =
  { kind: "self" } | { kind: "user"; userId: string; client: "web" | "mini" };

// 长期地址在替换或移除后失效。历史私有头像的地址为空，兼容字段固定为零。
export interface AvatarLink {
  hasAvatar: true;
  avatarUrl: string;
  avatarExpiresAt: 0;
}

// 移除成功只返回已解除绑定的确认。
interface AvatarRemoved {
  hasAvatar: false;
}

// 目标编号保留符号和精度，只允许十进制路径段，客户端参数不能来自表单。
function avatarPath(target: AvatarTarget): `/api/v1/${string}` {
  if (target.kind === "self") return "/api/v1/account/avatar";
  if (!validId(target.userId) || (target.client !== "web" && target.client !== "mini"))
    throw new ApiError("http", "头像目标参数有误", 400);
  return `/api/v1/identity/users/${target.userId}/avatar?client=${target.client}`;
}

// 上传只允许契约声明的非空图片，拒绝 SVG、HTML 和超限内容。
function isAvatarFile(value: File): boolean {
  return (
    value instanceof Blob &&
    value.size > 0 &&
    value.size <= 5 * 1024 * 1024 &&
    ["image/jpeg", "image/png", "image/webp"].includes(value.type)
  );
}

// 只允许网关约定的绝对图片地址，不附带凭据、查询参数或片段。
function isAvatarUrl(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^https?:\/\/[^/?#@\\\s]+\/media\/avatars\/[a-f0-9]{64}$/.test(value) &&
    URL.canParse(value)
  );
}

// 读取时保留历史头像的已设置状态，空地址不能直接用作图片来源。
function isAvatarLink(value: unknown): value is AvatarLink {
  const data = value as Partial<AvatarLink> | null;
  return (
    data?.hasAvatar === true &&
    data.avatarExpiresAt === 0 &&
    (data.avatarUrl === "" || isAvatarUrl(data.avatarUrl))
  );
}

// 新上传成功时网关必须已经生成可读取的长期地址。
function isUploadedAvatar(value: unknown): value is AvatarLink {
  return isAvatarLink(value) && value.avatarUrl !== "";
}

// 只缓存契约中的三个字段，不向图片地址发送会话令牌。
function avatarLink({ avatarUrl, avatarExpiresAt }: AvatarLink): AvatarLink {
  return { hasAvatar: true, avatarUrl, avatarExpiresAt };
}

// 只获取当前会话可读的链接，未设置头像时由界面显示默认图。
export async function readAvatar(
  target: AvatarTarget,
  signal?: AbortSignal,
): Promise<AvatarLink | null> {
  try {
    const data = await protectedRequest(
      avatarPath(target),
      { method: "GET", signal },
      isAvatarLink,
    );
    return avatarLink(data);
  } catch (error) {
    // 网关在账号未设置头像时返回资源不存在，其他错误须交给界面处理。
    if (error instanceof ApiError && error.status === 404 && error.code === 404) return null;
    throw error;
  }
}

// 存储绑定完成后才返回上传成功，原文件名不进入传输。
export async function uploadAvatar(target: AvatarTarget, file: File): Promise<AvatarLink> {
  if (!isAvatarFile(file))
    throw new ApiError("http", "请选择不超过 5 MiB 的 JPEG、PNG 或 WebP 图片", 400);
  const body = new FormData();
  body.set("file", file, "avatar");
  const data = await protectedRequest(
    avatarPath(target),
    { method: "POST", body },
    isUploadedAvatar,
  );
  return avatarLink(data);
}

// 仅解除当前目标的绑定，不传原头像对象键。
export async function removeAvatar(target: AvatarTarget): Promise<AvatarRemoved> {
  // 删除后必须明确返回未设置。
  function removed(data: unknown): data is AvatarRemoved {
    return (data as Partial<AvatarRemoved> | null)?.hasAvatar === false;
  }
  const { hasAvatar } = await protectedRequest(avatarPath(target), { method: "DELETE" }, removed);
  return { hasAvatar };
}
