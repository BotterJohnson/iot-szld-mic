import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { TabBar } from "./tab-bar";

// 服务端渲染只核对可访问结构，不触发导航或写入。
function ignore() {
  return undefined;
}

// 个人主页只可切换，关闭按钮必须与标签同级，避免按钮嵌套。
it("顶部标签标记当前页、关联面板并保护个人主页", () => {
  const html = renderToStaticMarkup(
    <TabBar
      tabs={[
        { route: "/account", title: "个人主页" },
        { route: "/account/login-records", title: "登录记录" },
      ]}
      active="/account/login-records"
      onActivate={ignore}
      onAction={ignore}
      onReorder={ignore}
    />,
  );
  expect(html).toContain('role="tablist"');
  expect(html.match(/role="tab"/g)).toHaveLength(2);
  expect(html.match(/aria-selected="true"/g)).toHaveLength(1);
  expect(html).toContain('aria-controls="panel-/account/login-records"');
  expect(html).toContain('id="tab-/account/login-records"');
  expect(html).not.toContain("关闭个人主页");
  expect(html).toContain('aria-label="关闭登录记录"');
  expect(html).toContain('aria-label="标签页操作"');
});

// 跨过相邻标签中心才换位，拖到最左侧仍不得越过固定主页。
it("拖放按照实际宽度命中，固定项不占可用落点", async () => {
  const { dropIndex } = await import("./tab-bar-drag");
  const centers = [50, 160, 275, 385];
  expect(dropIndex(centers, 2, 1, 170)).toBe(2);
  expect(dropIndex(centers, 2, 1, 158)).toBe(1);
  expect(dropIndex(centers, 2, 1, -30)).toBe(1);
  expect(dropIndex(centers, 2, 0, -30)).toBe(0);
  expect(dropIndex(centers, 2, 1, 390)).toBe(3);
});

// 拖到边缘继续长按时，浮动标签不能撑大滚动区域，也不能覆盖固定主页。
it("拖动预览被限制在原始可移动范围内", async () => {
  const { dragOffset } = await import("./tab-bar-drag");
  expect(dragOffset(990, 210, 100, 906, 110)).toBe(586);
  expect(dragOffset(-900, 210, 100, 906, 110)).toBe(-110);
  expect(dragOffset(34, 210, 100, 906, 110)).toBe(34);
});
