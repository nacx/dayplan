# Plan: Recurring tasks
Branch: recurring-tasks · Worktree: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks

**Precondition (settled):** build starts after subtasks (#8) is merged to main and this branch is
fast-forwarded onto it (plan-gate sync). Re-check then: SUB's names (`Result.Change`, `tree`,
`NestTask`, `#record`, `upserted`), migration number (0004 assumed: main 0002, SUB 0003), ADR number
(0022 assumed), and the proto field numbers in design.md (checked against SUB HEAD 79b2974).

"Green" for every slice = `make lint`, `make test` (acceptance tests of later slices may fail but must
compile; tracked below), `make check` clean after committing, and `make build`. Slices that touch the
UI also run `make test-e2e`. A fresh worktree needs `make ui-build` once before `make lint`.

Acceptance tests live in `test/acceptance/recurring-tasks/` (README with one row per AC, `// AC-n:`
comments) and reuse the harness helpers listed in design.md → Reuse analysis; generic helpers go into
`harness/helpers.go`, never the feature folder. e2e specs go in `test/e2e`.

## Slice 0 — Contracts
- ACs: AC-16, AC-13 (protovalidate cases only: weekly with no weekday, every 0/366 days, every 53 weeks, monthly 0/32)
- Goal: every type, RPC and field the design names, compiling, with no behavior.
- Files:
  - `api/dayplan/v1/planner.proto`: `Recurrence`, `Series`, `SetRecurrence`/`StopRecurrence` RPCs and
    messages, `Task.series_id = 18`, `reserved 9; reserved "snoozed_until";`, `series[]` /
    `removed_series_ids[]` on every message listed in design.md (exact numbers there),
    `DeleteTaskResponse.upserted/series`, rewritten doc comments (conventions block, Complete/Delete,
    Undo/Redo, NestTask, MoveTask, SearchLinkCandidates exclusion). `api/buf.yaml` breaking config.
    `make gen` (Go, OpenAPI, `ui/src/gen` incl. `google/type/dayofweek_pb.ts`).
  - `internal/domain/recurrence.go` (types `Cadence`, `WeekdaySet`, `Rule`, `Series`; `Valid`, `Next`
    stubs), `domain/task.go` (`SeriesID`; `Occurrence` stub). `SnoozedUntil` stays until slice 2.
  - `internal/core/core.go`: `SetRecurrence`/`StopRecurrence` commands and `Planner` methods (stubs
    returning a wrapped "not implemented"), `Store.LoadSeries`, `Mutation.SeriesUpsert/SeriesRemove`,
    `ChangeEvent.Series/RemovedSeries`, `Snapshot.Series`. `memStore`, `nopStore`, `sqlite.Store`
    implement `LoadSeries` returning nothing and ignore the new mutation fields for now.
  - `adapter/connectapi/server.go`: two handlers returning `UNIMPLEMENTED`; `convert.go` drops the
    `snoozed_until` mapping.
  - `test/acceptance/harness/helpers.go`: `SetRecurrence`, `StopRecurrence`, rule builders
    (`Daily()`, `Weekdays()`, `Weekly(days...)`, `EveryNDays(n)`, `EveryNWeeks(n)`, `Monthly(d)`).
  - Stub params named `_` (revive).
- Done when: green; `make breaking` passes against main (AC-16); protovalidate rejects the invalid
  rules before the stub (AC-13 rule cases).
- Depends on: —

## Slice E1 — Extract Day.DaysUntil
- ACs: —
- Goal: `domain.Day.DaysUntil` (with unit tests) replaces core's private `dayNumber`
  (`internal/core/links.go:269-272`); `sortByDistance` uses it; `dayNumber` deleted.
- Existing call sites migrated: `sortByDistance` (the only one).
- Done when: green, existing tests unchanged, no behavior change.
- Depends on: 0

