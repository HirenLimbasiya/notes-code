import { useEffect, useRef, type RefObject } from "react";

export type Point = { x: number; y: number };

export function useDrag(
  ref: RefObject<HTMLElement | null>,
  toCanvas: (e: PointerEvent) => Point,
  onDrop: (delta: Point) => void,
) {
  // Drag state lives in a ref: changing it never re-renders anything.
  const drag = useRef<{ pointerId: number; start: Point } | null>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    const delta = (e: PointerEvent, start: Point): Point => {
      const p = toCanvas(e);
      return { x: p.x - start.x, y: p.y - start.y };
    };

    const onDown = (e: PointerEvent) => {
      if (e.button !== 0) return; // primary button, or a touch or pen contact
      e.stopPropagation(); // don't also drag the containers around this element
      drag.current = { pointerId: e.pointerId, start: toCanvas(e) };
      el.setPointerCapture(e.pointerId);
    };

    const onMove = (e: PointerEvent) => {
      const d = drag.current;
      if (!d || e.pointerId !== d.pointerId) return;
      const { x, y } = delta(e, d.start);
      el.style.transform = `translate(${x}px, ${y}px)`;
    };

    const finish = (e: PointerEvent, commit: boolean) => {
      const d = drag.current;
      if (!d || e.pointerId !== d.pointerId) return;
      drag.current = null;
      el.style.transform = "";
      if (commit) onDrop(delta(e, d.start));
    };
    const onUp = (e: PointerEvent) => finish(e, true);
    const onCancel = (e: PointerEvent) => finish(e, false);

    el.addEventListener("pointerdown", onDown);
    el.addEventListener("pointermove", onMove);
    el.addEventListener("pointerup", onUp);
    el.addEventListener("pointercancel", onCancel);
    return () => {
      el.removeEventListener("pointerdown", onDown);
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerup", onUp);
      el.removeEventListener("pointercancel", onCancel);
    };
  }, [ref, toCanvas, onDrop]);
}
