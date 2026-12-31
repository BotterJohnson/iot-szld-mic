import { validId } from "../../api/id";
import { protectedRequest } from "../../api/session";

const base = "/api/v1/identity/users";

// 入口用于隔离同名账号和授权关系。
export type UserClient = "web" | "mini";

// 账号摘要只包含列表可见字段。
export interface UserItem {
  id: string;
  client: UserClient;
  username: string;
  displayName: string;
  mobile: string;
  enabled: boolean;
  mobileVerified: boolean;
}

// 状态条件留空时包含启用和禁用账号。
interface UserQuery {
  client: UserClient;
  keyword?: string;
  enabled?: boolean;
  page: number;
  pageSize: number;
}

// 当前页和命中总数由网关返回。
interface UserPage {
  items: UserItem[];
  total: number;
}

// 校验入口以防误展示另一端的数据。
function isUser(data: unknown, client: UserClient): data is UserItem {
  const u = data as Partial<UserItem> | null;
  return (
    !!u &&
    validId(u.id) &&
    u.client === client &&
    typeof u.username === "string" &&
    typeof u.displayName === "string" &&
    typeof u.mobile === "string" &&
    typeof u.enabled === "boolean" &&
    typeof u.mobileVerified === "boolean"
  );
}

// 用户管理和组成员检索共用查询契约，交由调用方取消过时请求。
export function listUsers(query: UserQuery, signal: AbortSignal) {
  // 出现跨端或残缺记录时整页拒收。
  function valid(data: unknown): data is UserPage {
    const page = data as Partial<UserPage> | null;
    return (
      !!page &&
      typeof page.total === "number" &&
      Number.isSafeInteger(page.total) &&
      page.total >= 0 &&
      Array.isArray(page.items) &&
      page.items.every(
        // 逐个核对本次查询入口。
        (item) => isUser(item, query.client),
      )
    );
  }
  return protectedRequest(base, { method: "GET", query, signal }, valid);
}

// 整份替换的可写资料，工号保持文本。
interface UserProfile {
  realName: string;
  email: string;
  employeeNo: string;
  departmentName: string;
  jobTitle: string;
  remark: string;
}

// 没有建立过资料的账号返回 null。
export interface UserDetail {
  user: UserItem;
  profile: (UserProfile & { avatarKey?: string }) | null;
}

const profileKeys = [
  "realName",
  "email",
  "employeeNo",
  "departmentName",
  "jobTitle",
  "remark",
] as const;

// 详情严格绑定请求编号，资料缺字段时不开放整份编辑。
export function getUser(client: UserClient, id: string, signal: AbortSignal) {
  // 所有可写字段均需完整可读，避免保存时误清空。
  function valid(data: unknown): data is UserDetail {
    const d = data as Partial<UserDetail> | null;
    const p = d?.profile;
    return (
      !!d &&
      isUser(d.user, client) &&
      d.user.id === id &&
      (p === null ||
        (!!p &&
          (p.avatarKey === undefined || typeof p.avatarKey === "string") &&
          profileKeys.every(
            // 服务端的空文本与缺失字段意义不同。
            (name) => typeof p[name] === "string",
          )))
    );
  }
  return protectedRequest(`${base}/${id}`, { method: "GET", query: { client }, signal }, valid);
}

// 写入仅确认被修改的账号。
interface UserReceipt {
  id: string;
}

// 服务端返回的编号必须与本次写入一致。
function receipt(expected: string | undefined) {
  // 新建时允许网关分配新编号。
  return (data: unknown): data is UserReceipt => {
    const id = (data as Partial<UserReceipt> | null)?.id;
    return validId(id) && (expected === undefined || expected === id);
  };
}

// 仅向页面展示本地固定的输入错误，不回显请求正文。
export class UserInputError extends Error {}

