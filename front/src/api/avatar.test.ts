import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { type AvatarTarget, readAvatar, removeAvatar, uploadAvatar } from "./avatar";
import { type Profile, session } from "./session";

const http = vi.fn<typeof fetch>();
const traceId = "a9df09468637497a898239a2f74cd410";
const profile = {
  userId: "8",
  username: "reader",
  displayName: "管理员",
  roles: [],
  permissions: ["account.view", "user.read", "user.update", "mini.manage"],
  menus: [],
};
const self: AvatarTarget = { kind: "self" };
const mini: AvatarTarget = { kind: "user", userId: "0", client: "mini" };
const mine = "/api/v1/account/avatar";
const managed = "/api/v1/identity/users/0/avatar?client=mini";
const link = {
  hasAvatar: true,
  avatarUrl: `http://127.0.0.1:18080/media/avatars/${"a".repeat(64)}`,
  avatarExpiresAt: 0,
};

// 独立构造网关响应，错误正文不得传给页面。
function envelope(data: unknown, status = 200) {
  return Response.json(
    { code: status === 200 ? 0 : status, data, message: "private", traceId },
    { status },
  );
}

// 使用模拟会话，禁止向真实网关发送图片。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal("fetch", http.mockReset());
  http.mockResolvedValueOnce(
    envelope({
      profile,
      accessToken: "test.token",
      accessExpiresAt: 1_800_000_900,
      sessionExpiresAt: 1_800_028_800,
    }),
  );
  await session.restore();
  http.mockClear();
});

// 清除每个测试的模拟网络和时钟。
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

// 用单像素 PNG 校验头像上传时的文件内容。
const image = new File(
  [
    Uint8Array.from(
      Buffer.from(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
        "base64",
      ),
    ),
  ],
  "photo.png",
  { type: "image/png" },
);

// 头像接口只返回链接，浏览器显示图片时不应通过网关请求层转发令牌。
test("读取本人和指定账号的头像链接时只请求同源网关，保留长期地址原文", async () => {
  http
    .mockResolvedValueOnce(envelope({ ...link, objectKey: "private" }))
    .mockResolvedValueOnce(envelope(null, 404));
  expect(await readAvatar(self)).toEqual(link);
  expect(await readAvatar(mini)).toBeNull();
  expect(http).toHaveBeenCalledTimes(2);
  for (const path of [mine, managed]) {
    expect(http).toHaveBeenCalledWith(
      path,
      expect.objectContaining({
        method: "GET",
        mode: "same-origin",
        cache: "no-store",
        redirect: "error",
        headers: { Authorization: "Bearer test.token" },
      }),
    );
  }
});

// 已设置的历史头像没有公开地址，仍可移除。新上传必须返回可显示的地址。
test("历史头像仅在读取时允许空地址，上传成功必须有长期链接", async () => {
  const legacy = { ...link, avatarUrl: "" };
  http.mockResolvedValueOnce(envelope(legacy)).mockResolvedValueOnce(envelope(legacy));
  expect(await readAvatar(mini)).toEqual(legacy);
  await expect(uploadAvatar(self, image)).rejects.toMatchObject({ kind: "invalid", traceId });
  expect(http).toHaveBeenCalledTimes(2);
});

// 缺失路由时代理也可能返回普通 404 页面，不能误报为该账户没有头像。
test("只有网关返回约定的资源不存在响应才退回默认头像", async () => {
  http.mockResolvedValueOnce(new Response("not found", { status: 404 }));
  await expect(readAvatar(self)).rejects.toMatchObject({ kind: "http", status: 404 });
});

