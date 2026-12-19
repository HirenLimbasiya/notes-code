import type { Point } from "./use-drag";

// viewport: the element that scrolls. Inside it, the canvas content is
// scaled with transform: scale(zoom) and transform-origin: 0 0.
export function makeToCanvas(viewport: HTMLElement, getZoom: () => number) {
  return (e: { clientX: number; clientY: number }): Point => {
    const rect = viewport.getBoundingClientRect();
    const zoom = getZoom();
    return {
      x: (e.clientX - rect.left - viewport.clientLeft + viewport.scrollLeft) / zoom,
      y: (e.clientY - rect.top - viewport.clientTop + viewport.scrollTop) / zoom,
    };
  };
}
