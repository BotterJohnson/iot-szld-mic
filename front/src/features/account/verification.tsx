import { LoaderCircle, RefreshCw, ShieldCheck, Undo2, X } from "lucide-react";
import { Dialog } from "radix-ui";
import { type KeyboardEvent, type MouseEvent, useEffect, useRef, useState } from "react";
import { ApiError, type Captcha, getCaptcha, type Point, type Proof } from "@/api/session";
import { Button } from "@/components/ui/button";
import "./verification.css";

// 以图片左上角为原点，物理像素倍率、缩放、页面滚动不改变逻辑坐标。
export function logicalPoint(
  rect: Pick<DOMRect, "width" | "height" | "left" | "top">,
  clientX: number,
  clientY: number,
): Point | null {
  if (rect.width <= 0 || rect.height <= 0) return null;
  const x = Math.floor(((clientX - rect.left) * 320) / rect.width);
  const y = Math.floor(((clientY - rect.top) * 240) / rect.height);
  return x >= 0 && x < 320 && y >= 60 && y < 240 ? { x, y } : null;
}

// 弹层在加载、失败、待点选之间切换，不携带账号或密码。
type ChallengeState =
  | { kind: "loading" }
  | { kind: "error"; message: string; traceId?: string }
  | { kind: "ready"; captcha: Captcha };

