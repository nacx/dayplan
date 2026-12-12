## Reviewer: security
## Scope checked
Round 2. I read the diff e55ab9b..HEAD in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks: proto comments, `internal/core/series.go`, `internal/domain/{day,recurrence,task}.go` and their tests, the acceptance harness helpers, `RepeatPopover.svelte` and the rest of the UI and e2e diff. I checked it against the spec's security section, settled.md, round-1 `security.md` and round-2 `checks.md`. I used read-only git diff and grep and ran nothing.

Round-1 SEC-1 (a generated occurrence past year 9999 that the store can't reload) is fixed:
- `domain.LastDay` is defined at `internal/domain/day.go:30-33`.
- `Series.Next` now returns the zero Day when the next cadence day falls after `LastDay` (`internal/domain/recurrence.go:99-104`).
- `generate` treats a zero Day as "no next occurrence" and returns the step unchanged (`internal/core/series.go:213-215`), so nothing with a 5-digit year gets stored.
- The anchor can't pass the limit either: it is always an existing task's day, and request validation already keeps those within 1..9999.
- Tests cover daily, monthly, every-N and weekdays at the boundary (`internal/domain/recurrence_test.go`), and complete and delete at `LastDay` (`internal/core/series_test.go`, `TestGenerateStopsAtLastDay`).

Other changes:
- **New `checkSeries` case** (`internal/core/series.go:339-340`): it only adds a FAILED_PRECONDITION and tightens integrity on undo or redo across another client's change. The error message contains only task and series ids, which the local user already has.
- **`Occurrence` change**: subtask copies no longer get a series id. This tightens integrity.
- **UI `digits()` helper**: it only strips non-digits from a number field. No unsafe HTML sinks, storage or network calls were added; the only `evaluate` is Playwright test code in `test/e2e/fixtures.ts`.
- **Dependencies**: none added.
- **Trust boundary**: unchanged. The only principal is the local user through the Wails webview.

## Findings
None.

## Learnings candidates
- Round 1's candidate still isn't recorded: days the core computes must stay within the API's year 1..9999 contract, because `Day.String` and `ParseDay` only round-trip 4-digit years. It belongs in `/Users/nacx/src/dayplan/.factory/learnings.md`, now that `domain.LastDay` exists to enforce it.
