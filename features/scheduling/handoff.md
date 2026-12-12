# Handoff: scheduling

## Source: GitHub issue #9 (https://github.com/nacx/dayplan/issues/9), verbatim

### Schedule, postpone and recurring tasks

Roadmap item 4. Recurring tasks were merged in from #16. Snooze was dropped: postpone covers the same need.

## Schedule and postpone
- **Schedule:** set a task's day. A small date popover anchored to the task offers tomorrow, next week, or a picked date. Esc closes it.
- **Postpone:** move a task to a later day and increment `postpone_count`.

## Recurring tasks (from #16)
- Cadences: daily, weekdays, weekly on chosen weekdays, every N days or weeks, and monthly on a day of the month. Time stays day-granular.
- Set or change the cadence from the same date popover. No separate editor.
- **Each occurrence is its own task.** It can be completed, postponed and reordered on its own, without affecting the series.
- Generate the next occurrence when the current one is completed, or when its day arrives. Decide in the spec which, and whether unfinished occurrences pile up or the series skips ahead (the carry-over rule makes this matter).
- Editing an occurrence asks nothing. Decide in the spec how to apply a change to the whole series without a confirmation dialog (tenet 5).
- Stop a series from the same popover.
- Recurring tasks show a small repeat glyph.
- The series and its rule live in the core.

## Remove snooze
Snooze is out of the product. Remove what the scaffold already has for it:
- The `snoozed_until` field of `Task` in `api/dayplan/v1/planner.proto`. Reserve field number 9 and the name, so `buf breaking` stays clean.
- `SnoozedUntil` in `internal/domain/task.go`, its mapping in `internal/adapter/connectapi/convert.go`, and the `snoozed_until_day` column. Drop the column in a new migration; don't edit `0001_init.sql`.
- The snooze rules in `docs/architecture.md` and the plan in `docs/tenets.md` if it mentions snooze.

## Common
- Each action has a single-key shortcut.
- Every change is optimistic and undoable.
- Intent RPCs (ADR 0011), for example `ScheduleTask`, `PostponeTask`, `SetRecurrence` and `StopRecurrence`.

## Rules
Tenets 1, 2, 3, 5, 7 and 8, ADRs 0003 and 0011, and the schedule and postpone rules in `docs/architecture.md`.


## History
- Recurring tasks came from issue #16, which the user merged into #9 on 2026-12-02 and closed.
- The user dropped snooze on 2026-12-02 ("remove the need for snooze"). Postpone covers the need.
- Issue metadata: Type Feature, Priority High, Effort High, label `area: scheduling`.

## Related work already on main (base b449b40)
- dock-badge (#13, PR #22): a core "pending" count (`Task.Pending`) and a `WatchPendingCount` stream, plus a day watcher for midnight rollover. Scheduling and recurrence change which tasks are pending today, so the badge must stay correct; reuse the day watcher for generating occurrences if the spec chooses "when its day arrives".
- drag-reorder (#7) is being built in parallel in its own worktree (TaskList, ranks, a move RPC, probably proto changes). Keep proto/core changes additive to limit conflicts, and re-check the highest ADR number in docs/adr right before writing one.

## Open question raised with the user (not decided)
- Backups of the SQLite database: suggested an automatic `VACUUM INTO` backup at startup (daily) and before each migration. Not filed yet. This feature brings the first migration that drops data (the snooze column); if the spec touches migrations, ask the user whether a pre-migration backup belongs here or in a separate issue.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: in place (small anchored popovers, no editor), minimum clicks with keyboard parity, everything undoable without confirmations, day-granular, never wait, headless core with the rules in core.
- ADR 0011: intent RPCs; optimistic UI is canonical; paginated reads.
- macOS only. Verify by launching the real installed app before saying done.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/scheduling/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #9`.

## First step
Run the spec phase.

---
## Status 2026-12-02: spec approved, design PAUSED
- Spec approved (spec.md, 32 ACs; decisions in settled.md).
- Design investigation done (agent reports in agents/), design.md NOT written yet.
- The user paused the design until these are merged to main: drag-reorder (#7, in build), subtasks (#8), priority (#10). The user will say when to resume. Don't resume on your own.
- On resume: sync the worktree to origin/main first (nothing is committed on the branch yet), then re-run the placement and reuse investigations against the new main, because these will have changed:
  - drag-reorder brings `core.ErrPrecondition` + FailedPrecondition mapping, `dayFromProtoStrict`, `stepKind` in undo.go, `Task.MoveTo`, `MoveTask` (which can change the day), a multi-kind UI undo mirror, and an ADR numbering collision (its 0016 vs main's 0016).
  - subtasks and priority bring the API needed to set up AC-5, AC-9, AC-15, AC-17, AC-21 and AC-32.
- Questions still open for the user on resume:
  1. MoveTask across days doesn't bump postpone_count, which contradicts the settled rule that every move to a later day counts. Recommend a domain method (e.g. `Task.Reschedule`) that MoveTask also uses.
  2. Whether to predict the generated next occurrence in the UI. The working idea: don't predict it, let it arrive with the response or the change event, and make the UI undo mirror handle steps that touch several tasks.
- Findings worth keeping: Task's next free proto field is 14. Multi-task commands return `upserted[]/removed_ids[]/revision`, like Undo. SQLite 3.51 (modernc) supports `DROP COLUMN` on `snoozed_until_day`, which has no index. The UI has no popover, no date affordance on rows, and no weekday/month helpers on either side. The core's `step` already handles several tasks; the UI `UndoMirror` Step doesn't.

## New rule (2026-12-05)
Before the design gate, produce 3 visual design options as one interactive HTML prototype (`design-options.html` in the feature folder, published as a private Artifact) and let the user pick one. See `.factory/project.md` → Quality bars and `settled.md`.

## Resumed 2026-12-05
- The design was paused until #7, #8 and #10 merged. #7 (PR #25) and #10 (PR #26) are merged, plus dependencies (#27) and calendar-views (#29). The worktree was recreated from main at 0253546, so the base is new: re-check the design investigation against the current code before writing design.md.
- **calendar-views (#29)** already moves tasks between days by drag: check what core command and RPC it added, and reuse it for Schedule instead of adding a second one (that was the plan agreed in calendar-views' handoff).
- **dependencies (#27)** added a shared anchored `Popover` component: the date and recurrence popover must reuse it.
- **subtasks (#8) is NOT merged yet** (in build, slice 7, branch `subtasks`, local worktree /Users/nacx/src/git-worktrees/dayplan-subtasks). Moving a parent must move its subtasks: read `.factory/features/subtasks/design.md` and its branch to align the core rule, and plan to rebase once it lands. Ask the user whether to wait for it before building.
- **Visual design rule:** this feature is visual (date popover, recurrence settings, repeat glyph, postpone affordance). Before the design gate, produce 3 visual design options in one interactive HTML prototype and let the user choose. See `.factory/project.md` → Quality bars.
