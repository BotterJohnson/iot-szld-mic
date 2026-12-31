import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Camera, LoaderCircle, Upload, X } from "lucide-react";
import {
  type ChangeEvent,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  type AvatarLink,
  type AvatarTarget,
  readAvatar,
  removeAvatar,
  uploadAvatar,
} from "@/api/avatar";
import { ApiError, accessKey, session } from "@/api/session";
import { usePaneActive, WorkspaceLayer } from "@/components/common/workspace-layer";
import { Button } from "@/components/ui/button";
import { useTabGuard } from "@/layouts/tab-guard";
import "./avatar.css";

// 本人和管理端共用编辑器，写入必须保留入口原有的权限边界。
interface AvatarProps {
  target: AvatarTarget;
  name: string;
  editable: boolean;
  // 提醒响应式详情暂缓更换头像编辑器的父容器。
  onOpenChange?: (open: boolean) => void;
}

const self: AvatarTarget = { kind: "self" };
const renewalLeadMs = 10_000;

// 同一图片的全部展示位置共享解码失败和补签状态，避免分别重试。
interface AvatarImage extends AvatarLink {
  broken?: boolean;
  retried?: boolean;
}

// 已签发图片由浏览器直接加载，只有尚未上传的文件需要生成临时地址。
function Portrait({
  image,
  name,
  file,
  onPreview,
  onFailure,
}: {
  image?: AvatarImage | null;
  file?: File;
  name: string;
  onPreview?: (valid: boolean) => void;
  onFailure: () => void;
}) {
  const active = usePaneActive();
  const ref = useRef<HTMLImageElement>(null);
  useLayoutEffect(
    // 只为本次所选文件建立本地预览。
    () => {
      if (!file || !ref.current) return;
      const url = URL.createObjectURL(file);
      ref.current.src = url;
      // 一个地址只属于当前图片实例，预览退出后也必须释放。
      return () => URL.revokeObjectURL(url);
    },
    [file],
  );
  return (
    <span className="avatar">
      {file ? (
        <img
          alt=""
          key="local"
          ref={ref}
          onLoad={
            // 本地图片解码完成后才允许保存。
            () => onPreview?.(true)
          }
          onError={
            // 无法解码时不展示浏览器的损坏图标。
            () => onPreview?.(false)
          }
        />
      ) : image && !image.broken ? (
        <img
          key={image.avatarUrl}
          alt=""
          loading={active ? "eager" : "lazy"}
          referrerPolicy="no-referrer"
          src={image.avatarUrl}
          onError={onFailure}
        />
      ) : (
        Array.from(name)[0]
      )}
    </span>
  );
}

// 仅允许当前会话读取头像。组件重复挂载时复用已完成或正在执行的请求。
function useAvatar(target: AvatarTarget) {
  const client = useQueryClient();
  const active = usePaneActive();
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, session.getSnapshot);
  const profile = state.status === "authenticated" ? state.profile : undefined;
  const allowed =
    profile &&
    (target.kind === "self"
      ? profile.permissions.includes("account.view")
      : profile.permissions.includes("user.read") &&
        (target.client === "web" || profile.permissions.includes("mini.manage")));
  const queryKey = useMemo(
    // 同一账号在本人和管理员入口分别鉴权，不因普通重绘重置签名定时器。
    () => ["avatar", profile?.userId, target] as const,
    [profile?.userId, target],
  );
  const query = useQuery<AvatarImage | null>({
    queryKey,
    // 后台保留缓存，切回后才补读。侧栏账号始终在标签外。
    enabled: active && !!allowed,
    staleTime: Infinity,
    retry: false,
    retryOnMount: false,
    // 严格模式试挂载会立即取消，等待当前调用栈结束，避免发出无效请求。
    queryFn: async ({ signal }) => {
      await Promise.resolve();
      signal.throwIfAborted();
      const previous = client.getQueryData<AvatarImage | null>(queryKey);
      const next = await readAvatar(target, signal);
      // 损坏只自动重读一次。本机时钟超前时，连续签发的短链接也不能反复刷新。
      if (
        next &&
        previous &&
        (previous.broken || next.avatarExpiresAt * 1000 <= Date.now() + renewalLeadMs)
      )
        return { ...next, retried: true };
      return next;
    },
  });
  const image = allowed && !query.error ? query.data : null;
  // 仅第一个失败的图片实例标记损坏，过时的图片事件不能损坏新图。
  function onFailure() {
    if (!image || client.getQueryData(queryKey) !== image) return;
    client.setQueryData(queryKey, { ...image, broken: true });
  }
  const { dataUpdatedAt, refetch } = query;
  // 在签名到期前一次性续签；隐藏标签或切到其他浏览器页面时暂停，回来后重新核对。
  useLayoutEffect(() => {
    if (!active || !image) return;
    const expiresAt = Math.min(image.avatarExpiresAt * 1000, dataUpdatedAt + 300_000);
    const due = image.broken ? 0 : expiresAt - renewalLeadMs;
    if (image.retried && due <= dataUpdatedAt) return;
    let timer: number | undefined;
    // 相同头像可能同时露出多次，旧事件直接丢弃，进行中的补签由查询层复用。
    function schedule() {
      window.clearTimeout(timer);
      if (document.hidden || client.getQueryData(queryKey) !== image) return;
      const wait = due - Date.now();
      if (wait > 0) timer = window.setTimeout(schedule, wait);
      else void refetch({ cancelRefetch: false });
    }
    schedule();
    document.addEventListener("visibilitychange", schedule);
    // 销毁、切换目标或替换图片后撤销旧地址的定时任务。
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", schedule);
    };
  }, [active, client, dataUpdatedAt, image, queryKey, refetch]);
  return { queryKey, profile, query, image, onFailure };
}

