## Reviewer: consistency & duplication
## Scope checked
I read the round-2 diff (4a3dd7a..HEAD) and focused on the new units: `Ticker`, `harness.All`, `Snapshot.Task`, the e2e helpers `listRow`, `chip`, `seedReminder` and `remindAt`, and the core scheduler changes. I searched `test/`, `ui/src` and `internal/core` with grep for near-copies, including `setInterval`, `func all(`, `func get(` and `DayOffset(-30)`. I did not run tests.

## Findings
### CONS-1 [minor] `dependencies` acceptance package keeps its own `all()` beside the new `harness.All`
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/test/acceptance/dependencies/helpers_test.go:119
- Rule: Method step 3 (near-copy of an existing abstraction). It is minor because the package returns its own `snapshot` type through `read`, so the match is only partial.
- Evidence: `all` calls `read(t, c, harness.DayOffset(-30), harness.DayOffset(30))`. The new `harness.All` in `test/acceptance/harness/helpers.go:215` reads the same ±30-day range. The diff moved the `subtasks` and `reminders` copies into the harness but left this one.
- Fix: Only if `dependencies` can use `harness.Snapshot`, switch it to `harness.All`. Otherwise leave it, since the types differ.

## Learnings candidates
- None. The round deduplicated `Today` and `Minute` into `Ticker`, and moved the `all`/`get` test helpers into the harness. The brain's `abstractions.md` has no entry for `Ticker` (a grep for "Ticker" and "minute.svelte" found nothing). The approver may want to add `Ticker`, `harness.All` and `Snapshot.Task` to the catalogue.
