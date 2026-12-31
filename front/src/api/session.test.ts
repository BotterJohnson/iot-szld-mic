import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { getCaptcha, type Profile, register, session } from "./session";

const traceId = "1f18321be7e29e034614c60b0a01fd22";
const profile: Profile = {
  userId: "9007199254740993",
  username: "reader",
  displayName: "查看用户",
  roles: ["reader"],
  permissions: ["account.view", "login_log.view"],
  menus: [
    {
      code: "account",
      parentCode: "",
      title: "个人工作台",
      kind: "page",
      route: "/account",
      icon: "",
      sortOrder: 1,
    },
  ],
};
// 静态模拟输入只核对传输契约，保留零值与三次点击顺序。
const proof = {
  challengeId: "mock-login",
  points: [
    { x: 0, y: 60 },
    { x: 319, y: 239 },
    { x: 40, y: 100 },
  ],
};
const credentials = { username: "reader", password: "fake password ", ...proof };
const now = 1_800_000_000;
const grant = {
  profile,
  accessToken: "fake.access",
  accessExpiresAt: now + 900,
  sessionExpiresAt: now + 28800,
};
const request = vi.fn<typeof fetch>();

// 让用例按指定顺序释放响应，模拟后发先到或中止后返回。
function delayedResponse() {
  let resolve!: (value: Response) => void;
  const promise = new Promise<Response>(
    // 保存完成方法，直到用例主动送回响应。
    (complete) => {
      resolve = complete;
    },
  );
  return { promise, resolve };
}

// 只模拟 HTTP 边界，按网关统一响应结构生成成功数据。
function success(data: unknown) {
  return Response.json({ code: 0, message: "OK", data, traceId });
}

// 每个场景从相同的登录时刻开始，禁止测试请求穿透到真实网关。
beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(now * 1000);
  vi.stubGlobal("fetch", request.mockReset());
});

// 测试后恢复浏览器接口和系统时间。
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

// 登录仅发送契约字段，令牌不进入界面可观察的会话快照。
test("同源登录保留点击顺序、密码空格与大整数账号标识", async () => {
  request.mockResolvedValueOnce(success(grant));
  const changed = vi.fn();
  const unsubscribe = session.subscribe(changed);
  await session.login(credentials);
  unsubscribe();
  expect(changed).toHaveBeenCalled();
  expect(request).toHaveBeenCalledWith(
    "/api/v1/auth/login",
    expect.objectContaining({
      method: "POST",
      body: JSON.stringify(credentials),
      credentials: "same-origin",
      redirect: "error",
      headers: expect.objectContaining({ "Content-Type": "application/json" }),
    }),
  );
  expect(session.getSnapshot()).toEqual({
    status: "authenticated",
    profile,
    expiresAt: (now + 28800) * 1000,
  });
});

// 错误可能包含账号或内部信息，界面仅展示固定提示和已验证的追踪号。
test.each([
  [401, 401, "用户名或密码错误"],
  [403, 403, "没有访问权限"],
  [429, 429, "登录过于频繁，请稍后再试"],
  [503, 0, "服务暂不可用，请稍后再试"],
  [200, 409, "请求未成功"],
])("拒绝登录时按 HTTP %i 和业务码 %i 区分原因", async (status, code, message) => {
  request.mockResolvedValueOnce(
    Response.json({ code, message: "fake password", data: grant, traceId }, { status }),
  );
  await session.login(credentials);
  expect(session.getSnapshot()).toMatchObject({
    status: "anonymous",
    error: { status, code, message, traceId },
  });
  expect(JSON.stringify(session.getSnapshot())).not.toContain("fake");
});

// 未知响应不能登录成功，也不能自动重复提交密码。
test("网络中断或非契约响应时只提交一次，不泄露敏感信息", async () => {
  request.mockRejectedValueOnce(new TypeError("fake password"));
  await session.login(credentials);
  expect(request).toHaveBeenCalledTimes(1);
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error: { kind: "network" } });
  expect(JSON.stringify(session.getSnapshot())).not.toContain("fake");
  request.mockResolvedValueOnce(new Response("fake password"));
  await session.login(credentials);
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error: { kind: "invalid" } });
  request.mockResolvedValueOnce(
    success({ ...grant, profile: { ...profile, permissions: "invalid" } }),
  );
  await session.login(credentials);
  expect(session.getSnapshot()).toMatchObject({
    status: "anonymous",
    error: { kind: "invalid", traceId },
  });
});

