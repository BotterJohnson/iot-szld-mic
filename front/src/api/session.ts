import { ApiError, type LoginInput, type RegisterInput, request } from "./request";

export type { Point, Proof } from "./request";
export { ApiError };

// 验证码保留服务端原图和 Unix 秒过期时间。
export interface Captcha {
  challengeId: string;
  image: string;
  expiresAt: number;
}

// 只接受内嵌 PNG，避免异常地址触发外部请求。
function isCaptcha(data: unknown): data is Captcha {
  const value = data as Partial<Captcha> | null;
  return (
    !!value &&
    isString(value.challengeId) &&
    value.challengeId.length > 0 &&
    isString(value.image) &&
    /^data:image\/png;base64,[a-zA-Z0-9+/]+={0,2}$/.test(value.image) &&
    Number.isSafeInteger(value.expiresAt)
  );
}

// 匿名获取验证码；刷新时附带旧编号，页面切换可取消未完成的请求。
export async function getCaptcha(
  purpose: "login" | "register",
  previousId: string | undefined,
  signal: AbortSignal,
): Promise<Captcha> {
  const previous = previousId ? `&previousId=${encodeURIComponent(previousId)}` : "";
  const { challengeId, image, expiresAt } = await request(
    `/api/v1/auth/captcha?purpose=${purpose}${previous}`,
    { method: "GET", token: null, signal },
    isCaptcha,
  );
  return { challengeId, image, expiresAt };
}

// 菜单由服务端按角色筛选，目录通过父级编码组织。
export interface Menu {
  code: string;
  parentCode: string;
  title: string;
  kind: string;
  route: string;
  icon: string;
  sortOrder: number;
}

// 当前账号可见的入口与可执行的动作分开判断。
export interface Profile {
  userId: string;
  username: string;
  displayName: string;
  // 旧会话可缺省。长期链接的过期时间为零，页面通过头像接口核对当前绑定。
  avatarUrl?: string;
  avatarExpiresAt?: number;
  roles: string[];
  permissions: string[];
  menus: Menu[];
}

// 普通记录不含来源字段，来源接口只返回脱敏网段。
export interface LoginRecord {
  occurredAt: number;
  result: "success" | "failure" | "denied";
  sourceNetwork?: string;
}

// 仅在网络与会话模块之间传递短效令牌和 Unix 秒时间戳。
interface Grant {
  profile: Profile;
  accessToken: string;
  accessExpiresAt: number;
  sessionExpiresAt: number;
}

// 界面快照仅在认证成功后公开资料与毫秒级会话截止时间。
export type Session =
  | { status: "loading" }
  | { status: "anonymous"; error?: ApiError }
  | { status: "error"; error: ApiError }
  | { status: "authenticated"; profile: Profile; expiresAt: number };

let renewal: ReturnType<typeof setTimeout> | undefined;
let renewing: Promise<void> | undefined;
let accessExpiresAt = 0;
let token = "";
let scope = new AbortController();
let protectedReads = new AbortController();
let profileRead: AbortController | undefined;

// 切换身份后停止旧会话的定时任务和查询，令迟到响应失效。
function invalidate() {
  clearTimeout(renewal);
  renewing = undefined;
  accessExpiresAt = 0;
  scope.abort();
  scope = new AbortController();
  token = "";
  return scope.signal;
}
let snapshot: Session = { status: "loading" };
const listeners = new Set<() => void>();
const channel =
  typeof window !== "undefined" && window.BroadcastChannel
    ? new window.BroadcastChannel("account-session")
    : undefined;
if (channel) {
  // Cookie 在同源标签页间共享；收到切换提示只清理本机身份，不接收外部资料。
  channel.onmessage = (event) => {
    if (event.data !== "changed" || snapshot.status === "anonymous") return;
    invalidate();
    publish({ status: "anonymous" });
  };
}

// 页面草稿只绑定当前主体和授权，账号名称、菜单标题、图标和排序由界面正常更新。
export function accessKey(profile: Profile): string {
  const menus = profile.menus
    .map(
      // 保留入口身份、层级和路由，单独排序以免改变导航的展示顺序。
      ({ code, parentCode, kind, route }) => JSON.stringify([code, parentCode, kind, route]),
    )
    .sort();
  return JSON.stringify([profile.userId, profile.roles, profile.permissions, menus]);
}

// 仅同一有效会话且授权完全相同时，保留原页面的查询与缓存。
function sameAccess(previous: Session, next: Session): boolean {
  return (
    previous.status === "authenticated" &&
    next.status === "authenticated" &&
    previous.expiresAt === next.expiresAt &&
    next.expiresAt > Date.now() &&
    accessKey(previous.profile) === accessKey(next.profile)
  );
}

