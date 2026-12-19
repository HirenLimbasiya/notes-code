# drag-and-drop

TypeScript and React code from the note [Building Drag-and-Drop From Scratch with Pointer Events](https://www.hirenlimbasiya.com/notes/drag-and-drop-from-scratch/?utm_source=github&utm_medium=repo).

These are snippets from the note, not a full app. There is no package.json or build setup here.

- `use-drag.tsx`: the `useDrag` hook, built on pointer events and `setPointerCapture`
- `to-canvas.ts`: `makeToCanvas`, which converts pointer positions to canvas coordinates, including scroll and zoom
- `canvas.css`: `touch-action: none` for the canvas
- `nesting.ts`: drop-target hit test, highlight, and moving a node into a container
- `snap.ts`: snap guides on both axes
- `resize.ts`: eight resize handles and group resize

## How to build

Copy the files into a React and TypeScript project. The other files import types from `./use-drag` and `./snap`, so keep the file names.
