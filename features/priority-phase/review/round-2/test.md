## Reviewer: test quality
## Scope checked
Round-2 diff fc24da0..HEAD (a2d3cdc), spec.md and design.md, settled.md, and the round-2 checks. All of them pass (lint, test, e2e 48/48, build). I read the diffs of the acceptance helper extraction, the priority acceptance tests and the server and TaskRow changes. I did not run the race detector, because the checks are already green.

AC coverage is complete at the levels the design chose (acceptance, core unit, vitest, e2e). Acceptance-test integrity holds: the round-1 changes to `priority/*_test.go` and `today-list/*_test.go` only rename helpers to the shared harness (`TodayList`, `Find`, `Equal`, `IDs`, `SetNotes`). No assertions were removed or loosened. A new test was added: "a no-op inside the run does not split it".

## Findings
### TEST-1 [major] The `SetPriority` handler guards and `priorityFromProto` have no test that reaches them
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/adapter/connectapi/server.go:146-153 (nil-priority guard added in round 1); the deleted `internal/adapter/connectapi/convert_test.go` (`TestPriorityFromProto`)
- Rule: design.md "Architecture compliance", two-layer validation: "`defined_only` in the proto, `Priority.Valid` in the core, plus `priorityFromProto` errors" and "the core never trusts the validator alone". AC-7.
- Evidence: Round 1 added the `req.Msg.Priority == nil` guard and deleted `TestPriorityFromProto`. That test covered the round trip over `priorityToProto` and the `Priority(7)` to `ErrInvalid` path. I found no remaining test that names `priorityFromProto` or exercises the nil guard. The AC-7 acceptance cases ("priority omitted", out-of-enum) run through protovalidate, which rejects them before the handler. If the guard or the unknown-value branch regressed, every test would still pass. An omitted priority would then silently clear the task, which is the exact scenario the guard was added for.
- Fix: Restore a `convert_test.go` with `TestPriorityFromProto` (round trip and 7 gives `ErrInvalid`). Add a handler-level test that calls `Server.SetPriority` directly, without the validator interceptor, with a nil `Priority` and with `Priority(7)`. Assert `connect.CodeInvalidArgument`, and assert the task is unchanged. If the deletion was deliberate, for example because of a lint complaint, say why.

### TEST-2 [minor] The dimmed done-row dot has no test
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/ui/src/lib/components/TaskRow.svelte (new `.row.done .priority:not(.quiet) circle { opacity: 0.5 }`)
- Rule: spec "Completed tasks keep their priority. They show the dot when visible (dimmed…)".
- Evidence: I found nothing under `test/e2e/priority.spec.ts` that checks the dot's opacity or visibility on a completed row. AC-9 is covered at the API level only. This is cosmetic, so I mark it minor. I did not confirm that no other e2e spec covers it.
- Fix: Optionally add an e2e assertion that the dot on a completed row is visible and has a reduced opacity.

## Learnings candidates
- Where the validator interceptor sits in front of the handler, acceptance tests cannot reach the handler's own defense-in-depth checks. Deleting a unit test for such a path leaves it uncovered. Consider a convention: handler guards that duplicate protovalidate get a direct handler unit test.