// 仅交付可直接用于图片的地址，错误提示不包含头像地址和返回正文。
test("读取与上传均拒绝不安全地址和非零过期时间，保留追踪号且不重试", async () => {
  const invalid = [
    { avatarUrl: "javascript:alert(1)" },
    { avatarUrl: "data:image/png;base64,AA==" },
    { avatarUrl: "//images.example.test/test.png" },
    { avatarUrl: "https://account:secret@images.example.test/a" },
    { avatarUrl: "https://images.example.test/a#test" },
    { avatarUrl: "https://invalid host/test" },
    { avatarUrl: `${link.avatarUrl}?v=1` },
    { avatarUrl: link.avatarUrl.slice(0, -1) },
    { avatarUrl: link.avatarUrl.replace("avatars", "files") },
    { avatarUrl: link.avatarUrl.replace("127.", "user@127.") },
    { avatarExpiresAt: 1_800_000_300 },
    { avatarExpiresAt: "0" },
    { avatarExpiresAt: 1_800_000_300_000 },
    { avatarExpiresAt: 1_800_000_300.5 },
    { hasAvatar: false },
  ];
  for (const fields of invalid) {
    const data = { ...link, ...fields };
    http.mockResolvedValueOnce(envelope(data)).mockResolvedValueOnce(envelope(data));
    const failure = { kind: "invalid", message: "服务响应异常", traceId };
    await expect(readAvatar(mini)).rejects.toMatchObject(failure);
    await expect(uploadAvatar(self, image)).rejects.toMatchObject(failure);
  }
  expect(http).toHaveBeenCalledTimes(invalid.length * 2);
});

// 上传不手工指定 multipart 边界、对象键或目标参数，移除没有正文。
test("本人和管理目标均仅上传一个 file，上传返回新链接，删除只返回确认状态", async () => {
  const uploadedLink = {
    ...link,
    avatarUrl: `https://images.example.test/media/avatars/${"b".repeat(64)}`,
  };
  for (const [target, path] of [
    [self, mine],
    [mini, managed],
  ] as const) {
    http
      .mockClear()
      .mockResolvedValueOnce(envelope({ ...uploadedLink, objectKey: "private" }))
      .mockResolvedValueOnce(envelope({ hasAvatar: false }));
    expect(await uploadAvatar(target, image)).toEqual(uploadedLink);
    expect(await removeAvatar(target)).toEqual({ hasAvatar: false });
    const headers = { Authorization: "Bearer test.token" };
    expect(http).toHaveBeenCalledWith(path, expect.objectContaining({ method: "POST", headers }));
    const form = http.mock.calls[0]?.[1]?.body;
    if (!(form instanceof FormData)) throw new Error("未发送 multipart 表单");
    expect([...form.keys()]).toEqual(["file"]);
    const uploaded = form.get("file");
    if (!(uploaded instanceof File)) throw new Error("缺少文件");
    expect(await uploaded.arrayBuffer()).toEqual(await image.arrayBuffer());
    expect(http).toHaveBeenCalledWith(
      path,
      expect.objectContaining({ method: "DELETE", body: undefined, headers }),
    );
    expect(http).toHaveBeenCalledTimes(2);
  }
});

// 拒绝路径注入、越界编号、空文件、类型不符和超出文件上限的输入。
test("非法账号和文件不发起请求，允许负数目标及恰好 5 MiB", async () => {
  for (const userId of ["1/../2", "9223372036854775808"]) {
    await expect(readAvatar({ kind: "user", client: "web", userId })).rejects.toMatchObject({
      status: 400,
    });
  }
  for (const file of [
    new File([], "empty.jpg", { type: "image/jpeg" }),
    new File(["<svg/>"], "unsafe.svg", { type: "image/svg+xml" }),
    new File([new Uint8Array(5 * 1024 * 1024 + 1)], "large.png", { type: "image/png" }),
  ]) {
    await expect(uploadAvatar(self, file)).rejects.toMatchObject({ status: 400 });
  }
  expect(http).not.toHaveBeenCalled();
  // 传输层只验证文件类型和长度，内容解码由网关核验。
  const file = new File([new Uint8Array(5 * 1024 * 1024)], "max.webp", { type: "image/webp" });
  http.mockResolvedValueOnce(envelope(link));
  await uploadAvatar({ kind: "user", client: "web", userId: "-9007199254740993" }, file);
  expect(http.mock.calls[0]?.[0]).toBe(
    "/api/v1/identity/users/-9007199254740993/avatar?client=web",
  );
});

