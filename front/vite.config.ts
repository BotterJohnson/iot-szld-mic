import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    // 保留浏览器原始 Host，由网关按同源策略核对 Cookie 请求。
    proxy: { "/api/": { target: "http://127.0.0.1:18080", changeOrigin: false } },
  },
  test: { include: ["src/**/*.test.{ts,tsx}"] },
});
