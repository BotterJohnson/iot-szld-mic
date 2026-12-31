import type { Menu } from "./menus-api";

// 层级路径用于区分同名目录，断链或历史环仅展示，不允许挂接子项。
interface MenuRow extends Menu {
  depth: number;
  path: string;
  invalid: boolean;
}

// 保留服务端同级排序，以显式栈遍历根目录，避免异常层深导致调用栈溢出。
export function menuRows(items: Menu[], exclude?: string) {
  const children = new Map<string, Menu[]>();
  for (const item of items) {
    const key = item.parentId ?? "";
    const siblings = children.get(key) ?? [];
    siblings.push(item);
    children.set(key, siblings);
  }
  const rows: MenuRow[] = [];
  const seen = new Set<string>();
  const stack: MenuRow[] = [];
  // 逆序入栈后按服务端顺序取出，移动时剪掉自身整棵子树。
  function pushChildren(parentId: string, path: string, depth: number) {
    for (const item of children.get(parentId)?.reverse() ?? []) {
      if (item.id !== exclude)
        stack.push({
          ...item,
          depth,
          path: path ? `${path} / ${item.title}` : item.title,
          invalid: false,
        });
    }
  }
  pushChildren("", "", 0);
  while (stack.length) {
    const row = stack.pop();
    if (!row || seen.has(row.id)) continue;
    seen.add(row.id);
    rows.push(row);
    if (row.kind === "directory") pushChildren(row.id, row.path, row.depth + 1);
  }
  if (exclude === undefined) {
    for (const item of items) {
      if (!seen.has(item.id)) rows.push({ ...item, depth: 0, path: item.title, invalid: true });
    }
  }
  return rows;
}

// 上级只能是能沿完整目录链抵达根的目录。
export function parentOptions(items: Menu[], editingId?: string) {
  return menuRows(items, editingId).filter(
    // 页面不能有下级。
    (row) => row.kind === "directory" && !row.invalid,
  );
}
