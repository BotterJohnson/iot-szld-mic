import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import { DeviceEditor, FieldEditor, ScopeReview } from "./role-scope";
import type { DeviceScope, FieldScope } from "./role-scope-api";

// 字段控件遵循目标端和目录的可写限制，保留未映射规则提示。
test("小程序只展示合规的读写选项，未授权字段默认隐藏", () => {
  const draft: FieldScope = {
    kind: "fields",
    catalog: [
      { code: "name", name: "设备名称", writable: true },
      { code: "other", name: "其他", writable: true },
      { code: "is_wifi_config", name: "配网开关", writable: false },
    ],
    levels: new Map([["other", "read"]]),
    legacy: [{ code: "old_version", accessLevel: "read" }],
  };
  const html = renderToStaticMarkup(<FieldEditor draft={draft} client="mini" onChange={vi.fn()} />);
  expect(html.match(/value="write"/g)).toHaveLength(1);
  expect(html.match(/value="" selected/g)).toHaveLength(2);
  expect(html).toContain("old_version");
  const readonly = renderToStaticMarkup(<FieldEditor draft={draft} client="web" />);
  expect(readonly).not.toContain("<select");
});

// 无全部设备权限不能选择全部，已授权状态仍须能识别。
test("权限不足隐藏全部设备选项，已有全部授权仍可核对", () => {
  const draft: DeviceScope = { kind: "devices", mode: "none", ids: new Set() };
  const html = renderToStaticMarkup(<DeviceEditor draft={draft} all={false} onChange={vi.fn()} />);
  expect(html).not.toContain("全部设备");
  const readonly = renderToStaticMarkup(
    <DeviceEditor draft={{ ...draft, mode: "all" }} all={false} />,
  );
  expect(readonly).toContain("全部设备");
  expect(readonly).not.toContain('type="radio"');
});

// 在确认步骤揭示实际移除的设备，空的指定清单不能被误解为全部。
test("清空指定清单时展示移除目标和无设备可用的后果", () => {
  const initial: DeviceScope = { kind: "devices", mode: "selected", ids: new Set(["-3", "0"]) };
  const html = renderToStaticMarkup(
    <ScopeReview initial={initial} draft={{ ...initial, ids: new Set() }} />,
  );
  expect(html).toContain("-3");
  expect(html).toContain("无设备可用");
});
