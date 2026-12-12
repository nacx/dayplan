## Reviewer: consistency & duplication
## Scope checked
I read the whole diff (core, dockbadge adapter, connectapi, main.go, harness, acceptance tests) against `conventions.md` and `abstractions.md`. I searched the codebase for duplicate clocks, helpers, subscription code and day logic, using grep and by reading the neighbouring packages. I ran no build or tests.

## Findings
### CONS-1 [major] Settable test clock now exists in three copies, and the design didn't extract it
- Where: `/Users/nacx/src/git-worktrees/dayplan-dock-badge/test/acceptance/harness/harness.go:40-60`, `/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending_test.go:103-120`, `/Users/nacx/src/dayplan/test/e2e/server/server.go:232-248`
- Rule: `conventions.md`, "Do NOT imitate", fixed-clock row. The row says the e2e `testClock` is a settable variant, and to extract a shared helper when a fourth copy appears.
- Evidence: this diff adds two mutex-guarded settable clocks: `harness.SettableClock` and `core.settableClock`. The e2e `testClock` is a third. Together with the three `fixedClock` copies, that makes six clock test doubles. The new harness `SettableClock` is the only one that is exported and importable.
- Fix: delete the private `settableClock` in `pending_test.go` and use one exported settable clock. Put it somewhere both core tests and the harness can import. Core unit tests cannot import the acceptance harness without a dependency inversion, so a small `internal/testutil/clock` package is the likely home. Then point the e2e `testClock` at it too. At minimum, record the decision.

### CONS-2 [major] The `dock-badge` acceptance helpers copy `today-list`'s, with a different signature
- Where: `/Users/nacx/src/git-worktrees/dayplan-dock-badge/test/acceptance/dock-badge/helpers_test.go:34-90` against `/Users/nacx/src/git-worktrees/dayplan-dock-badge/test/acceptance/today-list/helpers_test.go:39-125`
- Rule: Reuse-before-write. Two near-copies now exist, and the design didn't extract them. The shared importable harness is the convention (ADR 0010, `conventions.md` Testing layout).
- Evidence: `dayOffset`, `add`, `start`, `complete`, `remove` and `undo` do the same thing in both packages. The only differences are that `dock-badge` hard-codes a `client` constant and returns nothing, while `today-list` takes a `client` argument and returns the response. Both packages are `_test` files, so neither can import the other.
- Fix: move the generic helpers into `test/acceptance/harness` as exported functions that take `client`, and have both feature packages use them. This is cheap now and becomes more expensive with each new feature. If it is deferred, record it as a settled decision.

## Learnings candidates
- The "Do NOT imitate" fixed-clock row is stale. Clock doubles are now `fixedClock` x3 plus a settable clock x3. State the extraction home, for example `internal/testutil`, and make the threshold cover settable variants.
- Add a rule that acceptance helpers shared across features live in `test/acceptance/harness`.
- Undocumented but consistent: derived-value watchers use a buffered(1) channel with latest-value semantics, while `Subscribe` drops slow readers. This is a deliberate split, and ADR 0016 may already cover it. It is worth adding to `abstractions.md`.
