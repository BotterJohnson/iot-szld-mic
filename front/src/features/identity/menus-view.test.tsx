import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { MenuFields } from "./menus";
import { CatalogActions } from "./menus-catalog";
import { matchesPermission, PermissionFields } from "./permissions";

const menu = {
  id: "1",
  client: "web",
  code: "ops",
  title: "设备",
  kind: "directory",
  route: "",
  icon: "",
  sortOrder: 0,
  enabled: true,
} as const;
const page = {
  ...menu,
  id: "2",
  parentId: "1",
  kind: "page",
  title: "列表",
  route: "/test",
} as const;
const action = {
  id: "8",
  client: "mini",
  name: "查看设备",
  resource: "device",
  action: "read",
  code: "device.read",
  enabled: false,
} as const;

// 静态渲染只检查可见动作，实际提交由请求测试验证。
function ignore() {}

// 资源中文标题也能找到组内名称不含资源名的动作，自定义资源仍可用原编码检索。
test("按资源标题检索权限时保留组内动作和自定义资源", () => {
  expect(matchesPermission({ ...action, name: "读取详情" }, "设备")).toBe(true);
  const custom = { ...action, name: "查询批次", resource: "batch", code: "batch.read" };
  expect(matchesPermission(custom, "batch")).toBe(true);
  expect(matchesPermission(custom, "设备")).toBe(false);
});

// 目录无绑定入口，动作字典和菜单的写权限各自独立。
test("按当前账号动作控制行操作，页面单独提供所需动作入口", () => {
  const permissions = ["menu.read", "menu.status", "permission.update"];
  const row = renderToStaticMarkup(
    <CatalogActions item={page} permissions={permissions} open={ignore} />,
  );
  expect(row).toContain("所需动作");
  expect(row).toContain("停用");
  expect(row).not.toContain("编辑");
  const directory = renderToStaticMarkup(
    <CatalogActions item={menu} permissions={permissions} open={ignore} />,
  );
  expect(directory).not.toContain("所需动作");
  const permission = renderToStaticMarkup(
    <CatalogActions item={action} permissions={permissions} open={ignore} />,
  );
  expect(permission).toContain("编辑");
  expect(permission).not.toContain("启用");
});

// 验证菜单类型决定路径，动作资源、动作段和菜单类型只在新建时可输入。
test("编辑保留不可变字段，目录隐藏路由，页面可编辑路由", () => {
  const items = [menu, page];
  const directory = renderToStaticMarkup(<MenuFields item={menu} items={items} />);
  expect(directory).not.toContain('name="kind"');
  expect(directory).not.toContain('name="code"');
  expect(directory).not.toContain('name="route"');
  const child = renderToStaticMarkup(<MenuFields item={page} items={items} />);
  expect(child).toContain('name="route"');
  expect(child).toContain('value="/test"');
  expect(renderToStaticMarkup(<MenuFields items={items} />)).toContain('name="code"');
  const edit = renderToStaticMarkup(<PermissionFields item={action} />);
  expect(edit).toContain("device.read");
  expect(edit).toContain('name="name"');
  expect(edit).not.toContain('name="action"');
  expect(renderToStaticMarkup(<PermissionFields />)).toContain('name="resource"');
});
