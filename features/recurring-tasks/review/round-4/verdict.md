# Round 4 verdict: DONE
The integration with main holds up. API and UI found nothing. The other four reviewers raised only minor findings, and I checked each one in the code at 0add19b: all are real, none is blocking or major. Checks are green apart from the known `reorder-perf @perf` e2e flake, which main fails the same way. It was accepted in rounds 2 and 3 and passes when run alone. No oscillation: none of these findings touches anything fixed in earlier rounds. The deferred CONS-1 from rounds 2 and 3 is now resolved by 8d1ef85, which removes the private helper copies in the dependencies, priority and subtasks acceptance packages.

## Fix brief
None.

Before merge, the conductor could make three one-line doc and comment edits (D-1, D-2, D-3 below). They need no re-review.
- `docs/adr/0022-recurring-series.md:41`: after "`CompleteTask` and `DeleteTask`", add "(and `SetPhase` to Done, which delegates to `CompleteTask`; waiting statuses never generate)".
- `internal/adapter/connectapi/convert.go:133-134`: drop "The deprecated snoozed_until is never set." The field is now reserved.
- `docs/adr/0024-reminders-and-notifications.md:75-77`: add "(superseded by ADR 0022: the column is dropped in migration 0005 and field 9 is reserved)". Leave this one if the project's rule is never to edit committed ADRs; see the learnings candidates.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| D-1 (ARCH-1) | minor | ADR 0022 and design.md name only CompleteTask/DeleteTask as generating | Confirmed. ADR 0022:41 is stale. The conductor already amended design.md:27, but :248 and :366 still name only CompleteTask/DeleteTask. The code, settled.md:40, docs/architecture.md, the Planner doc comment and the proto doc are all correct. It's doc-only: use the pre-merge edit above. |
| D-2 (SPEC-1) | minor | Stale "deprecated snoozed_until" comment in convert.go | Confirmed at convert.go:133-134. Only the comment is wrong; behaviour is correct. Use the pre-merge edit above. |
| D-3 (SPEC-2) | minor | ADR 0024 still says the column stays and the field is deprecated | Confirmed at 0024:75-77. ADR 0022:71 records that it supersedes this. Whether to back-annotate a committed ADR is an open convention question (see learnings). |
| D-4 (PRAC-1, TEST-1 merged) | minor | No vitest or e2e that the status picker's Done adopts the generated occurrence into the same undo step | Confirmed there's no test. Today the behaviour is safe: the `setPhase` case in `#call` (ui/src/lib/stores/tasks.svelte.ts:879-881) returns `changed(res)`, which reads `upserted` and `series` on the same generic path that the tested `complete` uses. Core and acceptance tests cover the server side. Worth adding as a regression guard later. |
| D-5 (TEST-2) | minor | SetPhase(Done) generation not undone or redone in core or acceptance tests | Real gap. SetPhase(Done) returns `CompleteTask` directly (internal/core/planner.go:404-407), so it takes the same step and undo machinery that AC-14 already tests. Nothing new can fail there today. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Re-review scope for next round
None (DONE). Note: this round had no consistency reviewer. Every changed area was covered by architecture, practices, spec, test, API and UI, so I don't think it's needed.

## Learnings candidates
- **One completion rule (ARCH-1, TEST-2).** Any command that can complete a task goes through `CompleteTask`, so a later status or phase feature can't skip series generation without anyone noticing. Candidate for architecture.md (Recurrence). The matching test rule: when a new intent can complete a task, add a "completion generates" test, plus undo and redo, for that path at each level (core, acceptance, UI mirror, e2e).
- **Superseding a committed ADR (ARCH, SPEC-2).** There's no convention yet for marking an older committed ADR as partly superseded. Pick one: either the superseding ADR adds a one-line back-reference note to the old one, or committed ADRs are never edited and only the new ADR records it. Candidate for conventions.md.
- **abstractions.md RepeatPopover entry (UI).** It still says the `r` key. Update it to Shift+R (shown as ⇧ R) when the branch merges.
- **Carried from round 3, still unrecorded:** a reactivation guard should check "this id was used before", not "this id isn't active now"; rows that many tasks depend on should list the paths that bring them back and how the invariant is re-checked on each; guards against becoming something compare `before` with `after`; implementation drift from the design goes to the build gate as a question; computed days stay within year 1..9999 (`domain.LastDay`).

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/docs/adr/0022-recurring-series.md
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/docs/adr/0024-reminders-and-notifications.md
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/adapter/connectapi/convert.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/planner.go
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/stores/tasks.svelte.ts
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/design.md
