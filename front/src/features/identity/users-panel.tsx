import { useQuery, useQueryClient } from "@tanstack/react-query";
import { X } from "lucide-react";
import {
  type FormEvent,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { ApiError, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabForm } from "../../layouts/tab-guard";
import { RoleAssignment } from "./roles-assignment";
import { Button, Drawer, Feedback, Notice } from "./ui";
import { MiniOperations, UserPreview } from "./user-insights";
import {
  approveUser,
  getUser,
  resetUserPassword,
  saveUser,
  setUserStatus,
  type UserClient,
  type UserDetail,
  UserInputError,
} from "./users-api";
import {
  AccountForm,
  PasswordFields,
  type UserAction,
  UserActions,
  UserRoles,
  UserSummary,
} from "./users-detail";
import { UserWave } from "./users-wave";

// 用户操作成功后刷新当前页，不改变搜索条件或分页。
interface PanelProps {
  client: UserClient;
  id?: string;
  permissions: string[];
  // 收起当前用户详情。
  onClose: () => void;
  // 将新建账号编号同步给列表选中态。
  onCreated?: (id: string) => void;
  // 在原分页刷新列表。
  refresh: () => void;
}

// 编辑必须基于打开时的完整资料，防止后台重查替换表单对应的账号。
interface Operation {
  action: UserAction;
  detail: UserDetail;
}

// 面板的操作标题、确认文案和成功提示。
const labels = {
  create: ["新增用户", "创建用户", "用户已创建，请先分配角色。"],
  edit: ["编辑资料", "保存修改", "用户资料已更新。"],
  reset: ["重置密码", "确认重置", "密码已重置，原会话已失效。"],
  approve: ["审批并启用", "确认审批并启用", "审批已通过，账号已启用。"],
  disable: ["禁用账号", "确认禁用", "账号已禁用。"],
  enable: ["启用账号", "确认启用", "账号已启用。"],
} as const;

// 把一次操作绑定到独立 HTTP 契约，避免将动作名或额外表单字段传给网关。
function write(client: UserClient, form: FormData, operation?: Operation) {
  if (!operation) return saveUser(client, form);
  const { action, detail } = operation;
  switch (action) {
    case "edit":
      return saveUser(client, form, detail);
    case "approve":
      return approveUser(detail.user);
    case "status":
      return setUserStatus(detail.user, !detail.user.enabled);
    case "reset":
      return resetUserPassword(detail.user, form);
    default:
      throw new UserInputError("请重新选择操作。");
  }
}

// 账号创建、修改与敏感操作在提交前均显示作用对象，失败后允许返回核对。
function EditPanel({
  client,
  operation,
  cancel,
  done,
}: {
  client: UserClient;
  operation?: Operation;
  // 取消编辑后返回原详情。
  cancel: () => void;
  // 按服务端回执编号回查。
  done: (id: string, message: string) => void;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const lock = useRef(false);
  const editor = useTabForm();
  const user = operation?.detail.user;
  const action = operation?.action;
  if (action === "roles" || action === "operations" || action === "preview") return null;
  const type = action === "status" ? (user?.enabled ? "disable" : "enable") : (action ?? "create");
  const [title, submitLabel, message] = labels[type];
  const uncertain =
    error instanceof ApiError &&
    (error.status >= 500 || ["network", "timeout", "invalid"].includes(error.kind));
  // 发送期间锁住重复提交，结果不确定时必须先退出表单回查。
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (lock.current || uncertain) return;
    const form = new FormData(event.currentTarget);
    lock.current = true;
    setBusy(true);
    setError(undefined);
    try {
      const result = await write(client, form, operation);
      done(result.id, message);
    } catch (failure) {
      setError(failure);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  }
  return (
    <Drawer
      title={title}
      description={
        user ? `${user.displayName} · ID ${user.id}` : client === "web" ? "Web 管理端" : "小程序"
      }
      busy={busy}
      onClose={cancel}
      footer={
        <>
          {error != null && (
            <div className="w-full">
              {error instanceof UserInputError ? (
                <Notice tone="danger">{error.message}</Notice>
              ) : (
                <Feedback error={error} write />
              )}
              {error instanceof ApiError &&
                error.status === 409 &&
                (type === "enable" || type === "approve") && (
                  <Notice tone="warning">请返回详情核对用户状态及已分配的角色。</Notice>
                )}
            </div>
          )}
          <Button disabled={busy} onClick={cancel}>
            {user ? "返回详情" : "取消"}
          </Button>
          <Button
            type="submit"
            form={editor.id}
            busy={busy}
            disabled={uncertain}
            variant={type === "disable" ? "danger" : "primary"}
          >
            {submitLabel}
          </Button>
        </>
      }
    >
      <form {...editor} autoComplete="off" onSubmit={submit}>
        <fieldset className="id-stack" disabled={busy || uncertain}>
          {(type === "create" || type === "edit") && (
            <AccountForm client={client} detail={operation?.detail} />
          )}
          {type === "disable" && (
            <Notice tone="warning">
              禁用后，该用户将无法继续使用账号。{client === "web" && "已登录的会话也将失效。"}
            </Notice>
          )}
          {(type === "enable" || type === "approve") && (
            <Notice>请先确认已分配启用的角色。启用后，用户会获得这些角色授予的权限。</Notice>
          )}
          {type === "reset" && (
            <>
              <Notice tone="warning">
                密码重置后，该用户的所有旧会话将失效，需使用新密码重新登录。
              </Notice>
              <PasswordFields />
            </>
          )}
        </fieldset>
      </form>
    </Drawer>
  );
}

// 宽度变化只切换详情容器，不重建独立编辑表单。
function watchWidth(update: () => void) {
  const media = window.matchMedia("(min-width: 1180px)");
  media.addEventListener("change", update);
  // 仅清理本标签的监听。
  return () => media.removeEventListener("change", update);
}
// 与用户列表两栏布局共用断点。
function isWide() {
  return window.matchMedia("(min-width: 1180px)").matches;
}
// 每次选人重建面板，切换时取消之前的读取，保存后只按回执编号重新读取。
export function UserPanel({ client, id, permissions, onClose, refresh, onCreated }: PanelProps) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const desktop = useSyncExternalStore(watchWidth, isWide);
  const [avatarLayout, setAvatarLayout] = useState<boolean>();
  const wide = avatarLayout ?? desktop;
  // 头像编辑器拥有文件和页签保护，跨断点时延迟切换其父容器直到操作结束。
  const onAvatarOpenChange = useCallback(
    // 首次打开即记录布局，关闭后采用最新窗口宽度。
    (open: boolean) => setAvatarLayout(open ? isWide() : undefined),
    [],
  );
  const panel = useRef<HTMLDialogElement>(null);
  const allowed =
    permissions.includes("user.read") && (client === "web" || permissions.includes("mini.manage"));
  const [current, setCurrent] = useState(id);
  const [operation, setOperation] = useState<Operation>();
  const [message, setMessage] = useState("");
  const info = useQuery({
    queryKey: ["user-detail", client, current],
    enabled: active && allowed && current !== undefined && !operation && avatarLayout === undefined,
    staleTime: 5_000,
    refetchOnMount: "always",
    // 将查询取消信号传至网关，新建时不发详情请求。
    queryFn: ({ signal }) => getUser(client, current ?? "", signal),
    refetchOnWindowFocus: false,
  });
  // 返回前使旧快照失效，后台不主动请求，避免误用短时缓存。
  function back() {
    if (!current) onClose();
    else {
      void queries.invalidateQueries({ queryKey: ["user-detail", client, current], exact: true });
      void queries.invalidateQueries({
        queryKey: ["user-summary-roles", client, current],
        exact: true,
      });
      setOperation(undefined);
    }
  }
  // 写入成功后回查目标和列表。修改自己时复核会话。
  function done(target: string, success: string) {
    void queries.invalidateQueries({ queryKey: ["user-detail", client, target], exact: true });
    if (current === undefined) onCreated?.(target);
    setCurrent(target);
    setOperation(undefined);
    setMessage(success);
    refresh();
    const state = session.getSnapshot();
    if (client === "web" && state.status === "authenticated" && target === state.profile.userId)
      void session.refresh();
  }
  // 始终用本次查询快照打开对应表单或独立授权、预览与记录面板。
  function open(action: UserAction) {
    if (!active || !info.data || info.error || info.isFetching) return;
    setMessage("");
    setOperation({ action, detail: info.data });
  }
  // 失败时只重试详情读取。
  function reload() {
    void info.refetch();
  }

  // 仅当前页的非模态详情消费 Esc，头像弹层和编辑抽屉优先。
  useLayoutEffect(() => {
    if (!active || !wide || operation || !current) return;
    const element = panel.current;
    if (!element) return;
    // 菜单展开时先折叠菜单，不同时关闭资料。
    function closeOnEscape(event: KeyboardEvent) {
      if (
        event.key !== "Escape" ||
        event.defaultPrevented ||
        event.isComposing ||
        !element ||
        element.closest("[inert],[hidden]")
      )
        return;
      const target = event.target;
      if (
        !(target instanceof Element) ||
        target.closest("input,textarea,select,[role=menu],[role=listbox]")
      )
        return;
      const menu = element.querySelector<HTMLDetailsElement>("details[open]");
      event.preventDefault();
      if (menu) {
        menu.open = false;
        menu.querySelector("summary")?.focus();
        return;
      }
      onClose();
    }
    window.addEventListener("keydown", closeOnEscape);
    // 关闭详情后不再接收快捷键。
    return () => window.removeEventListener("keydown", closeOnEscape);
  }, [active, wide, operation, current, onClose]);
  if (current === undefined) return <EditPanel client={client} cancel={back} done={done} />;
  if (!allowed) return null;
  const overlay =
    operation?.action === "roles" ? (
      <RoleAssignment client={client} target="user" targetId={current} onClose={back} />
    ) : operation?.action === "preview" ? (
      <UserPreview client={client} userId={current} onClose={back} />
    ) : operation?.action === "operations" && client === "mini" ? (
      <MiniOperations userId={current} onClose={back} />
    ) : operation ? (
      <EditPanel client={client} operation={operation} cancel={back} done={done} />
    ) : null;
  const content = (
    <div className="users-details">
      {info.error ? (
        <div className="id-stack users-loading">
          <Feedback error={info.error} />
          <Button onClick={reload}>重新读取</Button>
        </div>
      ) : info.data ? (
        <>
          <UserSummary
            onAvatarOpenChange={onAvatarOpenChange}
            key={current}
            detail={info.data}
            permissions={permissions}
          >
            {info.isFetching ? (
              <p role="status">正在更新用户资料…</p>
            ) : (
              <UserActions user={info.data.user} permissions={permissions} open={open} />
            )}
            {message && <Notice tone="success">{message}</Notice>}
          </UserSummary>
          <UserRoles
            refreshing={info.isFetching}
            user={info.data.user}
            permissions={permissions}
            open={open}
          />
        </>
      ) : (
        <p role="status" className="users-loading">
          正在读取用户资料…
        </p>
      )}
    </div>
  );
  // 操作层固定在第二个位置，跨断点时仅更换资料容器，以保留编辑草稿。
  return (
    <>
      {!wide ? (
        !overlay && (
          <Drawer
            title="用户详情"
            description={`${client === "web" ? "Web 管理端" : "小程序"} · ID ${current}`}
            onClose={onClose}
          >
            {content}
          </Drawer>
        )
      ) : (
        <dialog open ref={panel} className="users-inspector" aria-label="用户详情">
          <header className="users-wave-banner">
            <UserWave />
            <h2 tabIndex={-1}>用户详情</h2>
            <button aria-label="关闭面板" type="button" onClick={onClose}>
              <X />
            </button>
          </header>
          {content}
        </dialog>
      )}
      {overlay}
    </>
  );
}