// 侧栏与个人主页共享本人查询，无个人主页权限只显示首字。
export function SelfAvatar({ name }: { name: string }) {
  const { image, onFailure } = useAvatar(self);
  return <Portrait image={image} name={name} onFailure={onFailure} />;
}

// 以目标和会话身份隔离选择中的文件和移除确认，避免切换详情后误操作。
export function AvatarEditor(props: AvatarProps) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, session.getSnapshot);
  const owner = state.status === "authenticated" ? state.profile.userId : "";
  return <Editor key={JSON.stringify([owner, props.target, props.editable])} {...props} />;
}

// 只展示安全错误和追踪号，避免披露对象存储路径。
function failure(error: unknown) {
  if (error instanceof ApiError)
    return error.traceId ? `${error.message} · 追踪号 ${error.traceId}` : error.message;
  return "暂时无法处理头像，请稍后重试。";
}

// 选图仅本地预览，保存和确认移除才发起一次写入。
function Editor({ name, target, editable, onOpenChange }: AvatarProps) {
  const { profile, query, queryKey, image, onFailure } = useAvatar(target);
  const client = useQueryClient();
  const [file, setFile] = useState<File>();
  const [ready, setReady] = useState(false);
  const [open, setOpen] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [warning, setWarning] = useState("");
  const [pending, setPending] = useState(false);
  const writing = useRef(false);
  const picker = useRef<HTMLInputElement>(null);
  const titleId = useId();
  const descriptionId = useId();
  useTabGuard(!!file, pending);
  // 只传递弹窗状态，文件和提交锁始终由当前编辑器持有。
  useLayoutEffect(() => {
    if (!open || !onOpenChange) return;
    onOpenChange(true);
    // 成功写入、主动关闭或目标失效时恢复布局响应。
    return () => onOpenChange(false);
  }, [open, onOpenChange]);
  // 打开时只展示当前头像，尚未选择文件。
  function show() {
    setOpen(true);
  }
  // 关闭弹窗后清除所有草稿，防止下次误提交；写入期间不伪装成已取消。
  function close() {
    if (writing.current) return;
    setOpen(false);
    setConfirming(false);
    setFile(undefined);
    setWarning("");
  }
  // 同一文件可以再次选择，浏览器的文件类型过滤不能替代提交前检查。
  function choose(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.currentTarget.files?.[0];
    event.currentTarget.value = "";
    if (!selected || writing.current) return;
    setReady(false);
    const error = !["image/jpeg", "image/png", "image/webp"].includes(selected.type)
      ? "仅支持 JPEG、PNG 或 WebP 图片。"
      : selected.size === 0
        ? "图片不能为空。"
        : selected.size > 5 * 1024 * 1024
          ? "图片大小不能超过 5 MiB。"
          : "";
    setWarning(error);
    setFile(error ? undefined : selected);
  }
  // 无法预览的文件不提交，清空草稿后允许重新选择。
  function preview(valid: boolean) {
    setReady(valid);
    if (!valid) {
      setFile(undefined);
      setWarning("无法读取图片，请选择有效的 JPEG、PNG 或 WebP 文件。");
    }
  }
  // 只有服务端确认写入后才刷新共享查询；迟到的写入不能给其他账号填充缓存。
  async function save() {
    if (!editable || writing.current || !profile || (!confirming && (!file || !ready))) return;
    writing.current = true;
    setPending(true);
    setWarning("");
    try {
      const result = file ? await uploadAvatar(target, file) : await removeAvatar(target);
      if (result.hasAvatar !== !!file) throw new Error();
      const keys = [queryKey];
      if (target.kind === "self" && profile.permissions.includes("user.read"))
        keys.push([
          "avatar",
          profile.userId,
          { kind: "user", client: "web", userId: profile.userId },
        ]);
      if (
        target.kind === "user" &&
        target.client === "web" &&
        target.userId === profile.userId &&
        profile.permissions.includes("account.view")
      )
        keys.push(["avatar", profile.userId, self]);
      // 同时取消本人和管理员入口的旧读取，写入确认后不再取一次同样的签名。
      await Promise.all(
        keys.map(
          // 取消读取，禁止迟到的结果覆盖刚写入的头像。
          (key) => client.cancelQueries({ queryKey: key }),
        ),
      );
      const current = session.getSnapshot();
      if (current.status !== "authenticated" || accessKey(current.profile) !== accessKey(profile))
        return;
      for (const key of keys) {
        if (client.getQueryState(key)) client.setQueryData(key, result.hasAvatar ? result : null);
      }
      setOpen(false);
      setFile(undefined);
      setConfirming(false);
    } catch (error) {
      setWarning(failure(error));
    } finally {
      writing.current = false;
      setPending(false);
    }
  }
  const portrait = <Portrait name={name} image={image} onFailure={onFailure} />;
  if (!editable) return <span className="avatar-editor">{portrait}</span>;
  return (
    <>
      <button
        type="button"
        className="avatar-editor"
        aria-label="管理头像"
        title="管理头像"
        aria-haspopup="dialog"
        aria-expanded={open}
        onClick={show}
      >
        {portrait}
        <span className="avatar-camera">
          <Camera size={14} />
        </span>
      </button>
      {open && (
        <WorkspaceLayer
          titleId={titleId}
          descriptionId={descriptionId}
          maskClassName="avatar-mask"
          className="avatar-dialog"
          busy={pending}
          onClose={close}
        >
          <h2 id={titleId} tabIndex={-1}>
            {confirming ? "移除头像" : "管理头像"}
          </h2>
          <Button
            type="button"
            size="icon"
            variant="ghost"
            className="avatar-close"
            aria-label="关闭头像管理"
            disabled={pending}
            onClick={close}
          >
            <X />
          </Button>
          <p id={descriptionId}>
            {confirming
              ? "移除后将显示姓名首字。确认移除当前头像？"
              : "支持 JPEG、PNG 和 WebP，最大 5 MiB。"}
          </p>
          <div className="avatar-preview">
            <Portrait
              name={name}
              image={image}
              file={file}
              onPreview={preview}
              onFailure={onFailure}
            />
            <strong>{name}</strong>
            {!confirming && (
              <>
                <input
                  ref={picker}
                  hidden
                  type="file"
                  aria-label="头像文件"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={choose}
                  disabled={pending}
                />
                <Button
                  type="button"
                  variant="outline"
                  disabled={pending}
                  onClick={
                    // 文件选择器由用户主动打开，取消时保留当前预览。
                    () => picker.current?.click()
                  }
                >
                  <Upload />
                  {file ? "重新选择" : "选择图片"}
                </Button>
              </>
            )}
          </div>
          {(query.error || (image?.broken && image.retried)) && !warning && (
            <div role="alert" className="notice">
              读取头像失败。{query.error && failure(query.error)}{" "}
              <Button
                type="button"
                variant="link"
                disabled={pending || query.isFetching}
                onClick={
                  // 读取失败后允许主动重查，不重放写入。
                  () => void query.refetch()
                }
              >
                重新读取
              </Button>
            </div>
          )}
          {warning && (
            <div role="alert" className="notice">
              {warning}
            </div>
          )}
          <div className="avatar-actions">
            {!!query.data && !confirming && !file && (
              <Button
                type="button"
                variant="ghost"
                className="avatar-remove"
                disabled={pending}
                onClick={
                  // 必须进入确认步骤后，才允许解除头像关联。
                  () => {
                    setWarning("");
                    setConfirming(true);
                  }
                }
              >
                移除头像
              </Button>
            )}
            <Button type="button" variant="outline" disabled={pending} onClick={close}>
              取消
            </Button>
            {(confirming || (file && ready)) && (
              <Button
                type="button"
                disabled={pending}
                variant={confirming ? "destructive" : "default"}
                onClick={save}
              >
                {pending && <LoaderCircle className="animate-spin" />}
                {confirming ? "确认移除" : "保存头像"}
              </Button>
            )}
          </div>
        </WorkspaceLayer>
      )}
    </>
  );
}