## Slice 1 — Cadence math
- ACs: AC-5 (domain unit table)
- Goal: `Day.Weekday`, `MonthEnd`, `WeekdaySet.Has`, `Rule.Valid`, `Series.Next`, `Task.Occurrence`.
- Files: `internal/domain/day.go`, `recurrence.go`, `task.go` + `_test.go`.
- Reuse: `Day.DaysUntil` (E1), `Day.AddDays`.
- Unit tests to add: table for `Next` over every cadence, anchors on and off cadence days, completion
  before/after/on the occurrence's day, monthly 15 and 31 across Feb (leap and not), a 30-day and a
  31-day month, every-N from an anchor far in the past; `Valid` ranges and unused-field rule;
  `Occurrence` copies and resets the right fields.
- Acceptance tests to turn green: none (AC-5 acceptance cases need generation, slice 4).
- Done when: green.
- Depends on: E1

## Slice 2 — Store: migration, series rows, snooze removal
- ACs: AC-17
- Goal: `0004_recurrence.sql` (drop `snoozed_until_day`, add `tasks.series_id`, `series` table);
  `taskColumns` without snooze and with `series_id`; `LoadSeries`; `SeriesUpsert/SeriesRemove` in
  `Apply`'s transaction; `domain.Task.SnoozedUntil` removed everywhere (core, tests, e2e server).
- Files: `internal/store/sqlite/migrations/0004_recurrence.sql`, `store.go`, `store_test.go`,
  `internal/domain/task.go`, any test referencing `SnoozedUntil` (grep).
- Unit tests to add: migration from a 0003-level DB with a snoozed task and a `postpone_count`
  (AC-17); series row round trip; upsert replaces; remove of an absent row is fine; bounds checked
  before int narrowing; insert of a child whose id sorts before its parent's in one Apply (with the
  core ordering from slice 4 this is exercised end to end; here the store test feeds parents first).
- Done when: green.
- Depends on: 0

## Slice 3 — Set and stop a series (core + API)
- ACs: AC-1, AC-12 (except "completing the open one generates nothing"), AC-13 (subtask, done task outside a series, unknown task, used series_id), AC-14 (set, change, stop cases)
- Goal: `seriesIndex` (`byID`, `used`, `lastOpen`), `SetRecurrence`, `StopRecurrence`, `step.seriesBefore/After`
  with `inverse`/`mutation`/`overlay`, keepOpen (incl. the `lastOpen` tombstone), `apply` writing
  series rows and filling `ChangeEvent.Series/RemovedSeries`, `Snapshot.Series` in `GetSnapshot`,
  `New` loading series. Adapter: the two handlers, `ruleFromProto`/`seriesToProto`, `series[]` /
  `removed_series_ids[]` on GetSnapshot, WatchChanges, Undo/Redo and the two new responses.
- Files: `internal/core/series.go` (new), `planner.go`, `undo.go`, `core.go`;
  `adapter/connectapi/server.go`, `convert.go`; `memStore`/`nopStore` series support.
- Reuse: links' entity pattern (`linkGraph`, `linksBefore/After`), `validClient`, `canonicalUUID`,
  `toConnectError` (`ErrConflict` → ALREADY_EXISTS).
- Unit tests to add: core tests for no-op set (same rule), anchor reset on change, stop no-op,
  keepOpen after another client's change, `used` covering dangling task ids.
- Acceptance tests to turn green: AC-1; AC-12 (event/response report removal, no other task re-sent,
  snapshot lists neither as repeating, `series_id` kept); AC-13 listed cases; AC-14 set/change/stop.
- Done when: green.
- Depends on: 2

## Slice 4 — Generate the next occurrence
- ACs: AC-2, AC-3, AC-4, AC-5 (one acceptance case per cadence kind), AC-6, AC-8, AC-9, AC-10, AC-11, AC-12 (completing after stop generates nothing), AC-14 (complete and delete cases), AC-15
- Goal: `Service.generate` in `CompleteTask`/`DeleteTask` (top-level open occurrence of an active
  series): `Series.Next`, the occurrence last on its day, subtasks copied (reopened, same order),
  `seriesAfter.Open = newID`; `step.mutation()` orders `Insert` parents before children; `series[]`
  on every remaining task-carrying response (exact list in design.md); `ChangeEvent.Series` = series
  of upserted tasks.
