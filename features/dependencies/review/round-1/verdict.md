# Round 1 verdict: FIX
All checks are green, and every AC is met according to the spec reviewer. I confirmed by reading the code that the core paths are sound. Two major findings hold up: the ADR number 0017 is already taken, and generic acceptance helpers are copied into feature folders. Both must be fixed. I added a few cheap minor fixes to this round, because each one is a one-line or near-mechanical change, or it removes noise from production. Nothing needs a human decision, and nothing shows that the design or spec is wrong.

## Fix brief

### FX-1 (from ARCH-1) Renumber ADR 0017 to 0018
- **Where:** `docs/adr/0017-task-links.md`. It is referenced in:
  - `api/dayplan/v1/planner.proto:657`, plus the generated Go, TS and OpenAPI
  - `internal/core/links.go:29`, `internal/core/planner.go:515`, `internal/core/undo.go:33`
  - `ui/src/lib/links.ts:17`
  - `docs/architecture.md:63,74,86`
- **Problem:** the `drag-reorder` branch, which has been through learn and lands first, already has `docs/adr/0017-explicit-neighbour-moves.md`. The brain's architecture.md and abstractions.md also use "ADR 0017" to mean moves. I checked main, scheduling, dock-badge and drag-reorder: 0018 is free on all of them.
- **Expected outcome:**
  - The file is `docs/adr/0018-task-links.md`, and its title and number are updated inside it.
  - Every reference above, including settled-decision wording that the code cites, says 0018.
  - `make gen` has been re-run so the generated code matches, and `make check` is clean.
  - The renumber is recorded in implementation-notes.md.

### FX-2 (from CONS-1) Move the generic acceptance helpers into the harness
- **Where:**
  - `test/acceptance/dependencies/helpers_test.go:100` (`setTitle`) and `:114` (`pendingCount`)
  - The copies in `test/acceptance/today-list/helpers_test.go:55` (`setTitle`) and `test/acceptance/dock-badge/helpers_test.go:34` (`pendingCount`)
- **Problem:** this breaks the convention "Shared acceptance helpers" (generic helpers live in `test/acceptance/harness/helpers.go`). `pendingCount` is now an identical copy in two places, and `setTitle` is a near-copy in two places.
- **Expected outcome:**
  - `harness.SetTitle` and `harness.PendingCount` exist, taking `testing.TB` like the other harness helpers.
  - All three feature folders use them, and the local copies are deleted.
  - Add the new functions at the end of `helpers.go`, so they merge cleanly against drag-reorder's identical copy of that file. Note the new divergence in implementation-notes.md next to the existing `Related` note.
  - `mustUpserted` (a fatal-on-missing wrapper used only by this feature) and `wantCode` (no function copy exists elsewhere) can stay.
  - No assertion is removed or weakened. The acceptance tests are unchanged except for the helper names.

### FX-3 (from PRAC-1, PRAC-2) Extra candidate searches, and ERROR logs for cancelled requests
- **Where:**
  - `ui/src/lib/components/LinkPopover.svelte:86-97` (search `$effect`)
  - `ui/src/lib/stores/tasks.svelte.ts` `searchCandidates`
  - `internal/adapter/apphttp/apphttp.go:83-85`
- **Problem:**
  - The search effect re-runs on every change to the identity of `task.links`. `#render` rebuilds the predicted task objects on each render, so one link action sends about 4 searches.
  - Each superseded search is aborted, and the server returns 499. The middleware logs every status ≥ 400 with `logger.Error`, so type-ahead writes ERROR lines in production as part of normal use. checks.md shows these lines in the e2e log.
  - The effect has no cleanup, so closing the popover leaves the last search running.
- **Expected outcome:**
  - The effect depends on the content of the links (for example a key built from role and task ID), not on the object's identity. A link action re-searches at most once per real change to the links.
  - Closing or unmounting the popover aborts its in-flight search.
  - A request the client cancelled (status 499 / context cancelled) is logged at Debug or not at all. Real 4xx and 5xx responses are still logged at Error.
  - The e2e log no longer shows `SearchLinkCandidates status=499` ERROR lines.

### FX-4 (from PRAC-3) Core search must check that the task ID is canonical
- **Where:** `internal/core/planner.go:455` (`SearchLinkCandidates` calls `s.get(q.For)` without checking the ID)
- **Problem:** this breaks the convention "the core never trusts the adapter". Protovalidate's `string.uuid` accepts upper case, so a malformed or upper-case ID returns NOT_FOUND where INVALID_ARGUMENT is expected. LinkTasks and UnlinkTasks already check through `validPair`.
- **Expected outcome:**
  - A non-canonical `For` returns `ErrInvalid` before the lookup, the same way `validPair` does.
  - A core unit test covers this case.

### FX-5 (from ARCH-3, UI-1 part) Shared link presentation helpers in lib
- **Where:**
  - `ui/src/lib/components/LinkPopover.svelte:38` imports `LINK_GROUPS` from `TaskLinks.svelte`'s `<script module>`
  - The `dayOf(t)` function is byte-for-byte the same in `LinkPopover.svelte:159` and `TaskLinks.svelte:68`
- **Problem:** this feature introduced duplicated presentation logic and made one leaf component depend on another.
- **Expected outcome:**
  - The role → label table lives in `ui/src/lib/links.ts`.
  - The other-day label lives in `ui/src/lib/day.ts`, for example `otherDayLabel(t, viewed)`.
  - Both components import from those lib modules, and the behaviour is unchanged.

