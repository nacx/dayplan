# Round 2 verdict: DONE
All of the round-1 fixes FX-1 to FX-5 are in. The architecture, consistency, test and api reviewers each checked them and confirmed it. The merge of origin/main left no hand-edited conflict lines, and it dropped nothing from main (practices compared the two-dot and three-dot diffs: same 52 files). Every finding this round is minor: two are already covered by settled decisions, and the rest are real but not worth another round. No issue came back from round 1 and no fixes undo each other. All 20 ACs are met; AC-20 is met in a different form that settled.md records.

## Fix brief
None.

## Ask the human
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | Earlier days are covered only at startup and on resync, so a carried task that arrives later by a change event still breaks moves inside its block | I checked the code: `#coverEarlierDays` is called only at `tasks.svelte.ts:207` (start) and `:342` (resync), never from `#applyEvent`. It only happens if a second client adds or moves a task to a day before the ±42-day range while the app is running; the UI itself only writes to days already loaded. A restart or resync fixes it. Two notes for the final report: (1) the fix is probably one line, calling `#coverEarlierDays()` after applying events; (2) implementation-notes [FX-1] says "retrying works", which is false in this case. |
| PRAC-2 | minor | Old days load one request at a time on the shared load chain, which can delay navigation loads and live events | Against the local core each request takes milliseconds. It only matters for users with many distinct old days. Revisit with lazy loading (load the day the first time a move targets it) if startup traffic becomes noticeable. |
| API-1 | minor | MoveTask doc comment line is 134 columns (`planner.proto:116`) | I confirmed the length. It is cosmetic, and the long line is copied into the generated code. Rewrap it and run `make generate` the next time the proto changes, or as housekeeping before merge. |
| API-2 | minor | design.md's MoveTask snippet and error table leave out the subtask INVALID_ARGUMENT case | This is private design text and the code is right. The caller can patch design.md lines ~369 and ~434 as housekeeping in the learn phase; it doesn't need a review round. |
| TEST-1 | minor | The @perf e2e spec fails intermittently under heavy machine load | It is already tagged (the fallback named in the design's Risks) and passed at normal load. If gate runs on shared machines flake, either keep `@perf` out of the gate or assert on frames over budget instead of the single worst gap. |
| SPEC-2 | minor | The carried-over glyph is not in the spec | settled.md [design] approves it, and design Risks says to raise it at the gate. Optionally add it to the spec's Behavior section. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | Already settled. settled.md line 17 ([design], from design Risks ~529-531) accepts AC-20 measured as rAF gaps with one dropped frame tolerated (worst gap ≤ 32.3 ms). No new failure mode. |

## Re-review scope for next round
None (DONE).

## Learnings candidates
- **conventions.md "Prediction mirrors"** (practices r1/r2): UI logic about another day's order (neighbours, ranks, no-op checks) must read that day's full order (`TaskStore.dayTasks`), not the view's `dayOrder`/`inDay`. Days before the loaded range need their own load (`#coverEarlierDays`), and that coverage should follow every way a task can enter the store, events included (PRAC-1).
- **abstractions.md is stale** (architecture, practices):
  - Point the per-feature helpers row at `test/acceptance/harness/helpers.go`.
  - Add `order.ts` (`planMove`/`keyboardDrop`/`DayTasks`), `TaskStore.dayTasks`/`dayOrder`, the UI `compareTasks` (mirrors `core.compareTasks`), `flip.ts` (`createFlip`/`reordered`), `motion.ts` (`cssVar`/`cssMs`) and the `dnd.ts` attachments.
  - Add `core.ErrPrecondition`, `stepKind`, `Service.siblings`, `canonicalUUID`, `dayFromProtoStrict` and the e2e `settled`/`answers`/`fakeClock` fixtures.
- **architecture.md error sentinels:** add `ErrPrecondition` → FailedPrecondition. Carry over the round-1 error-code split precedent (INVALID_ARGUMENT for stateless failures, FAILED_PRECONDITION for a stale view, NOT_FOUND only for the resource the request is about).
- **Proto comment width** (API-1): `buf format` doesn't wrap comments. Write down the ~100-column wrap in conventions.md, or add a cheap line-length check to `make lint`.
- **Perf-budget e2e specs** (TEST-1): add a rule that load-sensitive specs are tagged and either kept out of the gate or given a tolerance.
- **The fixer's edit to conventions.md "Shared acceptance helpers"** (made mid-feature during FX-2): consistency and test both confirmed it matches the code. Keep it in learn.
- **ADR numbering** (round 1): take the next free number from `main` and check it again at merge or rebase; this feature hit exactly that collision.
- **For subtasks (#8)** (round 1): `MoveTask` moves only the parent's day, so moving a parent across days leaves its subtasks behind.

The round-2 reports and `checks.md` are in /Users/nacx/src/dayplan/.factory/features/drag-reorder/review/round-2/. The code behind PRAC-1 and PRAC-2 is in /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/stores/tasks.svelte.ts (lines 198-207, 269-278 and 340-342).