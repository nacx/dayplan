# Review summary: dependencies

## Round 1 (range b449b40..05b6a01) — FIX
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| architecture | 0 | 1 | 2 |
| consistency | 0 | 1 | 1 |
| practices | 0 | 0 | 3 |
| security | 0 | 0 | 0 |
| test | 0 | 0 | 1 |
| spec | 0 | 0 | 3 |
| api | 0 | 0 | 3 |
| ux | 0 | 0 | 3 |
| ui | 0 | 0 | 2 |
Fixed (f4a5114): FX-1 ADR 0017→0018 (ARCH-1), FX-2 SetTitle/PendingCount into harness (CONS-1), FX-3 search effect keyed on content + abort + 499 logged at Debug (PRAC-1/2), FX-4 canonical UUID in search (PRAC-3), FX-5 role labels/other-day label in lib (ARCH-3, UI-1 part), FX-6 trimmed query documented (API-3).
Deferred: API-2, ARCH-2, CONS-2, SPEC-1, SPEC-2, SPEC-3, TEST-1, UI-1 (kbd), UI-2, UX-1, UX-2, UX-3. Rejected: API-1 (NOT_FOUND for both IDs is required by AC-11 and was approved in design).

## Round 2 (range 05b6a01..f4a5114, spec full range) — DONE
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| architecture | 0 | 0 | 0 |
| consistency | 0 | 0 | 0 |
| practices | 0 | 0 | 2 |
| api | 0 | 0 | 1 |
| spec | 0 | 0 | 1 |
Fixed: none. Deferred: comment width at planner.proto:197 and planner.go:515 (PRAC-2/API-1, merged; fix at PR prep), stale cycle flags in the popover with multiple clients (PRAC-1; core rejects and rolls back). Rejected: SPEC-1 r2 (499→Debug logging is FX-3 infrastructure; mention in PR).

## Deferred items (to track)
- Rewrap doc comments to 100 cols (planner.proto:197, planner.go:515), `make gen`. Recommended before opening the PR.
- Popover cycle flags: key the search on a store-level link revision (multi-client staleness).
- Acceptance tests for SearchLinkCandidates impossible date / deleted task, and Undo recreating a cycle (API-2).
- Move `step.touched` → undo.go, `Service.result` → planner.go (ARCH-2).
- UI polish: shared kbd style, `--text-xs` token, empty-day "No matching tasks" wording, quiet failed-search sign, keyboard-reachable unlink glyph (UI-1, UI-2, UX-1..3); App.svelte date formatter reuse (CONS-2).
- Optimistic delete leaves a neighbour's link glyph until the server event (SPEC-3, ms); `predictLink` no-op identity (SPEC-2); e2e for core-rejected link notice (TEST-1).

## Final checks (f4a5114)
make lint 0 · make test 0 · make build 0 · make test-e2e 0 (50 passed, no 499 ERROR lines) · make check clean.
Human-only: the real-app popover checks listed in implementation-notes.md (slice 7).
