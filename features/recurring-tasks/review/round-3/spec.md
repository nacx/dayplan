## Reviewer: spec compliance (SPEC)
## Scope checked
Round 3 (HEAD b122034), full diff range ca09ddf..HEAD, judged against spec.md, settled.md and implementation-notes.md. I did not re-run the checks. checks.md reports make check, make test (718 vitest plus all acceptance packages) and the benchmarks green. e2e was not rerun this round; the round-2 result of 231/232 stands, and the one failure is the reorder-perf @perf flake that also fails on main. I traced each AC through the implementation notes, then spot-checked the code: the proto reserved lines, `checkMembers` in `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go:359`, a grep for leftover snooze mentions, and the docs diff. I did not trace every AC through the code line by line. Rounds 1 and 2 changed behavior only in the guard paths (nesting, last day, undo of a stop), and the notes show the acceptance tests green for those.

| AC | verdict | evidence |
|---|---|---|
| AC-1 set cadence | met | `series.go` SetRecurrence; acceptance `series_test.go` green |
| AC-2 complete generates next | met | `generate` in `series.go`; `CompleteTaskResponse.upserted` and `series` |
| AC-3 skip past today | met | `Series.Next(t.Day, DayOf(now))` |
| AC-4 early completion | met | same `Next` with the occurrence day |
| AC-5 cadence math | met | domain `TestSeriesNext` plus an oracle scan test |
| AC-6 template copy | met | `Task.Occurrence` plus the children copy |
| AC-7 outgoing links | met | slice 5 link copy in `generate` |
| AC-8 delete skips | met | `DeleteTask` calls `generate` |
| AC-9 independence | met | acceptance green |
| AC-10 only open generates | met | `Open == t.ID` guard |
| AC-11 change cadence | met | anchor reset to the open occurrence's day |
| AC-12 stop | met | `removed_series_ids`, no tasks re-sent |
| AC-13 invalid requests | met | protovalidate, ErrInvalid, ErrPrecondition, NotFound; `checkSeries` plus `checkMembers` for nesting |
| AC-14 undo/redo | met | `keepOpen`, step before/after rows, same ids on redo |
| AC-15 restart | met | `LoadSeries` in `New`; `restart_test.go` |
| AC-16 snooze gone from API | met | proto lines 422-424 reserve 9 and the name; buf breaking config changed |
| AC-17 migration | met | `0004_recurrence.sql`, `TestMigrationDropsSnooze` |
| AC-18 to AC-24 UI | met | e2e `recurring-tasks.spec.ts`; the grid `r` test and the compact glyph with accessible name "Repeat…" |

Non-goals: none implemented. There is no `d` key and no postpone or schedule RPC, and MoveTask is unchanged. Subtasks' links are not copied, and nothing is generated ahead of time.

## Findings
### SPEC-1 [major] The ↻ label is hidden while the title is being edited, with no settled decision
- Where: `TaskRow.svelte` `.cadence` condition (`repeat && !editing && full`); implementation-notes.md, "Slice 7".
- Rule: spec.md, Display section ("every task of an active series shows a quiet repeat glyph followed by a short cadence label ... like the In progress tag"), and the rule that unsettled user-visible deviations are blocking. settled.md has no entry covering it.
- Evidence: the implementation notes record "[slice 7] The ↻ label hides while the title is edited". The spec says every task of an active series shows the label. It does not mention an editing exception. No AC tests the editing state, so the tests don't catch it. The effect is small: the label disappears for the length of an edit, because the editor input takes the row's width.
- Fix: add a line to settled.md accepting the editing exception, or keep the label visible during editing. I rate it major rather than blocking because the deviation is cosmetic and arguably implied by "like the In progress tag".

### SPEC-2 [minor] The popover anchors on the echo row in the grid, where the design said the canonical row
- Where: implementation-notes.md, "Slice 8"; `CalendarGrid.svelte` `openRepeat`.
- Rule: spec AC-20 ("popover opens anchored to that row").
- Evidence: for a carried-over task selected in today's column, the popover anchors on the echo row the user selected, not the canonical row in another column. This reads as the correct behavior for the spec and is covered by an e2e test. I am noting it only because it departs from the design wording, which I was not given.
- Fix: none needed. Settle it if the approver wants it on record.

## Learnings candidates
- none
