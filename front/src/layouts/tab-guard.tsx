import {
  type ChangeEvent,
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

// 标签页只接收未保存和正在提交两种信号，不保存表单内容。
export interface TabGuardState {
  dirty: boolean;
  busy: boolean;
}

// 逐实例登记，只有整页保护状态发生变化时才通知工作台。
export function createGuardRegistry(report: (state: TabGuardState) => void) {
  const entries = new Map<string, TabGuardState>();
  let previous: TabGuardState = { dirty: false, busy: false };
  // 同一来源只保留最新状态，空闲或卸载的来源立即移除。
  return (id: string, dirty: boolean, busy: boolean) => {
    if (dirty || busy) entries.set(id, { dirty, busy });
    else if (!entries.delete(id)) return;
    const next: TabGuardState = { dirty: false, busy: false };
    for (const state of entries.values()) {
      next.dirty ||= state.dirty;
      next.busy ||= state.busy;
    }
    if (previous.dirty === next.dirty && previous.busy === next.busy) return;
    previous = next;
    report(next);
  };
}

const GuardContext = createContext<ReturnType<typeof createGuardRegistry> | null>(null);

// 每个保留的标签页拥有独立的状态集合，包括通过 Portal 渲染的对话框。
interface ScopeProps {
  onChange: (state: TabGuardState) => void;
  children: ReactNode;
}

// 保持上下文引用稳定，外层回调更新时不要求子组件重新登记。
export function TabGuardScope({ onChange, children }: ScopeProps) {
  const notify = useRef(onChange);
  // 在下一次交互前更新工作台回调。
  useLayoutEffect(() => {
    notify.current = onChange;
  }, [onChange]);
  const [update] = useState(
    // 初始化当前标签页专用的登记函数。
    () =>
      createGuardRegistry(
        // 每次通知使用当前标签页最新的回调。
        (state) => notify.current(state),
      ),
  );
  return <GuardContext.Provider value={update}>{children}</GuardContext.Provider>;
}

// 仅在标签页内登记。更新和卸载分别处理，避免编辑转为提交时短暂解除保护。
export function useTabGuard(dirty: boolean, busy: boolean) {
  const update = useContext(GuardContext);
  const id = useId();
  // 同步登记本实例的状态，不影响同一标签中的其他表单。
  useLayoutEffect(() => {
    update?.(id, dirty, busy);
  }, [update, id, dirty, busy]);
  // 组件离开当前标签页时撤销登记。
  useLayoutEffect(() => {
    // 只释放本实例持有的保护。
    return () => update?.(id, false, false);
  }, [update, id]);
}

// 外置提交按钮必须指向本表单，避免触发保留在后台的同类编辑器。
export function useTabForm() {
  const id = useId();
  const [dirty, setDirty] = useState(false);
  useTabGuard(dirty, false);
  // 只记下拉选项的位置和初始为空的控件，密码、手机号、备注等原文始终留在控件内。
  const selected = useRef(new WeakMap<HTMLSelectElement, number>());
  const empty = useRef(new WeakSet<Element>());
  const ref = useCallback(
    // 弹层可能稍后才挂载，使用稳定的表单引用初始化一次。
    (form: HTMLFormElement | null) => {
      if (!form) return;
      for (const field of form.elements) {
        if (field instanceof HTMLSelectElement) selected.current.set(field, field.selectedIndex);
        else if (field instanceof HTMLInputElement && !field.defaultValue) empty.current.add(field);
      }
    },
    [],
  );
  // 仅检查有名称的编辑控件。受控的资源和动作输入会更新 defaultValue，需按初始空值比较。
  function changed(field: Element) {
    if (field instanceof HTMLSelectElement)
      return !!field.name && field.selectedIndex !== selected.current.get(field);
    if (
      !(field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement) ||
      !field.name ||
      field.readOnly
    )
      return false;
    if (field instanceof HTMLInputElement && field.type === "checkbox")
      return field.defaultChecked !== field.checked;
    return (
      field.validity.badInput ||
      field.value !== (empty.current.has(field) ? "" : field.defaultValue)
    );
  }
  // 每次输入重新判断当前全部控件，改回原值即解除提醒。
  function onChange(event: ChangeEvent<HTMLFormElement>) {
    setDirty(Array.from(event.currentTarget.elements).some(changed));
  }
  return { id, ref, onChange };
}
