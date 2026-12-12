# Round 1 verdict: FIX

None of the reviewers raised a blocking finding, and every check passed except the two @perf e2e tests. settled.md already makes those a quiet-machine step for a human, so they don't count against the round. The only major finding (CONS-1, with PRAC-2) holds up: the list filters with `tree.matches` and the calendar with `Filter.matches`, so the two can drift apart. Since this round is needed anyway, I added a few small verified fixes to it: one UI bug that breaks a settled rule, two contract and doc mismatches, a missing test for the merge-era cells, and an e2e sleep that breaks a convention. Everything else is deferred.

## Fix brief

### FX-1 (from CONS-1, PRAC-2) Use one filter match predicate
- **Where:** `ui/src/lib/filter.svelte.ts:42` (`Filter.matches`), `ui/src/lib/tree.ts:63` (`matches(t, query)`) and `ui/src/lib/components/CalendarGrid.svelte:88` (`.filter(filter.matches)`). I checked these myself.
- **Problem:** the same lower-cased title/notes `includes` test exists twice. TaskList uses the `tree.ts` copy and the week/month cells use the `Filter` copy. A change to one would make the list and the calendar disagree about what matches.
- **Expected outcome:** one implementation. For example, `Filter.matches = (t) => matches(t, this.#query)` delegates to `tree.ts`, or CalendarGrid calls the `tree.ts` predicate directly and `Filter.matches` is removed if nothing else uses it. Existing tests stay green.

### FX-2 (from PRAC-1) Allow drag-reordering subtasks under a done parent
- **Where:** `ui/src/lib/components/TaskList.svelte:337-342` (`nestable`). It is used as `accepts` (line 735, which passes `task.parentId` for depth-1 rows) and in `dragDrop` (lines 185 and 324). That reaches `order.ts:290` (`if (!nestable(parent)) return null`) and the `canDrop` check in `dnd.ts:169`.
- **Problem:** settled.md [build] says the done-parent check applies only when a move changes the parent, so reordering under a done parent is allowed. The core and Alt+↑/↓ allow it. Drag doesn't: `nestable(c2)(P)` is false because `isDone(P)` is true, so the drop is refused and no indicator shows.
- **Expected outcome:** you can drag a subtask that is already a child of `parent` to reorder it among its siblings, even when the parent is done. Nesting a new task into a done parent stays refused. Add an `order.ts` `dragDrop` unit test (vitest) for a reorder under a done parent, plus a negative case for nesting into a done parent. If it costs little, put the rule in a pure helper in `lib/tree.ts` that both the drag path and the Tab path use (ARCH-1). This is optional.

### FX-3 (from API-2, API-1 doc half) Make the MoveTask/AddTask proto docs match the behaviour
- **Where:** `api/dayplan/v1/planner.proto`, around line 678 (`MoveTaskRequest.day`), plus the AddTask and MoveTask RPC docs.
- **Problem:** the `day` field doc still says "unset means the task's current day". `moveTarget` (`internal/core/planner.go:482-504`) actually returns the parent's day whenever the task ends up under a parent, and returns FAILED_PRECONDITION when a given day differs from it. The docs also don't say that AddTask and MoveTask with a `parent_task_id` leave a collapsed parent collapsed. Only NestTask expands it, so other clients have to call SetCollapsed themselves.
- **Expected outcome:**
  - The `day` doc reads roughly: "unset means the parent's day when the task ends up under a parent, else the task's current day; under a parent a different day is FAILED_PRECONDITION."
  - The AddTask and MoveTask docs say they don't change the parent's `collapsed`.
  - The generated code is regenerated, and `buf lint`, `buf format` and `buf breaking` stay clean.

