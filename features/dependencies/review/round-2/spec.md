## Reviewer: spec compliance
## Scope checked
I read spec, settled and implementation-notes, then spot-checked the code: LinkPopover.svelte, TaskRow.svelte, the apphttp diff and the diff stat. I also read the round-2 checks. They are all green: make lint, test, build and check exit 0, and e2e passes 50 with none skipped, so AC-16..23 are enabled. Acceptance tests cover AC-1..15. I did not re-run the commands. The AC verdicts for AC-1..15 rest on the notes and the check results, not on my own line-by-line trace.

| AC | verdict | evidence |
|---|---|---|
| AC-1..15 | met | acceptance `test/acceptance/dependencies` green (checks.md); core `internal/core/links.go`, `planner.go`, `undo.go`; notes slices 2-4 |
| AC-16..19, 21, 23 | met | e2e green and none skipped (checks.md); `ui/src/lib/components/LinkPopover.svelte` (Tab at :145, Enter at :154, "would create a cycle" at :232, "No matching tasks" at :241) |
| AC-20, 22 | met | `TaskLinks.svelte`, `TaskRow.svelte:115,286`; e2e green |

Edge cases are covered: the empty-results line, the rollback notice, the cross-day links and the completed-candidate exclusion.

Non-goals: none implemented (no jump-to, no lock on blocked tasks, Dock badge unchanged, no subtask UI).

Deviations in implementation-notes: none change user-visible behaviour.
- The core rejects a zero `Near` and a query over 1000 characters. Both repeat protovalidate rules.
- `searchCandidates` returns null when superseded or failed. This is not user-visible, and it matches "until results arrive the previous list stays".
- AC-19 was revised in design and is settled.

## Findings
### SPEC-1 [minor] apphttp cancelled-call logging is outside the spec
- Where: internal/adapter/apphttp/apphttp.go:91
- Rule: scope creep check. Behaviour the spec didn't ask for.
- Evidence: The round-1 fix logs a cancelled API call at Debug instead of Error. It is internal logging only and has no user-visible effect. It supports the spec's type-ahead search, where a newer search aborts the older request.
- Fix: none needed. Mention it in the PR description.

## Learnings candidates
- none
