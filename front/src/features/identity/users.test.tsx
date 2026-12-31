import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { session } from "../../api/session";
import { UserWorkspace } from "./users";
import {
  approveUser,
  getUser,
  listUsers,
  resetUserPassword,
  saveUser,
  setUserStatus,
  type UserItem,
} from "./users-api";
import { AccountForm, UserActions, UserSummary } from "./users-detail";

const api = "/api/v1/identity/users";
const http = vi.fn<typeof fetch>();
const user = {
  id: "-9007199254740995",
  client: "web" as const,
  username: "tester",
  displayName: "演示",
  mobile: "00123456789",
  enabled: false,
  mobileVerified: true,
};

// 通过实际请求边界模拟网关返回，不跳过会话校验。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    data,
    traceId: "0123456789abcdef0123456789abcdef",
  });
}

// 恢复模拟的管理员会话，只保留业务请求供断言。
beforeEach(async () => {
  vi.useFakeTimers();
  const now = Math.floor(Date.now() / 1000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "42",
          username: "tester",
          displayName: "管理员",
          menus: [],
          roles: [],
          permissions: ["user.read"],
        },
        accessToken: "test.token",
        accessExpiresAt: now + 300,
        sessionExpiresAt: now + 600,
      }),
    ),
  );
  await session.restore();
  http.mockClear();
});

// 隔离每个用例的续期与请求模拟。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 检查禁用条件、精度以及网关错误返回另一入口账号时的数据隔离。
it("原样传递分页条件与长编号，拒绝混入小程序用户", async () => {
  const query = { client: "web" as const, enabled: false, page: 2, pageSize: 20 };
  const signal = new AbortController().signal;
  http
    .mockResolvedValueOnce(ok({ items: [user], total: 21 }))
    .mockResolvedValueOnce(ok({ items: [{ ...user, client: "mini" }], total: 21 }));
  expect((await listUsers(query, signal)).items[0]?.id).toBe("-9007199254740995");
  expect(http).toHaveBeenCalledWith(
    `${api}?client=web&enabled=false&page=2&pageSize=20`,
    expect.objectContaining({ method: "GET" }),
  );
  await expect(listUsers(query, signal)).rejects.toMatchObject({ kind: "invalid" });
  for (const id of ["12345678901234567890", "03", "-0"]) {
    http.mockResolvedValueOnce(ok({ items: [{ ...user, id }], total: 21 }));
    await expect(listUsers(query, signal)).rejects.toMatchObject({ kind: "invalid" });
  }
});

const profile = {
  realName: "示例",
  employeeNo: "0007",
  email: "",
  departmentName: "",
  jobTitle: "",
  remark: "原备注",
  avatarKey: "avatars/user",
};

// 表单只允许维护账号和指定资料，编辑后仍须保留其他资料与工号格式。
it("只接收目标详情，编辑时区分原值、省略与清空，资料整份提交", async () => {
  const signal = new AbortController().signal;
  http
    .mockResolvedValueOnce(ok({ user, profile: null }))
    .mockResolvedValueOnce(ok({ user, profile }));
  await expect(getUser("web", "12", signal)).rejects.toMatchObject({ kind: "invalid" });
  const detail = await getUser("web", user.id, signal);
  expect(http).toHaveBeenLastCalledWith(
    `${api}/${user.id}?client=web`,
    expect.objectContaining({ method: "GET" }),
  );
  const form = new FormData();
  form.set("username", user.username);
  form.set("displayName", "新名字");
  form.set("password", "should-not-send");
  form.set("enabled", "true");
  form.set("mobile", user.mobile);
  http.mockResolvedValueOnce(ok({ id: user.id })).mockResolvedValueOnce(ok({ id: user.id }));
  await saveUser("web", form, detail);
  const expected = { client: "web", username: user.username, displayName: "新名字" };
  expect(JSON.parse(String(http.mock.calls[2]?.[1]?.body))).toEqual(expected);
  form.set("remark", "新备注");
  form.set("avatarKey", "fake");
  form.set("mobile", "");
  await saveUser("web", form, detail);
  expect(http).toHaveBeenLastCalledWith(
    `${api}/${user.id}`,
    expect.objectContaining({ method: "PUT" }),
  );
  const fields = {
    realName: "示例",
    employeeNo: "0007",
    email: "",
    departmentName: "",
    jobTitle: "",
    remark: "新备注",
  };
  expect(JSON.parse(String(http.mock.calls[3]?.[1]?.body))).toEqual({
    ...expected,
    mobile: "",
    profile: fields,
  });
  http
    .mockResolvedValueOnce(ok({ user, profile: fields }))
    .mockResolvedValueOnce(ok({ id: user.id }));
  const withoutKey = await getUser("web", user.id, signal);
  form.set("remark", "再次修改");
  await saveUser("web", form, withoutKey);
  expect(JSON.parse(String(http.mock.calls[5]?.[1]?.body)).profile).toEqual({
    ...fields,
    remark: "再次修改",
  });
});

