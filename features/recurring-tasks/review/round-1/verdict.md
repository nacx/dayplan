# Round 1 verdict: FIX
The core is sound: all 24 ACs are met, test quality is strong, and every check except one is green. I checked the code behind each major finding and all of them hold. The UI offers a nest that the core always refuses (two reviewers found this independently). A generated occurrence can be stored past year 9999, and the database then fails to load. The acceptance helpers and the repeat-eligibility rule break the approved reuse decisions, and new font-size literals break a confirmed styling convention. A few cheap integrity and correctness fixes go into the same round. Nothing needs a human decision, and the design and spec stand.

Checks: one `make test-e2e` failure, the `reorder-perf.spec.ts:120 @perf` frame-budget spec. It also fails on main ca09ddf in 2 of 3 runs under the same load, and recurring-tasks.spec.ts passes 8/8. I'm not treating it as a fix item. To get DONE next round, checks.md must show `make test-e2e` green, or only this same @perf spec failing, with a rerun result and a main-baseline comparison recorded.

## Fix brief

### FX-1 (from ARCH-1, PRAC-1) The UI offers to nest a repeating task, which the core always rejects
- **Where:** `ui/src/lib/tree.ts:95` `mayNest`, `nestTarget` (~line 80), and its callers in `ui/src/lib/components/TaskList.svelte`: `indent` (~487) for Tab, and `nestable` (~357-363) for the drag make-child check through `dragDrop`/`dnd.ts:150`. The store's `#expected` "nest" and "move with parent" cases are at `ui/src/lib/stores/tasks.svelte.ts:~986-1000`.
- **Problem:** core `checkSeries` (`internal/core/series.go:306`) rejects making any task of an active series a subtask. `mayNest` still checks only the parent and whether the task has children. Tab on a top-level `↻` task predicts the nest. The core then answers FAILED_PRECONDITION, so the row snaps back and a rollback notice shows. Dragging onto a make-child target fails the same way. This breaks the "Prediction mirrors" convention, and implementation-notes Slice 5 already asked for this guard.
- **Expected outcome:**
  - `mayNest` (or an input it gets, like `hasChildren`) returns false when the source repeats, meaning `store.seriesOf(source)` is defined. Tab then nudges, the drag offers no make-child target, and nothing is sent.
  - Add the same guard to the store prediction for nest/move-with-parent, so no optimistic nest happens if another path reaches it.
  - Add `tree.test.ts` cases and one e2e or vitest case: Tab on a repeating row nudges and sends no NestTask.
  - Update the `mayNest` entry in abstractions.md (in the brain) so it also names `checkSeries`.

### FX-2 (from CONS-3, ARCH-2) The "may this task repeat" rule is written out in three or four places
- **Where:** `TaskList.svelte:458` and `CalendarGrid.svelte:259` (`!task || task.parentId || (isDone(task) && !store.seriesOf(task))`), `TaskRow.svelte:222` (`repeatable`: `depth === 0 && !done`), and the `setRecurrence` guard in the store's `#expected`.
- **Expected outcome:** one predicate (e.g. `TaskStore.mayRepeat(t)`) that mirrors the core SetRecurrence gate: not a subtask, and not done unless it is in an active series. Both views' `openRepeat` and `#expected` use it, and TaskRow's `repeatable` is derived from it or passed in. Optional, same pass: a `TaskStore.ruleOf(t)` that replaces the three `ruleFromProto(store.seriesOf(task)?.recurrence)` copies (`TaskList.svelte:809`, `DayCell.svelte:247`, `RepeatPopover.svelte:82`). Keep the select-then-open sequences separate per view.

