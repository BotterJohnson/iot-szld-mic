import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { session } from "@/api/session";
import { watchTabSession } from "@/layouts/tab-storage";
import { router } from "@/routes";
import "@/styles/app.css";
import "@/styles/workspace.css";

const queries = new QueryClient({
  defaultOptions: {
    queries: { retry: false, gcTime: 0, networkMode: "always" },
    mutations: { retry: false },
  },
});
// 账号、会话或权限变化时清空旧查询，仅修改本人展示资料则保留。
session.subscribeAccess(() => queries.clear());
// 在首次会话恢复之前订阅，使标签与查询缓存按相同的身份与权限边界失效。
watchTabSession();
// 严格模式重新挂载组件时，不重复恢复会话。
void session.restore();
// 返回已打开的标签页时核对最新权限，过期或撤权由会话层统一处理。
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") void session.refresh();
});

const root = document.getElementById("root");
if (root)
  createRoot(root).render(
    <StrictMode>
      <QueryClientProvider client={queries}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </StrictMode>,
  );
