import type { Point } from "./use-drag";

export type Node = {
  id: string;
  parentId: string | null; // null: placed directly on the canvas
  x: number; // relative to the parent
  y: number;
  w: number;
  h: number;
};

// Containers are marked <div data-container data-id="...">.
export function findDropTarget(e: PointerEvent, dragged: HTMLElement): HTMLElement | null {
  for (const el of document.elementsFromPoint(e.clientX, e.clientY)) {
    if (!(el instanceof HTMLElement) || !el.hasAttribute("data-container")) continue;
    if (dragged.contains(el)) continue; // the dragged element itself, or its children
    return el;
  }
  return null;
}

let highlighted: HTMLElement | null = null;

export function highlightTarget(target: HTMLElement | null) {
  if (target === highlighted) return;
  highlighted?.removeAttribute("data-drop-target");
  target?.setAttribute("data-drop-target", "");
  highlighted = target;
}

// Absolute canvas position of a node: its x/y plus every parent's.
export function absolute(id: string | null, nodes: Map<string, Node>): Point {
  let x = 0;
  let y = 0;
  let n = id ? nodes.get(id) : undefined;
  while (n) {
    x += n.x;
    y += n.y;
    n = n.parentId ? nodes.get(n.parentId) : undefined;
  }
  return { x, y };
}

// Move a node under a new parent without moving it on screen.
export function reparent(node: Node, newParentId: string | null, nodes: Map<string, Node>): Node {
  const from = absolute(node.parentId, nodes);
  const to = absolute(newParentId, nodes);
  return {
    ...node,
    parentId: newParentId,
    x: node.x + from.x - to.x,
    y: node.y + from.y - to.y,
  };
}