// 每次提交开启一轮验证，关闭时释放表单回调，不用上轮输入重新提交。
export function useVerification(purpose: "login" | "register") {
  const [state, setState] = useState<ChallengeState>();
  const previous = useRef<string>(undefined);
  const source = useRef<AbortController>(undefined);
  const trigger = useRef<HTMLElement | null>(null);
  const complete = useRef<(proof: Proof) => Promise<void>>(undefined);
  useEffect(
    // 切换表单或身份时丢弃未完成的挑战与回调。
    () => {
      // 即使已发起请求也不允许响应落入另一个表单。
      return () => {
        source.current?.abort();
        complete.current = undefined;
      };
    },
    [],
  );
  // 旧图片立即作废，不允许较晚返回的响应覆盖新挑战。
  async function load() {
    source.current?.abort();
    const controller = new AbortController();
    source.current = controller;
    setState({ kind: "loading" });
    try {
      const captcha = await getCaptcha(purpose, previous.current, controller.signal);
      if (controller.signal.aborted) return;
      previous.current = captcha.challengeId;
      setState({ kind: "ready", captcha });
    } catch (error) {
      if (controller.signal.aborted) return;
      setState({
        kind: "error",
        message: error instanceof ApiError ? error.message : "验证图片加载失败，请换一张",
        traceId: error instanceof ApiError ? error.traceId : undefined,
      });
    }
  }
  // 只由本地校验通过的原始提交触发，避免严格模式重复签发。
  function verify(form: HTMLFormElement, submit: (proof: Proof) => Promise<void>) {
    if (complete.current) return;
    trigger.current = form.querySelector("button[type=submit]");
    complete.current = submit;
    void load();
  }
  // 第三个点立即消费本次回调，连击、回车重复及关闭事件不会重发。
  function finish(proof?: Proof) {
    const submit = complete.current;
    if (!submit) return;
    complete.current = undefined;
    source.current?.abort();
    setState(undefined);
    if (proof) {
      previous.current = undefined;
      trigger.current = null;
      void submit(proof);
    }
  }
  const dialog = state && (
    <Dialog.Root
      open
      onOpenChange={
        // Escape、关闭按钮、点击外部都只取消验证。
        (open) => {
          if (!open) finish();
        }
      }
    >
      <Dialog.Portal>
        <Dialog.Overlay className="backdrop" />
        <Dialog.Content
          className="challenge"
          onCloseAutoFocus={
            // 取消时还原提交按钮焦点，发出请求后由表单处理校验错误。
            (event) => {
              event.preventDefault();
              trigger.current?.focus();
            }
          }
        >
          <div className="challenge-head">
            <ShieldCheck aria-hidden size={21} />
            <Dialog.Title>请按顺序点击图中图标</Dialog.Title>
            <Dialog.Close asChild>
              <Button type="button" variant="ghost" size="icon" aria-label="关闭验证">
                <X />
              </Button>
            </Dialog.Close>
          </div>
          <Dialog.Description className="challenge-hint">
            按上方提示依次选择 3 个图标，选完自动提交。
          </Dialog.Description>
          {state.kind === "ready" ? (
            <Picture
              key={state.captcha.challengeId}
              captcha={state.captcha}
              finish={finish}
              reload={load}
            />
          ) : (
            <>
              <div className="challenge-placeholder">
                {state.kind === "loading" ? (
                  <span role="status">
                    <LoaderCircle aria-hidden className="animate-spin" />
                    正在加载验证图片…
                  </span>
                ) : (
                  <div role="alert" className="notice">
                    {state.message}
                    {state.traceId && <small>追踪号 {state.traceId}</small>}
                  </div>
                )}
              </div>
              <div className="challenge-controls">
                <Button
                  type="button"
                  variant="outline"
                  disabled={state.kind === "loading"}
                  onClick={load}
                >
                  <RefreshCw />
                  换一张
                </Button>
              </div>
            </>
          )}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
  return { dialog, verify };
}

// 每张图单独持有已选点和键盘光标；换图时不沿用任何旧坐标。
function Picture({
  captcha,
  finish,
  reload,
}: {
  captcha: Captcha;
  finish: (proof: Proof) => void;
  reload: () => void;
}) {
  const [points, setPoints] = useState<Point[]>([]);
  const [cursor, setCursor] = useState<Point | undefined>({ x: 160, y: 150 });
  const [error, setError] = useState("");
  const picture = useRef<HTMLButtonElement>(null);
  const expires = captcha.expiresAt * 1000;
  const expired = "验证已过期，请换一张";
  useEffect(
    // 后台标签页可能推迟计时，点选时也会再次检查实际截止时间。
    () => {
      const timer = window.setTimeout(
        // 过期仅要求主动换图，不自动重发。
        () => setError(expired),
        Math.max(0, expires - Date.now()),
      );
      picture.current?.focus();
      // 替换图片时解除原定时器。
      return () => window.clearTimeout(timer);
    },
    [expires],
  );
  // 服务端判定点选是否正确，客户端只校验顺序、坐标范围与有效期。
  function pick(point: Point) {
    if (Date.now() >= expires) {
      setError(expired);
      return;
    }
    const next = [...points, point];
    setPoints(next);
    if (next.length === 3) finish({ challengeId: captcha.challengeId, points: next });
  }
  // 支持鼠标和触屏，辅助技术触发的按钮单击使用当前键盘位置。
  function click(event: MouseEvent<HTMLButtonElement>) {
    if (event.detail === 0) {
      pick(cursor ?? { x: 160, y: 150 });
      return;
    }
    setCursor(undefined);
    const point = logicalPoint(
      event.currentTarget.getBoundingClientRect(),
      event.clientX,
      event.clientY,
    );
    if (point) pick(point);
  }
  // 撤销只删除最后一步，键盘用户可以继续调整位置。
  function undo() {
    setPoints(points.slice(0, -1));
    picture.current?.focus();
  }
  // 方向键移动五像素，Shift 微调；按住回车不会连续选中三个点。
  function key(event: KeyboardEvent<HTMLButtonElement>) {
    if (
      !["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Enter", " ", "Backspace"].includes(
        event.key,
      )
    )
      return;
    event.preventDefault();
    const position = cursor ?? { x: 160, y: 150 };
    if (event.key === "Backspace") {
      undo();
      return;
    }
    if (event.key === "Enter" || event.key === " ") {
      if (!event.repeat) {
        setCursor(position);
        pick(position);
      }
      return;
    }
    const step = event.shiftKey ? 1 : 5;
    const x =
      position.x + (event.key === "ArrowRight" ? step : event.key === "ArrowLeft" ? -step : 0);
    const y = position.y + (event.key === "ArrowDown" ? step : event.key === "ArrowUp" ? -step : 0);
    setCursor({ x: Math.max(0, Math.min(319, x)), y: Math.max(60, Math.min(239, y)) });
  }
  return (
    <>
      {error ? (
        <div className="challenge-placeholder">
          <p role="alert" className="notice">
            {error}
          </p>
        </div>
      ) : (
        <button
          ref={picture}
          type="button"
          className="picture"
          onClick={click}
          onKeyDown={key}
          aria-describedby="point-help"
        >
          <img
            src={captcha.image}
            alt="图形验证"
            draggable={false}
            width={320}
            height={240}
            onError={
              // 损坏的图片不允许继续提交。
              () => setError("验证图片加载失败，请换一张")
            }
          />
          {[1, 2, 3].map(
            // 三个序号表示点选次序，不能根据坐标去重。
            (order) => {
              const point = points[order - 1];
              return (
                point && (
                  <span
                    key={order}
                    className="point"
                    aria-hidden
                    style={{ left: `${point.x / 3.2}%`, top: `${point.y / 2.4}%` }}
                  >
                    {order}
                  </span>
                )
              );
            },
          )}
          {cursor && (
            <span
              aria-hidden
              className="cursor"
              style={{ left: `${cursor.x / 3.2}%`, top: `${cursor.y / 2.4}%` }}
            />
          )}
        </button>
      )}
      <div className="challenge-controls">
        <span aria-live="polite">已选 {error ? 0 : points.length} / 3</span>
        <Button type="button" variant="ghost" disabled={!points.length || !!error} onClick={undo}>
          <Undo2 />
          撤销
        </Button>
        <Button type="button" variant="outline" onClick={reload}>
          <RefreshCw />
          换一张
        </Button>
      </div>
      <p id="point-help">方向键移动，Shift 微调，回车选点，退格撤销。</p>
    </>
  );
}