// 两端建号要求不同，Web 凭据按 UTF-8 字节限制，确认密码绝不外发。
it("小程序必填号码且不传密码，Web 可不设密码并拒绝非法凭据", async () => {
  const form = new FormData();
  form.set("displayName", "小林");
  form.set("password", "不可传给小程序");
  await expect(saveUser("mini", form)).rejects.toThrow("手机号");
  form.set("mobile", "00123");
  http.mockResolvedValueOnce(ok({ id: "9" }));
  await saveUser("mini", form);
  expect(http).toHaveBeenLastCalledWith(api, expect.objectContaining({ method: "POST" }));
  expect(JSON.parse(String(http.mock.calls[0]?.[1]?.body))).toEqual({
    client: "mini",
    username: "",
    displayName: "小林",
    mobile: "00123",
  });
  form.set("username", "tester");
  form.delete("password");
  form.delete("mobile");
  http.mockResolvedValueOnce(ok({ id: "10" })).mockResolvedValueOnce(ok({ id: "11" }));
  await saveUser("web", form);
  expect(JSON.parse(String(http.mock.calls[1]?.[1]?.body))).toEqual({
    client: "web",
    username: "tester",
    displayName: "小林",
  });
  form.set("password", "一二三");
  await expect(saveUser("web", form)).rejects.toThrow("字节");
  form.set("password", "一二三四");
  form.set("confirmPassword", "一二三四");
  await saveUser("web", form);
  expect(JSON.parse(String(http.mock.calls[2]?.[1]?.body))).toEqual({
    client: "web",
    username: "tester",
    displayName: "小林",
    password: "一二三四",
  });
});

// 三个独立动作分别检查请求契约、错误回执和不确定结果下的调用次数。
it("启停显式传布尔值，审批与密码仅限 Web，结果未知不重试", async () => {
  const mini = { ...user, client: "mini" as const };
  const form = new FormData();
  form.set("password", "一二三四");
  form.set("confirmPassword", "一二三四");
  await expect(approveUser(mini)).rejects.toThrow("Web");
  await expect(resetUserPassword(mini, form)).rejects.toThrow("Web");
  expect(http).not.toHaveBeenCalled();
  http
    .mockResolvedValueOnce(ok({ id: user.id }))
    .mockResolvedValueOnce(ok({ id: "123" }))
    .mockRejectedValueOnce(new Error("断网"));
  await setUserStatus({ ...mini, enabled: true }, false);
  await expect(approveUser(user)).rejects.toMatchObject({ kind: "invalid" });
  await expect(resetUserPassword(user, form)).rejects.toMatchObject({ kind: "network" });
  expect(http).toHaveBeenCalledTimes(3);
  expect(http).toHaveBeenNthCalledWith(
    1,
    `${api}/${user.id}/status`,
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "mini", enabled: false }),
    }),
  );
  expect(http).toHaveBeenNthCalledWith(
    2,
    `${api}/${user.id}/approve`,
    expect.objectContaining({ method: "POST", body: JSON.stringify({ client: "web" }) }),
  );
  expect(http).toHaveBeenNthCalledWith(
    3,
    `${api}/${user.id}/reset-password`,
    expect.objectContaining({
      method: "POST",
      body: JSON.stringify({ client: "web", newPassword: "一二三四" }),
    }),
  );
});