### FX-4 (from API-3) Check AddTask's task_id conflict before the parent checks
- **Where:** `internal/core/planner.go:179-194`.
- **Problem:** `checkParent` and the day-versus-parent check run before the in-memory `s.tasks[id]` conflict check. Take a retried AddTask whose first attempt succeeded, where the parent was completed in between, or where the task now has subtasks. The retry gets FAILED_PRECONDITION instead of the documented ALREADY_EXISTS dedup signal.
- **Expected outcome:** under the lock, an existing `task_id` returns ErrConflict (ALREADY_EXISTS) before any parent check runs. Add a core unit test: add X under P, complete P, add X again under P, and expect ErrConflict.

### FX-5 (from TEST-1) Test subtasks in the week/month cells
- **Where:** `test/e2e/subtasks.spec.ts` or a calendar spec, alternatively a vitest case on `store.forDay`/`dayOrder`. This covers the behaviour of `CalendarGrid.svelte`.
- **Problem:** settled.md has merge decisions for the cells: they show top-level tasks only, and a parent moved to another day carries its subtasks. Nothing tests either. A subtask leaking into a cell, or the keyboard-move path (`planMove(..., () => [])`), breaking would pass the whole suite.
- **Expected outcome:** at least one test that seeds a parent with a subtask on a day and opens the week view.
  - It asserts that the cell lists only the parent.
  - It moves the parent to the next day with Alt+→ (or the cell's move path), then asserts that the subtask moved with it. Use `rpc` or the list for this, with a reload only at the end.

### FX-6 (from TEST-2) Use the fake clock instead of a wall-clock sleep
- **Where:** `test/e2e/subtasks.spec.ts:932` (`await page.waitForTimeout(1000)`).
- **Problem:** this breaks the conventions rule "drive time with `page.clock.runFor`/`fastForward`, never wall-clock sleeps".
- **Expected outcome:** the test advances past the grace period with `page.clock` and asserts the same things. Leave the older `complete.spec.ts` sleeps alone, since they are outside this diff.

### FX-7 (from UX-1, partly UX-2) Document the new keys
- **Where:** the `docs/design.md` "Keys" section (around lines 107-140) and the `TaskList.svelte` HINTS (around lines 63-65).
- **Problem:** the key reference doesn't mention Tab, Shift+Tab or `c`. Alt+↑/↓ now stops at the sibling edges for subtasks, and that isn't documented either. Shift+Tab doesn't appear in the UI anywhere.
- **Expected outcome:**
  - The Keys section lists Tab / Shift+Tab (nest / un-nest, which also work while typing in the new-task line and the title editor) and `c` (collapse or expand subtasks, list view).
  - It notes that Alt+↑/↓ keeps a subtask within its parent.
  - The `⇥` hint reads `⇥ / ⇧⇥` with the "nest" label, or there is a separate `⇧⇥` hint, as long as the hint row still fits at the minimum window width.
  - A short sentence on the subtask visuals (indent, hairline, count/chevron button) is welcome but optional.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| API-1 | minor | AddTask/MoveTask don't expand a collapsed parent (only NestTask does) | The UI meets the spec through `expandFor`. Moving the expand into the core changes response shapes and semantics and needs a decision of its own. FX-3 documents the current contract. Worth taking up when another API client appears. |
| ARCH-1 | minor | The "may nest" rule exists twice (tree.ts vs TaskList `nestable`) | The core stays the authority, so a mismatch shows up as a rollback. FX-2 offers it as an optional extraction. |
| ARCH-2 | minor | `childIndex` vs `childrenIn` in the store | Both are justified (live vs hypothetical views). At most a comment is needed. |
| CONS-2 | minor | `done`/`isDone` helper repeated | A trivial one-liner. Its order.ts copy predates this diff. |
| CONS-3 | minor | Repeated `{Task, Revision, Upserted}` construction in the handlers | The responses are different generated types, so a helper would save little. |
| UI-1 | minor | `.guide` hairline CSS duplicated in TaskRow and NewTaskLine | Cosmetic drift risk only. Worth a token when the check size next changes. |
| UX-2 | minor (rest) | Measuring the hint row width | Partly covered by FX-7. Nothing further needed. |
| UX-3 | minor | No screen-reader depth cue for subtasks | A real accessibility gap, but the app is a keyboard-first, single-user macOS app. Record it in the final report as a known limitation. |
| SPEC-1 | minor | Alt+↑/↓ at a subtask's sibling edge plays a nudge | Harmless, changes no state, and matches the Tab no-op language. Record it in settled.md as accepted. |
| SPEC-2 | minor | `⇥ nest`/`c subtasks` hints and `Task.completed_with_parent` aren't in the spec | Additive and needed for reopen semantics. Record it in settled.md. A one-line "informational, set by the core" note on the proto field would be enough. |

## Rejected
| ID | Reason |
|---|---|
| (checks) e2e @perf failures | settled.md [build] says the two @perf drag tests are a quiet-machine human step. main misses the same budget under the same load, and CI excludes @perf. |

## Re-review scope for next round
- **api:** FX-3 and FX-4.
- **practices:** FX-2 and FX-4.
- **test:** FX-2's vitest, FX-4's unit test, FX-5 and FX-6.
- **ux:** FX-7.
- **consistency:** always included; FX-1 also falls here.

## Learnings candidates
- **abstractions.md is stale after this feature.** These entries need adding or correcting:
  - The `Service.descendants` row should be replaced with `Service.children` / `put` / `remove` / the `subtasks` index (`internal/core/tree.go`), with the rule that every writer of `s.tasks` goes through `put`/`remove`. Add `Service.tree` / `checkTree` / `checkParent` as the one place for subtask cascades and invariants.
  - The `Service.siblings` row should be reworded to "live children of `parent` on `day`".
  - The TaskStore row should drop `descendants`/`carriedBy`/`#carry` and add `childrenOf`/`rows`/`nest`/`unnest`/`setCollapsed`.
  - Add the new `lib/tree.ts` entries (`rows`, `matches`, `progress`, `nestTarget`, `lineNestTarget`, `blockEnd`) and `lib/subtasks.ts` `cascade`. `cascade` is a prediction mirror of `Service.tree`, so the rule is to change both together.
  - The `Filter` row should point to the single `matches`, whichever survives FX-1.
  - Add `motion.ts` `shake`, the `--indent`/`--nudge` tokens, and the TaskRow props `depth`, `context`, `progress`, `accepts` and `nudging`. (from ARCH, CONS, UI)
- **architecture.md runtime model:** the "Moves" line should name ADR 0019, which covers `parent_task_id` with explicit presence and the carry done by `Service.tree` in `apply`. Add a "Subtasks (ADR 0019)" bullet: `checkTree` runs on every write, and `collapsed` is non-undoable view state kept through undo by `keepView`. (ARCH)
- **Convention:** a pure UI prediction mirror of a core rule says so in its header comment and is listed next to `rankBetween` in the catalogue. (CONS)
- **Convention (API):** every RPC that can re-parent a task (create, move, nest) has to document what it does to the parent's view state, or apply the same side effects. A side effect should not sit on only one of them. (API-1)
- **Convention (UI rule parity):** a UI gate that mirrors a core precondition should apply the same "changes the parent vs keeps it" distinction as the core. Test the keyboard and drag paths for the same rule together. (PRAC-1)
- **Checklist:** a feature that touches `forDay`/`dayOrder` or adds per-task structure must test the week/month cells too. Cells became a blind spot after the calendar-views merge. (TEST-1)
- **Checklist:** a new key or gesture updates the `docs/design.md` Keys section and the HINTS bar together. (UX-1)
- **Conventions hygiene:** `complete.spec.ts` still uses `waitForTimeout` despite the "never wall-clock sleeps" rule. Fix it or record it as an exception. (TEST-2)

Files: reviews and checks are in /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-1/. The worktree is /Users/nacx/src/git-worktrees/dayplan-subtasks (HEAD 50315dc).
