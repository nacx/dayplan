## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Diff b449b40..HEAD in /Users/nacx/src/git-worktrees/dayplan-priority-phase. I read the core code (`internal/core/{planner,undo,core}.go`, `internal/domain/task.go`), the Connect adapter (`convert.go`, `server.go`), the proto, the harness `Stack`/`Restart`, the UI (`priority.ts`, `tasks.svelte.ts` UndoMirror, `TaskRow.svelte`, `TaskList.svelte`, `tokens.css`) and ADR 0013. I checked them against the go, typescript and protobuf stack review checklists, settled.md and the spec. I did not re-run lint or tests. round-1/checks.md records `make lint`, `make test`, `make test-e2e`, `make build` and `make check` all exiting 0 at fc24da0, and that is HEAD.

No bugs found. The core and UI merge rules match (`history.merges` and `UndoMirror.#merges`). The seal is cleared only when a step is actually pushed, and is set only after a successful undo or redo. The core keeps its lock across apply and push. `inverse()` carries `kind`. The version guard restores the mirror's seal correctly. `nextPriority` matches the enum values 0–3. The harness `close()` releases the server and the store, and the old core's background goroutines stop once the connections are cut.

## Findings
### PRAC-1 [minor] A run that wraps back to its starting priority leaves an undo step that changes nothing visible
- Where: internal/core/undo.go:84-101 (`push`/`merges`); twin in ui/src/lib/stores/tasks.svelte.ts `UndoMirror.record`
- Rule: ADR 0013 "Commands that change nothing … record no step"; spec "Setting a task to the priority it already has is a no-op"
- Evidence: The run is merged by setting `h.undo[n-1].after = s.after`, and nothing checks whether the merged step now ends where it began. Scenario: a task is at HIGH and the user presses `p` once (HIGH → none, because the cycle wraps). Or a task is at none and the user presses `p` four times. Either way the merged step has before.Priority == after.Priority. Only UpdatedAt differs. The first Cmd+Z then writes to the store, publishes an event and bumps the revision, but the user sees no change. A second Cmd+Z is needed to undo the action they actually meant. This follows the letter of the spec ("Cmd+Z returns the task to its priority before the first change of the run"), but in practice an undo press is wasted and nothing tells the user why.
- Fix: When a priority merge leaves after.Priority == before.Priority, pop the step instead of keeping it. Do the same in the TS mirror. Or record it as accepted behaviour in settled.md or ADR 0013.

### PRAC-2 [minor] The handler relies on the validator alone to reject an omitted priority
- Where: internal/adapter/connectapi/server.go:145 (`priorityFromProto(req.Msg.GetPriority())`)
- Rule: the comment on `priorityFromProto` in convert.go says "the core never trusts the validator alone"; settled [design] says an omitted priority is INVALID_ARGUMENT
- Evidence: `GetPriority()` returns PRIORITY_UNSPECIFIED when the optional field is absent. If the protovalidate interceptor were not installed (in a test wiring, for example), an omitted priority would silently clear the task's priority instead of returning INVALID_ARGUMENT. Undefined values are checked twice, but omission is checked only once.
- Fix: Add `if req.Msg.Priority == nil { return nil, toConnectError(fmt.Errorf("%w: priority is required", core.ErrInvalid)) }` before the mapping, or drop the "never trusts the validator alone" wording. This is low risk if the validator is always wired, so it stays minor.

### PRAC-3 [minor] `.priority` repeats the padding, margin and radius of `.quiet`
- Where: ui/src/lib/components/TaskRow.svelte:485-489
- Rule: Simplification
- Evidence: `.priority { padding: 3px; margin: -3px; border-radius: var(--radius); }` repeats the box rules of `.quiet` (lines 467-470). This keeps the slot the same size with and without `.quiet`, but the two rule sets can drift apart.
- Fix: Optional. Move the shared box model into one rule (for example `.quiet, .priority { … }`), or add a comment that the two must stay in step.

## Learnings candidates
- none
