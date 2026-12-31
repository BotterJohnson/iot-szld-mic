import { useQuery } from "@tanstack/react-query";
import {
  BadgeCheck,
  BriefcaseBusiness,
  Building2,
  Check,
  ChevronRight,
  Copy,
  Ellipsis,
  Eye,
  EyeOff,
  IdCard,
  KeyRound,
  Mail,
  Pencil,
  ScanEye,
  ShieldCheck,
  Smartphone,
  UserRound,
  UserRoundCheck,
  UsersRound,
} from "lucide-react";
import { type ReactNode, useState } from "react";
import { usePaneActive } from "../../components/common/workspace-layer";
import { AvatarEditor } from "../account/avatar";
import { readBindings } from "./roles-api";
import { Badge, Button, Feedback, Field, Notice } from "./ui";
import type { UserClient, UserDetail, UserItem } from "./users-api";
import "./users-detail.css";

// 账号查看和编辑共用资料的中文名称与字段限制。
const profileFields = [
  ["realName", "真实姓名", 100],
  ["employeeNo", "工号", 64],
  ["departmentName", "部门", 128],
  ["jobTitle", "职位", 100],
  ["email", "联系邮箱", 254],
] as const;

// 仅在当前用户详情中主动查看完整号码。
export function maskMobile(mobile: string) {
  if (!mobile) return "未填写";
  if (mobile.length < 8) return "••••";
  return `${mobile.slice(0, 3)} •••• ${mobile.slice(-4)}`;
}

// 通过首字和显示名称帮助区分同名账号。
export function UserName({ user }: { user: UserItem }) {
  return (
    <span className="users-name">
      <span aria-hidden="true">{Array.from(user.displayName.trim())[0]}</span>
      <strong>{user.displayName}</strong>
    </span>
  );
}

// 状态与文字同时传达启用情况。
export function UserStatus({ enabled }: { enabled: boolean }) {
  return <Badge tone={enabled ? "success" : "neutral"}>{enabled ? "已启用" : "已禁用"}</Badge>;
}

// 只复制精确的字符串编号，浏览器禁止访问剪贴板时仍可手选。
function AccountId({ id }: { id: string }) {
  const [label, setLabel] = useState("复制用户 ID");
  // 写入成功后才展示勾号。
  async function copy() {
    try {
      await navigator.clipboard.writeText(id);
      setLabel("已复制");
    } catch {
      setLabel("请手动复制");
    }
  }
  return (
    <div className="users-detail-id">
      ID {id}
      <button type="button" title={label} aria-label={label} onClick={copy}>
        {label === "已复制" ? <Check /> : <Copy />}
      </button>
      <span role="status">{label === "复制用户 ID" ? "" : label}</span>
    </div>
  );
}

// 资料区只展示网关提供的字段，完整号码需当前账号内主动展开。
export function UserSummary({
  detail,
  permissions,
  children,
  onAvatarOpenChange,
}: {
  detail: UserDetail;
  permissions: string[];
  children?: ReactNode;
  // 打开头像管理时锁定当前详情容器。
  onAvatarOpenChange?: (open: boolean) => void;
}) {
  const { user, profile } = detail;
  const editable =
    permissions.includes("user.update") &&
    (user.client === "web" || permissions.includes("mini.manage"));
  const [visible, setVisible] = useState(false);
  // 只在明确点击时切换明文。
  function toggleMobile() {
    setVisible(!visible);
  }
  return (
    <>
      <div className="users-portrait">
        <AvatarEditor
          target={{ kind: "user", userId: user.id, client: user.client }}
          name={user.displayName}
          editable={editable}
          onOpenChange={onAvatarOpenChange}
        />
        <AccountId id={user.id} />
      </div>
      <div className="users-display">
        <strong>{user.displayName}</strong>
        <UserStatus enabled={user.enabled} />
      </div>
      <p className="users-handle">{user.username || "未填写用户名"}</p>
      {children}
      <section className="users-profile">
        <h3>用户资料</h3>
        <dl>
          <dt>
            <UserRound />
            真实姓名
          </dt>
          <dd>{profile?.realName || "—"}</dd>
          <dt>
            <IdCard />
            工号
          </dt>
          <dd>{profile?.employeeNo || "—"}</dd>
          <dt>
            <Building2 />
            部门
          </dt>
          <dd>{profile?.departmentName || "—"}</dd>
          <dt>
            <BriefcaseBusiness />
            职位
          </dt>
          <dd>{profile?.jobTitle || "—"}</dd>
          <dt>
            <Smartphone />
            手机号
          </dt>
          <dd className="users-mobile">
            {user.mobile ? (
              <>
                <button
                  type="button"
                  title={visible ? "隐藏号码" : "查看完整号码"}
                  aria-label={visible ? "隐藏号码" : "查看完整号码"}
                  aria-pressed={visible}
                  onClick={toggleMobile}
                >
                  <span>{visible ? user.mobile : maskMobile(user.mobile)}</span>
                  {visible ? <EyeOff /> : <Eye />}
                </button>
                <span data-verified={user.mobileVerified}>
                  {user.mobileVerified && <BadgeCheck />}
                  {user.mobileVerified ? "已验证" : "未验证"}
                </span>
              </>
            ) : (
              "未填写"
            )}
          </dd>
          <dt>
            <Mail />
            联系邮箱
          </dt>
          <dd>{profile?.email || "—"}</dd>
          {profile?.remark && (
            <>
              <dt>管理备注</dt>
              <dd className="users-remark">{profile.remark}</dd>
            </>
          )}
        </dl>
      </section>
    </>
  );
}

// 授权来源独立加载，角色请求失败时仍可使用可读的账号资料。
export function UserRoles({
  user,
  permissions,
  open,
  refreshing,
}: ActionProps & { refreshing: boolean }) {
  const active = usePaneActive();
  const allowed =
    permissions.includes("role.read") &&
    (user.client === "web" || permissions.includes("mini.manage"));
  const roles = useQuery({
    queryKey: ["user-summary-roles", user.client, user.id],
    enabled: active && allowed,
    refetchOnWindowFocus: false,
    // 仅取当前目标的绑定，不下载全部可授予角色。
    queryFn: ({ signal }) =>
      readBindings({ client: user.client, target: "user", targetId: user.id }, signal),
  });
  if (!allowed)
    return (
      <section className="users-profile">
        <h3>用户角色</h3>
        <p className="id-muted">当前账号无权查看角色</p>
      </section>
    );
  // 转至既有的角色详情或授权流程。
  function manage() {
    open("roles");
  }
  return (
    <section className="users-profile">
      <div className="users-roles-heading">
        <h3>用户角色</h3>
        <button type="button" disabled={refreshing} onClick={manage}>
          {permissions.includes("role.assign") ? "管理角色" : "查看角色"}
          <ChevronRight />
        </button>
      </div>
      {roles.error ? (
        <Feedback error={roles.error} />
      ) : roles.isFetching ? (
        <p role="status">正在读取角色…</p>
      ) : roles.data?.length ? (
        roles.data.map(
          // 所有来源均保留，禁用来源明确标记，避免误判为有效授权。
          ({ role, direct, groups }) => {
            const sources = groups.map(
              // 组停用不等于角色停用。
              (group) => `来自${group.groupName}${group.enabled ? "" : "（组已停用）"}`,
            );
            if (direct) sources.unshift("直接授权");
            return (
              <div className="users-role" key={role.id}>
                <span data-direct={direct}>{direct ? <ShieldCheck /> : <UsersRound />}</span>
                <strong>
                  {role.name}
                  {!role.enabled && "（已停用）"}
                </strong>
                <small>{sources.join("、")}</small>
              </div>
            );
          },
        )
      ) : (
        <p className="id-muted">暂未分配角色</p>
      )}
    </section>
  );
}
// 当前面板可进入的业务动作。
export type UserAction =
  "edit" | "roles" | "preview" | "operations" | "status" | "approve" | "reset";

// 仅允许显式授权的动作出现在详情页。
interface ActionProps {
  user: UserItem;
  permissions: string[];
  // 以当前账号快照打开指定操作。
  open: (action: UserAction) => void;
}

