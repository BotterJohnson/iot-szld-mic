import { expect, test } from "vitest";
import { groupNavigation } from "./nav-sections";

const links = [
  { route: "/account", title: "个人主页" },
  { route: "/identity/users", title: "用户管理" },
  { route: "/account/login-records", title: "登录记录" },
  { route: "/identity/groups", title: "用户组" },
  { route: "/identity/mini-users", title: "小程序用户" },
] as const;

// 复现跨组交错的服务端菜单，首个入口决定组序，各组内保持原始顺序。
test("同名组只保留一个标题，保留授权入口顺序和标题", () => {
  expect(groupNavigation(links, "")).toEqual([
    { id: "account", links: [links[0], links[2]] },
    { id: "identity", links: [links[1], links[3]] },
    { id: "mini", links: [links[4]] },
  ]);
});
