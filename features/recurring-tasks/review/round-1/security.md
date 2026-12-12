## Reviewer: security
## Scope checked
I reviewed the diff ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-recurring-tasks, covering these files:
- `api/dayplan/v1/planner.proto` (new protovalidate rules)
- `internal/adapter/connectapi/{convert,server}.go`
- `internal/core/series.go`
- `internal/domain/recurrence.go`
- `internal/store/sqlite/{store.go,migrations/0004_recurrence.sql}`
- the UI diff, which I searched for `{@html}`, `innerHTML`, `localStorage` and `eval`

I checked them against the spec's security section, settled.md and the Security sections of the go, typescript and protobuf stacks. I also checked `main.go` to map the trust boundary. The Connect handler is mounted only as Wails asset middleware, so there is no network listener and the only principal is the local user through the webview. I used read-only git diff, grep and sed. I ran nothing.

What holds up:
- **New inputs are validated twice.** Every new request field has protovalidate bounds: UUID ids, client_id 1..64, weekdays min 1, max 7, unique, defined_only, not 0, and n / day_of_month ranges. The core repeats the checks with `Rule.Valid()`, `canonicalUUID` and `weekdayFromProto`.
- **SQL is parameterised.** The new `series` table is STRICT, with CHECK constraints.
- **No new dependencies.** `google/type/dayofweek` comes from googleapis, which was already a dependency.
- **The UI sinks are clean.** I found no unsafe HTML sinks.
- **No secrets are involved.**

## Findings
### SEC-1 [major] Generated next occurrence can land past year 9999, and the store then can't reload it
- Where: `internal/domain/recurrence.go:96-127` (`Series.Next`), `internal/core/series.go:212` (`generate`), `internal/store/sqlite/store.go:305,331` (`ParseDay` on load)
- Rule: protobuf stack Security rule: "protovalidate rules on every untrusted field". The API contract bounds days to year 1..9999 (`planner.proto:842-843`, `:1075-1076`). Go stack: validate anything from users.
- Evidence:
  - Request days are bounded to year 1..9999, but `generate` computes the new day with `ser.Next(t.Day, today)` and never checks the result against that range.
  - Scenario: put a task on 9999-12-31 (valid for AddTask/MoveTask), call SetRecurrence with daily (or monthly, or every N days near the end of 9999), then CompleteTask or DeleteTask it.
  - The next occurrence gets day 10000-01-01. `Day.String()` (`internal/domain/day.go:54`, `%04d`) writes "10000-01-01" to `tasks.day`.
  - On the next launch, `scanTask` calls `domain.ParseDay`, which is `time.Parse(time.DateOnly, …)` and fails on a 5-digit year.
  - Loading the tasks fails, so the planner can't start on the user's database. The fault is persistent and can only be fixed by editing the SQLite file by hand.
  - Before restart, the same day also goes out in responses and events as a `google.type.Date` with year 10000, which breaks the API's own documented range.
  - Before this change, no server-side path could store a day beyond 9999: requests are validated, and carry-over doesn't rewrite the day.
  - The only principal is the local user, so this is an integrity/availability issue, not an exploit. Hence major.
- Fix: in `generate` (or in `Series.Next`), treat a next day after 9999-12-31 as "no next occurrence". Either complete or delete without generating, or return `ErrPrecondition`. Add a unit test for daily, monthly and every-N cases at the end of 9999. Optionally bound the series anchor the same way.

## Learnings candidates
- Server-derived values must respect the same ranges the API validates on input. Any day the core computes (generation, carry, offsets) must stay within the year 1..9999 contract, because `Day.String`/`ParseDay` only round-trip 4-digit years. Suggest adding this to `/Users/nacx/src/dayplan/.factory/learnings.md`.
