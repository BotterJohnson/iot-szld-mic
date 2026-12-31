import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { canInspect, PreviewDetails } from "./user-insights";

// 拒绝结果仍应能追溯到直授、组授和同一角色字段要求。
it("写入被拒绝时解释同一角色要求并保留全部授权来源", () => {
  const html = renderToStaticMarkup(
    <PreviewDetails
      device
      result={{
        allowed: false,
        reasonCode: "fields_denied",
        readableFields: [],
        writableFields: [],
        roles: [
          {
            roleId: "-7",
            roleCode: "operator",
            sources: [{ kind: "direct" }, { kind: "group", groupId: "0", groupName: "设备组" }],
            deviceScope: "selected",
            actionMatched: true,
            scopeMatched: true,
            fields: [{ code: "name", accessLevel: "write" }],
            matched: false,
          },
        ],
      }}
    />,
  );
  for (const label of [
    "不允许",
    "同一角色",
    "直接授权",
    "设备组",
    "operator",
    "指定设备",
    "name",
    "可读写",
  ])
    expect(html).toContain(label);
});

// 分离预览和历史记录的动作要求，只有小程序入口额外要求管理权限。
it("按入口限制权限预览，操作记录缺任一权限都不可打开", () => {
  const permissions = ["permission.preview"];
  expect(canInspect(permissions, "web")).toBe(true);
  expect(canInspect(permissions, "mini")).toBe(false);
  expect(canInspect([...permissions, "mini.manage"], "mini")).toBe(true);
  const grants = ["mini.manage", "device_scope.read", "mini.operations"];
  expect(canInspect(grants, "operations")).toBe(true);
  for (const missing of grants) {
    expect(
      canInspect(
        grants.filter(
          // 构造只缺一项的权限集。
          (code) => code !== missing,
        ),
        "operations",
      ),
    ).toBe(false);
  }
});
