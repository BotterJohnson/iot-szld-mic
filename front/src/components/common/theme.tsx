import { Check, ChevronDown, Monitor, Moon, Sun } from "lucide-react";
import { DropdownMenu as Menu } from "radix-ui";
import { useLayoutEffect, useState } from "react";
import { Button } from "@/components/ui/button";

const choices = [
  { key: "system", text: "跟随系统", Icon: Monitor },
  { key: "light", text: "浅色", Icon: Sun },
  { key: "dark", text: "深色", Icon: Moon },
] as const;

// 私密浏览场景不一定允许读写偏好，失败时仍可使用当前页面。
export function preference(key: string, next?: string) {
  try {
    if (next !== undefined) localStorage.setItem(key, next);
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

// 每个账号独立保存外观。无本地配置时使用登录页的选择，系统模式实时响应变化。
export function ThemeMenu({ owner = "guest" }: { owner?: string }) {
  return <ThemeSelector key={owner} owner={owner} />;
}

// 切换账号时重新读取独立选择，保留访客页的紧凑图标。
function ThemeSelector({ owner }: { owner: string }) {
  const key = `ui.theme.${owner}`;
  const [theme, setTheme] = useState(
    // 仅读取界面偏好，不存储账号内容或凭证。
    () => {
      const saved = preference(key) ?? preference("ui.theme.guest");
      return saved === "dark" || saved === "light" ? saved : "system";
    },
  );
  useLayoutEffect(
    // 在第一次绘制前应用主题，卸载时释放系统偏好监听。
    () => {
      const media = window.matchMedia("(prefers-color-scheme: dark)");
      // 仅明确的主题值覆盖系统选择。
      function apply() {
        document.documentElement.classList.toggle(
          "dark",
          theme === "dark" || (theme !== "light" && media.matches),
        );
      }
      apply();
      media.addEventListener("change", apply);
      // 重新选择时取消旧值绑定。
      return () => media.removeEventListener("change", apply);
    },
    [theme],
  );
  const { Icon, text } =
    choices.find(
      // 为切换按钮显示当前偏好图标。
      (item) => item.key === theme,
    ) ?? choices[0];
  // 仅保存手动选择的值，保留跟随系统的含义。
  function change(value: string) {
    setTheme(value);
    preference(key, value);
  }
  return (
    <Menu.Root>
      <Menu.Trigger asChild>
        <Button
          variant="ghost"
          size="icon-lg"
          className="theme-control"
          aria-label="切换主题"
          title={`切换主题 · ${text}`}
        >
          <Icon className="size-[17px]" />
          {owner !== "guest" && (
            <>
              <span>{text}</span>
              <ChevronDown className="size-[13px]" />
            </>
          )}
        </Button>
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Content align="end" sideOffset={6} className="popover theme-menu">
          <Menu.RadioGroup value={theme} onValueChange={change}>
            {choices.map(
              // 使用 Radix 原生菜单焦点和单选语义。
              ({ key, text, Icon }) => (
                <Menu.RadioItem key={key} value={key}>
                  <Icon size={16} />
                  {text}
                  <Menu.ItemIndicator className="ml-auto">
                    <Check size={16} />
                  </Menu.ItemIndicator>
                </Menu.RadioItem>
              ),
            )}
          </Menu.RadioGroup>
        </Menu.Content>
      </Menu.Portal>
    </Menu.Root>
  );
}
