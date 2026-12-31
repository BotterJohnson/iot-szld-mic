import {
  createContext,
  type ReactNode,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import type { AccountRoute } from "@/features/account/access";
import "./workspace-layer.css";

const Active = createContext(true);
const PaneTitle = createContext<string | undefined>(undefined);

// 标题沿用当前标签的授权菜单名，独立使用时由页面提供默认文案。
export function usePaneTitle() {
  return useContext(PaneTitle);
}
// null 表示标签容器尚未挂载，undefined 表示组件独立使用。
const LayerHost = createContext<HTMLDivElement | null | undefined>(undefined);

// 仅需要区分前后台的查询和快捷键订阅此状态，工作区之外默认可用。
export function usePaneActive() {
  return useContext(Active);
}

// 一个路由对应一份独立 DOM，切换时保留未受控表单与滚动位置。
interface WorkspacePaneProps {
  active: boolean;
  title?: string;
  route: AccountRoute;
  children: ReactNode;
}

// 弹层和滚动正文同属一个标签，后台整页退出焦点顺序和无障碍树。
export function WorkspacePane({ active, route, title, children }: WorkspacePaneProps) {
  const [host, setHost] = useState<HTMLDivElement | null>(null);
  const management = route.startsWith("/identity/");
  return (
    <div
      role="tabpanel"
      id={`panel-${route}`}
      aria-labelledby={`tab-${route}`}
      className="workspace-pane"
      hidden={!active}
      inert={!active}
    >
      <div className="workspace-page-scroll">
        <main
          id={active ? "content" : undefined}
          tabIndex={-1}
          className={management ? "content identity-content" : "content"}
        >
          <Active.Provider value={active}>
            <PaneTitle.Provider value={title}>
              <LayerHost.Provider value={host}>{children}</LayerHost.Provider>
            </PaneTitle.Provider>
          </Active.Provider>
        </main>
      </div>
      <div className="workspace-page-layers" ref={setHost} />
    </div>
  );
}

// 业务弹层关联当前页面的标题和说明。独立组件测试可不提供工作区容器。
interface WorkspaceLayerProps {
  className: string;
  maskClassName: string;
  titleId: string;
  descriptionId?: string;
  busy?: boolean;
  onClose: () => void;
  children: ReactNode;
}

// 只阻止操作被本层覆盖的正文或下层抽屉，保留顶栏与导航的键盘访问。
export function WorkspaceLayer({
  className,
  maskClassName,
  titleId,
  descriptionId,
  busy = false,
  onClose,
  children,
}: WorkspaceLayerProps) {
  const host = useContext(LayerHost);
  const layer = useRef<HTMLDivElement>(null);
  const active = usePaneActive();
  // 切换标签时保持挂载，不重新聚焦。先移走焦点再隐藏被覆盖层。
  useLayoutEffect(() => {
    const current = layer.current;
    if (!current) return;
    const under = host && (current.previousElementSibling ?? host.previousElementSibling);
    const origin = document.activeElement;
    if (!current.closest("[hidden]")) current.querySelector("h2")?.focus({ preventScroll: true });
    if (under instanceof HTMLElement) {
      under.inert = true;
      under.setAttribute("aria-hidden", "true");
    }
    // 后台保存成功或跨层切换时不能抢走其他标签或新面板的焦点。
    return () => {
      if (under instanceof HTMLElement) {
        under.inert = false;
        under.removeAttribute("aria-hidden");
      }
      if (
        current.closest("[hidden]") ||
        (document.activeElement !== document.body && !current.contains(document.activeElement))
      )
        return;
      if (origin instanceof HTMLElement && origin.isConnected)
        origin.focus({ preventScroll: true });
      if (document.activeElement === document.body || current.contains(document.activeElement)) {
        under?.querySelector<HTMLElement>("h2[tabindex], main")?.focus({ preventScroll: true });
      }
    };
  }, [host]);
  // 切回标签后焦点仍在标签栏，Esc 只交给当前页最上层，保留菜单和输入法的按键。
  useLayoutEffect(() => {
    if (!active) {
      // 隐藏会重置 CSS 动画，给已保留的层标记一次，切回时直接显示最终位置。
      layer.current?.setAttribute("data-retained", "");
      return;
    }
    // 后台和被嵌套弹层覆盖的抽屉都不消费按键。
    function handleEscape(event: KeyboardEvent) {
      const current = layer.current;
      if (
        !current ||
        current.inert ||
        event.key !== "Escape" ||
        event.defaultPrevented ||
        event.isComposing
      )
        return;
      const target = event.target;
      if (
        !(target instanceof Element) ||
        (target !== document.body && !current.contains(target) && !target.closest('[role="tab"]'))
      )
        return;
      event.preventDefault();
      if (!busy) onClose();
    }
    window.addEventListener("keydown", handleEscape);
    // 标签切走、关闭或替换面板后立即停止监听。
    return () => window.removeEventListener("keydown", handleEscape);
  }, [active, busy, onClose]);
  if (host === null) return null;
  const content = (
    <div className="workspace-layer" ref={layer}>
      <button
        type="button"
        tabIndex={-1}
        className={maskClassName}
        aria-label="点击遮罩收起"
        disabled={busy}
        onClick={onClose}
      />
      <dialog
        open
        className={className}
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
        aria-busy={busy}
      >
        {children}
      </dialog>
    </div>
  );
  return host ? createPortal(content, host) : content;
}