- Files: `internal/core/series.go`, `planner.go`, `undo.go`; `adapter/connectapi/convert.go`,
  `server.go`; `connectapi/bench_test.go` (complete-with-generation within the command budget).
- Reuse: `lastRank` + `RankBetween`, `tree` (SUB) for the completed task's cascade, `before=nil`
  inserts with soft-delete undo and same-id redo.
- Unit tests to add: core: generation never runs on Undo/Redo; uncomplete of an old occurrence leaves
  the generated one; insert order with a child id sorting before the parent's.
- Acceptance tests to turn green: the listed ACs; AC-2 asserts `upserted` is exactly old + subtasks +
  occurrence + its subtasks and `series` holds the one row.
- Done when: green, `make bench` within budget.
- Depends on: 1, 3

## Slice 5 — Links copy, nesting guard, two-client undo
- ACs: AC-7, AC-13 (nesting: open occurrence and a past occurrence, via NestTask and MoveTask with a parent), AC-14 (two-client set → complete → undo → redo case)
- Goal: `generate` copies the open occurrence's live outgoing links (`Dependent == t.ID`) into
  `linksAfter`; `checkSeries` (every live task with an active `SeriesID` is top-level; the open
  occurrence of each series in `seriesAfter` is live and top-level) in `apply`;
  `BenchmarkStopRecurrenceRPC` on a 730-member series (constant-size stop).
- Files: `internal/core/series.go`, `planner.go`; `connectapi/bench_test.go`.
- Reuse: `linkGraph.live`, `checkCycles`, `touched`'s link-end widening.
- Existing tests a new check could break: SUB's nesting acceptance/unit tests (none set a series, so
  expected unaffected; list any that fail).
- Acceptance tests to turn green: listed cases.
- Done when: green, `make bench` within budget.
- Depends on: 4