// 恢复只用同源 Cookie。无会话时正常显示登录，服务故障则允许重试。
test("恢复区分无会话和故障，不发送空对象或旧令牌", async () => {
  request.mockResolvedValueOnce(
    Response.json({ code: 401, message: "未登录", data: null, traceId }, { status: 401 }),
  );
  await session.restore();
  expect(session.getSnapshot()).toEqual({ status: "anonymous" });
  request.mockRejectedValueOnce(new Error("fake password"));
  await session.restore();
  expect(session.getSnapshot()).toMatchObject({ status: "error", error: { kind: "network" } });
  request.mockResolvedValueOnce(success(grant));
  await session.restore();
  expect(request).toHaveBeenLastCalledWith(
    "/api/v1/auth/restore",
    expect.objectContaining({ method: "POST", credentials: "same-origin" }),
  );
  expect(request.mock.calls[2]?.[1]?.body).toBeUndefined();
  expect(new Headers(request.mock.calls[2]?.[1]?.headers).has("Authorization")).toBe(false);
  expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile });
});

// 资料与登录记录均为只读请求。普通记录不应包含来源字段。
test("携带内存令牌查询本人资料与两个记录接口，未变更的资料复用引用", async () => {
  const item = { occurredAt: now, result: "success" };
  const withSource = { ...item, sourceNetwork: "192.0.2.0/24" };
  request
    .mockResolvedValueOnce(success(grant))
    .mockResolvedValueOnce(success(profile))
    .mockResolvedValueOnce(success({ items: [item] }))
    .mockResolvedValueOnce(success({ items: [withSource] }));
  await session.login(credentials);
  const original = session.getSnapshot();
  await session.refresh();
  expect(session.getSnapshot()).toBe(original);
  expect(await session.records(false, new AbortController().signal)).toEqual([item]);
  expect(await session.records(true, new AbortController().signal)).toEqual([withSource]);
  for (const suffix of ["me", "login-records", "login-records/sources"]) {
    expect(request).toHaveBeenCalledWith(
      `/api/v1/account/${suffix}`,
      expect.objectContaining({ method: "GET", headers: { Authorization: "Bearer fake.access" } }),
    );
  }
});

// 无权查看来源后只核对权限，不重放被拒绝的请求。401 直接清除身份。
test("403 后收回来源权限，401 后阻止继续使用旧令牌", async () => {
  const restricted = Response.json(
    { code: 403, message: "拒绝", data: null, traceId },
    { status: 403 },
  );
  const expired = Response.json(
    { code: 401, message: "失效", data: null, traceId },
    { status: 401 },
  );
  request
    .mockResolvedValueOnce(
      success({
        ...grant,
        profile: { ...profile, permissions: [...profile.permissions, "login_log.source"] },
      }),
    )
    .mockResolvedValueOnce(restricted)
    .mockResolvedValueOnce(success(profile))
    .mockResolvedValueOnce(expired);
  await session.login(credentials);
  await expect(session.records(true, new AbortController().signal)).rejects.toMatchObject({
    status: 403,
    traceId,
  });
  expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile });
  await session.refresh();
  expect(session.getSnapshot()).toMatchObject({
    status: "anonymous",
    error: { status: 401, traceId },
  });
  await expect(session.records(false, new AbortController().signal)).rejects.toMatchObject({
    status: 401,
  });
  expect(request).toHaveBeenCalledTimes(4);
});

// 旧查询即使忽略中止、最终返回成功，也不能覆盖新账号或交给新查询缓存。
test("切换账号和取消查询都会中断旧请求并丢弃迟到结果", async () => {
  const delayed = delayedResponse();
  const old = delayedResponse();
  request
    .mockResolvedValueOnce(success(grant))
    .mockReturnValueOnce(delayed.promise)
    .mockReturnValueOnce(old.promise)
    .mockResolvedValueOnce(success({ ...grant, profile: { ...profile, userId: "42" } }));
  await session.login(credentials);
  const read = new AbortController();
  const records = session.records(false, read.signal);
  read.abort();
  delayed.resolve(success({ items: [] }));
  await expect(records).rejects.toMatchObject({ kind: "cancelled" });
  const refresh = session.refresh();
  await session.login(credentials);
  expect(request.mock.calls[2]?.[1]?.signal?.aborted).toBe(true);
  old.resolve(success(profile));
  await refresh;
  expect(session.getSnapshot()).toMatchObject({
    status: "authenticated",
    profile: { userId: "42" },
  });
});

