## Reviewer: practices (PRAC), round 2
## Scope checked
The fix diff 05b6a01..f4a5114 in /Users/nacx/src/git-worktrees/dayplan-dependencies, checked against round-1 PRAC-1/2/3 and FX-1..FX-6. Files: apphttp.go and its test, core/planner.go (SearchLinkCandidates), the harness helper move, LinkPopover.svelte and its test, TaskLinks.svelte, lib/day.ts, lib/links.ts, stores/tasks.svelte.ts and its test, the proto and ADR renumber. I read the TypeScript stack checklist (effect dependencies, cleanup, async error paths). I ran `make lint` in the worktree: exit 0, no new violations. I relied on checks.md for test, build and e2e results (all exit 0, no `status=499` lines left).

All round-1 PRAC findings are resolved:
- **PRAC-1:** the search effect now keys on task ID, day time and a role:taskId links key. It returns a cleanup that aborts the search, and the store chains the caller's signal into its own controller. The `{ signal: search.signal }` listener option removes the listener once the store's controller aborts, so a superseded search leaves nothing behind. Tests cover rerender with no new search and abort on unmount.
- **PRAC-2:** a 499 response or a cancelled request context is logged at Debug. Real 4xx and 5xx responses are still logged at Error. A test covers it.
- **PRAC-3:** `canonicalUUID(q.For)` runs before the lookup and returns ErrInvalid. Tests cover an empty ID, a non-UUID and an upper-case UUID.
- **Others:** the helper move into the harness is mechanical, with no assertion changes. No references to 0017 as task-links remain in the repo.

## Findings
### PRAC-1 [minor] The popover's "would create a cycle" flags no longer refresh when another task's links change
- Where: ui/src/lib/components/LinkPopover.svelte:474 (`linksKey`), 484-500
- Rule: TypeScript stack checklist, "effect dependencies correct". AC-19 is an indirect cycle (settled.md, design entry).
- Evidence: the search now re-runs only when the selected task's own links change. Whether a candidate closes a cycle also depends on links between other tasks. Before this fix, the effect re-ran on every re-render (rebuilt objects), so it caught those changes by accident. Failure scenario:
  1. The popover is open on A, and A is blocked by B.
  2. Another window or client links B blocked by C.
  3. A's links are unchanged, so no new search runs and C is still offered as enabled.
  4. Choosing it makes A depend on C. C is not a valid choice, because the core treats it as closing a cycle (AC-19).
  5. The core rejects the link with an error and the prediction rolls back.
  The core stays the authority, so nothing is corrupted. This only happens with more than one client, so it is minor.
- Fix: also re-search when a change event touches a task that is a candidate or linked to one. The simplest form keys the effect on a store link revision counter that `#render` bumps only when some link set changes. Otherwise, record it as accepted (the server rejects it, and the user sees the error).

### PRAC-2 [minor] Doc comments rewrapped past the line width
- Where: api/dayplan/v1/planner.proto:197 (about 150 characters), internal/core/planner.go:518
- Rule: the surrounding comments are wrapped at 100 columns. Lint does not enforce this.
- Evidence: the rewritten SearchLinkCandidates comment adds "Returns at most 20 tasks; …" to a line that already ends near column 100. The ADR renumber left the `apply` comment line over-long as well. The proto comment also flows into the generated planner.pb.go, connect.go, planner_pb.ts and openapi.yaml.
- Fix: rewrap both comments to the file's width and regenerate.

## Learnings candidates
- A UI read whose result depends on graph state beyond the selected entity (here, cycle detection over other tasks' links) should be keyed on a store-level revision, not on the selected entity's fields. Otherwise a dependency fix like FX-3 silently narrows freshness. This is a candidate for the typescript stack learnings.