// 用户角色与预览由对应模块继续核验写权限和授予范围。
export function UserActions({ user, permissions, open }: ActionProps) {
  // 避免用菜单权限代替操作权限。
  function can(code: string) {
    return permissions.includes(code);
  }
  // 将每个按钮关联到具体动作，保留当前账号。
  function go(action: UserAction) {
    // 点击后按本次选择打开对应面板。
    return () => open(action);
  }
  const web = user.client === "web";
  if (!web && !can("mini.manage")) return null;
  const operations = !web && can("mini.operations") && can("device_scope.read");
  const more = can("user.status") || operations;
  return (
    <div className="users-actions">
      {can("user.update") && (
        <Button onClick={go("edit")}>
          <Pencil />
          编辑资料
        </Button>
      )}
      {web && can("user.reset_password") && (
        <Button onClick={go("reset")}>
          <KeyRound />
          重置密码
        </Button>
      )}
      {can("permission.preview") && (
        <Button onClick={go("preview")}>
          <ScanEye />
          权限预览
        </Button>
      )}
      {more && (
        <details
          className="users-overflow"
          onBlur={
            // 点击其他操作或移出菜单时自动折叠。
            (event) => {
              if (!event.currentTarget.contains(event.relatedTarget))
                event.currentTarget.open = false;
            }
          }
        >
          <summary aria-label="更多操作">
            <Ellipsis />
          </summary>
          <div>
            {operations && <Button onClick={go("operations")}>操作记录</Button>}
            {can("user.status") && (
              <Button onClick={go("status")}>{user.enabled ? "禁用账号" : "启用账号"}</Button>
            )}
          </div>
        </details>
      )}
      {web && !user.enabled && can("user.approve") && (
        <Button variant="primary" onClick={go("approve")}>
          <UserRoundCheck />
          审批并启用
        </Button>
      )}
    </div>
  );
}
// 密码留在输入控件内，提交时才读取，提交确认密码仅用于本地校验。
export function PasswordFields({ initial = false }: { initial?: boolean }) {
  return (
    <div className="id-grid">
      <Field
        label={initial ? "初始密码" : "新密码"}
        hint={initial ? "选填，留空将无法登录" : "12 至 256 字节"}
      >
        <input
          type="password"
          name="password"
          autoComplete="new-password"
          placeholder="12 至 256 字节"
          required={!initial}
        />
      </Field>
      <Field label="确认密码">
        <input
          type="password"
          name="confirmPassword"
          autoComplete="new-password"
          placeholder="再次输入密码"
          required={!initial}
        />
      </Field>
    </div>
  );
}

// 根据账号入口设置必填字段，编辑始终从完整详情回填。
export function AccountForm({ client, detail }: { client: UserClient; detail?: UserDetail }) {
  const web = client === "web";
  const user = detail?.user;
  return (
    <>
      {!detail && <Notice>新用户默认禁用。请先分配启用的角色，再启用账号。</Notice>}
      <div className="id-grid">
        <Field label="显示名称">
          <input
            name="displayName"
            autoComplete="off"
            required
            maxLength={100}
            defaultValue={user?.displayName}
          />
        </Field>
        <Field label="用户名">
          <input
            name="username"
            autoComplete="off"
            required={web}
            maxLength={64}
            defaultValue={user?.username}
            placeholder={web ? "登录时使用" : "选填"}
          />
        </Field>
      </div>
      <Field
        label="手机号"
        hint={user?.mobileVerified ? "更换或清空号码后，原验证状态会被清除。" : undefined}
      >
        <input
          name="mobile"
          type="tel"
          autoComplete="off"
          required={!web}
          maxLength={20}
          defaultValue={user?.mobile}
          placeholder={web ? "选填" : "必填，可带国际区号"}
        />
      </Field>
      {web && !detail && <PasswordFields initial />}
      <h3 className="id-title">
        用户资料 <small className="id-muted">选填</small>
      </h3>
      <div className="id-grid">
        {profileFields.map(
          // 文本工号保留前导零，头像由独立流程处理。
          ([name, label, limit]) => (
            <Field label={label} key={name}>
              <input name={name} maxLength={limit} defaultValue={detail?.profile?.[name]} />
            </Field>
          ),
        )}
      </div>
      <Field label="管理备注" hint="仅管理员可见">
        <textarea name="remark" rows={3} defaultValue={detail?.profile?.remark} />
      </Field>
    </>
  );
}
