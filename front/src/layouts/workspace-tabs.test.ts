import { expect, test, vi } from "vitest";
import { canDiscard, moveTab, planAction, restoreTabs, syncTabs } from "./workspace-tabs-state";

const home = "/account";
const users = "/identity/users";
const roles = "/identity/roles";
const groups = "/identity/groups";
const links = [
  { route: users, title: "用户" },
  { route: roles, title: "角色" },
  { route: groups, title: "用户组" },
  { route: home, title: "主页" },
] as const;

// 储存顺序可能重复、带有撤权路由和旧位置，只有实际访问的页面才挂载。
test("固定主页、裁剪无权页面并按当前 URL 激活，不重复打开", () => {
  const tabs = restoreTabs([roles, roles, home, "/identity/mini-users"], links, users);
  expect(tabs).toEqual([
    { route: home, title: "主页", visited: false, revision: 0 },
    { route: roles, title: "角色", visited: false, revision: 0 },
    { route: users, title: "用户", visited: true, revision: 0 },
  ]);
  const opened = syncTabs(tabs, links, roles);
  expect(opened[1]?.visited).toBe(true);
  expect(opened[2]).toBe(tabs[2]);
  expect(syncTabs(opened, links, users)).toBe(opened);
  expect(syncTabs(opened, [{ route: roles, title: "角色管理" }], undefined)).toEqual([
    { route: roles, title: "角色管理", visited: true, revision: 0 },
  ]);
});
// 从左向右移动后仍落在目标原来的位置，不能跨过首页。
test("排序保持页面实例与固定主页", () => {
  const tabs = restoreTabs([users, roles, groups], links, roles);
  expect(moveTab(tabs, users, groups)).toEqual([tabs[0], tabs[2], tabs[3], tabs[1]]);
  expect(moveTab(tabs, groups, users)).toEqual([tabs[0], tabs[3], tabs[1], tabs[2]]);
  expect(moveTab(tabs, home, roles)).toBe(tabs);
  expect(moveTab(tabs, roles, home)).toBe(tabs);
});

// 关闭当前页优先右邻，没有右邻时回到左邻，后台关闭不切换。
test("批量操作按右键目标处理，导航遵循原可见顺序", () => {
  const tabs = restoreTabs([users, roles, groups], links, roles);
  expect(planAction(tabs, roles, "close", roles)).toEqual({
    tabs: [tabs[0], tabs[1], tabs[3]],
    removed: [roles],
    destination: groups,
  });
  expect(planAction(tabs, groups, "close", groups).destination).toBe(roles);
  expect(planAction(tabs, roles, "left", roles)).toEqual({
    tabs: [tabs[0], tabs[2], tabs[3]],
    removed: [users],
  });
  expect(planAction(tabs, groups, "right", users)).toEqual({
    tabs: [tabs[0], tabs[1]],
    removed: [roles, groups],
    destination: users,
  });
  expect(planAction(tabs, users, "others", groups)).toEqual({
    tabs: [tabs[0], tabs[3]],
    removed: [users, roles],
    destination: groups,
  });
  expect(planAction(tabs, users, "all", roles)).toEqual({
    tabs: [tabs[0]],
    removed: [users, roles, groups],
    destination: home,
  });
  expect(planAction(tabs, users, "close", home).tabs).toBe(tabs);
});
// 未获主页授权时，不得创建虚构主页或关闭最后一个仍可访问的标签。
test("没有主页时全部关闭保留当前项，最后一个页签不能单独关闭", () => {
  const tabs = restoreTabs([users, roles], links.slice(0, 3), roles);
  expect(planAction(tabs, roles, "all", users)).toEqual({ tabs: [tabs[1]], removed: [users] });
  expect(planAction(tabs, undefined, "all", roles)).toEqual({ tabs: [tabs[0]], removed: [roles] });
  const only = restoreTabs([users], links.slice(0, 3), users);
  expect(planAction(only, users, "close", users).tabs).toBe(only);
});
// 后台刷新不改变当前 URL，也不提前加载从存储恢复的未访问标签。
test("只给刷新目标增量换实例，记录原有访问状态", () => {
  const tabs = restoreTabs([roles], links, users);
  const result = planAction(tabs, users, "refresh", roles);
  expect(result).toEqual({ tabs: [tabs[0], { ...tabs[1], revision: 1 }, tabs[2]], removed: [] });
  expect(result.tabs[2]).toBe(tabs[2]);
});
// 旧地址暂留期间页面继续可见，导航后再卸载；明确后退则可重新打开。
test("关闭当前页与路由提交分两步，浏览器后退不受旧标记影响", () => {
  const tabs = restoreTabs([users, roles, groups], links, roles);
  expect(syncTabs(tabs, links, roles, roles)).toBe(tabs);
  const after = syncTabs(tabs, links, groups, roles);
  expect(after).toEqual([tabs[0], tabs[1], { ...tabs[3], visited: true }]);
  expect(syncTabs(after, links, roles)).toEqual([...after, tabs[2]]);
  expect(syncTabs(tabs, links.slice(2), roles, roles)).toEqual([tabs[0], tabs[3]]);
});
// 用户关闭或刷新前统一确认，忙碌项阻止整批操作；显式退出仍可确认继续。
test("只检查受影响的页签，多份草稿最多一次确认", () => {
  const confirm = vi.fn().mockReturnValue(false);
  const alert = vi.fn();
  vi.stubGlobal("window", { confirm, alert });
  try {
    const dirty = { dirty: true, busy: false };
    const guards = new Map([
      [roles, dirty],
      [users, dirty],
      [groups, { dirty: false, busy: true }],
    ] as const);
    expect(canDiscard([users, roles, groups], guards, "others")).toBe(false);
    expect(alert).toHaveBeenCalledTimes(1);
    expect(confirm).not.toHaveBeenCalled();
    expect(canDiscard([users, roles], guards, "right")).toBe(false);
    expect(confirm).toHaveBeenCalledTimes(1);
    expect(canDiscard([home], guards, "refresh")).toBe(true);
    expect(confirm).toHaveBeenCalledTimes(1);
    confirm.mockReturnValue(true);
    expect(canDiscard([groups], guards, "logout")).toBe(true);
    expect(confirm).toHaveBeenCalledTimes(2);
  } finally {
    vi.unstubAllGlobals();
  }
});
