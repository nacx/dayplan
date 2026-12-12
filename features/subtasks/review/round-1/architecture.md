## Reviewer: architecture
## Scope checked
I reviewed the diff 9f42b7d..HEAD in /Users/nacx/src/git-worktrees/dayplan-subtasks against the brain (architecture, abstractions, conventions), ADRs 0013, 0017, 0019 and 0020, and the feature's design.md, settled.md and implementation-notes.md. I read the core (`tree.go`, the `planner.go`, `core.go`, `links.go` and `undo.go` diffs), the domain, the sqlite store, the connectapi adapter, the UI lib modules (`tree.ts`, `subtasks.ts`, `order.ts`, `dnd.ts`, `flip.ts`, `motion.ts`, `actions.ts`), the store helpers, TaskList, CalendarGrid, CommandBar and the harness helpers. I used git diff, grep and file reads, and ran no build commands. The lint, test, build and bench results come from checks.md, where depguard is green.

## Findings
### ARCH-1 [minor] The UI's "may nest" rule is written twice
- Where: `ui/src/lib/components/TaskList.svelte:337-342` (`nestable`) and `ui/src/lib/tree.ts:78-115` (`nestTarget` / `parentAbove`)
- Rule: Placement. Design "Components & placement" puts the nest rules (`nestTarget`) in the pure `lib/tree.ts` projection. abstractions.md says to reuse or extend before writing logic again.
- Evidence: Two places decide whether a task may become a subtask of another (the parent is not done, and the source has no subtasks, hidden ones included):
  - Tab uses `tree.ts` (`parentAbove` checks `Phase.DONE`; the caller passes `hasChildren`).
  - Drag uses its own closure inside the component: `!!p && parent !== source && !isDone(p) && store.childrenOf(source).length === 0`.
  The two copies already differ in form. Only e2e covers the drag copy (`dnd.test.ts` tests `inChildZone` only), so a later rule change, for example scheduling adding a rule, could reach one path and not the other. The core stays the authority, so a mismatch would show up as a rollback, not as corrupt data.
- Fix: Export a pure `canNest(source, parent, get, childrenOf)` from `lib/tree.ts`. Use it in `nestTarget`/`lineNestTarget` and in TaskList's `accepts`/`dragDrop`, and unit-test it in `tree.test.ts`.

### ARCH-2 [minor] The store has two ways to list a parent's subtasks
- Where: `ui/src/lib/stores/tasks.svelte.ts:1127-1143` (`childIndex` and `childrenIn`)
- Rule: Abstraction decisions. One children lookup per layer, like the core's `children`, which reads the `subtasks` index.
- Evidence: `#children = $derived(childIndex(this.tasks))` backs `childrenOf`. `childrenIn(view, id)` is a second scan with the same ordering, used for `#expected` on hypothetical views (implementation-notes slice 7). Each is justified alone, but having both invites them to drift, for example in ordering or a future done filter.
- Fix: Optional. Have `childrenIn` call `childIndex(view).get(id) ?? []`, or keep both and add one comment saying `childrenIn` exists only for hypothetical views. No change is needed for correctness.

No blocking or major findings. I verified:
- **Dependency rules:** domain imports nothing new. Core does not import the adapter, store or api. The adapter talks only to `core.Planner`. UI components reach the backend only through the store. `tree.ts` and `subtasks.ts` import only generated types and lib helpers.
- **Single write path:** `tree` and `checkTree` run inside `apply`. `SetCollapsed` uses `apply(record=false)`. `put`/`remove` are now the only writers of `s.tasks`, which keeps the index consistent.
- **Cascades in the core:** `Service.tree` is the only cascade. Main's `Service.descendants` and its carry loop in `MoveTask`, and the TypeScript carry (`descendants`, `carriedBy`, `#carry`), were removed in favour of it, as ADR 0019 intends.
- **Interfaces:** the new seams are command structs and `Result.Change` (a plain `ChangeEvent` of `domain.Task`s), with no speculative interfaces.
- **ADRs:** 0013 and 0017 carry amendment lines naming 0019. 0019's rules match `tree.go` and `checkTree`. ADR 0020's "every descendant is carried" still holds at one level.
- **Deviations:** all are recorded in implementation-notes.md and settled.md and are sound:
  - the subtask index replaces the design's "children = siblings wrapper";
  - `Result.Relations` is kept beside `Change`;
  - `upserted` can be a superset of the changed tasks;
  - a reorder under a done parent is allowed;
  - calendar cells show top-level tasks only.
- **Contracts:** the code matches design.md: `checkParent`, `moveTarget` with explicit-presence `Parent *domain.ID` mapped by `optionalID`, `keepView` on undo and redo, the union merge in `history.push` via `overlay`, and migration 0003 with STRICT-safe defaults.

## Learnings candidates
- The `/Users/nacx/src/dayplan/.factory/abstractions.md` row for `Service.descendants` is stale: the method is gone. Replace it with `Service.children` / `put` / `remove` / the `subtasks` index (`internal/core/tree.go`), adding "any writer of `s.tasks` must go through `put`/`remove`", plus `Service.tree` / `checkTree` / `checkParent` as the one place for subtask cascades and invariants.
- The same file's `TaskStore` row still lists `descendants` / `carriedBy` / `#carry` for the move carry. They were removed: the carry is now predicted by `subtasks.cascade` through `#expected`. Also add `childrenOf` / `rows` / `nest` / `unnest` / `setCollapsed`, and `lib/tree.ts` (`rows`, `progress`, `nestTarget`, `lineNestTarget`, `blockEnd`, `matches`) and `lib/subtasks.ts` (`cascade`).
- The same file's `Service.siblings` row says "Live top-level tasks of (day, parent)". It returns the live children of `parent` on `day` (top-level only when `parent` is ""), so it should be reworded.
- `/Users/nacx/src/dayplan/.factory/architecture.md`'s runtime-model "Moves" line should name ADR 0019 (`parent_task_id` with explicit presence; the carry is done by `Service.tree` in `apply`). Add a "Subtasks (ADR 0019)" runtime bullet beside the links one: `checkTree` on every write, and `collapsed` as non-undoable view state kept by undo through `keepView`.
- `motion.ts` `shake(el)` is the shared nudge, used by TaskRow, CommandBar and NewTaskLine, and belongs in the catalogue next to `cssMs`/`cssVar`.
