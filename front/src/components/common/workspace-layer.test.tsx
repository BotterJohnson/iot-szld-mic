import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { usePaneActive, WorkspaceLayer, WorkspacePane } from "./workspace-layer";

// 用同一份未受控表单验证活跃上下文及后台 DOM 是否保留。
function Draft() {
  return <input name="name" defaultValue={usePaneActive() ? "当前编辑" : "已输入草稿"} />;
}

// 每页标签关联唯一面板，隐藏时仍挂载内容，只有当前页提供跳转目标。
it("保留后台页面，隔离不可见控件和主内容锚点", () => {
  const html = renderToStaticMarkup(
    <>
      <WorkspacePane active route="/account">
        <Draft />
      </WorkspacePane>
      <WorkspacePane active={false} route="/identity/users">
        <Draft />
      </WorkspacePane>
    </>,
  );
  expect(html.match(/id="content"/g)).toHaveLength(1);
  expect(html.match(/role="tabpanel"/g)).toHaveLength(2);
  expect(html).toContain('aria-labelledby="tab-/account"');
  const background = html.match(/<div[^>]*id="panel-\/identity\/users"[^>]*>/)?.[0];
  expect(background).toContain('aria-labelledby="tab-/identity/users"');
  expect(background).toContain('hidden=""');
  expect(background).toContain('inert=""');
  expect(html).toContain('class="content identity-content"');
  expect(html).toContain('value="当前编辑"');
  expect(html).toContain('value="已输入草稿"');
  expect(renderToStaticMarkup(<Draft />)).toContain('value="当前编辑"');
});

// 独立渲染时使用原生对话框语义，工作区其他标签仍应允许操作。
it("弹层保留可访问的标题和说明，写入期间遮罩不能关闭", () => {
  const html = renderToStaticMarkup(
    <WorkspaceLayer
      titleId="title"
      descriptionId="desc"
      className="dialog"
      maskClassName="mask"
      busy
      onClose={
        // 静态预览没有关闭操作。
        () => undefined
      }
    >
      <h2 id="title">编辑</h2>
      <p id="desc">示例说明</p>
    </WorkspaceLayer>,
  );
  expect(html).toContain("<dialog");
  expect(html).toContain('aria-labelledby="title"');
  expect(html).toContain('aria-describedby="desc"');
  expect(html).toContain('aria-busy="true"');
  expect(html).not.toContain('aria-modal="true"');
  expect(html).toMatch(/<button[^>]*disabled=""/);
});
