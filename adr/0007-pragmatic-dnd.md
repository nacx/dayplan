# 7. Pragmatic drag and drop

**Status:** accepted (2026-12-01), to be implemented with the ordering feature

**Context.** Drag and drop covers reorder, nesting (subtasks) and moving tasks between days in
the week and month views, and must feel instant (60 fps).

**Decision.** Use `@atlaskit/pragmatic-drag-and-drop` (with its hitbox package for
reorder-above/below/make-child zones), wrapped in Svelte actions. One mechanism serves the
list, the tree and calendar cells. Each drag operation also has a keyboard equivalent.

**Consequences.** Small, framework-agnostic dependency built on native drag events. Drop
animations are ours (FLIP, see design.md).
