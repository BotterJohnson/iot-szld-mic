import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import { createGuardRegistry, useTabForm } from "./tab-guard";

// 嵌套头像弹窗和抽屉独立登记，移除一个来源不能误清另一个来源的保护。
test("同一标签按实例合并变更和提交状态，只报告实际变化", () => {
  const report = vi.fn();
  const update = createGuardRegistry(report);
  update("form", true, false);
  update("avatar", true, false);
  update("avatar", true, true);
  update("avatar", false, false);
  update("form", false, false);
  expect(report.mock.calls).toEqual([
    [{ dirty: true, busy: false }],
    [{ dirty: true, busy: true }],
    [{ dirty: true, busy: false }],
    [{ dirty: false, busy: false }],
  ]);
});

// 模拟同一编辑组件同时出现在前台和后台，提交按钮通过原生 form 属性关联。
function Editor() {
  const form = useTabForm();
  return (
    <>
      <form {...form} />
      <button type="submit" form={form.id}>
        保存
      </button>
    </>
  );
}

// 两处相同表单也需要不同的 DOM 标识，防止前台按钮提交隐藏页的输入。
test("每个编辑器生成独立的提交目标", () => {
  const html = renderToStaticMarkup(
    <>
      <Editor />
      <Editor />
    </>,
  );
  const ids = [...html.matchAll(/<form id="([^"]+)"/g)];
  expect(ids).toHaveLength(2);
  expect(ids[0]?.[1]).not.toBe(ids[1]?.[1]);
  for (const match of ids) expect(html).toContain(`form="${match[1]}"`);
});
