## Reviewer: spec compliance (SPEC)
## Scope checked
I checked all 24 ACs and the edge cases against the diff range ca09ddf..HEAD, using spec.md, settled.md, implementation-notes.md and checks.md. I did not run the suite. I relied on checks.md for results: make test is green with all acceptance packages, and e2e is green apart from the known flake that also fails on the main baseline. I grepped for stray snooze mentions and read the diff stat for scope creep and non-goals.

| AC | verdict | evidence |
|---|---|---|
| 1 set cadence | met | internal/core/series.go (SetRecurrence); acceptance AC-1 green |
| 2 complete generates next | met | series.go `generate`, called from CompleteTask; `Result.Series` and `upserted` carry it |
| 3 skip past today | met | `Series.Next(t.Day, DayOf(now))` in internal/domain/recurrence.go |
| 4 early completion | met | same `Next` call, with the later of today and the occurrence's day |
| 5 cadence math | met | `TestSeriesNext` plus a day-scan oracle test in domain |
| 6 template copy | met | `Task.Occurrence` plus the children copies in `generate` |
| 7 outgoing links | met | `generate` copies links where `Dependent == t.ID`; incoming links stay on the old occurrence |
| 8 delete generates | met | DeleteTask calls `generate` |
| 9 independence | met | acceptance green |
| 10 only open generates | met | `generate` is a no-op unless `Open == t.ID` |
| 11 change cadence | met | rule change in SetRecurrence resets the anchor to the open occurrence's day |
| 12 stop | met | StopRecurrence returns `removed_series_ids` only; task keeps `series_id` but its series is no longer listed |
| 13 invalid | met | protovalidate gives InvalidArgument; ErrPrecondition for the subtask, done-task and nesting cases; NotFound for an unknown task; `checkSeries` guards nesting |
| 14 undo/redo | met | step records `seriesBefore`/`seriesAfter`; `keepOpen`; generated ids survive redo |
| 15 restart | met | `Store.LoadSeries` at `New`; sqlite `series` table |
| 16 snooze gone from API | met | `reserved 9` and `reserved "snoozed_until"` at planner.proto:422-424; buf.yaml breaking config |
| 17 migration | met | 0004_recurrence.sql; `TestMigrationDropsSnooze` |
| 18 r then 1 | met | TaskList `r` key, RepeatPopover, e2e |
| 19 4, 3, Enter | met | number field selects its value on focus; `digits()` sanitises input |
| 20 glyph and Esc | met | `.cadence` button and quiet `.glyph.repeat`; Esc closes; e2e |
| 21 complete with x | met | the UI does not predict the occurrence; it adopts `upserted` from the response; undo mirror |
| 22 stop with s | met | `store.stopRecurrence`, optimistic |
| 23 subtask | met | `mayRepeat` gate; `seriesOf` returns undefined for subtasks; no `onrepeat` on subtask rows |
| 24 compact glyph | met | TaskRow `!full` branch renders `span.glyph.cycle`; a selected row is full and shows the label |

## Findings
### SPEC-1 [minor] LastDay clamp is behavior the spec did not ask for
- Where: internal/domain/day.go (`LastDay`); internal/domain/recurrence.go (`Series.Next` returns the zero Day past 9999-12-31); internal/core/series.go (`generate`)
- Rule: spec "Generating"; scope creep check
- Evidence: round-1 fix FX-3 makes complete or delete succeed without generating when the next cadence day would pass 9999-12-31. The spec says the core always creates the next occurrence. The case is internal-only and practically unreachable, and it avoids an overflow, so it is harmless.
- Fix: none required. It could be noted in the spec or ADR.

### SPEC-2 [minor] The ADR names snooze
- Where: docs/adr/0022-recurring-series.md:27, 70-71; api/dayplan/v1/planner.proto:422
- Rule: spec "Snooze removal: the docs no longer mention snooze"
- Evidence: architecture.md and design.md are clean. The ADR and the proto's reserved comment mention snooze only to record its removal. The spec itself requires the reserved name in the proto. I read the ADR mention as history, so I am not raising it above minor.
- Fix: none, unless you want the ADR wording to avoid the word.

Non-goals: none were implemented. I found no schedule, postpone, `d` key or date popover. MoveTask's drag semantics are unchanged. The only generation trigger is complete or delete. There is no ahead-of-time generation, subtasks' links are not copied, and no times of day or backups were added.

Deviations in implementation-notes.md that change visible behavior:
- Steppers in the number editor: covered by the settled decision (r1).
- `↻ label` hidden while the title is being edited: consistent with the In progress tag it imitates.
- Echo-row anchor for the popover in the grid: no user-visible conflict with the spec.
- `Result.Series` and the DeleteTask `upserted` addition: covered by the settled build adjustment.

None of these is a blocking deviation.

## Learnings candidates
- none
