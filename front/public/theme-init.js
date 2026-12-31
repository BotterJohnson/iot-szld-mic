// 首次绘制前仅恢复访客外观，鉴权后再由工作区读取对应账号的偏好。
{
  let saved;
  try {
    saved = localStorage.getItem("ui.theme.guest");
  } catch {
    // 禁止读写存储时，继续使用操作系统外观。
    saved = null;
  }
  document.documentElement.classList.toggle(
    "dark",
    saved === "dark" || (saved !== "light" && matchMedia("(prefers-color-scheme: dark)").matches),
  );
}
