# Handoff: recurring-tasks

## Origin
Carried over from factory feature `scheduling` (GitHub issue #9, https://github.com/nacx/dayplan/issues/9),
whose spec (32 ACs) and design were approved. During its plan phase the user narrowed the scope:

> "The scheduling feature has somehow an overlap with reminders. I want to repurpose this feature ONLY
> for recurrent tasks. Scheduling to another day is done by dragging the task to that day, so it is not
> needed. I need ONLY a way to configure recurrent tasks"

Follow-up answers (also in settled.md): keep snooze removal here; drag unchanged (no postpone bump);
entry point `r` + a quiet repeat glyph on the row, opening option A's Repeat section only; new slug.

## Carried-over artifacts (in this folder)
- `spec.md`: the old scheduling spec. **Revise it** (phase is back to spec): drop Goals/Behavior/ACs for
  schedule and postpone (AC-1..9, AC-26..28, the date-popover parts of AC-26/32), drop `d`/`p`, keep
  recurrence (AC-10..23), snooze removal (AC-24, AC-25), and UI ACs for `r`/the glyph (AC-29..31, AC-32
  for `r`). Re-number ACs. A recurring task's occurrences can still be moved by drag (MoveTask): "postponing
  the open occurrence moves only it; generation later uses its new day" now refers to a drag.
  Add an AC for opening the repeat popover by its row glyph and Esc closing it.
- `design.md`: approved design for the wider scope. After the spec gate, **revise** it: remove
  ScheduleTask/PostponeTask, `Task.Reschedule`, `schedule.go`, the MoveTask bump, the date picker; keep
  the series model, generation, API for SetRecurrence/StopRecurrence, `Recurrence`, reserved 9, buf.yaml
  breaking config, `Day.DaysUntil` extraction (still needed by `Series.Next`), keepOpen/checkSeries.
  Popover becomes `RepeatPopover` (option A's Repeat section). Re-run the architecture + API critique on the
  revised design (fresh reviewers) before the gate. Re-check ADR/migration numbers (main d0e8f45: ADR max
  0020, migration 0002; subtasks branch 0019/0003; swipe-navigation 0021) — ADR planned as 0022.
- `design-options.html`: the prototype; option A was chosen (published at
  https://claude.ai/artifact/T1ERyAJWaiN8A7kEYxEfdP). The visual choice still holds for the Repeat
  section and the row label; no new visual options are needed unless the user asks.
- `settled.md`, `learnings-inbox.md`: carried over (scope-change entries at the end of settled.md).

## Constraints still in force
- Build starts after subtasks (#8) is merged, then rebase (settled). Design against its rules (tree
  cascades, upserted[] responses, ErrPrecondition for tree rules).
- Next occurrence is not predicted in the UI; the undo mirror adopts core-returned tasks.
- Tenets, ADR 0011 intent RPCs, macOS only, real-app verification, `make check` before done,
  acceptance tests in test/acceptance/recurring-tasks/ with README + `// AC-n:`, e2e in test/e2e.
- PR description: "Closes #9" only if the user confirms #9 should close (schedule/postpone dropped from it;
  ask at PR time whether to edit the issue).

## First step (superseded)
Run the spec phase: revise spec.md per the above, then the spec gate.

## Status 2026-12-05
Spec revised and approved (24 ACs). Now in design: revise design.md per the Carried-over notes, then fresh architecture + API critique, then gate.

## Status 2026-12-05 (later)
Design approved (separate Series message in the API; spec amended AC-1/2/12). Now in plan. Build still waits for subtasks (#8) to merge.

## Status 2026-12-05 (plan approved)
Plan approved (11 slices). Base synced to 4c9d0e35eb66f0badef5896dfc5599cf42bd1adb. Build is blocked until subtasks (#8) merges to main: then run `python3 $F sync recurring-tasks --ff` (re-check SUB names, migration 0004, ADR 0022, proto field numbers per plan.md precondition), set phase build, and run the build skill.