// 资料有变化时才替换，未渲染的字段沿用详情，额外属性不进入请求。
function changedProfile(form: FormData, previous?: UserProfile | null) {
  // 资料可主动清空，区分空串和未填写。
  function field(name: keyof UserProfile) {
    return String(form.get(name) ?? previous?.[name] ?? "");
  }
  const profile: UserProfile = {
    realName: field("realName"),
    employeeNo: field("employeeNo"),
    email: field("email"),
    jobTitle: field("jobTitle"),
    departmentName: field("departmentName"),
    remark: field("remark"),
  };
  return profileKeys.some(
    // 原资料为空且所有输入留空时不建资料。
    (key) => profile[key] !== (previous?.[key] ?? ""),
  )
    ? profile
    : undefined;
}

// 账号表单的基础字段，未变化的手机号与资料不提交。
interface UserFields {
  client: UserClient;
  username: string;
  displayName: string;
  mobile?: string;
  profile?: UserProfile;
}

// 仅提交编辑白名单内的字段，路径编号只取服务端已核验的详情。
export async function saveUser(client: UserClient, form: FormData, original?: UserDetail) {
  const username = String(form.get("username") ?? "").trim();
  const displayName = String(form.get("displayName") ?? "");
  const mobile = String(form.get("mobile") ?? original?.user.mobile ?? "").trim();
  if (!displayName.trim()) throw new UserInputError("请填写显示名称。");
  if (client === "web" && !username) throw new UserInputError("请填写用户名。");
  if (client === "mini" && !mobile) throw new UserInputError("请填写手机号。");
  if (mobile && (!/^\+?\d+$/.test(mobile) || mobile.length > 20))
    throw new UserInputError("手机号只允许数字和开头的 +，最多 20 位。");
  const body: UserFields = {
    client,
    username,
    displayName,
    mobile: mobile !== (original?.user.mobile ?? "") ? mobile : undefined,
    profile: changedProfile(form, original?.profile),
  };
  if (!original) {
    const password = client === "web" ? readPassword(form, true) : undefined;
    return protectedRequest(
      base,
      { method: "POST", body: { ...body, password } },
      receipt(undefined),
    );
  }
  if (original.user.client !== client) throw new UserInputError("请重新读取账号资料。");
  return protectedRequest(
    `${base}/${original.user.id}`,
    { method: "PUT", body },
    receipt(original.user.id),
  );
}

// 验证字节数和二次输入，不去掉密码自身的首尾空格。
function readPassword(form: FormData, optional: boolean) {
  const value = String(form.get("password") ?? "");
  const confirm = String(form.get("confirmPassword") ?? "");
  if (optional && !value && !confirm) return undefined;
  const bytes = new TextEncoder().encode(value).length;
  if (bytes < 12 || bytes > 256 || !value.trim())
    throw new UserInputError("密码须为 12 至 256 字节，不能全为空格。");
  if (value !== confirm) throw new UserInputError("两次输入的密码不一致。");
  return value;
}

// 启停按操作者明确选择的目标状态提交。
export function setUserStatus(user: UserItem, enabled: boolean) {
  return protectedRequest(
    `${base}/${user.id}/status`,
    { method: "PUT", body: { client: user.client, enabled } },
    receipt(user.id),
  );
}

// 审批仅针对禁用的 Web 用户，启用角色由网关核实。
export async function approveUser(user: UserItem) {
  if (user.client !== "web" || user.enabled) throw new UserInputError("仅可审批禁用的 Web 用户。");
  return protectedRequest(
    `${base}/${user.id}/approve`,
    { method: "POST", body: { client: "web" } },
    receipt(user.id),
  );
}

// 重置的密码独立提交，绝不混入账号资料。
export async function resetUserPassword(user: UserItem, form: FormData) {
  if (user.client !== "web") throw new UserInputError("仅可重置 Web 用户密码。");
  const newPassword = readPassword(form, false);
  return protectedRequest(
    `${base}/${user.id}/reset-password`,
    { method: "POST", body: { client: "web", newPassword } },
    receipt(user.id),
  );
}
