## Reviewer: practices
## Scope checked
I reviewed the diff b449b40..HEAD in /Users/nacx/src/git-worktrees/dayplan-dependencies. That covered the domain link rules, the link graph in the core, the cycle check, how events are widened to neighbours, Snapshot `related`, candidate search, undo steps, the SQLite store and migration 0002, the adapter mapping, the proto validation, the UI store (link/unlink ops, `#loadRange`/`#subscribe`/`#replay`, UndoMirror `also`), and the LinkPopover, Popover, TaskLinks, TaskRow and TaskList components. I checked them against conventions.md, settled.md, ADR 0017 and the go/typescript/protobuf stack checklists. I ran `go vet ./internal/... ./test/...` (clean). I relied on checks.md for `make lint`, test, e2e and check, which all exit 0, so I didn't re-run them.

I looked closely at these and found no bug in them:
- **Cycle-check invariant:** links that become live only come from written links or from tasks brought back. Links whose ends are deleted can't hide a cycle, because bringing the task back runs `checkCycles`.
- **Event widening:** the relations captured before the step (`rel0`) against `affected`.
- **UI revisions:** the base revision only moves on stream events. So the widened neighbours sent on the stream for delete and complete aren't lost behind the shorter RPC answer.
- **SQL:** the pair delete-then-insert runs in one transaction.
- **Undo that would bring back a cycle:** the step stays on the stack, which ADR 0017 settles.

## Findings
### PRAC-1 [minor] LinkPopover sends extra candidate searches for each link, and closing the popover doesn't cancel a search
- Where: ui/src/lib/components/LinkPopover.svelte:86-97, ui/src/lib/links.ts:58-62 (`withLink` builds a new object)
- Rule: TypeScript checklist, "effect dependencies correct … cleanup subscriptions/timers"
- Evidence: the search effect re-runs whenever the `task` prop changes identity (`void task.links`). While a link op is pending, `TaskStore.#render` runs `predictLink` again on every render. That builds a new Task object for both ends each time, so any render (another op, a stream event, the op settling) starts a new search. One Enter in the popover sends about 4 searches:
  1. `query = ""` resets the filter.
  2. The predicted task.
  3. The answered task from LinkTasks.
  4. The task in the base once the stream event lands.

  Each newer search aborts the older one. Results stay correct, but every keystroke or link pays extra RPCs. Every aborted search also logs `ERROR api call failed … status=499` (see PRAC-2), which checks.md shows in the e2e log. The effect also has no cleanup, so closing the popover leaves the search running until `TaskStore.stop()`.
- Fix:
  - Make the effect depend on something stable, such as a key built from `task.links` (role:taskId joined), not on the object's identity.
  - Return a cleanup from the effect that aborts its own search, for example by having `searchCandidates` take or return an AbortController.

### PRAC-2 [minor] Requests the client cancelled are logged at ERROR, and type-ahead makes that routine
- Where: internal/adapter/apphttp/apphttp.go:83-85 (unchanged), triggered by ui/src/lib/stores/tasks.svelte.ts `searchCandidates` (abort on supersede)
- Rule: conventions.md › Logging, "Logging is minimal"
- Evidence: every superseded SearchLinkCandidates request ends with status 499. The middleware logs any status ≥ 400 with `logger.Error`. Before this feature, cancellation only happened at shutdown. Now each keystroke in the link filter can write an ERROR line in production. checks.md shows these lines in the e2e run.
- Fix: log 499 (the client closed the request, or the context was cancelled) at Debug or not at all, and keep Error for real 4xx/5xx. Alternatively, cut down the superseded requests as in PRAC-1.

### PRAC-3 [minor] SearchLinkCandidates doesn't check that `For` is a canonical UUID in the core
- Where: internal/core/planner.go:851 (`s.get(q.For)`)
- Rule: conventions.md › Validation, "The core never trusts the adapter: client-chosen IDs … are validated in the core too"
- Evidence: LinkTasks and UnlinkTasks check their IDs with `canonicalUUID` through `validPair`, but SearchLinkCandidates passes `q.For` straight to `get`. A malformed or upper-case ID gives NOT_FOUND, not INVALID_ARGUMENT. Protovalidate's `string.uuid` accepts upper case, so the API can reach this path. Nothing is stored, so nothing is corrupted: only the error code differs.
- Fix: check `canonicalUUID(q.For)` and return `ErrInvalid`, as `validPair` does.

## Learnings candidates
- Svelte effects that re-run on a task prop's identity: the store's `#render` rebuilds predicted ops on every render, so predicted objects get a new identity each time. Effects that start I/O should key on content, not on object identity. Candidate rule under TypeScript › State.
- The apphttp middleware treats status 499 (client cancelled) as an ERROR. Any UI feature that cancels requests (type-ahead) should expect this until the logging is fixed. Candidate note under Logging.
