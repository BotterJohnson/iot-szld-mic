import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { RegisterForm } from "./register";

// 注册只收集账号和两次新密码，不允许用户提交授权字段。
it("注册使用两个默认隐藏的新密码框，不预填凭据或选择角色", () => {
  const html = renderToStaticMarkup(<RegisterForm />);
  expect(html).toContain('name="username"');
  expect(html).toContain('name="confirmPassword"');
  expect(html.match(/autoComplete="new-password"/g)).toHaveLength(2);
  expect(html.match(/type="password"/g)).toHaveLength(2);
  expect(html).not.toMatch(/name="(?:role|permissions|status)"/);
  expect(html).toContain('method="post"');
});
