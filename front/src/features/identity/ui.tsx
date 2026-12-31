import { cn } from "cn";
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  Inbox,
  Info,
  ListFilter,
  LoaderCircle,
  Monitor,
  Search,
  Smartphone,
  TriangleAlert,
  X,
} from "lucide-react";
import {
  Children,
  type ComponentProps,
  cloneElement,
  type ReactElement,
  type ReactNode,
  useId,
} from "react";
import { usePaneTitle, WorkspaceLayer } from "@/components/common/workspace-layer";
import { Button as BaseButton } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useTabGuard } from "@/layouts/tab-guard";
import { ApiError } from "../../api/session";
import "./ui.css";

// 页头同时容纳路由名称、客户端切换和页面级操作。
interface PageHeadingProps {
  title: string;
  children?: ReactNode;
  actions?: ReactNode;
}

// 单页只使用一个一级标题，端切换与页面操作在窄屏可换行。
export function PageHeading({ title, children, actions }: PageHeadingProps) {
  const menuTitle = usePaneTitle();
  return (
    <header className="id-page-heading">
      <h1>{menuTitle || title}</h1>
      {children}
      {actions && <div className="id-actions">{actions}</div>}
    </header>
  );
}

// 切换客户端仅更新调用方持有的过滤条件。
interface ClientSwitchProps {
  client: "web" | "mini";
  onChange: (client: "web" | "mini") => void;
}

// 使用原生按钮显示选中态，沿用键盘操作与客户端名称。
export function ClientSwitch({ client, onChange }: ClientSwitchProps) {
  return (
    <fieldset className="id-tabs" aria-label="客户端">
      <button
        type="button"
        aria-pressed={client === "web"}
        onClick={
          // 切到 Web 端。
          () => onChange("web")
        }
      >
        <Monitor size={14} aria-hidden="true" />
        Web
      </button>
      <button
        type="button"
        aria-pressed={client === "mini"}
        onClick={
          // 切到小程序端。
          () => onChange("mini")
        }
      >
        <Smartphone size={14} aria-hidden="true" />
        小程序
      </button>
    </fieldset>
  );
}

// 具体页面决定可选状态及其对应的请求值。
interface StatusFilterProps {
  value: string;
  onChange: (value: string) => void;
  label?: string;
  children: ReactNode;
}

// 状态下拉保留原生选择、触控和读屏体验。
export function StatusFilter({ value, onChange, label = "状态", children }: StatusFilterProps) {
  return (
    <span className="id-filter">
      <ListFilter size={16} aria-hidden="true" />
      <select
        className="id-control"
        aria-label={label}
        value={value}
        onChange={
          // 将原生选项的字符串值交回业务页面。
          (event) => onChange(event.currentTarget.value)
        }
      >
        {children}
      </select>
      <ChevronDown size={14} aria-hidden="true" />
    </span>
  );
}

// 状态标签和提示共用同一套语义色，文字始终保留。
interface MessageProps {
  tone?: "neutral" | "success" | "warning" | "danger" | "info";
  children: ReactNode;
}

const icons = {
  neutral: Info,
  success: CircleCheck,
  warning: TriangleAlert,
  danger: CircleAlert,
  info: Info,
};

// 重要错误即时播报，其他操作反馈等读屏软件空闲时播报。
export function Notice({ tone = "info", children }: MessageProps) {
  const Icon = icons[tone];
  return (
    <div className="id-notice" data-tone={tone} role={tone === "danger" ? "alert" : "status"}>
      <Icon size={16} aria-hidden="true" />
      <div>{children}</div>
    </div>
  );
}

// 取消查询无需提示。写入未收到明确答复时引导先核实结果，避免重复操作。
export function Feedback({ error, write }: { error: unknown; write?: boolean }) {
  if (error == null) return null;
  const failure = error instanceof ApiError ? error : undefined;
  if (failure?.kind === "cancelled") return null;
  const uncertain =
    write &&
    (!failure || failure.status >= 500 || ["timeout", "network", "invalid"].includes(failure.kind));
  return (
    <Notice tone="danger">
      {failure?.message || "请求异常"}
      {uncertain && <div>操作结果未确认，请刷新核对后再决定是否重新提交。</div>}
      {failure?.traceId && <small>追踪号 {failure.traceId}</small>}
    </Notice>
  );
}