### FX-3 (from SEC-1) A generated occurrence can land past year 9999 and break the next load
- **Where:**
  - `internal/core/series.go:212` (`generate` uses `ser.Next(t.Day, today)` and doesn't check the result)
  - `internal/domain/recurrence.go:96` (`Series.Next`)
  - `internal/domain/day.go:54` `String` (`%04d`): writes "10000-01-01"
  - `ParseDay` (`time.DateOnly`): rejects that value on load, so the planner can't start
- **Problem:** a task on 9999-12-31 is valid input. Make it daily, monthly or every-N, then complete or delete it, and the core persists day 10000-01-01. The next launch fails to load the database, and the API emits a Date outside its documented range of year 1 to 9999.
- **Expected outcome:**
  - The core never stores or emits a computed day after 9999-12-31.
  - Recommended behaviour: when the next cadence day would pass that limit, treat it as "no next occurrence". Complete or delete still succeeds, nothing is generated, and the series is left unchanged.
  - Add unit tests for daily, monthly and every-N-days at the end of 9999.

### FX-4 (from PRAC-2, PRAC-3) Two series-integrity holes in `internal/core/series.go` and `internal/domain/task.go`
- **`checkSeries` (series.go:319-336):** the `seriesAfter` loop checks that the open occurrence is live and top-level, but not that it still belongs to the series. Two-client sequence:
  1. Client A stops S, whose open occurrence is T.
  2. Client B calls SetRecurrence on T. S is inactive, so the core creates S2 and T.SeriesID becomes S2 (verified in `SetRecurrence`, lines 154-166).
  3. Client A undoes the stop.

  `keepOpen` then restores S with Open=T, and S can never generate again. **Expected outcome:** reject with ErrPrecondition when `open.SeriesID != id`, with a core unit test for this sequence.
- **`Task.Occurrence` (task.go:~181):** copies `t.SeriesID` for subtask copies as well. A former member that was nested while its series was stopped (the accepted case) keeps its SeriesID, and that ID then spreads to every newly minted subtask copy. **Expected outcome:** subtask copies (`parent != ""`) carry no SeriesID. Update the doc comment and add a domain test.

### FX-5 (from CONS-1) Generic acceptance helpers in the feature folder go against the approved design
- **Where:** `test/acceptance/recurring-tasks/helpers_test.go`: `wantCode` (:299), `dayKey` (:63), `wantLinks`/`linksOf` (:210-219), `get`/`all`/`children`/`nest`, `ids`/`sorted`. `wantCode` is byte-identical to the copies in the dependencies and subtasks packages.
- **Problem:** design.md's reuse row says "Extend `harness/helpers.go` … Feature folder keeps no generic helper".
- **Expected outcome:**
  - The generic helpers live in `test/acceptance/harness/helpers.go` (at least `WantCode`, `DayKey` and `WantLinks`, plus `Children` if used), and this feature uses them. Where the harness already has an equivalent (`Snapshot.Find`, `Nest`, `SameDay`), use it.
  - The feature folder keeps only feature-specific helpers (`repeatTask`, `wantSeries`, `next`, `noNext`, `occurrences`, `members`, `runRejections`, state comparison).
  - Migrating the older packages is not required this round. Behaviour must not change and every AC test must still pass. Edit the helpers only; leave the test bodies' assertions alone.

### FX-6 (from UI-1) New sub-13px font-size literals, although the convention says to add a token first
- **Where:**
  - `ui/src/lib/components/RepeatPopover.svelte`: lines 369 and 449 (11px), 380 (11.5px), 474 (13px, which is `--text-sm`)
  - `ui/src/lib/components/TaskRow.svelte`: the new `.cadence` rule (11.5px)
- **Expected outcome:**
  - Add a small-text token, e.g. `--text-xs`, in `ui/src/styles/tokens.css`. Use it, or `--text-sm` where the value is 13px, in all the font sizes this diff adds.
  - Migrating the existing literals in the other components is optional.
  - Use `--space-*` tokens for new spacing where an exact one exists.
  - Update the Styling line in conventions.md (brain) to name the token.

### FX-7 (from PRAC-4) A number field can show characters that the draft ignores
- **Where:** `RepeatPopover.svelte:298` and `:321` (the `oninput` handlers strip non-digits into `numbers.*`, but the input keeps its raw text when the cleaned value hasn't changed).
- **Expected outcome:**
  - The input always shows exactly the digits the draft uses. For example, typing "a" after "3" leaves "3" visible, not "3a".
  - Add a vitest or e2e assertion for this.

### FX-8 (from API-1, API-2, SPEC-3) Proto doc comments: no-op wording, and wrapping
- **Where:** `api/dayplan/v1/planner.proto`:
  - SetRecurrence RPC doc (~315)
  - Task.series_id doc (field 18)
  - DeleteTask doc (:182, 136 columns)
  - MoveTask doc (:170-171)
- **Expected outcome:**
  - The docs match the settled behaviour, which doesn't change: the response always carries the task, and carries the series unless it is a no-op. Task.series_id's "every response carries its series" gets the no-op SetRecurrence exception.
  - Reflow both paragraphs to about 100 columns, run `make gen`, and keep `make check` clean.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-2 | minor | harness `Link`/`SetPriority` duplicate per-package helpers | The harness copy is the right one. Migrating the dependencies and priority packages is a follow-up. |
| SPEC-1 | minor | Stale "postpone" line in docs/architecture.md:96 | Older than this feature, and left on purpose (slice 9 notes). Fix in a docs follow-up. |
| SPEC-2 | minor | −/+ steppers in the inline editor go beyond the spec text | Within the approved visual option A. Record in settled.md and keep them. |
| UI-2 | minor | Repeat glyph SVG duplicated in RepeatPopover and TaskRow | Low drift risk. Extract a `RepeatGlyph` later. |
| UX-1 | minor | Out-of-range number disables Set with no explanation | Polish. The steppers already clamp. Consider an inline range hint later. |
| UX-2 | minor | Vague stepper and number-field ARIA labels | Small a11y polish. Do it together with UX-1. |

## Rejected
| ID | Reason |
|---|---|
| UI-3 | The reviewer states there is no violation and no fix required. It is a request for a manual check only. |
| SPEC-3 (behaviour part) | An empty `series` on a no-op SetRecurrence is settled (#34, slice 4), and no failure mode is shown. The doc mismatch is handled in FX-8. |

## Re-review scope for next round
architecture (FX-1, FX-2), practices (FX-1, FX-4, FX-7), security (FX-3), consistency (FX-2, FX-5), ui (FX-6). api is optional: FX-8 changes comments only, and `make check` catches generated drift.

## Learnings candidates
- **Core rules and their UI mirrors.** When a design adds a core rule that rejects a structural change (nest, move, set), it lists every existing TS mirror of that gate (`mayNest`, `canDrop`, cascades) in the reuse analysis and in the "Prediction mirrors" compliance row. This applies even when the Go rule lands in a new function (`checkSeries` vs `checkParent`). The slice that adds the rule also guards every UI entry point, so the UI nudges instead of sending a request it knows will fail. (ARCH, PRAC)
- **Computed values stay inside the API's ranges.** Days the server derives (generation, carry, offsets) must stay within year 1..9999, because `Day.String`/`ParseDay` only round-trip 4-digit years. Proposed for learnings.md. (SEC)
- **Shared acceptance helpers.** `WantCode`, `DayKey` and `WantLinks` live in `test/acceptance/harness`. `wantCode` existed in 3 packages, and the old copies should be migrated. (CONS)
- **One home for eligibility rules.** A UI eligibility rule used by more than one view ("may this task repeat") gets one store-level predicate. (CONS, ARCH)
- **conventions.md updates:**
  - API/Protobuf "Breaking changes" is stale. Fields are now removed by reserving their number and name (buf.yaml FIELD_NO_DELETE_UNLESS_*_RESERVED), and they are deprecated while still in use.
  - Consider a lint check for proto `//` comments over 100 columns. (API)
- **abstractions.md:** add `RepeatPopover`, the TaskRow `repeat`/`onrepeat` props, and the store's `mayRepeat`/`seriesOf`. (UI)

Relevant paths:
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/review/round-1/
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks
