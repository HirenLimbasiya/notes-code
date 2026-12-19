import type { Rect } from "./snap";

type Dir = { x: -1 | 0 | 1; y: -1 | 0 | 1 };

export const HANDLES: { name: string; cursor: string; dir: Dir }[] = [
  { name: "nw", cursor: "nwse-resize", dir: { x: -1, y: -1 } },
  { name: "n",  cursor: "ns-resize",   dir: { x:  0, y: -1 } },
  { name: "ne", cursor: "nesw-resize", dir: { x:  1, y: -1 } },
  { name: "e",  cursor: "ew-resize",   dir: { x:  1, y:  0 } },
  { name: "se", cursor: "nwse-resize", dir: { x:  1, y:  1 } },
  { name: "s",  cursor: "ns-resize",   dir: { x:  0, y:  1 } },
  { name: "sw", cursor: "nesw-resize", dir: { x: -1, y:  1 } },
  { name: "w",  cursor: "ew-resize",   dir: { x: -1, y:  0 } },
];

const MIN_SIZE = 16; // example value

// dx, dy: pointer movement since the resize started, in canvas units.
export function resize(start: Rect, dir: Dir, dx: number, dy: number): Rect {
  const w = Math.max(MIN_SIZE, start.w + dx * dir.x);
  const h = Math.max(MIN_SIZE, start.h + dy * dir.y);
  return {
    // Left and top handles keep the opposite edge where it was.
    x: dir.x === -1 ? start.x + start.w - w : start.x,
    y: dir.y === -1 ? start.y + start.h - h : start.y,
    w,
    h,
  };
}

// Multi-select: the same delta applied to each element's starting rect.
export function resizeGroup(start: Map<string, Rect>, dir: Dir, dx: number, dy: number) {
  const out = new Map<string, Rect>();
  for (const [id, rect] of start) out.set(id, resize(rect, dir, dx, dy));
  return out;
}
