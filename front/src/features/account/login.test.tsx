import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { LoginForm } from "./login";

// 用渲染结果检查登录凭证输入契约，确保浏览器可以识别并保护密码。
it("登录表单提供用户名和默认隐藏的当前密码，不通过地址提交", () => {
  const html = renderToStaticMarkup(<LoginForm />);
  expect(html).toContain('autoComplete="username"');
  expect(html).toContain('autoComplete="current-password"');
  expect(html).toContain('type="password"');
  expect(html).toContain('method="post"');
});
