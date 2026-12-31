// 用户按顺序选择的单个图标坐标。
export interface Point {
  x: number;
  y: number;
}

// 提交表单时携带本次挑战编号与点击序列。
export interface Proof {
  challengeId: string;
  points: Point[];
}

// 登录时必须同时提交凭据和本次点选结果。
export interface LoginInput extends Proof {
  username: string;
  password: string;
}

// 注册确认密码必须独立提交，便于服务端核对两次输入。
export interface RegisterInput extends LoginInput {
  confirmPassword: string;
}

// 业务写入必须携带会话令牌；凭据提交和会话恢复保留原契约。
type Options =
  | { method: "GET"; token: string | null; signal?: AbortSignal }
  | { method: "DELETE"; token: string }
  | { method: "POST" | "PUT"; body: object; token: string; signal?: AbortSignal }
  | {
      method: "POST";
      body?: LoginInput | RegisterInput;
      token?: string;
    };

// 供调用方区分请求中止、连接故障和服务端拒绝。
type Failure = "business" | "http" | "network" | "timeout" | "cancelled" | "invalid";

// 错误不携带原始正文、请求参数或异常详情。
export class ApiError extends Error {
  readonly kind: Failure;
  readonly status: number;
  readonly code: number;
  readonly traceId: string;

  // 追踪号只接受网关约定的 32 位十六进制格式。
  constructor(kind: Failure, message: string, status = 0, code = 0, traceId = "") {
    super(message);
    this.kind = kind;
    this.status = status;
    this.code = code;
    this.traceId = typeof traceId === "string" && /^[a-f0-9]{32}$/i.test(traceId) ? traceId : "";
  }
}

// 由客户端生成提示，避免错误正文中出现敏感信息。
function failureMessage(status: number, path: string) {
  if (status === 400 && (path === "/api/v1/auth/login" || path === "/api/v1/auth/register")) {
    return "图形验证失败，请重试";
  }
  if (status === 429 && path.startsWith("/api/v1/auth/captcha?"))
    return "验证码请求过于频繁，请稍后再试";
  if (path === "/api/v1/auth/register") {
    if (status === 409) return "账号不可用";
    if (status === 429) return "注册过于频繁，请稍后再试";
  }
  switch (status) {
    case 400:
      return "请求参数有误";
    case 401:
      return path === "/api/v1/auth/login" ? "用户名或密码错误" : "登录已失效，请重新登录";
    case 403:
      return "没有访问权限";
    case 404:
      return "目标不存在，请刷新后核对";
    case 409:
      return "操作冲突，请刷新后核对";
    case 429:
      return path === "/api/v1/auth/login"
        ? "登录过于频繁，请稍后再试"
        : "请求过于频繁，请稍后再试";
    default:
      return status >= 500 ? "服务暂不可用，请稍后再试" : "请求未成功";
  }
}

// 明确公共字段，业务数据需交给各接口的类型守卫核验。
interface Envelope {
  code: number;
  message: string;
  traceId: string;
  data: unknown;
}

// 仅访问同源网关，禁止重定向和缓存凭证响应。
export async function request<T>(
  path: `/api/v1/${string}`,
  options: Options,
  valid: (data: unknown) => data is T,
): Promise<T> {
  const deadline = new AbortController();
  const body = "body" in options ? options.body : undefined;
  const multipart = body instanceof FormData;
  // 头像上传路由的处理期限为十五秒，额外留一秒接收响应，其他请求仍等十秒。
  const timer = setTimeout(() => deadline.abort(), multipart ? 16000 : 10000);
  const signal =
    "signal" in options && options.signal
      ? AbortSignal.any([deadline.signal, options.signal])
      : deadline.signal;
  try {
    signal.throwIfAborted();
    const headers: { Authorization?: string; "Content-Type"?: string } = {};
    if (options.token) headers.Authorization = `Bearer ${options.token}`;
    // 文件上传由浏览器生成 multipart 边界，不能沿用 JSON 请求头。
    if (body && !multipart) headers["Content-Type"] = "application/json";
    const response = await fetch(path, {
      method: options.method,
      headers,
      body: multipart ? body : JSON.stringify(body),
      signal,
      // 匿名验证码和注册均不发送已有 Cookie，也不接受新会话。
      credentials:
        options.token === null || path === "/api/v1/auth/register" ? "omit" : "same-origin",
      redirect: "error",
      cache: "no-store",
      mode: "same-origin",
    });
    let envelope: Envelope | null;
    try {
      envelope = await response.json();
    } catch {
      envelope = null;
    }
    signal.throwIfAborted();
    const code = Number.isInteger(envelope?.code) ? envelope?.code : undefined;
    if (!response.ok || (code !== undefined && code !== 0)) {
      throw new ApiError(
        response.ok ? "business" : "http",
        failureMessage(response.status, path),
        response.status,
        code,
        envelope?.traceId,
      );
    }
    if (!envelope || code !== 0 || typeof envelope.message !== "string" || !valid(envelope.data)) {
      throw new ApiError("invalid", "服务响应异常", response.status, code, envelope?.traceId);
    }
    return envelope.data;
  } catch (error) {
    if (deadline.signal.aborted) throw new ApiError("timeout", "请求超时，未能确认结果");
    if (signal.aborted) throw new ApiError("cancelled", "查询已取消");
    if (error instanceof ApiError) throw error;
    throw new ApiError("network", "网络连接中断，请检查网络");
  } finally {
    clearTimeout(timer);
  }
}