// 权限动作逐项展示，手机默认脱敏，只在用户主动编辑时回填完整号码。
it("受限用户只见可执行动作，详情不回显完整手机号", () => {
  const summary = summaryFor(user, ["user.read"]);
  expect(summary).not.toContain(user.mobile);
  expect(summary).not.toContain(profile.avatarKey);
  expect(summary).toContain("0007");
  // 只观察各动作可见性，无需导航。
  function stay() {}
  const actions = renderToStaticMarkup(
    <UserActions user={user} permissions={["user.approve", "user.update"]} open={stay} />,
  );
  expect(actions).toContain("审批并启用");
  expect(actions).toContain("编辑资料");
  expect(actions).not.toContain("重置密码");
  expect(actions).not.toContain("用户角色");
  const mini = renderToStaticMarkup(
    <UserActions
      user={{ ...user, client: "mini" }}
      permissions={["mini.manage", "mini.operations", "user.approve", "user.reset_password"]}
      open={stay}
    />,
  );
  expect(mini).not.toContain("操作记录");
  expect(mini).not.toContain("重置密码");
  expect(mini).not.toContain("审批并启用");
});

// 头像读取组件沿用实际页面的查询提供器，服务端静态渲染不发起图片请求。
function summaryFor(account: UserItem, permissions: string[]) {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <UserSummary detail={{ user: account, profile }} permissions={permissions} />
    </QueryClientProvider>,
  );
}

// 验证调用者只能在对应入口具有更新权限时管理头像。
it("详情中的头像管理按钮逐端校验更新权限", () => {
  const mini = { ...user, client: "mini" as const };
  const update = ["user.read", "user.update"];
  expect(summaryFor(user, ["user.read"])).not.toContain("管理头像");
  expect(summaryFor(user, update)).toContain("管理头像");
  expect(summaryFor(mini, ["user.read", "mini.manage"])).not.toContain("管理头像");
  expect(summaryFor(mini, update)).not.toContain("管理头像");
  expect(summaryFor(mini, [...update, "mini.manage"])).toContain("管理头像");
});

// 密码只出现在 Web 建号时，小程序表单必填手机号。
it("建号区分两端必填字段，编辑不混入密码", () => {
  const mini = renderToStaticMarkup(<AccountForm client="mini" />);
  expect(mini).toContain("手机号");
  expect(mini).not.toContain('type="password"');
  const web = renderToStaticMarkup(<AccountForm client="web" />);
  expect(web).toContain('name="confirmPassword"');
  const edit = renderToStaticMarkup(<AccountForm client="web" detail={{ user, profile }} />);
  expect(edit).not.toContain('type="password"');
  expect(edit).not.toContain("avatarKey");
  expect(edit).toContain('value="0007"');
});

// 操作记录只按自身权限展示，无用户读取权时不应挂载列表查询。
it("小程序操作记录可单独进入，缺少任何一项权限都不提供入口", () => {
  const permissions = ["mini.manage", "mini.operations", "device_scope.read"];
  const html = renderToStaticMarkup(<UserWorkspace client="mini" permissions={permissions} />);
  expect(html).toContain("操作记录");
  expect(html).not.toContain("搜索显示名称");
  expect(html).not.toContain("新增用户");
  for (const missing of permissions) {
    const remaining = permissions.filter(
      // 逐项撤销，防止部分满足便能打开入口。
      (permission) => permission !== missing,
    );
    expect(
      renderToStaticMarkup(<UserWorkspace client="mini" permissions={remaining} />),
    ).not.toContain("操作记录");
  }
  expect(
    renderToStaticMarkup(<UserWorkspace client="web" permissions={permissions} />),
  ).not.toContain("操作记录");
  expect(http).not.toHaveBeenCalled();
});
