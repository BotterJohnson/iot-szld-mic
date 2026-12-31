import { defineConfig } from "@playwright/test";

// 联调错误也不附带无障碍树，避免将输入框和当前账号写入失败附件。仅影响本次测试进程。
if (process.env.M2_LIVE === "1") process.env.PLAYWRIGHT_NO_COPY_PROMPT = "1";

// 只连接已经核对过的本地开发服务。联调使用独立浏览器上下文，不保存页面和网络记录。
export default defineConfig({
  testDir: "./tests/e2e",
  testIgnore: process.env.M2_LIVE === "1" ? [] : ["**/live.spec.ts"],
  workers: 1,
  retries: 0,
  reporter: "list",
  preserveOutput: "never",
  use: {
    baseURL: "http://127.0.0.1:5173",
    channel: "chrome",
    headless: true,
    serviceWorkers: "block",
    trace: "off",
    screenshot: "off",
    video: "off",
    actionTimeout: 5000,
  },
});
