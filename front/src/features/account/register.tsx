import { ArrowRight, CircleCheck, LoaderCircle } from "lucide-react";
import { type SubmitEvent, useLayoutEffect, useRef, useState } from "react";
import { ApiError, register } from "@/api/session";
import { Button } from "@/components/ui/button";
import { PasswordField, UsernameField } from "./fields";
import { useVerification } from "./verification";

// 注册仅创建待启用账号，提交后不会自动切换身份或携带登录信息。
export function RegisterForm() {
  const { dialog, verify } = useVerification("register");
  const [pending, setPending] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [notice, setNotice] = useState<{ message: string; traceId?: string }>();
  const formRef = useRef<HTMLFormElement>(null);
  const nextFocus = useRef("username");
  const success = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(
    // 校验未通过时定位到对应输入，成功时让键盘用户直接读到结果。
    () => {
      if (submitted) success.current?.focus();
      else if (notice && !pending)
        formRef.current?.querySelector<HTMLInputElement>(`#${nextFocus.current}`)?.focus();
    },
    [notice, pending, submitted],
  );
  // 表单字段只在当次提交读取，登录名按字符计数，密码按 UTF-8 字节计数。
  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const form = event.currentTarget;
    const data = new FormData(form);
    const username = String(data.get("username") ?? "");
    const password = String(data.get("password") ?? "");
    const confirmPassword = String(data.get("confirmPassword") ?? "");
    const bytes = new TextEncoder().encode(password).length;
    // 只保存错误字段名，提交后密码框会重建以清除密码和明文显示状态。
    function invalid(
      field: "username" | "password" | "confirmPassword",
      message: string,
      traceId?: string,
    ) {
      nextFocus.current = field;
      setNotice({ message, traceId });
    }
    if (!username || username.trim() !== username || Array.from(username).length > 64) {
      invalid("username", "用户名需为 1 至 64 个字符，首尾不能有空白");
      return;
    }
    if (username.includes("\0") || username.includes("\r") || username.includes("\n")) {
      invalid("username", "用户名不能包含空字符或换行");
      return;
    }
    if (!password.trim()) {
      invalid("password", "密码不能全为空白");
      return;
    }
    if (bytes < 12 || bytes > 256) {
      invalid("password", "密码长度需为 12 至 256 字节");
      return;
    }
    if (password !== confirmPassword) {
      invalid("confirmPassword", "两次输入的密码不一致");
      return;
    }
    setNotice(undefined);
    verify(
      form,
      // 提交点选和两次原始密码，不允许申请人指定角色和启用状态。
      async (proof) => {
        setPending(true);
        try {
          await register({ username, password, confirmPassword, ...proof });
          form.reset();
          setSubmitted(true);
        } catch (error) {
          if (error instanceof ApiError)
            invalid(error.status === 409 ? "username" : "password", error.message, error.traceId);
          else invalid("password", "未能确认注册结果");
        } finally {
          setPending(false);
        }
      },
    );
  }
  if (submitted)
    return (
      <div className="login-form">
        <CircleCheck aria-hidden size={44} className="text-primary mb-5" />
        <h1 ref={success} tabIndex={-1}>
          注册申请已提交
        </h1>
        <p className="text-muted-foreground mt-3">请等待管理员启用账号并授权后再登录。</p>
      </div>
    );
  return (
    <form ref={formRef} method="post" className="login-form register-form" onSubmit={submit}>
      <h1>注册账号</h1>
      <p className="text-muted-foreground mt-3 mb-7">注册后需由管理员启用账号并授权。</p>
      <fieldset disabled={pending} className="grid gap-5">
        <UsernameField />
        <PasswordField key={pending ? "sending" : "ready"} kind="register" />
        <PasswordField key={pending ? "confirming" : "confirm"} kind="confirm" />
        <Button className="login-action" type="submit">
          {pending ? (
            <>
              <LoaderCircle className="animate-spin" />
              正在提交
            </>
          ) : (
            <>
              提交注册
              <ArrowRight />
            </>
          )}
        </Button>
      </fieldset>
      {dialog}
      {notice && (
        <div role="alert" className="notice">
          {notice.message}
          {notice.traceId && <small>追踪号 {notice.traceId}</small>}
        </div>
      )}
    </form>
  );
}
