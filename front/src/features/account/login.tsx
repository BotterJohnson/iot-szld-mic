import { ArrowRight, LoaderCircle } from "lucide-react";
import { type SubmitEvent, useLayoutEffect, useRef, useState } from "react";
import { session } from "@/api/session";
import { Button } from "@/components/ui/button";
import { PasswordField, UsernameField } from "./fields";
import { useVerification } from "./verification";

// 凭据只从当次提交读取，密码保留原样，避免进入路由和查询缓存。
export function LoginForm({ error }: { error?: { message: string; traceId?: string } }) {
  const { dialog, verify } = useVerification("login");
  const [pending, setPending] = useState(false);
  const [warning, setWarning] = useState("");
  const passwordField = useRef<HTMLInputElement>(null);
  useLayoutEffect(
    // 失败后等待 React 实际解除禁用，再把焦点交还给密码框。
    () => {
      if (error && !pending) passwordField.current?.focus();
    },
    [error, pending],
  );
  // 仅主动提交一次，提交期间锁定输入，失败后清除密码并恢复焦点。
  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const form = event.currentTarget;
    const data = new FormData(form);
    const username = String(data.get("username") ?? "").trim();
    const password = String(data.get("password") ?? "");
    if (!username || Array.from(username).length > 64) {
      setWarning("请输入 1 至 64 个字符的用户名");
      form.querySelector("input")?.focus();
      return;
    }
    const secret = passwordField.current;
    if (new TextEncoder().encode(password).length > 256) {
      setWarning("密码长度不能超过 256 字节");
      secret?.focus();
      return;
    }
    setWarning("");
    verify(
      form,
      // 只有三点完成后才发送本次凭据，失败不自动补交。
      async (proof) => {
        setPending(true);
        try {
          await session.login({ username, password, ...proof });
        } finally {
          setPending(false);
        }
      },
    );
  }
  return (
    <form method="post" onSubmit={submit} className="login-form">
      <h1>欢迎回来</h1>
      <p className="text-muted-foreground mt-3 mb-10">登录设备云管理平台</p>
      <fieldset disabled={pending} className="grid gap-6">
        <UsernameField />
        <PasswordField kind="login" key={pending ? "pending" : "idle"} ref={passwordField} />
        <Button type="submit" className="login-action">
          {pending ? (
            <>
              <LoaderCircle className="animate-spin" />
              正在登录
            </>
          ) : (
            <>
              登录
              <ArrowRight />
            </>
          )}
        </Button>
      </fieldset>
      {dialog}
      {(warning || error) && (
        <div role="alert" className="notice">
          {warning || error?.message}
          {!warning && error?.traceId && <small>追踪号 {error.traceId}</small>}
        </div>
      )}
    </form>
  );
}
