import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { session } from "../../api/session";
import { listMembers, replaceMembers } from "./groups-api";

const http = vi.fn<typeof fetch>();

// 构造与网关一致的成功响应。
function ok(data: unknown) {
  return Response.json({
    code: 0,
    message: "OK",
    data,
    traceId: "12b078d967668b929089571ceaa742b2",
  });
}

// 从恢复会话入口取得测试令牌，仅模拟 HTTP 边界。
beforeEach(async () => {
  vi.useFakeTimers();
  vi.setSystemTime(1_800_000_000_000);
  vi.stubGlobal(
    "fetch",
    http.mockReset().mockResolvedValueOnce(
      ok({
        profile: {
          userId: "4",
          username: "test",
          displayName: "管理员",
          roles: [],
          permissions: ["group.read", "group.members", "mini.manage"],
          menus: [],
        },
        accessToken: "fake.token",
        accessExpiresAt: 1_800_000_900,
        sessionExpiresAt: 1_800_028_800,
      }),
    ),
  );
  await session.restore();
  http.mockClear();
});

// 移除网关替身与续期计时器。
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// 成员查询必须读取完整结果，保留负号和超出 JS 整数精度的编号。
test("替换小程序组成员时保留其他页的编号，清空时显式提交空数组", async () => {
  http
    .mockResolvedValueOnce(ok({ userIds: ["-9223372036854775807", "3"] }))
    .mockResolvedValueOnce(ok({ id: "-4" }))
    .mockResolvedValueOnce(ok({ id: "-4" }));
  const ids = await listMembers("mini", "-4", new AbortController().signal);
  expect(http.mock.calls[0]?.[0]).toBe("/api/v1/identity/groups/-4/members?client=mini");
  const selected = new Set(ids);
  selected.delete("3");
  selected.add("4");
  await replaceMembers("mini", "-4", selected);
  expect(http).toHaveBeenNthCalledWith(
    2,
    "/api/v1/identity/groups/-4/members",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "mini", userIds: ["-9223372036854775807", "4"] }),
    }),
  );
  await replaceMembers("mini", "-4", new Set());
  expect(http.mock.calls[2]?.[1]?.body).toBe('{"client":"mini","userIds":[]}');
});

// 异常成员响应必须阻断编辑，即使只错了一个编号。
test("不把缺失或损坏的成员列表当成空组", async () => {
  for (const value of [{}, { userIds: ["-4", 42] }]) {
    http.mockResolvedValueOnce(ok(value));
    await expect(listMembers("web", "3", new AbortController().signal)).rejects.toMatchObject({
      kind: "invalid",
    });
  }
  expect(http).toHaveBeenCalledTimes(2);
});

// 先按父级构树，移动时只允许选择当前组及其子树之外的节点。
test("同入口查询分层展示，移动时排除自身和所有后代", async () => {
  const { listGroups, groupRows } = await import("./groups-api");
  const base = { client: "web", enabled: true, name: "维护", code: "ops", memberCount: 0 };
  const items = [
    { ...base, id: "-3", parentId: "-2" },
    { ...base, id: "-2", parentId: "1" },
    { ...base, id: "1", parentId: "" },
    { ...base, id: "4", parentId: "" },
  ];
  http.mockResolvedValueOnce(ok({ items }));
  const nodes = await listGroups("web", new AbortController().signal);
  expect(groupRows(nodes)).toMatchObject([
    { id: "1", depth: 0 },
    { id: "-2", depth: 1 },
    { id: "-3", depth: 2 },
    { id: "4", depth: 0 },
  ]);
  expect(groupRows(nodes, "-2")).toMatchObject([{ id: "1" }, { id: "4" }]);
  http.mockResolvedValueOnce(ok({ items }));
  await expect(listGroups("mini", new AbortController().signal)).rejects.toMatchObject({
    kind: "invalid",
  });
});

// 检查创建、修改和启停的写入边界，更新基本信息不得隐式变更启用状态。
test("新建根组显式停用，移动组与启用组分别提交", async () => {
  const { saveGroup, setGroupStatus } = await import("./groups-api");
  const data = { parentId: "", code: "qa", name: "质检" };
  http
    .mockResolvedValueOnce(ok({ id: "4" }))
    .mockResolvedValueOnce(ok({ id: "4" }))
    .mockResolvedValueOnce(ok({ id: "4" }));
  await saveGroup("web", data, undefined, false);
  await saveGroup("web", { ...data, parentId: "-1" }, "4");
  await setGroupStatus("web", "4", true);
  expect(http).toHaveBeenNthCalledWith(
    1,
    "/api/v1/identity/groups",
    expect.objectContaining({
      method: "POST",
      body: JSON.stringify({ client: "web", ...data, enabled: false }),
    }),
  );
  expect(http).toHaveBeenNthCalledWith(
    2,
    "/api/v1/identity/groups/4",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "web", ...data, parentId: "-1" }),
    }),
  );
  expect(http).toHaveBeenNthCalledWith(
    3,
    "/api/v1/identity/groups/4/status",
    expect.objectContaining({
      method: "PUT",
      body: JSON.stringify({ client: "web", enabled: true }),
    }),
  );
});

// 切页、搜索和角色授权都不能把未显示的原成员挤出选择范围。
test("变更预览逐个列明新增与移除，并保留所有未改成员", async () => {
  const { memberChanges } = await import("./groups-api");
  expect(memberChanges(["-7", "8", "3"], new Set(["-7", "3", "4", "5"]))).toEqual({
    added: ["4", "5"],
    removed: ["8"],
  });
});

// 网关接收规范的有符号 64 位整数，包括零，不允许溢出或前导零。
test("零号组可读取和写入零号成员以及有符号整数边界", async () => {
  const { listGroups } = await import("./groups-api");
  const ids = ["0", "-9223372036854775808", "9223372036854775807"];
  const node = {
    client: "web",
    id: "0",
    parentId: "",
    enabled: true,
    name: "零号组",
    code: "zero",
    memberCount: 3,
  };
  http
    .mockResolvedValueOnce(ok({ items: [node] }))
    .mockResolvedValueOnce(ok({ userIds: ids }))
    .mockResolvedValueOnce(ok({ id: "0" }));
  const signal = new AbortController().signal;
  expect(await listGroups("web", signal)).toEqual([node]);
  expect(await listMembers("web", "0", signal)).toEqual(ids);
  await replaceMembers("web", "0", new Set(ids));
  expect(http.mock.calls[2]?.[1]?.body).toBe(JSON.stringify({ client: "web", userIds: ids }));
  for (const id of ["-9223372036854775809", "9223372036854775808", "-0", "00"]) {
    http.mockResolvedValueOnce(ok({ userIds: [id] }));
    await expect(listMembers("web", "0", signal)).rejects.toMatchObject({ kind: "invalid" });
  }
});
