# 7. Pragmatic drag and drop

**Status:** accepted (2026-12-01), implemented for list reordering with drag-reorder (2026-12-02,
see [0017](0017-explicit-neighbour-moves.md)), for calendar cells with calendar-views (amended by
[0020](0020-calendar-views.md): moving a task to another day has no keyboard equivalent until
scheduling's date popover lands); nesting comes with its feature

**Context.** Drag and drop covers reorder, nesting (subtasks) and moving tasks between days in
the week and month views, and must feel instant (60 fps).

**Decision.** Use `@atlaskit/pragmatic-drag-and-drop` (with its hitbox package for
reorder-above/below/make-child zones), wrapped in Svelte 5 attachments (`{@attach}`), the
codebase's form, in `ui/src/lib/dnd.ts`. One mechanism serves the list, the tree and calendar
cells. Drag sources and drop targets carry typed data (`DragData`, `DropData`, and the resolved
`DropTarget` the monitor receives) that later uses extend: a make-child edge for nesting, a day
target for calendar cells. Each drag operation also has a keyboard equivalent.

**Consequences.** Small, framework-agnostic dependency built on native drag events. Drop
animations are ours (FLIP, see design.md).
