import { useQuery } from "@tanstack/react-query";
import { useState, useSyncExternalStore } from "react";
import { validId } from "../../api/id";
import { accessKey, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { formatTime } from "../account/labels";
import { type Client, listPermissions } from "./menus-api";
import { listFields, searchDevices } from "./role-scope-api";
import {
  Badge,
  Button,
  Drawer,
  Feedback,
  Field,
  Notice,
  Pagination,
  SearchInput,
  Table,
} from "./ui";
import {
  listMiniOperations,
  type PreviewRequest,
  type PreviewResult,
  previewPermission,
} from "./user-insights-api";

const reasons = new Map([
  ["allowed", "权限校验通过。"],
  ["account_disabled", "账号已禁用。"],
  ["mobile_unverified", "小程序账号尚未验证手机号。"],
  ["action_unavailable", "该入口未配置此动作，或动作已停用。"],
  ["no_effective_role", "账号没有有效角色。"],
  ["action_denied", "没有有效角色拥有此动作。"],
  ["scope_denied", "拥有此动作的角色均不包含目标设备。"],
  ["fields_denied", "写入需要同一角色同时覆盖动作、设备和全部所选字段。"],
  ["device_denied", "目标设备未通过访问校验。"],
]);
const scopes = { all: "全部设备", selected: "指定设备", none: "无设备" };
// 展示服务端结论，避免从多角色字段并集自行推导写入权限。
export function PreviewDetails({ result, device }: { result: PreviewResult; device: boolean }) {
  return (
    <section className="id-stack" aria-label="预览结果">
      <Notice tone={result.allowed ? "success" : "warning"}>
        <strong>{result.allowed ? "允许" : "不允许"}</strong> ·{" "}
        {reasons.get(result.reasonCode) ?? "请核对权限配置。"}{" "}
        <span className="id-code">{result.reasonCode}</span>
      </Notice>
      {device && result.allowed && (
        <div className="id-stack">
          <p>可读字段　{result.readableFields.join("、") || "无"}</p>
          <p>单项可写　{result.writableFields.join("、") || "无"}</p>
          <p className="id-muted">组合写入需要同一角色覆盖所有字段。</p>
        </div>
      )}
      <h3 className="id-title">有效角色 · {result.roles.length}</h3>
      {result.roles.map(
        // 同一角色只展示一次，保留每条来源。
        (role) => (
          <article className="id-panel id-stack p-4" key={role.roleId}>
            <div className="id-row">
              <strong>{role.roleCode}</strong>
              <span className="id-code">#{role.roleId}</span>
              <Badge tone={role.matched ? "success" : "neutral"}>
                {role.matched ? "通过" : "未通过"}
              </Badge>
            </div>
            <p className="id-muted">
              {role.sources
                .map(
                  // 组名相同时通过编号区分。
                  (source) =>
                    source.kind === "direct"
                      ? "直接授权"
                      : `${source.groupName} #${source.groupId}`,
                )
                .join(" · ") || "暂无来源"}
            </p>
            <div className="id-row">
              <Badge tone={role.actionMatched ? "info" : "warning"}>
                {role.actionMatched ? "拥有动作" : "缺少动作"}
              </Badge>
              {device && (
                <Badge tone={role.scopeMatched ? "info" : "warning"}>
                  {scopes[role.deviceScope]} · {role.scopeMatched ? "范围匹配" : "范围不匹配"}
                </Badge>
              )}
            </div>
            {device && (
              <details>
                <summary className="cursor-pointer">字段规则 · {role.fields.length}</summary>
                <div className="id-row mt-2">
                  {role.fields.map(
                    // 分开标出只读和可写，未配置项保持隐藏。
                    (field) => (
                      <Badge key={field.code}>
                        {field.code} · {field.accessLevel === "write" ? "可读写" : "只读"}
                      </Badge>
                    ),
                  )}
                  <span className="id-muted">未配置的字段默认隐藏</span>
                </div>
              </details>
            )}
          </article>
        ),
      )}
    </section>
  );
}
// 目标账号由上级账号列表固定，关闭时保留列表状态。
interface Target {
  userId: string;
  // 关闭当前抽屉。
  onClose: () => void;
}
// 独立核验抽屉权限，撤权后卸载所有查询。
export function canInspect(permissions: string[], view: Client | "operations") {
  if (view !== "web" && !permissions.includes("mini.manage")) return false;
  return view === "operations"
    ? permissions.includes("mini.operations") && permissions.includes("device_scope.read")
    : permissions.includes("permission.preview");
}
// 切换入口、操作者或目标时重建表单，禁止沿用上一账号的结果。
export function UserPreview({ client, userId, onClose }: Target & { client: Client }) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { profile } = state;
  return (
    <Drawer
      title="权限预览"
      description={`${client === "web" ? "Web" : "小程序"} 账号 #${userId} · 仅校验权限，不执行操作`}
      onClose={onClose}
    >
      {canInspect(profile.permissions, client) && validId(userId) ? (
        <PreviewForm
          key={JSON.stringify([accessKey(profile), client, userId])}
          client={client}
          userId={userId}
          permissions={profile.permissions}
        />
      ) : (
        <Notice tone="warning">当前无法预览此账号，请检查账号和权限。</Notice>
      )}
    </Drawer>
  );
}
// 按需搜索可见设备，仅用主键提交，避免将 SN 当作编号。
function DeviceOptions({
  onChoose,
}: {
  // 选择设备并收起搜索。
  onChoose: (id: string) => void;
}) {
  const [keyword, setKeyword] = useState("");
  const [page, setPage] = useState(1);
  const active = usePaneActive();
  const devices = useQuery({
    enabled: active,
    staleTime: 5_000,
    queryKey: ["insights-devices", keyword, page],
    // 输入变化时撤销旧检索。
    queryFn: ({ signal }) => searchDevices(keyword, page, 5, signal),
  });
  return (
    <div className="id-stack id-panel p-3">
      <SearchInput
        placeholder="搜索设备编号、SN 或名称"
        value={keyword}
        onChange={
          // 新关键词从第一页查起。
          (e) => {
            setKeyword(e.target.value);
            setPage(1);
          }
        }
      />
      <Feedback error={devices.error} />
      {devices.isFetching ? (
        <span role="status">正在检索…</span>
      ) : (
        !devices.error &&
        devices.data && (
          <>
            {devices.data.items.length ? (
              devices.data.items.map(
                // 描述字段可能均不可见，此时仅显示编号。
                (option) => (
                  <Button
                    key={option.id}
                    variant="ghost"
                    onClick={
                      // 返回精确设备主键。
                      () => onChoose(option.id)
                    }
                  >
                    #{option.id} · {option.name || option.deviceNo || option.sn || "选择此设备"}
                  </Button>
                ),
              )
            ) : (
              <span className="id-muted">没有匹配的设备</span>
            )}
            {devices.data.total > 5 && (
              <Pagination page={page} pageSize={5} total={devices.data.total} onChange={setPage} />
            )}
          </>
        )
      )}
    </div>
  );
}
// 动作字典、设备检索和字段目录按各自权限独立读取。
function PreviewForm({
  client,
  userId,
  permissions,
}: {
  client: Client;
  userId: string;
  permissions: string[];
}) {
  const [action, setAction] = useState("");
  const active = usePaneActive();
  const [deviceId, setDeviceId] = useState("");
  const [picker, setPicker] = useState(false);
  const [fields, setFields] = useState<string[]>([]);
  const [submitted, setSubmitted] = useState<PreviewRequest>();
  const device = ["device.read", "device.update", "firmware.upgrade"].includes(action);
  const write = action === "device.update";
  const actions = useQuery({
    refetchOnWindowFocus: false,
    queryKey: ["preview-actions", client],
    enabled: active && permissions.includes("permission.read"),
    staleTime: 5_000,
    // 使用目标入口的动作字典，包括停用项以便诊断。
    queryFn: ({ signal }) => listPermissions(client, signal),
  });
  const catalog = useQuery({
    refetchOnWindowFocus: false,
    queryKey: ["preview-fields"],
    enabled: active && write && permissions.includes("field_scope.read"),
    staleTime: 5_000,
    // 只在需要写入时读取字段目录。
    queryFn: ({ signal }) => listFields(signal),
  });
  const preview = useQuery({
    queryKey: ["preview", submitted],
    // 预览只在用户明确提交时发起，标签、前台和网络切换一律不重放。
    enabled: !!submitted,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    // 表单变化即切换查询键，中止尚未完成的旧判定。
    queryFn: ({ signal }) => {
      if (!submitted) throw new Error("请先填写预览条件");
      return previewPermission(submitted, signal);
    },
  });
  const validAction =
    /^[^.\s]+\.\S+$/.test(action) && (device || !/^(device|firmware)\./.test(action));
  const invalid = !validAction || (device && !validId(deviceId)) || (write && !fields.length);
  // 切换动作时清空旧字段，防止将上次写入参数带到只读请求。
  function chooseAction(value: string) {
    setAction(value);
    setFields([]);
    setSubmitted(undefined);
    setPicker(false);
  }
  // 保留精确编号，撤回与新设备无关的旧结果。
  function chooseDevice(value: string) {
    setDeviceId(value);
    setPicker(false);
    setSubmitted(undefined);
  }
  return (
    <div className="id-stack">
      <form
        className="id-stack"
        onSubmit={
          // 只传本次动作要求的条件，重复核验时重新查询。
          (e) => {
            e.preventDefault();
            if (!active || invalid || preview.isFetching) return;
            if (submitted) void preview.refetch();
            else
              setSubmitted({
                client,
                userId,
                action,
                ...(device ? { deviceId } : {}),
                writeFields: write ? fields : [],
              });
          }
        }
      >
        <Feedback error={actions.error} />
        <Field
          label="待核验动作"
          hint={
            action && !validAction
              ? "请填写有效的资源.动作编码，设备仅支持读取、修改和固件升级。"
              : undefined
          }
        >
          {actions.data?.length && !actions.error ? (
            <select
              value={action}
              onChange={
                // 选择目标端实际登记的动作。
                (e) => chooseAction(e.target.value)
              }
            >
              <option value="">请选择动作</option>
              {actions.data.map(
                // 明示停用状态，避免将无效动作误判成角色配置错误。
                (item) => (
                  <option value={item.code} key={item.id}>
                    {item.name} · {item.code}
                    {item.enabled ? "" : "（已停用）"}
                  </option>
                ),
              )}
            </select>
          ) : (
            <input
              maxLength={128}
              placeholder={actions.isFetching ? "正在读取动作…" : "输入动作编码，如 device.read"}
              disabled={actions.isFetching}
              value={action}
              onChange={
                // 仅有预览权限时允许直接输入已知动作。
                (e) => chooseAction(e.target.value.trim())
              }
            />
          )}
        </Field>
        {device && (
          <>
            <Field
              label="设备 ID"
              hint={deviceId && !validId(deviceId) ? "请输入有效的有符号整数编号。" : undefined}
            >
              <input
                placeholder="输入设备 ID"
                value={deviceId}
                onChange={
                  // 手输编号也保留零和负值。
                  (e) => chooseDevice(e.target.value.trim())
                }
              />
            </Field>
            {permissions.includes("device_scope.read") && (
              <div>
                <Button
                  variant="link"
                  aria-expanded={picker}
                  onClick={
                    // 不主动加载设备选项。
                    () => setPicker(!picker)
                  }
                >
                  {picker ? "收起搜索" : "查找设备"}
                </Button>
              </div>
            )}
            {picker && <DeviceOptions onChoose={chooseDevice} />}
          </>
        )}
        {write && (
          <>
            <Feedback error={catalog.error} />
            {catalog.isFetching ? (
              <span role="status">正在读取字段…</span>
            ) : catalog.data && !catalog.error ? (
              <fieldset className="id-stack">
                <legend className="id-title mb-2">写入字段</legend>
                {catalog.data.items
                  .filter(
                    // 小程序只能对名称和配网标志授予写权限。
                    (field) =>
                      field.writable &&
                      (client === "web" || ["name", "is_wifi_config"].includes(field.code)),
                  )
                  .map(
                    // 一次核验全部选中的字段。
                    (field) => (
                      <label className="id-choice" key={field.code}>
                        <input
                          type="checkbox"
                          checked={fields.includes(field.code)}
                          onChange={
                            // 每次勾选都让原组合的判定失效。
                            (e) => {
                              const next = new Set(fields);
                              if (e.target.checked) next.add(field.code);
                              else next.delete(field.code);
                              setFields([...next]);
                              setSubmitted(undefined);
                            }
                          }
                        />
                        {field.name} <span className="id-code">{field.code}</span>
                      </label>
                    ),
                  )}
                <p className="id-muted">请选择至少一项，同一角色须覆盖全部写入字段。</p>
              </fieldset>
            ) : (
              <Field label="写入字段" hint="输入字段编码，多个编码用逗号分隔。">
                <input
                  defaultValue={fields.join(", ")}
                  placeholder="例如 name"
                  onChange={
                    // 无目录权限时仅接受手动填写的编码，交由网关校验。
                    (e) => {
                      setFields([...new Set(e.target.value.split(/[，,\s]+/).filter(Boolean))]);
                      setSubmitted(undefined);
                    }
                  }
                />
              </Field>
            )}
          </>
        )}
        <Button
          variant="primary"
          type="submit"
          busy={preview.isFetching}
          disabled={invalid || catalog.isFetching}
        >
          {submitted ? "重新核验" : "核验权限"}
        </Button>
      </form>
      <Feedback error={preview.error} />
      {submitted && preview.data && !preview.error && !preview.isFetching && (
        <PreviewDetails result={preview.data} device={device} />
      )}
    </div>
  );
}

