import { Check, ChevronRight, RefreshCw, Search, X } from "lucide-react";
import { type ComponentProps, type ReactNode, useId, useState } from "react";
import { ApiError } from "@/api/session";
import { useTabGuard } from "@/layouts/tab-guard";
import {
  Badge,
  Button,
  Drawer,
  Feedback,
  Field,
  Notice,
  PageHeading,
  SearchInput,
} from "../identity/ui";
import { useTask } from "./data";
import "./business.css";

export { Badge, Button, Drawer, Feedback, Field, Notice, Pagination, Table } from "../identity/ui";

// 业务页沿用已授权菜单标题和工作区的统一边距。
export function Page({
  title,
  actions,
  children,
}: {
  title: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="id-page biz-page">
      <div className="id-panel">
        <PageHeading title={title} actions={actions} />
        {children}
      </div>
    </section>
  );
}

// 搜索框仅在回车、按搜索键或明确清空后更新条件。
export function SearchBar({
  label,
  onSearch,
  maxLength = 128,
  children,
}: {
  label: string;
  onSearch: (value: string) => void;
  maxLength?: number;
  children?: ReactNode;
}) {
  const [value, setValue] = useState("");
  return (
    <form
      className="id-row biz-search"
      onSubmit={
        // 保留输入过程，跳转到查询结果第一页。
        (e) => {
          e.preventDefault();
          onSearch(value);
        }
      }
    >
      <SearchInput
        placeholder={label}
        value={value}
        maxLength={maxLength}
        onChange={
          // 清除原生搜索框时同步重置筛选。
          (e) => {
            setValue(e.target.value);
            if (!e.target.value) onSearch("");
          }
        }
      />
      <Button type="submit">
        <Search />
        查询
      </Button>
      {children}
    </form>
  );
}

// 刷新只调用当前可见查询，不提交表单。
export function Refresh({
  query,
  label = "刷新",
}: {
  query: { refetch: () => Promise<unknown>; isFetching: boolean };
  label?: string;
}) {
  return (
    <Button
      title={label}
      aria-label={label}
      busy={query.isFetching}
      onClick={
        // 手动复核只读数据。
        () => void query.refetch()
      }
    >
      <RefreshCw />
    </Button>
  );
}

// 请求状态与返回内容分离，避免空结果被误认作网络故障。
export function Loading({
  query,
  empty,
}: {
  query: { error: unknown; isLoading: boolean };
  empty?: string | false;
}) {
  if (query.error) return <Feedback error={query.error} />;
  if (query.isLoading)
    return (
      <div className="biz-loading" role="status">
        正在读取…
      </div>
    );
  return empty ? (
    <div className="biz-empty" role="status">
      {empty}
    </div>
  ) : null;
}

// 详情区的单行信息，缺失字段不补写默认业务值。
export function Line({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="biz-line">
      <span>{label}</span>
      <div>{children ?? "—"}</div>
    </div>
  );
}

// 在可选的并列范围中切换，不持久化本次操作偏好。
export function Switcher<T extends string>({
  label,
  items,
  value,
  onChange,
}: {
  label: string;
  items: readonly (readonly [T, string])[];
  value: T;
  onChange: (next: T) => void;
}) {
  return (
    <fieldset className="id-tabs biz-tabs" aria-label={label}>
      {items.map(
        // 原生按钮支持回车、空格及触控激活。
        ([key, name]) => (
          <button
            key={key}
            type="button"
            aria-pressed={key === value}
            onClick={
              // 传回枚举值，避免显示文案参与接口匹配。
              () => onChange(key)
            }
          >
            {name}
          </button>
        ),
      )}
    </fieldset>
  );
}

// 语义明确的表单输入，所有约束交由调用处按字段指定。
export function Entry({
  label,
  hint,
  ...props
}: ComponentProps<"input"> & { label: string; hint?: ReactNode }) {
  return (
    <Field label={label} hint={hint}>
      <input autoComplete="off" {...props} />
    </Field>
  );
}

// 选择器支持普通文本和显式禁用的候选项。
export function Choice({
  label,
  hint,
  items,
  children,
  ...props
}: ComponentProps<"select"> & {
  label: string;
  hint?: ReactNode;
  items?: readonly (readonly [string, string])[];
}) {
  return (
    <Field label={label} hint={hint}>
      <select aria-label={label} {...props}>
        {items?.map(
          // 选项值保持原始文本，不转换数字主键。
          ([value, title]) => (
            <option key={value} value={value}>
              {title}
            </option>
          ),
        )}
        {children}
      </select>
    </Field>
  );
}

