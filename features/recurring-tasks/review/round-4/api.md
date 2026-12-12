## Reviewer: API
## Scope checked
The proto/API diff f0728f6..HEAD (api/dayplan/v1/planner.proto, api/buf.yaml, generated Go/TS/OpenAPI), focused on this round's integration with main. That covers: Task.series_id renumbered to 19; field 9 and the name `snoozed_until` reserved; `series` added to SetReminder/ClearReminder/SetPhase responses; SetPhase(PHASE_DONE) creating the next occurrence; the rewritten reminders TestAC25. To check the handlers keep what the contract promises, I followed the code from connect handler to core (`result`/`applied`/`seriesOf`) to the UI store's `changed()`. In the worktree /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/api I ran:
- `go tool buf format -d --exit-code`: exit 0.
- `go tool buf lint`: exit 0.
- `go tool buf breaking --against '<main repo .git>#ref=f0728f6…,subdir=api'` with the project's buf.yaml config: exit 0.
- The same check with plain `FILE` rules: one failure only, "field 9 snoozed_until deleted". That is the break settled.md already accepts.

My `buf generate` rerun in the scratchpad failed: protoc-gen-es is missing from the copied tree. So for generated code being up to date I'm relying on `make check` exiting 0 in checks.md (it regenerates and fails on any diff).

## Findings
No findings.

What I verified:
- **Numbering:** Task.series_id = 19 follows remind_at = 18. Every `series`/`removed_series_ids` field takes the next free number in its message on main: SetReminderResponse.series = 3, ClearReminderResponse.series = 3, SetPhaseResponse.series = 4. No number is reused.
- **Field 9:** reserved by number and name (planner.proto, Task message). The buf.yaml change to `FIELD_NO_DELETE_UNLESS_NUMBER/NAME_RESERVED` is the settled [integration] decision.
- **SetPhase(PHASE_DONE):** it goes through CompleteTask (internal/core/planner.go:405-408), so the no-op, undo-step and generation rules are the same as CompleteTask. The handler returns `upserted` and `series` from `res.Series` (internal/adapter/connectapi/server.go:202-221). That matches the updated RPC and response doc comments. Waiting statuses go through `setPhase` and never generate.
- **SetReminder/ClearReminder:** both handlers fill `series` from `Service.result`/`seriesOf` (internal/adapter/connectapi/server.go:460-490, internal/core/links.go:273-284). That includes the no-op path, which matches "the task's repeating series, if any". The UI store takes `series` from these responses through `changed()` (ui/src/lib/stores/tasks.svelte.ts:824-835).
- **TestAC25** (test/acceptance/reminders/reminders_test.go:258): asserts the reserved number and name, and that an old client sending unknown field 9 is ignored on every path that reads the task. This matches settled.md line 39.

## Learnings candidates
- none
