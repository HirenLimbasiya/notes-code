export type Rect = { x: number; y: number; w: number; h: number };
export type Guide = { axis: "x" | "y"; at: number };

const SNAP_THRESHOLD = 5; // px

// Start, centre and end of a rect along one axis.
const lines = (r: Rect, axis: "x" | "y") =>
  axis === "x" ? [r.x, r.x + r.w / 2, r.x + r.w] : [r.y, r.y + r.h / 2, r.y + r.h];

export function snap(moving: Rect, others: Rect[], threshold = SNAP_THRESHOLD) {
  const rect = { ...moving };
  const guides: Guide[] = [];

  for (const axis of ["x", "y"] as const) {
    let best: { dist: number; shift: number; at: number } | null = null;
    for (const other of others) {
      for (const target of lines(other, axis)) {
        for (const line of lines(moving, axis)) {
          const dist = Math.abs(target - line);
          if (dist <= threshold && (!best || dist < best.dist)) {
            best = { dist, shift: target - line, at: target };
          }
        }
      }
    }
    if (best) {
      rect[axis] += best.shift;
      guides.push({ axis, at: best.at });
    }
  }
  return { rect, guides };
}
