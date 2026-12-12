## Reviewer: consistency & duplication
## Scope checked
Read the brain's conventions and abstractions, settled.md and the diff. For each non-trivial unit the diff adds I searched the codebase for a near-copy. That covered the Go core changes (descendants, overlay), the UI libs (day, dnd, flip, order, prefs, actions, grace), TaskList against CalendarGrid and DayCell, and the e2e and acceptance helpers. Commands were git diff, grep and file reads. I did not run the test suites.

## Findings
### CONS-1 [major] CalendarGrid.svelte is a near-copy of TaskList.svelte's keyboard, drag-drop and FLIP logic
- Where: `ui/src/lib/components/CalendarGrid.svelte:146-150` and `:264-273` (run/session and moveSelected), `:275-342` (FLIP scaffolding and dropTask), `:375-507` (lineKeydown, MODIFIERS, keydown); compare `ui/src/lib/components/TaskList.svelte:105-120`, `:226-255`, `:200-222`, `:324-420`.
- Rule: review method step 3 (two or more near-copies and the design didn't extract). Convention "Reorders and focus" says reorder motion is `flip.ts`. The Alt+arrow session logic is documented only as a TaskList behaviour. The diff already extracted `rowActions` (`actions.ts`) for the row intents, but only that part.
- Evidence: the following are copied nearly verbatim between the two components.
  - the `run: {id, session}` field with the same doc comment;
  - the `$effect` that clears `run` when the selection changes;
  - `moveSelected`, which differs only in its row and day sources;
  - `const MODIFIERS = new Set(["Alt","Shift","Meta","Control"])`;
  - the `keydown` preamble (`moveKey`, run reset, `isTextField`, Cmd+Backspace, the Alt+arrow branch, the modifier guard);
  - the `switch` arms for j/k, n, /, Enter, x, s, p, P, Space and Escape, where the arms differ in their guards but call the same `actions.*`;
  - `lineKeydown` (blur, then select);
  - the FLIP scaffolding (`sliding`, `landed`, the pre-effect plus play effect, `void tick().then(() => (landed = null))`);
  - the `dropTask` tail: build `Drop` from the edge, then `landed = source.id; store.move(...)`.
  A change to row keys (for example a new key) must now be made in two 120-line handlers, and the two can drift apart.
- Fix: extract the shared parts and keep layout-specific code in each component.
  - Put a `rowKeys` helper next to `actions.ts` (or `ui/src/lib/rowkeys.ts`). It takes `{ selected: () => Task | undefined, actions, remove, ... }` and handles the shared key table plus the Alt+arrow `run`/session.
  - Put a `useReorderSlide(...)` helper, or a class in `flip.ts`, that owns `sliding`/`landed`/effects. Both components can then use it with `reordered` or `relocated`.
  - Put `dropFromEdge(rows, target)` in `order.ts`, since `Drop` lives there.
  Add the extracted names to abstractions.md in the learn phase.

### CONS-2 [major] `moveTo` and `sameDay` duplicate drag-reorder's acceptance helpers instead of living in the harness
- Where: `test/acceptance/calendar-views/move_test.go:28-50` (`moveTo`, `clientA`/`clientB`) and `:76-79` (`sameDay`).
- Rule: conventions.md, Testing, "Shared acceptance helpers": a generic helper goes at the end of `harness/helpers.go`, and feature folders keep only feature-specific helpers. Both `moveReq.call` and `move` already exist in `test/acceptance/drag-reorder/helpers_test.go:46-75`, and `sameDay` is copied there verbatim at `:93-96`.
- Evidence: `moveTo` builds the same `MoveTaskRequest` as `moveReq.call`. It is the second copy of the move helper and the second of `sameDay`. The `clientA`/`clientB` constants are also copied.
- Fix: move `Move(t, c, client, id, day, after, before)` and `SameDay` into `harness/helpers.go` (appended at the end), and migrate drag-reorder and calendar-views to them.

### CONS-3 [minor] Stale scaffolding left in the e2e helpers
- Where: `test/e2e/calendar.ts:153-156` (`slice()`), `test/e2e/calendar-views.spec.ts:20-21`, 39 call sites such as `test/e2e/calendar-drag.spec.ts:93`.
- Rule: the principle of no dead scaffolding. The header comment says "Tests are `test.fixme` until the slice named in their annotation builds them", but no `test.fixme` remains.
- Evidence: `slice(n)` only adds a "built in slice n" annotation to tests that are now plain `test`. The comment in `calendar.ts:17-30` also still speaks of "the slices implement it".
- Fix: drop `slice()` and its annotations, and reword the two comments to describe the final contract.

### CONS-4 [minor] `inflight` in calendar.ts is a fourth RPC-counting helper
- Where: `test/e2e/calendar.ts:138-150`.
- Rule: conventions "E2E practice" ("move into fixtures.ts when a second spec needs them"). `answers(page, rpc)` is in `fixtures.ts:71`, and `requests` is in `links.spec.ts:46`.
- Evidence: `inflight` counts requests minus finished ones. That is semantically distinct, so it is not a blocking duplicate. But `requests` (links.spec) and `inflight` now share the same URL-matching skeleton.
- Fix: if a third consumer appears, put these in `fixtures.ts`. Confirm they are really different before merging.

### CONS-5 [minor] Duplicated "descendants not on `day`" filter in tasks.svelte.ts
- Where: `ui/src/lib/stores/tasks.svelte.ts:764` (`#carry`) and `:844` (`carriedBy`).
- Evidence: both compute `descendants(view, id).filter(d => dayKey(d.day) !== dayKey(day))`.
- Fix: have `#carry` call `carriedBy`, or share a small helper.

## Learnings candidates
- Document the new prediction mirror `descendants`/`#carry`/`carriedBy` (`tasks.svelte.ts`) as the twin of core `Service.descendants` (`planner.go:794`) in the "Prediction mirrors" convention. Link it to ADR 0020's "subtasks move with the parent", with a cross-checked test. Also note that `history.push` and `UndoMirror` now merge by union of before/after maps.
- Add to abstractions.md: `rowActions`/`RowActions` (`actions.ts`), `Grace`, `Reveal`, `View` (`view.svelte.ts`), `planCellDrop`/`planAppend`, `canDrop`/`dayDropTarget`, `relocated`, `loadPrefChoice`/`savePrefChoice`, the day-grid helpers in `day.ts` (`startOfWeek`, `monthGrid`, `weekDays`, `isoWeek`, ...), `windowfit.ts`, `dragfix.ts` and the `CalendarGrid`/`DayCell`/`NewTaskLine`/`ViewTabs`/`CommandBar` components. The catalogue still lists `TaskList` as the single day listbox.
- The convention "Test clock doubles duplicated per package" is not touched by this diff.
