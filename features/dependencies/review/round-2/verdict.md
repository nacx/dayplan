# Round 2 verdict: DONE

All checks are green: lint, test, build, e2e (50 passed, no `status=499` ERROR lines) and `make check`. All six round-1 fix items (FX-1 to FX-6) are confirmed resolved by their re-review owners, and architecture and consistency found nothing new. Three minor findings came in. I checked each one myself. None is blocking or major, so none justifies another round. Nothing repeats from round 1.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-2, API-1 (merged) | minor | Doc comments wrapped past 100 columns | **Verified:** `api/dayplan/v1/planner.proto:197` is about 150 columns and `internal/core/planner.go:515` (the `apply` comment, after the ADR renumber) is 122 columns. Both break the conventions "Comment width" rule. The change is comment-only, so it doesn't need a review round. **Recommended:** fix it mechanically during PR prep: rewrap both comments at about 100 columns, optionally change "spaces" to "whitespace" (the core uses `strings.TrimSpace`), re-run `make gen`, and confirm `make check` is clean. |
| PRAC-1 | minor | Popover "would create a cycle" flags go stale when another client changes other tasks' links | **Verified:** `LinkPopover.svelte:78,95` keys only on the selected task's own `linksKey`. The spec already covers this case at spec.md:95: the core rejects "a cycle that the UI didn't know about yet", the link rolls back and the user sees a notice. The core stays the authority, so no data is corrupted, and it only happens with more than one client. A store-level link revision key would close the gap. Do that later if it ever matters. |
| (carried from round 1) | minor | API-2, ARCH-2, CONS-2, SPEC-1(r1), SPEC-2, SPEC-3, TEST-1, UI-1 kbd, UI-2, UX-1, UX-2, UX-3 | Unchanged from the round-1 verdict. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 (r2) | Not a defect. The 499→Debug logging was required by round-1 FX-3: it is the supporting infrastructure for the spec's cancelled type-ahead searches, and it changes nothing users see. Mention it in the PR description, as the reviewer suggested. |

## Re-review scope for next round
None (DONE).

## Learnings candidates
- **conventions.md (Shared acceptance helpers).** Add `SetTitle` and `PendingCount` to the harness helper list. Line 79 uses "dock-badge's `pendingCount`" as its example of a feature-specific helper, so replace it with a current one such as dependencies' `mustUpserted`. (ARCH)
- **ADR numbering.** Before picking an ADR number, scan every in-flight sibling branch (`git ls-tree <branch> docs/adr/`). Don't hard-code ADR numbers in proto doc comments. The 0017 gap on this branch is drag-reorder's ADR. (ARCH, repeated from round 1)
- **TypeScript state / effects.** Effects that start I/O should key on content, not on object identity, and must abort their requests in cleanup (round 1). A follow-on point: if a read's result depends on graph state beyond the selected entity (here, cycle flags over other tasks' links), key it on a store-level revision. Otherwise narrowing an effect's dependencies silently reduces how fresh the result is. (PRAC-1, r1 and r2)
- **Comment width.** Reviewer-requested doc edits easily break the 100-column rule, because `buf format` does not reflow comments. Consider a cheap lint check for proto comment width. (API-1, PRAC-2)
- **Logging.** Requests the client cancelled (499 or context cancelled) are logged at Debug, not Error. (r1)
- Round-1 items still to promote: the error-code split for peer IDs (NOT_FOUND for both IDs in Link/Unlink, an exception to the MoveTask exemplar), the bounded type-ahead pagination exception (ADR 0018), and the abstractions.md entries listed in round 1 (now including `LINK_GROUPS`/`roleLabel` in `links.ts`, `otherDayLabel` in `day.ts`, and `harness.SetTitle`/`PendingCount`).

Files used:
- /Users/nacx/src/dayplan/.factory/features/dependencies/review/round-2/ (architecture.md, consistency.md, practices.md, api.md, spec.md, checks.md)
- /Users/nacx/src/dayplan/.factory/features/dependencies/review/round-1/verdict.md
- /Users/nacx/src/dayplan/.factory/features/dependencies/spec.md
- /Users/nacx/src/git-worktrees/dayplan-dependencies/api/dayplan/v1/planner.proto
- /Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/planner.go
- /Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/components/LinkPopover.svelte