// 头像只能由网关确认，拒绝伪装成图片的文本及自相矛盾的变更结果。
test("拒绝错误响应类型，写入结果缺失或网络中断时不重放", async () => {
  http
    .mockResolvedValueOnce(new Response("<svg/>", { headers: { "Content-Type": "image/svg+xml" } }))
    .mockResolvedValueOnce(envelope({ hasAvatar: false }))
    .mockResolvedValueOnce(envelope({ hasAvatar: true }))
    .mockRejectedValueOnce(new TypeError("private"));
  await expect(readAvatar(self)).rejects.toMatchObject({ kind: "invalid" });
  await expect(uploadAvatar(self, image)).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(removeAvatar(mini)).rejects.toMatchObject({ kind: "invalid", traceId });
  await expect(uploadAvatar(mini, image)).rejects.toMatchObject({ kind: "network" });
  expect(http).toHaveBeenCalledTimes(4);
});

// 读取可以取消，403 复核本人权限，401 清理内存令牌。
test("头像请求遵守原有权限和会话隔离", async () => {
  http
    .mockResolvedValueOnce(envelope(link))
    .mockResolvedValueOnce(envelope(null, 403))
    .mockResolvedValueOnce(envelope(profile))
    .mockResolvedValueOnce(envelope(null, 401));
  const controller = new AbortController();
  const reading = readAvatar(self, controller.signal);
  controller.abort();
  await expect(reading).rejects.toMatchObject({ kind: "cancelled" });
  await expect(uploadAvatar(mini, image)).rejects.toMatchObject({ status: 403, traceId });
  expect(http.mock.calls[2]?.[0]).toBe("/api/v1/account/me");
  await expect(removeAvatar(self)).rejects.toMatchObject({ status: 401, traceId });
  expect(session.getSnapshot().status).toBe("anonymous");
  await expect(readAvatar(self)).rejects.toMatchObject({ status: 401 });
  expect(http).toHaveBeenCalledTimes(4);
});

// 旧会话没有头像字段，换图、清空和真正撤权应分别处理。
test("资料中的头像链接替换或清空不重置授权，撤权仍清理", async () => {
  const withAvatar: Profile = {
    ...profile,
    avatarUrl: link.avatarUrl,
    avatarExpiresAt: link.avatarExpiresAt,
  };
  const empty: Profile = { ...profile, avatarUrl: "", avatarExpiresAt: 0 };
  http
    .mockResolvedValueOnce(envelope(withAvatar))
    .mockResolvedValueOnce(envelope(empty))
    .mockResolvedValueOnce(envelope({ ...empty, permissions: [] }));
  const clear = vi.fn();
  const stop = session.subscribeAccess(clear);
  try {
    for (const expected of [withAvatar, empty]) {
      await session.refresh();
      expect(session.getSnapshot()).toMatchObject({ status: "authenticated", profile: expected });
      expect(clear).not.toHaveBeenCalled();
    }
    await session.refresh();
    expect(clear).toHaveBeenCalledTimes(1);
  } finally {
    stop();
  }
});

// 上传专用路由有十五秒处理期限，不能沿用十秒读超时，也不能重复上传。
test("上传给网关留足处理时间，超时后只提交一次", async () => {
  let resolve!: (response: Response) => void;
  // 延迟到超时后才返回成功，验证迟到响应不覆盖超时。
  const response = new Promise<Response>((finish) => {
    resolve = finish;
  });
  http.mockReturnValueOnce(response);
  const pending = uploadAvatar(self, image);
  await vi.advanceTimersByTimeAsync(15000);
  expect(http.mock.calls[0]?.[1]?.signal?.aborted).toBe(false);
  await vi.advanceTimersByTimeAsync(1000);
  resolve(envelope(link));
  await expect(pending).rejects.toMatchObject({ kind: "timeout" });
  expect(http).toHaveBeenCalledTimes(1);
});