// 只将 UI 需要的状态发布给订阅者。
function publish(next: Session) {
  if (snapshot.status === "authenticated" && !sameAccess(snapshot, next)) {
    // 刷新授权后，旧权限范围内发起的查询不能再次填入缓存。
    profileRead?.abort();
    protectedReads.abort();
    protectedReads = new AbortController();
  }
  snapshot = next;
  for (const notify of listeners) notify();
}

// 注册界面更新，返回独立的清理方法。
function subscribe(notify: () => void) {
  listeners.add(notify);
  // 组件离开时解除订阅。
  return () => {
    listeners.delete(notify);
  };
}

// 查询缓存只跟随会话和授权失效，个人展示资料仍通过常规订阅更新。
function subscribeAccess(notify: () => void) {
  let previous = snapshot;
  // 先替换旧快照，即使清理回调触发新的会话通知也按最新边界判断。
  return subscribe(() => {
    const unchanged = sameAccess(previous, snapshot);
    previous = snapshot;
    if (!unchanged) notify();
  });
}

// 快照引用保持稳定，直到会话状态变化。
function getSnapshot() {
  return snapshot;
}

// 只在 HTTP 边界接受未知值，数组元素逐项校验。
function isString(value: unknown): value is string {
  return typeof value === "string";
}

// 菜单必须提供完整的显示和路由字段。
function isMenu(data: unknown): data is Menu {
  const m = data as Partial<Menu> | null;
  return (
    !!m &&
    [m.code, m.parentCode, m.title, m.kind, m.route, m.icon].every(isString) &&
    Number.isInteger(m.sortOrder)
  );
}

// 账号标识保留十进制字符串，拒绝结构错误的授权数据。
function isProfile(data: unknown): data is Profile {
  const p = data as Partial<Profile> | null;
  return (
    !!p &&
    isString(p.userId) &&
    /^\d+$/.test(p.userId) &&
    isString(p.username) &&
    isString(p.displayName) &&
    (p.avatarUrl === undefined || isString(p.avatarUrl)) &&
    (p.avatarExpiresAt === undefined || Number.isSafeInteger(p.avatarExpiresAt)) &&
    Array.isArray(p.roles) &&
    p.roles.every(isString) &&
    Array.isArray(p.permissions) &&
    p.permissions.every(isString) &&
    Array.isArray(p.menus) &&
    p.menus.every(isMenu)
  );
}

// 仅接收含完整用户资料和两项有效期的凭据。
function isGrant(data: unknown): data is Grant {
  const g = data as Partial<Grant> | null;
  return (
    !!g &&
    isProfile(g.profile) &&
    isString(g.accessToken) &&
    /^\S+$/.test(g.accessToken) &&
    Number.isSafeInteger(g.accessExpiresAt) &&
    Number.isSafeInteger(g.sessionExpiresAt)
  );
}

// 恢复时只使用浏览器持有的 Cookie，匿名访问时不显示失效提示。
async function restore() {
  const current = invalidate();
  publish({ status: "loading" });
  try {
    const grant = await request("/api/v1/auth/restore", { method: "POST" }, isGrant);
    if (!current.aborted) accept(grant);
  } catch (error) {
    if (current.aborted) return;
    const failure = error as ApiError;
    publish(failure.status === 401 ? { status: "anonymous" } : { status: "error", error: failure });
  }
}

// 只有明确返回待审批才算申请已受理，不把其他成功响应误作准入凭据。
function isPendingApproval(data: unknown): data is { pendingApproval: true } {
  return (data as { pendingApproval?: unknown } | null)?.pendingApproval === true;
}

// 自助申请不建立会话，显式挑选字段，防止附带角色或其他表单内容。
export async function register({
  username,
  password,
  confirmPassword,
  challengeId,
  points,
}: RegisterInput): Promise<void> {
  await request(
    "/api/v1/auth/register",
    { method: "POST", body: { username, password, confirmPassword, challengeId, points } },
    isPendingApproval,
  );
}

// 登录凭据仅随本次请求传输，保持密码原样。
async function login({ username, password, challengeId, points }: LoginInput) {
  const current = invalidate();
  if (snapshot.status !== "anonymous") publish({ status: "anonymous" });
  try {
    const grant = await request(
      "/api/v1/auth/login",
      { method: "POST", body: { username, password, challengeId, points } },
      isGrant,
    );
    if (!current.aborted) {
      accept(grant);
      channel?.postMessage("changed");
    }
  } catch (error) {
    if (!current.aborted) publish({ status: "anonymous", error: error as ApiError });
  }
}

