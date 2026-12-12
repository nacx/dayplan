## Reviewer: consistency & duplication
## Scope checked
I read the round-2 diff (38ea198..HEAD) and `settled.md`. I read the abstractions catalogue. I grepped the worktree for `kbd` styles, `MoveTaskRequest{`, `sameDay`/`SameDay` and `move` helpers. I did not run the build or the tests.

## Findings
### CONS-1 [minor] A second raw `MoveTask` test helper stays next to the new `harness.Move`
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/acceptance/drag-reorder/helpers_test.go:58 and /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/acceptance/harness/helpers.go:311
- Rule: `abstractions.md` "shared acceptance helpers": feature folders keep only feature-specific helpers.
- Evidence: round 2 moved `sameDay` and `moveTo` into the harness as `SameDay` and `Move`. `drag-reorder`'s `move(moveReq)` still builds a `MoveTaskRequest` and calls `MoveTask` itself. It carries `moveReq` fields that `Move` lacks, such as a session, so it is a superset rather than a copy. The two near-copies are therefore a deliberate split, not a clear duplicate.
- Fix: optional. If `drag-reorder` can express its calls through the harness, make `move` a thin wrapper. Otherwise leave it as is.

Round 2 cleaned up the duplication it addressed:
- The three copies of the `kbd` CSS moved to one global rule in `tokens.css`.
- The three hints footers moved to one `Hints` component.
- `sameDay` is no longer duplicated between the `calendar-views` and `drag-reorder` tests.
- The unused `slice()` helper was removed.

## Learnings candidates
- `abstractions.md` is missing the new `Hints` component and its `Hint` type (`ui/src/lib/components/Hints.svelte`), the global `kbd` key-cap style in `tokens.css`, and the harness helpers `SameDay` and `Move`.
- A conventions note could say that key hints use `Hints`, not per-component `kbd` styles.
