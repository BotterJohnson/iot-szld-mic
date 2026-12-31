import type { Menu, Permission } from "./menus-api";
import { Badge } from "./ui";

// 选择和复核共用完整列表，只有编辑模式才接收切换回调。
interface ChoiceProps {
  items: readonly (Menu | Permission)[];
  before: ReadonlySet<string>;
  selected: ReadonlySet<string>;
  review: boolean;
  keyword: string;
  onToggle?: (id: string) => void;
}

// 搜索仅影响当前显示。复核时列出所有已改项，便于检查筛选范围之外的变更。
export function AccessChoices({ items, before, selected, review, keyword, onToggle }: ChoiceProps) {
  const search = keyword.trim().toLowerCase();
  const rows = [];
  for (const item of items) {
    const { id, code, enabled } = item;
    const name = "title" in item ? item.title : item.name;
    const checked = selected.has(id);
    const changed = before.has(id) !== checked;
    if (review ? !changed : ![name, code, id].join(" ").toLowerCase().includes(search)) continue;
    rows.push(
      <label
        key={id}
        className="id-choice rounded-lg px-3 py-2.5 transition-colors hover:bg-muted has-[:focus-visible]:ring-2 has-[:checked]:bg-[var(--accent)]"
      >
        <input
          type="checkbox"
          checked={checked}
          disabled={!onToggle}
          onChange={
            // 始终按服务端编号切换，同名动作不会互相影响。
            () => onToggle?.(id)
          }
        />
        <span className="min-w-0 flex-1">
          <span className="id-row">
            <span className="font-medium">{name}</span>
            {"kind" in item && (
              <span className="id-muted">{item.kind === "directory" ? "目录" : "页面"}</span>
            )}
            {!enabled && <Badge tone="warning">已停用</Badge>}
          </span>
          <span className="id-muted id-code">{code}</span>
        </span>
        {changed && (
          <Badge tone={checked ? "success" : "danger"}>{checked ? "新增" : "移除"}</Badge>
        )}
      </label>,
    );
  }
  return rows.length ? (
    <div className="grid gap-1">{rows}</div>
  ) : (
    <p className="id-muted py-6 text-center" role="status">
      {search ? "没有匹配的选项" : "暂无可选项"}
    </p>
  );
}