// 访问凭据可更新，账号和服务端签发的会话终止时间不可变。
function accept(grant: Grant, previous?: Session) {
  const expiresAt = grant.sessionExpiresAt * 1000;
  const accessEnd = grant.accessExpiresAt * 1000;
  const now = Date.now();
  const active = snapshot.status === "authenticated" ? snapshot : undefined;
  if (
    Math.min(expiresAt, accessEnd) <= now ||
    (active && (active.profile.userId !== grant.profile.userId || active.expiresAt !== expiresAt))
  ) {
    rejectAccess(new ApiError("http", "会话已变更或过期，请重新登录", 401));
    return;
  }
  token = grant.accessToken;
  accessExpiresAt = Math.min(accessEnd, expiresAt);
  clearTimeout(renewal);
  const due =
    accessEnd >= expiresAt ? expiresAt : accessEnd - Math.min(30000, (accessEnd - now) / 10);
  renewal = setTimeout(renew, due - now);
  // 若续期期间已有新的授权快照，只更新令牌，不回写旧权限。
  if (previous && active !== previous) return;
  if (!active || JSON.stringify(active.profile) !== JSON.stringify(grant.profile)) {
    publish({ status: "authenticated", profile: grant.profile, expiresAt });
  }
}

// 提前换取短效令牌，最后一段直接等待固定期限，不循环请求。
function renew() {
  if (snapshot.status !== "authenticated") return;
  if (Date.now() >= snapshot.expiresAt) {
    rejectAccess(new ApiError("http", "登录已过期，请重新登录", 401));
    return;
  }
  renewing ??= renewAccess();
  return renewing;
}

// 唤醒后的并行查询和定时器共享同一次续期，旧账号的响应不能清除新账号的任务。
async function renewAccess() {
  const previous = snapshot;
  const current = scope.signal;
  try {
    const grant = await request("/api/v1/auth/restore", { method: "POST" }, isGrant);
    if (!current.aborted) accept(grant, previous);
  } catch (error) {
    if (!current.aborted) rejectAccess(error as ApiError);
  } finally {
    if (!current.aborted) renewing = undefined;
  }
}

// 认证失效强制重新登录，授权与服务故障由独立的状态页处理。
function rejectAccess(error: ApiError) {
  invalidate();
  if (error.status === 401) publish({ status: "anonymous", error });
  else publish({ status: "error", error });
}

// 重新拉取菜单和权限，内容未变时保持引用以免清空有效查询。
async function refresh(caller?: AbortSignal) {
  if (snapshot.status !== "authenticated") return;
  profileRead?.abort();
  profileRead = new AbortController();
  const signal = AbortSignal.any([profileRead.signal, scope.signal, ...(caller ? [caller] : [])]);
  try {
    // 休眠可能推迟定时器，发送只读请求前再次核对令牌期限。
    if (!signal.aborted && Date.now() >= accessExpiresAt) await renew();
    if (signal.aborted) return;
    const profile = await request(
      "/api/v1/account/me",
      { method: "GET", token, signal },
      isProfile,
    );
    if (signal.aborted) return;
    if (profile.userId !== snapshot.profile.userId)
      rejectAccess(new ApiError("http", "账号已变更，请重新登录", 401));
    else if (JSON.stringify(snapshot.profile) !== JSON.stringify(profile))
      publish({ ...snapshot, profile });
  } catch (error) {
    if (!signal.aborted) rejectAccess(error as ApiError);
  }
}

// 按契约拒绝缺失或越权返回的来源字段。
async function records(sources: boolean, caller: AbortSignal): Promise<LoginRecord[]> {
  const path = sources ? "/api/v1/account/login-records/sources" : "/api/v1/account/login-records";
  // 两个接口的来源字段存在性不同。
  function isRecord(data: unknown): data is LoginRecord {
    const item = data as Partial<LoginRecord> | null;
    return (
      !!item &&
      Number.isSafeInteger(item.occurredAt) &&
      (item.result === "success" || item.result === "failure" || item.result === "denied") &&
      (sources ? isString(item.sourceNetwork) : item.sourceNetwork === undefined)
    );
  }
  // 先校验每一项，再交给查询缓存。
  function isList(data: unknown): data is { items: LoginRecord[] } {
    const items = (data as { items?: unknown } | null)?.items;
    return Array.isArray(items) && items.every(isRecord);
  }
  const result = await protectedRequest(path, { method: "GET", signal: caller }, isList);
  return result.items;
}

// 按管理端契约列出允许传入地址栏的标量条件，编号保留十进制字符串。
interface Query {
  client?: string;
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
  userId?: string;
  deviceId?: string;
  productId?: string;
  field?: string;
  capabilityId?: string;
  fromMs?: number;
  toMs?: number;
  requestId?: string;
  status?: string;
  pendingOnly?: boolean;
  dataVersion?: string;
  groupId?: string;
  typeId?: string;
  code?: string;
  value?: string;
  configKey?: string;
  categoryId?: string;
  jobId?: string;
  runKey?: string;
  kind?: string;
  days?: number;
  result?: string;
  untilMs?: number;
  action?: string;
  audience?: string;
  unreadOnly?: boolean;
}

