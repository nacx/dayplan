## Reviewer: spec compliance (SPEC)
## Scope checked
I traced every AC through the diff b449b40..HEAD: proto, connectapi server and convert, core planner and undo, the domain `Priority.Valid` and `WithPriority`, the TaskList and TaskRow UI, tokens.css, and the acceptance and e2e spec files. I also read the round-2 checks, which show lint, unit, acceptance, e2e (48/48), build and check all green. I did not re-run anything. Read-only.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `internal/core/planner.go:277-302` calls `WithPriority`, which changes only `Priority` and `UpdatedAt`. The server returns the task at `internal/adapter/connectapi/server.go:145-164`. `test/acceptance/priority/priority_test.go` covers it. |
| AC-2 | met | `planner.go:277-302` accepts every level, including none, and `Priority.Valid` at `internal/domain/task.go:33` covers the range. |
| AC-3 | met | The change goes through `s.apply` with persist, and the harness `Restart` is in `test/acceptance/harness/harness.go`. |
| AC-4 | met | `planner.go` sets `st.kind = stepPriority` and the step goes through the normal undo/redo path. |
| AC-5 | met | `undo.go` `merges`: a `stepPriority` run on the same task merges, and a different task starts a new step. The acceptance test includes the no-op-inside-run case. |
| AC-6 | met | The early return at `planner.go:~290` has no `apply`, so there is no push and no event. The history is not unsealed, so Undo undoes the previous action. |
| AC-7 | met | `Server.SetPriority` rejects a nil priority at `server.go:147`, and `priorityFromProto` rejects unknown values. The core checks `validClient` and `Valid`. The proto has `uuid`, `required` and `defined_only`. NotFound comes from `s.get`. |
| AC-8 | met | The change goes through `apply`, which publishes the event to `WatchChanges`, and the acceptance suite covers it. |
| AC-9 | met | `Complete` and `Reopen` don't touch `Priority`. |
| AC-10 | met | `TaskList.svelte` handles `case "p"` and `case "P"`. Both are guarded by `selected < 0`, and `P` also requires `shiftKey`. The existing text-field guard applies, and the e2e spec covers the cycle. |
| AC-11 | met | `TaskRow.svelte:~257-272` renders the dot as a button, with `.quiet` applied when the priority is none. `.row:hover .quiet` and `.row.selected .quiet` (lines 514-515) show the ring. The click handler calls `stopPropagation()` and `onpriority`, which cycles forward. The dot sits under `{#if !editing}`. |
| AC-12 | met | `aria-label` and `title` both read "Priority: {low\|medium\|high}". `tokens.css` defines three distinct tokens for light and dark. |
| AC-13 | met | `store.setPriority`, the optimistic `UndoMirror` and Cmd+Z/Cmd+Shift+Z are covered in `ui/src/lib/stores/tasks.test.ts` and in `test/e2e/priority.spec.ts`. |
| AC-14 | met | `tasks.test.ts` has the rollback test, and the e2e spec has a fault-injection test. |
| AC-15 | met | `TaskList.svelte` adds `<kbd>p</kbd> priority` to the footer. |

Edge cases: completed tasks keep their priority and the dot is dimmed (`TaskRow.svelte:508`). Deleting and then undoing is handled by the existing delete/undo. Priority does not touch order, sort, filter or the badge. All edge cases are met.

Non-goals: no `SetPhase`, no direct-set keys, no filter change and no sorting change. Phase behaviour is untouched. None were implemented.

## Findings
No findings.

Notes, none of them blocking. The deviations in `implementation-notes.md` that touch behaviour are all in `settled.md`: the `#version`-guarded seal restore, AC-13 without a reload, and the `optional`/`required` priority field. The `UpdateTask` edit-session doc change (an Undo or Redo now ends the session's step) is an intended consequence of ADR 0013's amendment. It was not in the spec text, but it is tied to the sealing that AC-5 needs and is recorded in `settled.md`. The `UpdateTask` sealing is user-visible but only affects when notes edits coalesce.

## Learnings candidates
- none