// 注销立即屏蔽本机身份，冲突时不重试，保留另一标签页的有效 Cookie。
test.each([200, 409])("退出结果 %i 时都清空本机授权，一次发送 Bearer 与 Cookie", async (status) => {
  request
    .mockResolvedValueOnce(success(grant))
    .mockResolvedValueOnce(
      status === 200
        ? success({ loggedOut: true })
        : Response.json({ code: 409, message: "冲突", traceId, data: null }, { status }),
    );
  await session.login(credentials);
  const logout = session.logout();
  expect(session.getSnapshot().status).not.toBe("authenticated");
  await logout;
  expect(request).toHaveBeenCalledTimes(2);
  expect(request).toHaveBeenLastCalledWith(
    "/api/v1/auth/logout",
    expect.objectContaining({
      method: "POST",
      headers: { Authorization: "Bearer fake.access" },
      credentials: "same-origin",
    }),
  );
  expect(request.mock.calls[1]?.[1]?.body).toBeUndefined();
  expect(session.getSnapshot()).toMatchObject(
    status === 200 ? { status: "anonymous" } : { status: "anonymous", error: { status, traceId } },
  );
});

// Cookie 可恢复同一会话的短期访问令牌，但不能延长固定会话或切到另一个用户。
test("访问令牌临期时通过 Cookie 更新，固定期限一到即清理", async () => {
  const short = { ...grant, sessionExpiresAt: now + 1000 };
  request
    .mockResolvedValueOnce(success(short))
    .mockResolvedValueOnce(
      success({ ...short, accessToken: "renewed", accessExpiresAt: now + 1000 }),
    )
    .mockResolvedValueOnce(success(profile));
  await session.login(credentials);
  await vi.advanceTimersByTimeAsync(900_000);
  expect(request).toHaveBeenLastCalledWith(
    "/api/v1/auth/restore",
    expect.objectContaining({ method: "POST" }),
  );
  await session.refresh();
  expect(request).toHaveBeenLastCalledWith(
    "/api/v1/account/me",
    expect.objectContaining({ headers: { Authorization: "Bearer renewed" } }),
  );
  await vi.advanceTimersByTimeAsync(100_000);
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error: { status: 401 } });
  expect(request).toHaveBeenCalledTimes(3);
});

// 即使共享 Cookie 已被其他标签页替换，也不能把新身份应用到旧视图。
test("续期遇到其他用户时清理旧账号", async () => {
  request
    .mockResolvedValueOnce(success(grant))
    .mockResolvedValueOnce(
      success({ ...grant, profile: { ...profile, userId: "42" }, accessExpiresAt: now + 1800 }),
    );
  await session.login(credentials);
  await vi.advanceTimersByTimeAsync(900_000);
  expect(session.getSnapshot().status).toBe("anonymous");
});

// 即使网关始终不返回，前端也只提交一次并给出可识别的超时状态。
test("请求超时后中断底层读取，不自动重发", async () => {
  const delayed = delayedResponse();
  request.mockReturnValueOnce(delayed.promise);
  const login = session.login(credentials);
  await vi.advanceTimersByTimeAsync(10_000);
  expect(request.mock.calls[0]?.[1]?.signal?.aborted).toBe(true);
  delayed.resolve(success(grant));
  await login;
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error: { kind: "timeout" } });
  expect(request).toHaveBeenCalledTimes(1);
});

// 标签页间只广播身份变化提示，不共享账号资料和令牌。
test("收到其他标签页的会话变更后立即隐藏旧资料", async () => {
  const send = vi.fn();
  let channel: TestChannel | undefined;
  // 模拟浏览器消息通道，不跨测试共享会话。
  class TestChannel {
    onmessage?: (event: MessageEvent) => void;
    postMessage = send;
    // 保存浏览器建立的通道以投递标签页消息。
    constructor() {
      channel = this;
    }
  }
  vi.stubGlobal("window", { BroadcastChannel: TestChannel });
  vi.resetModules();
  const { session: tab } = await import("./session");
  request.mockResolvedValueOnce(success(grant));
  await tab.login(credentials);
  expect(send).toHaveBeenCalledWith("changed");
  channel?.onmessage?.(new MessageEvent("message", { data: "changed" }));
  expect(tab.getSnapshot().status).toBe("anonymous");
});