// 表格保留原生行和单元格，筛选、选择和分页状态由业务页面持有。
interface TableProps {
  label: string;
  headers: readonly ReactNode[];
  children: ReactNode;
  loading?: boolean;
  empty?: ReactNode;
}

// 后台刷新时沿用当前行，首次加载时才使用占位提示，避免表格高度跳动。
export function Table({
  label,
  headers,
  children,
  loading = false,
  empty = "暂无数据",
}: TableProps) {
  const rows = Children.toArray(children);
  return (
    <div className="id-table-wrap">
      <table className="id-table" aria-label={label} aria-busy={loading}>
        <thead>
          <tr>
            {Children.map(
              headers,
              // 表头名称可由复选框等控件提供。
              (header) => (
                <th scope="col">{header}</th>
              ),
            )}
          </tr>
        </thead>
        <tbody>
          {rows.length ? (
            rows
          ) : (
            <tr>
              <td colSpan={headers.length}>
                <div className="id-empty" role="status">
                  {loading ? (
                    <>
                      <LoaderCircle className="id-spin" aria-hidden="true" />
                      正在加载…
                    </>
                  ) : (
                    <>
                      <Inbox aria-hidden="true" />
                      {empty}
                    </>
                  )}
                </div>
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

// 分页使用服务端的一基页码，加载期间禁用翻页。
interface PaginationProps {
  page: number;
  pageSize: number;
  total: number;
  onChange: (page: number) => void;
  onPageSizeChange?: (size: number) => void;
  unit?: string;
  disabled?: boolean;
}

// 最后一条被删除后仍能返回有效页。
export function Pagination({
  page,
  pageSize,
  total,
  onChange,
  onPageSizeChange,
  unit = "条",
  disabled,
}: PaginationProps) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  const start = Math.max(1, Math.min(page - 2, pages - 4));
  const sizes = [10, 20, 50];
  if (!sizes.includes(pageSize)) sizes.push(pageSize);
  return (
    <nav className="id-pagination" aria-label="分页">
      <span>
        共 {total} {unit}
      </span>
      {onPageSizeChange && (
        <span className="id-page-size">
          <select
            aria-label="每页条数"
            value={pageSize}
            disabled={disabled}
            onChange={
              // 由业务页面处理重置页码和重新请求。
              (event) => onPageSizeChange(Number(event.currentTarget.value))
            }
          >
            {sizes.map(
              // 兼容已配置非标准分页大小的页面。
              (size) => (
                <option key={size} value={size}>
                  {size} 条 / 页
                </option>
              ),
            )}
          </select>
          <ChevronDown size={14} aria-hidden="true" />
        </span>
      )}
      <div className="id-page-links">
        <Button
          variant="ghost"
          aria-label="上一页"
          disabled={disabled || page <= 1}
          onClick={
            // 删除使页数缩减时跳到最后一个有效页。
            () => onChange(Math.min(page - 1, pages))
          }
        >
          <ChevronLeft aria-hidden="true" />
        </Button>
        {Array.from(
          { length: Math.min(5, pages) },
          // 页码窗口随当前页前移或后移，避免海量数据创建过多节点。
          (_, index) => {
            const number = start + index;
            return (
              <Button
                key={number}
                variant="ghost"
                aria-label={`第 ${number} 页`}
                aria-current={page === number ? "page" : undefined}
                disabled={disabled || page === number}
                onClick={
                  // 直接跳转到选定页。
                  () => onChange(number)
                }
              >
                {number}
              </Button>
            );
          },
        )}
        <span className="sr-only" aria-live="polite">
          {page} / {pages}
        </span>
        <Button
          variant="ghost"
          aria-label="下一页"
          disabled={disabled || page >= pages}
          onClick={
            // 只请求相邻页，避免越过最后一页。
            () => onChange(page + 1)
          }
        >
          <ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </nav>
  );
}

// 与基础按钮的主题对齐，只有显式提交才能触发表单。
interface ButtonProps extends ComponentProps<"button"> {
  variant?: "default" | "primary" | "ghost" | "danger" | "link";
  busy?: boolean;
}

const variants = {
  default: "outline",
  primary: "default",
  ghost: "ghost",
  danger: "destructive",
  link: "link",
} as const;

// 忙碌时以原生禁用阻止重复点击，加载图标覆盖原标签以维持宽度。
export function Button({
  variant = "default",
  busy = false,
  disabled,
  type = "button",
  className,
  children,
  ...props
}: ButtonProps) {
  return (
    <BaseButton
      {...props}
      className={cn("id-button", className)}
      type={type}
      variant={variants[variant]}
      aria-busy={busy || props["aria-busy"]}
      disabled={disabled || busy}
    >
      {children}
      {busy && <LoaderCircle className="id-spin" aria-hidden="true" />}
    </BaseButton>
  );
}

// 使用原生搜索输入框，保留清除按钮、回车提交和输入法行为。
export function SearchInput({
  placeholder = "搜索",
  className,
  ...props
}: ComponentProps<"input">) {
  return (
    <span className="id-search">
      <Search size={15} aria-hidden="true" />
      <Input
        type="search"
        aria-label={placeholder}
        placeholder={placeholder}
        {...props}
        className={cn("id-control", className)}
      />
    </span>
  );
}

// 给单个表单控件补齐标签与提示关联，保留调用处指定的标识和说明。
export function Field({
  label,
  hint,
  children,
}: {
  label: string;
  hint?: ReactNode;
  children: ReactElement<{ id?: string; "aria-describedby"?: string }>;
}) {
  const fieldId = useId();
  const id = children.props.id || fieldId;
  const hintId = `${fieldId}-hint`;
  const describedBy = children.props["aria-describedby"];
  return (
    <div className="id-field">
      <label htmlFor={id}>
        <span>{label}</span>
        {cloneElement(children, {
          id,
          "aria-describedby": hint ? [describedBy, hintId].filter(Boolean).join(" ") : describedBy,
        })}
      </label>
      {hint && (
        <div id={hintId} className="id-muted">
          {hint}
        </div>
      )}
    </div>
  );
}

// 状态点旁始终显示状态文字，避免只通过颜色区分。
export function Badge({ tone = "neutral", children }: MessageProps) {
  return (
    <span className="id-badge" data-tone={tone}>
      {children}
    </span>
  );
}

// 详情和编辑共用侧滑面板，由调用页面决定打开时机和是否允许关闭。
interface DrawerProps {
  title: string;
  description?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  busy?: boolean;
  onClose: () => void;
}

// 工作区允许切换到其他标签，写入期间同时锁住关闭入口及标签销毁。
export function Drawer({
  title,
  description,
  children,
  footer,
  busy = false,
  onClose,
}: DrawerProps) {
  useTabGuard(false, busy);
  const titleId = useId();
  const descriptionId = useId();
  return (
    <WorkspaceLayer
      className="id-drawer"
      maskClassName="id-overlay"
      titleId={titleId}
      descriptionId={description ? descriptionId : undefined}
      busy={busy}
      onClose={onClose}
    >
      <header className="id-drawer-head">
        <div>
          <h2 id={titleId} tabIndex={-1}>
            {title}
          </h2>
          {description && (
            <div id={descriptionId} className="id-muted">
              {description}
            </div>
          )}
        </div>
        <Button variant="ghost" disabled={busy} aria-label="关闭面板" onClick={onClose}>
          <X />
        </Button>
      </header>
      <div className="id-drawer-body">{children}</div>
      {footer && <footer className="id-drawer-footer">{footer}</footer>}
    </WorkspaceLayer>
  );
}
