## Reviewer: consistency & duplication
## Scope checked
I listed the units the diff adds in Go (core series, domain recurrence, connectapi convert, sqlite store, acceptance harness and helpers) and in the UI (recurrence.ts, RepeatPopover, TaskList and CalendarGrid popover wiring, TaskRow). I grepped the codebase for near-copies and read the brain's conventions, "Do NOT imitate" table, the design's reuse analysis and settled.md. I did not run tests. The Go core, domain, store and adapter code follows existing patterns:
- `scanSeries` mirrors `scanTask`.
- `seriesChange` and `generate` reuse `step`, `links.live`, `lastRank` and `children`.
- `Day.DaysUntil` was extracted and reused in `links.go`.
- No legacy pattern from the "Do NOT imitate" table was imitated.

## Findings
### CONS-1 [major] Generic acceptance helpers re-copied into the feature folder despite the design's "no generic helper" decision
- Where: `test/acceptance/recurring-tasks/helpers_test.go:63` (`dayKey`), `:299` (`wantCode`), `:287` (`nest`), and `wantDay`, `get`, `all`, `children`, `ids`, `sorted`, `wantLinks`/`linksOf`.
- Rule: design.md "Reuse analysis", acceptance helpers row (design.md:672): "Extend `harness/helpers.go` … Feature folder keeps no generic helper". Also the learned convention that acceptance helpers live in the harness.
- Evidence:
  - `wantCode` is byte-identical in `test/acceptance/dependencies/helpers_test.go:193`, `test/acceptance/subtasks/helpers_test.go:188` and here, so there are 3 copies.
  - `dayKey` is duplicated in `test/acceptance/subtasks/helpers_test.go:112`.
  - `wantLinks` and `linksOf` duplicate `test/acceptance/dependencies/helpers_test.go:136,149`. `get`, `all`, `children` and `nest` duplicate `test/acceptance/subtasks/helpers_test.go:44-60,221`.
  - The harness already has `SameDay`, `Nest`, `Unnest`, `Snapshot.Find` and `Snapshot.Task`-style lookups.
- Fix: move `WantCode`, `DayKey` and `WantLinks` (plus `Children` if it is wanted) into `harness/helpers.go`. Use them from this feature. The older packages can migrate in a follow-up. Keep only feature-specific helpers here (`repeatTask`, `wantSeries`, `next`, `noNext`, `runRejections`).

### CONS-2 [minor] harness.Link and harness.SetPriority duplicate existing per-package helpers
- Where: `test/acceptance/harness/helpers.go:444` (`Link`), `:456` (`SetPriority`).
- Rule: no near-copies (duplication).
- Evidence: `dependencies.link` (`test/acceptance/dependencies/helpers_test.go:65`) and `priority.setPriority` (`test/acceptance/priority/helpers_test.go:51`) have the same signature and behaviour. The design's reuse row said to "reuse `Link`" as if it already existed in the harness. It did not, so these were added as new copies.
- Fix: this addition is the right extraction. Switch `dependencies` and `priority` to the harness versions, in this change or a follow-up, so each helper has one copy.

### CONS-3 [major] The repeat-popover open and eligibility logic is copied between TaskList and CalendarGrid
- Where: `ui/src/lib/components/TaskList.svelte` (`openRepeat`, `repeating`, `repeatTask`) and `ui/src/lib/components/CalendarGrid.svelte` (`openRepeat`, `repeating`, `repeatTask`).
- Rule: ≥2 near-copies and the design did not extract. A learnings candidate as well.
- Evidence: both files carry the same guard, `!task || task.parentId || (isDone(task) && !store.seriesOf(task))`. Both have the same `{id, anchor}` state, the same "select, `await tick()`, then open" sequence, and the same `$effect.pre` that closes the popover when the row is gone. TaskRow separately re-derives the rule as `depth === 0 && !done` in `repeatable` (`TaskRow.svelte:222`). If the eligibility rule changes, three places must change.
- Fix: put the eligibility predicate in one function, for example `canRepeat(store, task)` in `ui/src/lib/recurrence.ts` or on the store, and use it in both containers. TaskRow's `repeatable` could also use it. The select-then-open sequence differs between the list and the grid (echo suffix, focused day), so extracting only the predicate is enough.

## Learnings candidates
- conventions.md: record that acceptance packages should use shared helpers in `test/acceptance/harness` for `WantCode` and `DayKey`. `wantCode` now exists in 3 packages.
- conventions.md (UI): record a canonical home for "may this task repeat" eligibility, so the list, grid and row use the same rule.