// 刷新时授权收窄，已发出的查询即使成功也不能再写入缓存。
test("刷新权限后拒收此前发起的受限查询", async () => {
  const delayed = delayedResponse();
  request
    .mockResolvedValueOnce(success(grant))
    .mockReturnValueOnce(delayed.promise)
    .mockResolvedValueOnce(success({ ...profile, permissions: ["account.view"] }));
  await session.login(credentials);
  const old = session.records(false, new AbortController().signal);
  await session.refresh();
  delayed.resolve(success({ items: [{ result: "success", occurredAt: now }] }));
  await expect(old).rejects.toMatchObject({ kind: "cancelled" });
  expect(session.getSnapshot()).toMatchObject({
    status: "authenticated",
    profile: { permissions: ["account.view"] },
  });
});

// 续期在权限刷新之前发出时，旧资料不得覆盖后来确认的撤权状态。
test("换令牌的迟到响应不能恢复已经撤销的权限", async () => {
  const late = delayedResponse();
  request
    .mockResolvedValueOnce(success(grant))
    .mockReturnValueOnce(late.promise)
    .mockResolvedValueOnce(success({ ...profile, permissions: ["account.view"] }));
  await session.login(credentials);
  await vi.advanceTimersByTimeAsync(870000);
  await session.refresh();
  late.resolve(success({ ...grant, accessExpiresAt: now + 1800 }));
  await vi.advanceTimersByTimeAsync(1);
  expect(session.getSnapshot()).toMatchObject({
    status: "authenticated",
    profile: { permissions: ["account.view"] },
  });
});

// 休眠只推进壁钟，不执行定时器，模拟唤醒时可见性事件先于续期回调。
test("休眠跨过短期令牌有效期后，两个只读请求共用一次续期", async () => {
  const pending = delayedResponse();
  request
    .mockResolvedValueOnce(success(grant))
    .mockReturnValueOnce(pending.promise)
    .mockResolvedValueOnce(success(profile))
    .mockResolvedValueOnce(success({ items: [] }));
  await session.login(credentials);
  vi.setSystemTime((now + 1200) * 1000);
  const refresh = session.refresh();
  const records = session.records(false, new AbortController().signal);
  pending.resolve(success({ ...grant, accessToken: "renewed", accessExpiresAt: now + 2100 }));
  await Promise.all([refresh, records]);
  expect(request).toHaveBeenCalledTimes(4);
  expect(request.mock.calls[1]?.[0]).toBe("/api/v1/auth/restore");
  for (const path of ["me", "login-records"]) {
    expect(request).toHaveBeenCalledWith(
      `/api/v1/account/${path}`,
      expect.objectContaining({ headers: { Authorization: "Bearer renewed" } }),
    );
  }
  expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile });
});

// 超过固定会话期限不能重新换令牌，Cookie 指向其他会话时也不能沿用旧视图。
test.each([1200, 28800])("休眠 %i 秒后拒绝跨会话读取", async (seconds) => {
  request.mockResolvedValueOnce(success(grant)).mockResolvedValueOnce(
    success({
      ...grant,
      accessExpiresAt: now + seconds + 900,
      sessionExpiresAt: now + seconds + 28800,
    }),
  );
  await session.login(credentials);
  vi.setSystemTime((now + seconds) * 1000);
  await session.refresh();
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error: { status: 401 } });
  expect(request).toHaveBeenCalledTimes(seconds === 28800 ? 1 : 2);
  if (seconds < 28800) expect(request.mock.calls[1]?.[0]).toBe("/api/v1/auth/restore");
});

const application = {
  username: credentials.username,
  password: credentials.password,
  confirmPassword: credentials.password,
  challengeId: "mock-register",
  points: proof.points,
};

// 自助注册只提交凭据和点选结果，不授予角色，也不把用户自动登录。
test("注册申请进入待审批状态后保持未登录", async () => {
  request.mockResolvedValueOnce(
    Response.json({ code: 401, message: "未登录", data: null, traceId }, { status: 401 }),
  );
  await session.restore();
  const original = session.getSnapshot();
  expect(original.status).toBe("anonymous");
  request.mockClear().mockResolvedValueOnce(success({ pendingApproval: true }));
  const input = { ...application, roles: ["admin"] };
  await expect(register(input)).resolves.toBeUndefined();
  expect(request).toHaveBeenCalledTimes(1);
  expect(request).toHaveBeenCalledWith(
    "/api/v1/auth/register",
    expect.objectContaining({
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(application),
      credentials: "omit",
      redirect: "error",
    }),
  );
  expect(session.getSnapshot()).toBe(original);
});

