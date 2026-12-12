## Reviewer: consistency & duplication
## Scope checked
Read the conventions and abstractions catalogue. Read the new Go (`domain/link.go`, `core/links.go`, `core/undo.go`, `core/core.go`), the UI (`links.ts`, `popover.ts`, `Popover.svelte`, `day.ts`) and the acceptance helpers. Grepped the codebase for same-named or near-same helpers (`pendingCount`, `setTitle`, `wantCode`, date formatting, `sortTasks`). Did not run tests or linters.

## Findings
### CONS-1 [major] Generic acceptance helpers copied into a feature folder instead of the harness
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/test/acceptance/dependencies/helpers_test.go:100` (`setTitle`) and `:114` (`pendingCount`). Possibly `mustUpserted` at `:208`, which duplicates `harness.Upserted`, and `wantCode` at `:218`.
- Rule: conventions.md, Testing, "Shared acceptance helpers": a new generic helper goes in `test/acceptance/harness/helpers.go`, not in a feature folder. Feature folders keep only feature-specific helpers.
- Evidence:
  - `pendingCount` is now an identical copy of `test/acceptance/dock-badge/helpers_test.go:34`.
  - `setTitle` is a near-copy of `test/acceptance/today-list/helpers_test.go:55`.
  - That makes three near-copies across features for `setTitle`'s family and two for `pendingCount`. The diff also migrated today-list and dock-badge to the harness without moving these.
  - `mustUpserted` looks like `harness.Upserted` plus a fatal on nil, so it duplicates an existing harness helper.
- Fix: move `PendingCount` and `SetTitle` into `harness/helpers.go` and delete the three copies. Either make `harness.Upserted` fatal-on-missing, or document why `mustUpserted` differs. Check whether `wantCode` is also duplicated elsewhere (for example, as inline `connect.CodeOf` checks) and move it too if it is.

### CONS-2 [minor] A third date formatter in the UI
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/day.ts:31` (`shortDay`), against `ui/src/App.svelte:38-52`.
- Rule: conventions.md, "reuse before writing new".
- Evidence: `App.svelte` builds "Tue, Dec 1" with its own `short()` helper and the same `weekday: "short"` and `month: "short", day: "numeric"` options. `shortDay` formats the same shape from a `PbDate`. The two are not shared, and the heading adds Yesterday/Tomorrow, so this is only partial overlap.
- Fix: optionally have `App.svelte` build its string from `shortDay(toPbDate(day))`, or leave it as is.

## Learnings candidates
- abstractions.md is missing the new reusable units:
  - Go: `domain.Link`, `Pair`, `PairOf`, `LinkRole`, `Reaches`, `Blocked`; `core.Relations`, `linkGraph`, `linkChange` and the step link maps; `Store.LoadLinks`, `Mutation.LinkUpsert` and `LinkRemove`; `ErrPrecondition` is listed already.
  - UI: `placePopover`, `Popover.svelte`, `links.ts` (`isBlocked`, `predictLink`, `predictUnlink`), `shortDay`, `LinkPopover` and `TaskLinks`.
  - Conventions: add `links.ts` to the "Prediction mirrors" list (↔ `domain.Blocked` and `Link.Role`).
- The `#loadRange` extraction listed in settled.md is present in the diff (`tasks.svelte.ts:237`). The convention "watch → baseline → snapshot helpers shared, never copied" appears satisfied.