// 业务接口仅声明方法与参数，令牌由当前会话提供。
type ProtectedOptions =
  | { method: "GET"; query?: Query; signal?: AbortSignal }
  | { method: "DELETE"; query?: { client: string } | { capabilityId: string } }
  | { method: "POST"; body: object; signal?: AbortSignal }
  | { method: "PUT"; body: object };

// 只拼接契约字段，避免误把表单中多余的敏感内容写入 URL。
function withQuery(path: `/api/v1/${string}`, query?: Query): `/api/v1/${string}` {
  if (!query) return path;
  const params = new URLSearchParams();
  for (const key of [
    "client",
    "keyword",
    "enabled",
    "page",
    "pageSize",
    "userId",
    "deviceId",
    "productId",
    "field",
    "capabilityId",
    "fromMs",
    "toMs",
    "requestId",
    "status",
    "pendingOnly",
    "dataVersion",
    "groupId",
    "typeId",
    "code",
    "value",
    "configKey",
    "categoryId",
    "jobId",
    "runKey",
    "kind",
    "days",
    "result",
    "untilMs",
    "action",
    "audience",
    "unreadOnly",
  ] as const) {
    const value = query[key];
    if (value !== undefined) params.set(key, String(value));
  }
  return params.size ? `${path}?${params}` : path;
}

// 在发送前确认会话有效，权限变化时丢弃旧结果，拒绝后只复核权限。
export async function protectedRequest<T>(
  path: `/api/v1/${string}`,
  options: ProtectedOptions,
  valid: (data: unknown) => data is T,
): Promise<T> {
  if (snapshot.status !== "authenticated") throw new ApiError("http", "请重新登录", 401);
  // 仅允许取消无写入的预览和查询。OTA 预览会创建任务，必须等服务端确认。
  const read =
    options.method === "GET" ||
    (options.method === "POST" &&
      ([
        "/api/v1/identity/permission-preview",
        "/api/v1/fleet/search",
        "/api/v1/fleet/scan",
        "/api/v1/fleet/export",
        "/api/v1/rhythm/level-preview",
      ].includes(path) ||
        /^\/api\/v1\/(?:fleet\/(?:devices\/-?\d+\/model-preview|models\/-?\d+\/capability-preview)|rhythm\/versions\/-?\d+\/modes\/-?\d+\/fit-preview)$/.test(
          path,
        )));
  const caller = read ? options.signal : undefined;
  const current = scope.signal;
  const signal = AbortSignal.any([current, protectedReads.signal, ...(caller ? [caller] : [])]);
  try {
    if (!signal.aborted && Date.now() >= accessExpiresAt) await renew();
    signal.throwIfAborted();
    const url = "query" in options ? withQuery(path, options.query) : path;
    // 写入可能已经生效，不随视图卸载中断或重放。换账号后仍隔离旧结果。
    const transport = { ...options, token, signal: read ? signal : undefined };
    const result = await request(url, transport, valid);
    signal.throwIfAborted();
    return result;
  } catch (error) {
    const failure = error as ApiError;
    if (signal.aborted) throw new ApiError("cancelled", "请求已取消");
    if (failure.status === 401) rejectAccess(failure);
    if (failure.status === 403) {
      await refresh();
      // 本次复核可能刚撤销权限，仍需向原账号说明拒绝；切换账号或离开页面则静默丢弃。
      if (current.aborted || caller?.aborted) throw new ApiError("cancelled", "请求已取消");
    }
    throw failure;
  }
}

// 仅确认服务端已注销时才提示成功。
function isLoggedOut(data: unknown): data is { loggedOut: true } {
  return (data as { loggedOut?: boolean } | null)?.loggedOut === true;
}

// 先清内存，再等待服务端注销；冲突时绝不重试或主动删除共享 Cookie。
async function logout() {
  const bearer = token;
  const current = invalidate();
  publish({ status: "loading" });
  try {
    await request("/api/v1/auth/logout", { method: "POST", token: bearer }, isLoggedOut);
    if (!current.aborted) {
      channel?.postMessage("changed");
      publish({ status: "anonymous" });
    }
  } catch (error) {
    if (current.aborted) return;
    const failure = error as ApiError;
    failure.message =
      failure.status === 409 ? "账号已切换，已退出当前页面" : "本页已退出，服务端注销结果未确认";
    publish({ status: "anonymous", error: failure });
  }
}

export const session = {
  getSnapshot,
  subscribe,
  subscribeAccess,
  login,
  restore,
  records,
  refresh,
  logout,
};
