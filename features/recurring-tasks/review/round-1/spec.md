## Reviewer: spec compliance
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I traced the entrypoints (proto, adapter, core `series.go`, store, UI store, `RepeatPopover`, `TaskRow`, `TaskList`, `CalendarGrid`). I read checks.md and grepped for snooze and postpone. I did not re-run the test suite. I relied on checks.md for the green acceptance and e2e results (the one e2e failure is the unrelated `reorder-perf` spec).

| AC | verdict | evidence |
|---|---|---|
| AC-1 set cadence | met | `internal/core/series.go` (SetRecurrence). Task `series_id`, `Change.Series` and the day unchanged. The acceptance test is green. |
| AC-2 complete generates next | met | `generate` in `series.go`. `CompleteTaskResponse.upserted` and `series` come from `res.Series`. Green. |
| AC-3 skip past today | met | `Series.Next(t.Day, DayOf(now))`, `internal/domain/recurrence.go`. |
| AC-4 early completion | met | Same `Next`, which takes the max of the occurrence's day and today. `TestSeriesNextMatchesScan` is the oracle. |
| AC-5 cadence math | met | `recurrence_test.go` table plus the scan oracle. |
| AC-6 template copy | met | `Task.Occurrence` in `domain/task.go`. Children are copied reopened, in the same rank, with `postpone_count` 0. |
| AC-7 outgoing links | met | `generate` copies only the links where `Dependent == t.ID`. Z keeps blocking O. |
| AC-8 delete skips | met | `DeleteTask` calls `generate`. |
| AC-9 independence | met | `generate` computes the next day from the open occurrence's current day. |
| AC-10 only open generates | met | `generate` is a no-op unless `Open == t.ID`. |
| AC-11 change cadence | met | The anchor is reset to the open occurrence's day and the day is unchanged. |
| AC-12 stop | met | `StopRecurrence` returns `removed_series_ids` only, and no tasks. |
| AC-13 invalid requests | met | protovalidate for the rules (InvalidArgument). `ErrPrecondition` for subtask, done-outside-series and nesting. `checkSeries` covers nesting, including undo and redo. NotFound for an unknown task. |
| AC-14 undo/redo | met | `seriesChange` steps, `keepOpen`, and generation steps with both before and after rows. Redo reuses the same ids. |
| AC-15 restart | met | `New` loads series. `LoadSeries` is in the sqlite store. |
| AC-16 snooze gone from API | met | `planner.proto:421-423` reserves 9 and the name. `buf.yaml` breaking config updated. `make breaking` passes. |
| AC-17 migration | met | `0004_recurrence.sql` and `TestMigrationDropsSnooze`. |
| AC-18 to AC-20 | met | `r` and `1..6` keys in `RepeatPopover`. The `↻ label` button and the quiet glyph button are in `TaskRow.svelte` (~603, ~686). The `openRepeat` guards are in `TaskList.svelte` (~456). e2e 8/8 green. |
| AC-21 | met | The UI does not predict the occurrence. The store adopts `upserted` into the undo step. e2e green. |
| AC-22 | met | `s` calls `stopRecurrence`, which optimistically removes the series row. |
| AC-23 | met | `seriesOf` returns undefined for subtasks. `repeatable` requires `depth === 0`. `openRepeat` guards against subtasks. |
| AC-24 | met | `TaskRow.svelte` ~626-634 shows `role="img"` `Repeat: …` in the compact branch. Selected rows are full and show the label. |

Non-goals: none implemented. Schedule, postpone, `d`, drag and backups are untouched. `MoveTask` is unchanged. Subtask links are not copied.

## Findings
### SPEC-1 [minor] Stale "postpone" line left in architecture doc
- Where: `docs/architecture.md:96`
- Rule: spec "Docs updated … any doc that mentions snooze". This is not a snooze mention, and the line was untouched by this change.
- Evidence: The line reads "Schedule / postpone / drag to a day set `day`; postpone also bumps `postpone_count`." The spec's non-goals say there is no scheduling or postpone and that drag does not bump `postpone_count`. The line is already wrong, and this feature's edits to that doc made it more visible. Implementation notes (slice 9) record leaving it on purpose.
- Fix: Reword it to "Drag to a day sets `day`" and drop the postpone clause. Optional.

### SPEC-2 [minor] Numeric steppers (−/+) in the inline editor are not in the spec
- Where: `ui/src/lib/components/RepeatPopover.svelte:312`
- Rule: spec "Repeat popover": the inline editor is "a one-line inline editor (weekday toggles, or a number) with a Set ↵ button".
- Evidence: The number editor adds −/+ stepper buttons. They are small and within the approved visual option A. The settled decisions don't mention them explicitly. This is small user-visible scope beyond the spec text.
- Fix: Keep them and record them in settled.md, or remove them. This is not worth blocking on.

### SPEC-3 [minor] A same-rule SetRecurrence no-op response carries no series
- Where: `internal/core/series.go` (SetRecurrence same-rule branch); `internal/adapter/connectapi/server.go`
- Rule: spec "the task returned by the API … carries the id of its series, and the series travels beside the tasks". Settled #34 covers `Change.Series` being empty on a no-op.
- Evidence: Setting the identical rule returns the task with `series_id` and an empty `series[]`. The client already has the row, and the UI folds by upsert, so nothing breaks. A fresh client that issued this call blind would not get the row.
- Fix: Optionally return `res.Series` here, as the other handlers do. This is low value and has no AC.

## Learnings candidates
- none