// 独立入口只需操作记录三项权限，账号详情入口另固定当前用户。
export function MiniOperations({
  userId,
  onClose,
}: {
  userId?: string;
  // 关闭操作记录并返回原入口。
  onClose: () => void;
}) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { profile } = state;
  return (
    <Drawer
      title="小程序操作记录"
      description={
        userId === undefined
          ? "选择设备查看小程序操作，仅显示有权查看的变更字段"
          : `账号 #${userId} · 仅显示有权查看的设备和变更字段`
      }
      onClose={onClose}
    >
      {canInspect(profile.permissions, "operations") &&
      (userId === undefined || validId(userId)) ? (
        <OperationsList key={JSON.stringify([accessKey(profile), userId])} userId={userId} />
      ) : (
        <Notice tone="warning">当前无法查看此账号的操作记录，请检查账号和权限。</Notice>
      )}
    </Drawer>
  );
}
const results = { success: "成功", failure: "失败", denied: "已拒绝" };
// 按设备筛选并分页，始终使用服务端授权过滤后的总数。
function OperationsList({ userId }: { userId?: string }) {
  const active = usePaneActive();
  const [picker, setPicker] = useState(false);
  const [draft, setDraft] = useState("");
  const [deviceId, setDeviceId] = useState("");
  const [page, setPage] = useState(1);
  const pageSize = 20;
  const query = { userId, deviceId: deviceId || undefined, page, pageSize };
  const enabled = userId !== undefined || validId(deviceId);
  const canApply = validId(draft) || (!draft && userId !== undefined);
  const history = useQuery({
    enabled: active && enabled,
    staleTime: 5_000,
    queryKey: ["mini-operations", query],
    // 页码和设备变化均取消过期读取。
    queryFn: ({ signal }) => listMiniOperations(query, signal),
  });
  // 清空或应用设备筛选时重置分页。
  function apply(value: string) {
    if (enabled && value === deviceId && page === 1) void history.refetch();
    setPicker(false);
    setDraft(value);
    setDeviceId(value);
    setPage(1);
  }
  return (
    <div className="id-stack">
      <form
        className="id-row"
        onSubmit={
          // 非法编号不得被当作无过滤条件发送。
          (e) => {
            e.preventDefault();
            if (canApply) apply(draft);
          }
        }
      >
        <SearchInput
          placeholder="按设备 ID 筛选"
          value={draft}
          onChange={
            // 输入时保留当前已应用的条件。
            (e) => setDraft(e.target.value.trim())
          }
        />
        <Button variant="primary" type="submit" disabled={!canApply}>
          查询
        </Button>
        <Button
          variant="link"
          aria-expanded={picker}
          onClick={
            // 需要查找设备时再读取设备目录。
            () => setPicker(!picker)
          }
        >
          {picker ? "收起搜索" : "查找设备"}
        </Button>
        {(draft || deviceId) && (
          <Button
            onClick={
              // 账号入口回到该账号记录，独立入口清空记录并停止查询。
              () => apply("")
            }
          >
            重置
          </Button>
        )}
      </form>
      {picker && <DeviceOptions onChoose={apply} />}
      {!enabled && !picker && <Notice>输入设备 ID 或查找设备后，即可查看操作记录。</Notice>}
      {draft && !validId(draft) && <Notice tone="warning">设备 ID 须为有符号整数。</Notice>}
      {deviceId && <p className="id-muted">当前筛选 · 设备 #{deviceId}</p>}
      <Feedback error={history.error} />
      {enabled && !history.error && (
        <div className="id-panel">
          <Table
            label="小程序操作记录"
            headers={[
              userId === undefined ? "北京时间 / 账号 ID" : "北京时间 / 设备 ID",
              "动作 / 变更字段",
              "结果",
            ]}
            loading={history.isFetching}
            empty="暂无可见的操作记录"
          >
            {!history.isFetching &&
              history.data?.items.map(
                // 只展示动作与可见字段名，不渲染原始值或日志正文。
                (row) => (
                  <tr key={row.id}>
                    <td>
                      {formatTime(row.occurredAt * 1000)}
                      <br />
                      <span className="id-code">
                        #{userId === undefined ? row.userId : row.deviceId}
                      </span>
                    </td>
                    <td>
                      <span className="id-code">{row.action}</span>
                      <p className="id-muted">{row.changedFields.join("、") || "无可见变更字段"}</p>
                    </td>
                    <td>
                      <Badge
                        tone={
                          row.result === "success"
                            ? "success"
                            : row.result === "denied"
                              ? "warning"
                              : "danger"
                        }
                      >
                        {results[row.result]}
                      </Badge>
                    </td>
                  </tr>
                ),
              )}
          </Table>
          {history.data && (
            <Pagination
              page={page}
              pageSize={pageSize}
              total={history.data.total}
              disabled={history.isFetching}
              onChange={setPage}
            />
          )}
        </div>
      )}
    </div>
  );
}
