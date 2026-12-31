// 用未变换的标签中心计算最终插入索引，避免邻居动画造成落点抖动。
export function dropIndex(centers: readonly number[], from: number, first: number, x: number) {
  let to = from;
  while (to > first && x < (centers[to - 1] ?? -Infinity)) to--;
  while (to < centers.length - 1 && x > (centers[to + 1] ?? Infinity)) to++;
  return to;
}

// 以未变换的标签边缘限位，防止浮动项扩大滚动区域并导致持续空滚。
export function dragOffset(delta: number, start: number, min: number, end: number, width: number) {
  return Math.max(min - start, Math.min(delta, end - start - width));
}

// 单次手势只改变合成层位移，释放后才通知工作区调整页面顺序。
export function startDrag(
  button: HTMLButtonElement,
  event: PointerEvent,
  from: number,
  first: number,
  drop: (to: number) => void,
) {
  const list = button.parentElement?.parentElement;
  if (!list || event.button !== 0 || !event.isPrimary) return;
  const cells = Array.from(list.querySelectorAll<HTMLElement>(".tab-cell"));
  const row = cells[from];
  if (!row) return;
  const touch = event.pointerType === "touch";
  const id = event.pointerId;
  const origin = event.clientX;
  const scroll = list.scrollLeft;
  const bounds = list.getBoundingClientRect();
  const width = row.offsetWidth;
  const start = row.offsetLeft;
  const min = cells[first]?.offsetLeft ?? 0;
  const last = cells.at(-1) ?? row;
  const end = last.offsetLeft + last.offsetWidth;
  const maxScroll = Math.max(0, list.scrollWidth - list.clientWidth);
  const centers = cells.map(
    // 屏幕指针坐标需转换到列表的内容坐标系。
    (cell) => cell.offsetLeft + cell.offsetWidth / 2,
  );
  let current = origin;
  let to = from;
  let frame = 0;
  let moved = false;
  let sort = !touch && from >= first;
  const controller = new AbortController();
  const options = { signal: controller.signal };
  const timer = window.setTimeout(
    // 触摸后立即滑动执行横向浏览，原地长按后才准备排序。
    () => {
      if (!moved && from >= first) sort = true;
    },
    300,
  );
  button.setPointerCapture(id);

  // 每帧最多更新一次位移，指针进入边缘时按距离连续滚动。
  function paint() {
    frame = 0;
    if (!list || !row) return;
    if (!sort) {
      list.scrollLeft = scroll + origin - current;
      return;
    }
    const left = Math.max(0, current - bounds.left);
    const right = Math.max(0, bounds.right - current);
    const speed = Math.max(0, 32 - right) - Math.max(0, 32 - left);
    const before = list.scrollLeft;
    if (speed) list.scrollLeft = Math.min(maxScroll, before + speed * 0.38);
    const delta = current - origin + list.scrollLeft - scroll;
    const dest = dropIndex(centers, from, first, (centers[from] ?? 0) + delta);
    row.style.transform = `translate3d(${dragOffset(delta, start, min, end, width)}px,0,0)`;
    if (dest !== to) {
      to = dest;
      for (const [i, cell] of cells.entries()) {
        if (i === from) continue;
        const shift = i >= to && i < from ? width : i <= to && i > from ? -width : 0;
        cell.style.transform = shift ? `translateX(${shift}px)` : "";
      }
    }
    if (before !== list.scrollLeft) frame = requestAnimationFrame(paint);
  }
  // 抑制拖动结束后浏览器补发的一次鼠标点击，不影响键盘激活。
  function preventClick(click: MouseEvent) {
    if (click.detail) {
      click.preventDefault();
      click.stopImmediatePropagation();
    }
  }
  // 中断和正常结束统一释放捕获、样式和监听。
  function stop() {
    if (controller.signal.aborted) return;
    controller.abort();
    window.clearTimeout(timer);
    cancelAnimationFrame(frame);
    if (button.hasPointerCapture(id)) button.releasePointerCapture(id);
    if (!moved) return;
    button.addEventListener("click", preventClick, { capture: true, once: true });
    window.setTimeout(
      // 浏览器没有生成点击时也不能拦住用户下一次正常操作。
      () => button.removeEventListener("click", preventClick, true),
      0,
    );
    if (sort) {
      for (const cell of cells) cell.style.removeProperty("transform");
      list?.removeAttribute("data-dragging");
      row?.removeAttribute("data-lifted");
    }
  }
  // 轻微手抖按普通点击处理，不启动排序。
  function move(e: PointerEvent) {
    if (e.pointerId !== id || !list || !row) return;
    current = e.clientX;
    if (!moved) {
      if (Math.abs(current - origin) < 5) return;
      moved = true;
      if (sort) {
        list.dataset.dragging = "";
        row.dataset.lifted = "";
      }
    }
    if (!frame) frame = requestAnimationFrame(paint);
  }
  // 最后一帧即使未绘制也按松手位置结算。
  function finish(e: PointerEvent) {
    if (e.pointerId !== id) return;
    if (moved) {
      current = e.clientX;
      cancelAnimationFrame(frame);
      paint();
    }
    stop();
    if (sort && to !== from) drop(to);
  }
  button.addEventListener("pointermove", move, options);
  button.addEventListener("pointerup", finish, options);
  button.addEventListener("pointercancel", stop, options);
  button.addEventListener("lostpointercapture", stop, options);
  window.addEventListener("blur", stop, options);
  window.addEventListener(
    "keydown",
    // 允许键盘取消当前手势。
    (e) => {
      if (e.key === "Escape") stop();
    },
    options,
  );
  return stop;
}