// 注册和登录共用请求层，仍需区分两种动作的限流和冲突提示。
test.each([
  [409, "账号不可用"],
  [429, "注册过于频繁，请稍后再试"],
])("注册失败 %i 时保留追踪号且不透传服务端错误", async (status, message) => {
  request.mockResolvedValueOnce(
    Response.json({ code: status, message: "fake password", data: null, traceId }, { status }),
  );
  await expect(register(application)).rejects.toMatchObject({
    status,
    code: status,
    message,
    traceId,
  });
  expect(request).toHaveBeenCalledTimes(1);
});

// 未明确受理的响应不能触发审批成功提示，断网后也不重放注册。
test("待审批字段不为真或网络中断时注册结果不确定", async () => {
  request
    .mockResolvedValueOnce(success({ pendingApproval: false }))
    .mockRejectedValueOnce(new Error("fake password"));
  await expect(register(application)).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(register(application)).rejects.toMatchObject({
    kind: "network",
    message: "网络连接中断，请检查网络",
  });
  expect(request).toHaveBeenCalledTimes(2);
});

const captcha = {
  challengeId: "mock-current",
  image: "data:image/png;base64,iVBORw0KGgo=",
  expiresAt: now + 90,
};

// 用固定占位值核对首次申请和刷新契约，仅检查图片字段格式。
test("获取图形验证码时区分登录与注册，刷新对旧编号编码", async () => {
  request.mockResolvedValueOnce(success(captcha)).mockResolvedValueOnce(success(captcha));
  const { signal } = new AbortController();
  expect(await getCaptcha("login", undefined, signal)).toEqual(captcha);
  expect(await getCaptcha("register", "abc&x=1", signal)).toEqual(captcha);
  for (const suffix of ["purpose=login", "purpose=register&previousId=abc%26x%3D1"]) {
    expect(request).toHaveBeenCalledWith(
      `/api/v1/auth/captcha?${suffix}`,
      expect.objectContaining({
        method: "GET",
        credentials: "omit",
        headers: {},
        cache: "no-store",
      }),
    );
  }
});

// 验证码拉取、登录和注册分别给出固定提示，不能重复发送凭据或透传响应正文。
test("验证码限流和图形验证失败时按操作提示", async () => {
  request
    .mockResolvedValueOnce(
      Response.json({ code: 429, message: "private", data: null, traceId }, { status: 429 }),
    )
    .mockResolvedValueOnce(
      Response.json({ code: 400, message: "private", data: null, traceId }, { status: 400 }),
    )
    .mockResolvedValueOnce(
      Response.json({ code: 400, message: "private", data: null, traceId }, { status: 400 }),
    );
  await expect(getCaptcha("login", undefined, new AbortController().signal)).rejects.toMatchObject({
    status: 429,
    traceId,
    message: "验证码请求过于频繁，请稍后再试",
  });
  const error = { message: "图形验证失败，请重试", status: 400, traceId };
  await session.login(credentials);
  expect(session.getSnapshot()).toMatchObject({ status: "anonymous", error });
  await expect(register(application)).rejects.toMatchObject(error);
  expect(request).toHaveBeenCalledTimes(3);
});

// 已切换页面的旧图、站外图片和未声明字段都不能交给下一次表单。
test("验证码取消后丢弃迟到结果，仅返回契约定义的图片与元数据", async () => {
  const pending = delayedResponse();
  request
    .mockReturnValueOnce(pending.promise)
    .mockResolvedValueOnce(success({ ...captcha, image: "https://example.invalid/image.png" }))
    .mockResolvedValueOnce(success({ ...captcha, extra: "unused" }));
  const old = new AbortController();
  const first = getCaptcha("login", undefined, old.signal);
  old.abort();
  pending.resolve(success(captcha));
  await expect(first).rejects.toMatchObject({ kind: "cancelled" });
  const { signal } = new AbortController();
  await expect(getCaptcha("register", undefined, signal)).rejects.toMatchObject({
    kind: "invalid",
    traceId,
  });
  expect(await getCaptcha("register", undefined, signal)).toEqual(captcha);
});
