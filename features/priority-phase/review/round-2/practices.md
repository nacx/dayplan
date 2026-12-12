## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I reviewed diff fc24da0..HEAD (a2d3cdc) in /Users/nacx/src/git-worktrees/dayplan-priority-phase, which covers the following:
- the SetPriority nil-priority guard in /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/adapter/connectapi/server.go
- removal of convert_test.go
- the undo.go comment fix
- the acceptance helpers moved into /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/harness/helpers.go, plus the call sites updated to match
- the new no-op-inside-run case for AC-5
- the TaskRow.svelte CSS consolidation and the dimmed dot on completed tasks

I ran `go vet ./internal/... ./test/...` and it was clean. I read round-2/checks.md: lint, test, test-e2e, build and check all exit 0. I checked each part of the diff against conventions.md, settled.md and the go/typescript review checklists.

Notes on what I verified:
- **Nil-priority guard:** the guard in server.go runs before `GetPriority()`, so an omitted priority can never be read as UNSPECIFIED and clear the task. AC-7 has an acceptance case for an omitted priority (/Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/priority/errors_test.go:57). The error wraps `core.ErrInvalid`, so it maps to INVALID_ARGUMENT through the existing `toConnectError`.
- **Deleted convert_test.go:** conventions.md:80 (ADR 0010) says adapter mapping is tested only through `test/acceptance`, never by adapter unit tests. The deletion follows that rule, and AC-7 covers rejection of undefined priority values.
- **Moved harness helpers:** `SnapshotRange` handles paging correctly. It takes the revision from the first page, stops when the page token is empty, and fails the test after 10,000 pages instead of looping forever. `Snapshot.Equal` compares tasks with `proto.Equal`. `SameTasks` correctly ignores revision. I found no behaviour change compared with the per-package helpers it replaces.
- **TaskRow.svelte CSS:** the padding, margin and radius rules are now shared by `.quiet` and `.priority` without changing the result. The hover background now also applies to a filled dot, which is consistent with it being clickable. On completed tasks only the filled dot is dimmed (`:not(.quiet)`), so the empty ring still uses the quiet-control opacity and the two rules don't stack.

## Findings
No findings.

## Learnings candidates
- none
