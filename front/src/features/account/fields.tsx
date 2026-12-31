import { Eye, EyeOff, LockKeyhole, UserRound } from "lucide-react";
import { type Ref, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

// 登录和注册使用相同的账号字段，供浏览器识别用户名。
export function UsernameField() {
  return (
    <div>
      <label htmlFor="username">用户名</label>
      <div className="field">
        <UserRound size={18} aria-hidden />
        <Input
          id="username"
          name="username"
          autoComplete="username"
          placeholder="请输入用户名"
          required
        />
      </div>
    </div>
  );
}

// 不同用途分别声明密码自动填充语义，每个输入框独立控制明文显示。
export function PasswordField({
  kind,
  ref,
}: {
  kind: "login" | "register" | "confirm";
  ref?: Ref<HTMLInputElement>;
}) {
  const [visible, setVisible] = useState(false);
  const confirm = kind === "confirm";
  const id = confirm ? "confirmPassword" : "password";
  const label = confirm ? "确认密码" : "密码";
  return (
    <div>
      <label htmlFor={id}>{label}</label>
      <div className="field">
        <LockKeyhole size={18} aria-hidden />
        <Input
          id={id}
          ref={ref}
          name={id}
          autoComplete={kind === "login" ? "current-password" : "new-password"}
          type={visible ? "text" : "password"}
          placeholder={confirm ? "请再次输入密码" : "请输入密码"}
          required
        />
        <Button
          type="button"
          variant="ghost"
          size="icon"
          aria-label={`${visible ? "隐藏" : "显示"}${label}`}
          onClick={
            // 只切换显示状态，不复制密码。
            () => setVisible(!visible)
          }
        >
          {visible ? <EyeOff /> : <Eye />}
        </Button>
      </div>
      {kind === "register" && (
        <p className="text-xs text-muted-foreground mt-2">
          密码长度为 12 至 256 字节，英文字母和数字各占 1 字节。
        </p>
      )}
    </div>
  );
}
