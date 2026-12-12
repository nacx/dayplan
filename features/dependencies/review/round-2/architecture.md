## Reviewer: architecture
## Scope checked
I re-reviewed the round 2 fix range 05b6a01..f4a5114, covering FX-1 and FX-5 as the verdict's re-review scope asked. I also looked at the architectural side of FX-2, FX-3 and FX-4. I checked the diff against design.md, settled.md, implementation-notes.md ("Review round 1 fixes"), round-1/verdict.md and the brain's conventions.md. Commands run:
- `git diff 05b6a01..HEAD`
- a grep for leftover "0017" references in the worktree (.go, .ts, .svelte, .proto, .md, .yaml)
- `git ls-tree` of `docs/adr` on drag-reorder, main, scheduling and dock-badge

I did not re-run the gates. round-2/checks.md reports lint, test, build, e2e and check all passing.

## Findings
No findings.

- **FX-1 (ADR renumber):** done. The file is now `/Users/nacx/src/git-worktrees/dayplan-dependencies/docs/adr/0018-task-links.md`, and its heading is now "# 18.".
  - Nothing committed still says "0017". The regenerated Go, TS and OpenAPI all say 0018.
  - drag-reorder keeps `0017-explicit-neighbour-moves.md`.
  - 0018 is not used on main, scheduling, dock-badge or drag-reorder.
- **FX-5 (shared helpers):** done.
  - `LINK_GROUPS` and `roleLabel` are now in `ui/src/lib/links.ts`, and `otherDayLabel` is in `ui/src/lib/day.ts`.
  - TaskLinks no longer has a `<script module>` export, so LinkPopover no longer imports from another component.
  - Both components now import only from lib modules, and the old `dayOf` duplicates are gone.
  - `day.test.ts` and `links.test.ts` cover the new helpers.
- **FX-2:** the generic helpers `SetTitle` and `PendingCount` now live in `test/acceptance/harness/helpers.go`, as the "Shared acceptance helpers" convention requires.
  - They take `testing.TB` and are added at the end of the file, which keeps the merge with drag-reorder simple. implementation-notes.md records the divergence.
  - The copies in the feature folders are gone.
- **FX-3:**
  - The "cancelled call is only a debug log" handling sits in the HTTP adapter (`apphttp.Route`), where request logging already lives. It is not in the core or in connectapi, and it is unit-tested in apphttp_test.go.
  - The UI's cancellation goes through the store's existing `searchCandidates`, now with an optional `AbortSignal`. The component never touches the client directly.
  - The store unhooks its abort listener through `search.signal`, so the listener does not leak.
- **FX-4:** the core now rejects a non-canonical ID itself (`canonicalUUID` → `ErrInvalid`) before the lookup, matching `validPair`. This follows "the core never trusts the adapter", and the core has unit tests for it.

The dependency rules still hold. The changes add no new imports across layers, and the UI still reaches the core only through the generated client via TaskStore.

## Learnings candidates
- `conventions.md:79` in the brain is now out of date. It gives "dock-badge's `pendingCount`" as an example of a feature-specific helper, and its list of harness helpers has neither `SetTitle` nor `PendingCount`. After this feature lands, update that list and replace the example, since `pendingCount` is now `harness.PendingCount`.
- (Repeated from round 1, still open) Before picking an ADR number, scan every in-flight sibling branch with `git ls-tree <branch> docs/adr/`. Avoid putting ADR numbers in proto doc comments, because a renumber then forces a regen.