// 将布尔开关与其作用范围放在同一行。
export function CheckField({ label, ...props }: ComponentProps<"input"> & { label: ReactNode }) {
  return (
    <label className="id-choice">
      <input type="checkbox" {...props} />
      {label}
    </label>
  );
}

// 入口说明和右侧箭头保留在同一个可聚焦的按钮里。
export function Shortcut({
  icon,
  title,
  detail,
  onClick,
}: {
  icon: ReactNode;
  title: string;
  detail?: string;
  onClick: () => void;
}) {
  return (
    <button className="biz-shortcut" type="button" onClick={onClick} aria-label={title}>
      {icon}
      <span>
        <b>{title}</b>
        {detail && <small>{detail}</small>}
      </span>
      <ChevronRight size={15} />
    </button>
  );
}

// 重要写操作展示目标和实际范围，提交期间锁定关闭及重复点击。
interface EditorProps<T> {
  title: string;
  description?: ReactNode;
  children: ReactNode;
  submit?: string;
  secondary?: ReactNode;
  danger?: boolean;
  disabled?: boolean;
  onSave: (data: FormData) => Promise<T>;
  onClose: () => void;
  refresh?: string | string[];
  onSaved?: (result: T) => void;
  dirty?: boolean;
}

// 输入只存在表单内，出错时留在原页；放弃修改须显式确认。
export function Editor<T = unknown>({
  title,
  description,
  children,
  submit = "保存",
  secondary,
  danger,
  disabled,
  onSave,
  onClose,
  refresh,
  onSaved,
  dirty,
}: EditorProps<T>) {
  const id = useId();
  const task = useTask();
  const [edited, setEdited] = useState(false);
  const [discard, setDiscard] = useState(false);
  const modified = dirty ?? edited;
  useTabGuard(modified, task.busy);
  // 遮罩和键盘返回不会静默丢弃编辑。
  function cancel() {
    if (modified) setDiscard(true);
    else onClose();
  }
  return (
    <Drawer
      title={title}
      description={description}
      busy={task.busy}
      onClose={cancel}
      footer={
        discard ? (
          <>
            <span className="biz-push">放弃未保存的修改？</span>
            <Button
              onClick={
                // 继续当前表单的编辑。
                () => setDiscard(false)
              }
            >
              继续编辑
            </Button>
            <Button variant="danger" onClick={onClose}>
              放弃修改
            </Button>
          </>
        ) : (
          <>
            {secondary && (
              <fieldset className="biz-push" disabled={task.busy || task.uncertain}>
                {secondary}
              </fieldset>
            )}
            <Button onClick={cancel} disabled={task.busy}>
              取消
            </Button>
            <Button
              type="submit"
              form={id}
              variant={danger ? "danger" : "primary"}
              busy={task.busy}
              disabled={disabled || task.uncertain}
            >
              {danger ? <X /> : <Check />}
              {submit}
            </Button>
          </>
        )
      }
    >
      <form
        id={id}
        onChange={
          // 修改输入后取消遗留的放弃提示。
          () => {
            setEdited(true);
            setDiscard(false);
          }
        }
        onSubmit={
          // 隔离抽屉内的提交，避免冒泡触发外层表单。
          (event) => {
            event.preventDefault();
            event.stopPropagation();
            if (disabled || discard || task.uncertain) return;
            const data = new FormData(event.currentTarget);
            void task.run(
              // 仅读取本次表单快照。
              () => onSave(data),
              onSaved ?? onClose,
              refresh,
            );
          }
        }
      >
        <fieldset disabled={task.busy} className="id-stack">
          {children}
        </fieldset>
        {task.error != null && (
          <div className="biz-error">
            <ActionError error={task.error} />
          </div>
        )}
      </form>
    </Drawer>
  );
}

// 本地校验反馈与网关拒绝分别处理，异常不回显请求正文。
export function ActionError({ error }: { error: unknown }) {
  if (error instanceof InputError) return <Notice tone="warning">{error.message}</Notice>;
  return <Feedback error={error} write />;
}

// 明确区分提交前的表单错误和未知的网络结果。
export class InputError extends ApiError {
  // 400 表示数据尚未送入写入接口，可以修正以后重试。
  constructor(message: string) {
    super("business", message, 400);
  }
}

// 将启停状态与颜色同时呈现。
export function Enabled({ value }: { value: boolean }) {
  return <Badge tone={value ? "success" : "neutral"}>{value ? "已启用" : "已停用"}</Badge>;
}