## Slice 6 — UI store: series map and ops
- ACs: —
- Goal: `ui/src/lib/recurrence.ts` (`cadenceLabel`, `ruleToProto`/`ruleFromProto`, compact glyph);
  `TaskStore` keeps `series` by id from snapshot pages, responses, Undo/Redo and events
  (`series[]` upsert, `removed_series_ids[]` delete); `seriesOf(task)`; optimistic `setRecurrence`
  (client-chosen series id; re-key to the response's series when `task.seriesId` differs) and
  `stopRecurrence`; the undo mirror records series rows before/after and adopts unpredicted upserts
  (the generated occurrence).
- Files: `ui/src/lib/recurrence.ts` (+ test), `ui/src/lib/stores/tasks.svelte.ts` (+ tests),
  mirror tests.
- Unit tests to add (vitest): labels for every cadence (`↻ daily`, `↻ weekdays`, `↻ Mon Thu`,
  `↻ every 3d`, `↻ every 2w`, `↻ monthly 15`); series map folding incl. removal and a task whose
  series is unknown (plain); optimistic set/stop with rollback on error; mirror adopts an
  unpredicted occurrence and Cmd+Z removes it.
- Acceptance tests to turn green: none (e2e in slice 7).
- Done when: green.
- Depends on: 5

## Slice 7 — Repeat popover and row in the list view
- ACs: AC-18, AC-19, AC-20, AC-21, AC-22, AC-23
- Goal: `RepeatPopover.svelte` inside `Popover` (radiogroup, keys `1`–`6`, inline editor with Set ↵,
  `s` Stop, Esc focus return); `TaskRow` `↻ label` button on full rows, repeat glyph button among the
  quiet controls (not on subtasks or done rows outside a series), `onrepeat`; `TaskList` `Shift+R` key,
  popover mount outside the scroll region, `R repeat` hint.
- Files: `ui/src/lib/components/RepeatPopover.svelte` (+ test), `TaskRow.svelte` (+ test),
  `TaskList.svelte`, `Hints`; `test/e2e/recurring-tasks.spec.ts`; `test/e2e/links.spec.ts` (scope its
  dialog locator to `{ name: /^Link / }`).
- Reuse: `Popover`/`placePopover`, the `LinkPopover` open-state wiring, row glyph button idiom,
  `.tag` style, e2e `fixtures.ts` (`rpc("SetRecurrence")` seeding, `setNow`, `answers`, `settled`).
- Acceptance tests to turn green: AC-18–AC-23 (e2e).
- Done when: green incl. `make test-e2e`.
- Depends on: 6

## Slice 8 — Calendar grid: popover and compact glyph
- ACs: AC-24
- Goal: `CalendarGrid` `Shift+R` key and `RepeatPopover` mount (outside the paged area, anchor from the
  canonical row id); compact rows show `↻` only, full/selected rows the label; hint.
- Files: `CalendarGrid.svelte`, `DayCell.svelte`/`TaskRow.svelte` compact branch,
  `test/e2e/recurring-tasks.spec.ts` (week view case).
- Acceptance tests to turn green: AC-24.
- Done when: green incl. `make test-e2e`.
- Depends on: 7

## Slice 9 — Docs, ADR and real-app check
- ACs: —
- Goal: `docs/adr/0022-recurring-series.md` (from `BRAIN/decisions/recurring-tasks-series.md`; number
  re-checked), `docs/architecture.md` (series entity, generation, `series[]` beside tasks, no snooze;
  `Relations` stays link state), `docs/design.md` (repeat popover, row label), every other doc that
  mentions snooze (grep). Real-app verification of the worktree's own bundle on a scratch DB: set a
  cadence with `Shift+R` and `1`, see `↻ daily`, complete with `x`, see tomorrow's occurrence, Cmd+Z.
- Human step (can't be automated): clicking the `↻` label and the hover glyph button in the real
  app; the review gate asks for it.
- Done when: green, real-app keyboard check done.
- Depends on: 8

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 3 |
| AC-2 | 4 |
| AC-3 | 4 |
| AC-4 | 4 |
| AC-5 | 1 (unit table), 4 (acceptance per cadence) |
| AC-6 | 4 |
| AC-7 | 5 |
| AC-8 | 4 |
| AC-9 | 4 |
| AC-10 | 4 |
| AC-11 | 4 |
| AC-12 | 3 (removal, snapshot, no re-send), 4 (no generation after stop) |
| AC-13 | 0 (invalid rules), 3 (subtask, done, unknown, used series_id), 5 (nesting) |
| AC-14 | 3 (set/change/stop), 4 (complete/delete), 5 (two-client redo) |
| AC-15 | 4 |
| AC-16 | 0 ✓ |
| AC-17 | 2 ✓ |
| AC-18 | 7 |
| AC-19 | 7 |
| AC-20 | 7 |
| AC-21 | 7 |
| AC-22 | 7 |
| AC-23 | 7 |
| AC-24 | 8 |

## Slice I1 — Integrate with main (reminders #42)
- ACs: AC-16, AC-18, AC-20, AC-23 (re-verify all)
- Goal: rebase recurring-tasks onto origin/main; resolve conflicts keeping both features; renumber Task.series_id to 19 and every series/removed_series_ids field to the next free number on main's messages; rename migration to 0005_recurrence.sql (its AC-17 test builds a 0004-level DB with reminders); repeat key Shift+R (r stays reminder) in TaskList/CalendarGrid/Hints/docs/e2e; merge harness helpers with reminders' (one of Snapshot.Get/Snapshot.Task, migrate private copies per the deferred CONS item); regenerate; docs.
- Done when: full toolchain green, make breaking vs origin/main, real-app keyboard check with Shift+R.
- Depends on: 9
