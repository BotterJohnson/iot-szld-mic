import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { AccessChoices } from "./role-access-choices";

const items = [
  {
    id: "5",
    client: "mini",
    resource: "device",
    action: "view",
    code: "device.view",
    name: "查看设备",
    enabled: true,
  },
  {
    id: "6",
    client: "mini",
    resource: "device",
    action: "edit",
    code: "device.edit",
    name: "调整设备",
    enabled: false,
  },
] as const;

// 用真实列表核对禁用关联和跨筛选的变化，不通过内部状态判断。
test("已停用的原关联仍然勾选，复核变更时忽略当前搜索", () => {
  const props = { items, before: new Set(["6"]), selected: new Set(["6", "5"]), keyword: "EDIT" };
  const editing = renderToStaticMarkup(<AccessChoices {...props} review={false} />);
  expect(editing).toContain("调整设备");
  expect(editing).toContain("已停用");
  expect(editing).toContain('checked=""');
  expect(editing).not.toContain("查看设备");
  const review = renderToStaticMarkup(<AccessChoices {...props} review />);
  expect(review).toContain("查看设备");
  expect(review).toContain("新增");
  expect(review).not.toContain("调整设备");
});