### FX-6 (from API-3) Document that the query is trimmed
- **Where:** `api/dayplan/v1/planner.proto`, the `query` field of SearchLinkCandidatesRequest (around lines 194-199 and 654-655)
- **Expected outcome:**
  - The comment says that leading and trailing spaces are ignored and that a blank query lists the tasks of `day`.
  - Code is regenerated in the same pass as FX-1.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| API-2 | minor | Some documented error codes are never asserted through the API | The behaviour exists and the core tests it (`links_test.go:277,317`). The shared `toConnectError` mapping is already exercised. Worth adding later; not needed now. |
| ARCH-2 | minor | `step.touched` and `Service.result` placed in links.go | A pure move with no behaviour change. Low value compared with the churn. |
| CONS-2 | minor | A third date formatter in the UI | Only partial overlap (the heading adds Yesterday/Tomorrow). The reviewer marked the fix optional. |
| SPEC-1 | minor | Footer hint `l link` was not asked for | Matches the existing footer hints and is harmless. Keep it. |
| SPEC-2 | minor | `predictLink` for an identical link returns a new map | The UI cannot reach it, because the popover turns a same-kind pick into an unlink. |
| SPEC-3 | minor | Link glyph may linger briefly after an optimistic delete of the only linked task | Verified: the optimistic `delete` does not remove the neighbours' `links`. The glyph disappears when the local server event arrives, within milliseconds, and the blocked state is already correct. |
| TEST-1 | minor | No e2e test for the rollback notice when the core rejects a link | Not an AC gap. vitest and the core tests cover it. |
| UI-1 (kbd part) | minor | `kbd` styling hand-written again in LinkPopover | Cosmetic. Better handled when a shared kbd style or token is introduced. |
| UI-2 | minor | Hard-coded sizes next to existing tokens | Cosmetic. Add a `--text-xs` token in a later polish pass. |
| UX-1 | minor | "No matching tasks" shown with an empty filter on an empty day | Wording polish. The spec's quiet line is still acceptable. |
| UX-2 | minor | A failed candidate search leaves the stale list with no sign | Failures are local-only and rare, and failing quietly is consistent with type-ahead. Record it as intended if it comes up again. |
| UX-3 | minor | The unlink glyph in the expanded row can't be reached by keyboard | Matches the other row buttons (`tabindex=-1`). The keyboard path exists through the popover (AC-18). |

## Rejected
| ID | Reason |
|---|---|
| API-1 | AC-11 in the spec requires NotFound for an unknown or deleted task named by a link, and the design approved NOT_FOUND for both IDs. Recorded below as a learnings candidate for the conventions instead. |

## Re-review scope for next round
- **architecture:** FX-1, FX-5
- **consistency:** FX-2, FX-5
- **practices:** FX-3, FX-4
- **api:** a light check of FX-1 and FX-6, because the proto changed and code was regenerated

## Learnings candidates
- **ADR numbering (conventions › ADRs).** Before picking an ADR number, scan every in-flight sibling branch (`git ls-tree <branch> docs/adr/`), not just the worktree and main. Don't hard-code ADR numbers in proto doc comments: a renumber then forces a regen. (ARCH-1; already in the dependencies learnings-inbox.)
- **Error code split (conventions › Errors).** Say how an RPC that names two tasks as peers (LinkTasks/UnlinkTasks) classifies its second ID. Dependencies uses NOT_FOUND for both IDs, as AC-11 requires, which differs from the MoveTask exemplar (FAILED_PRECONDITION for referenced tasks). Record this as an explicit exception or rule. (API-1)
- **Pagination (conventions › API / Protobuf).** Record the "bounded type-ahead" exception from ADR 0018: `page_size` is clamped, there is no page token, and the cap is 20 or less. (API)
- **Svelte effects (conventions › TypeScript › State).** Effects that start I/O must key on content, not on object identity, because `#render` rebuilds predicted task objects on every render. Effects that start requests must abort them in cleanup. (PRAC-1)
- **Logging.** Requests the client cancelled (499) are not errors. Any UI that cancels requests (type-ahead) depends on this. (PRAC-2)
- **abstractions.md.** Add the new reusable units:
  - Go: `domain.Link`, `Pair`, `PairOf`, `LinkRole`, `Reaches`, `Blocked`; `core.Relations`, `linkGraph`, `linkChange` and the step link maps; `Store.LoadLinks`, `Mutation.LinkUpsert` and `LinkRemove`.
  - UI: `placePopover`, `Popover.svelte`, `links.ts` (`isBlocked`, `predictLink`, `predictUnlink`, plus the role labels after FX-5), `shortDay` and the other-day label helper, `LinkPopover`, `TaskLinks`.
  - Add `links.ts` to the "Prediction mirrors" list (it mirrors `domain.Blocked` and `Link.Role`). (CONS)

Files used:
- /Users/nacx/src/dayplan/.factory/features/dependencies/review/round-1/ (reviewer reports and checks.md)
- /Users/nacx/src/dayplan/.factory/features/dependencies/spec.md
- /Users/nacx/src/dayplan/.factory/features/dependencies/settled.md
- /Users/nacx/src/dayplan/.factory/features/dependencies/implementation-notes.md
- Worktree: /Users/nacx/src/git-worktrees/dayplan-dependencies
