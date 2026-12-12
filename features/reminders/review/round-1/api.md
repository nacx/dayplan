## Reviewer: API
## Scope checked
I reviewed the proto diff in `/Users/nacx/src/git-worktrees/dayplan-reminders/api/dayplan/v1/planner.proto` for ca09ddf..HEAD. It adds `SetReminder`, `ClearReminder`, `WatchReminders`, the request/response messages, `DueReminder`, `Task.remind_at = 18`, and deprecates `snoozed_until = 9`. I compared it with the project's API conventions and the exemplar RPCs (`SetPriority`, `SetCollapsed`, `WatchChanges`, `WatchPendingCount`).

I followed one request end to end, from the handlers in `internal/adapter/connectapi/server.go` and `convert.go` (`timeFromProto`, `dueToProto`) through `internal/core/reminders.go` (`SetReminder`, `ClearReminder`, `WatchReminders`, `fireDue`) to `domain.ReminderAt`. Then I checked the error codes against `test/acceptance/reminders/errors_test.go` and `reminders_test.go`.

Commands run read-only from `api/` with `go tool -modfile=../tools/go.mod buf`:
- `buf lint`: exit 0.
- `buf format --diff --exit-code`: exit 0.
- `buf breaking --against '<git-common-dir>#ref=ca09ddf,subdir=api'`: exit 0.

I also regenerated the code (Go, connect-go, OpenAPI, TS) from a copy of `api/` in the scratchpad. The output matches the committed `api/gen` and `ui/src/gen` exactly, so the generated code is not stale.

## Findings
No blocking, major or minor findings. What I verified:
- **Wire compatibility:** `snoozed_until = 9` is kept and marked `[deprecated = true]`, not removed, as `settled.md` requires. `remind_at` takes the new number 18, with no reuse or gaps. `buf breaking` against the pre-feature base is clean.
- **REST mapping:** `post: /v1/tasks/{task_id}:setReminder` and `:clearReminder` with `body: "*"` follow the existing custom-verb shape (`:setPriority`, `:setCollapsed`). The new stream RPC has no binding, as the convention says for streams. `task_id` sits in the path and is not repeated in the body.
- **Validation:**
  - `client_id` is bounded to 1..64.
  - `task_id` must be a UUID, and the core checks again with `canonicalUUID`.
  - `remind_at` is `required` with an upper bound of `lte` 9999-12-31T23:59Z.
  - The core rejects a time that is not after the current minute (`domain.ReminderAt` truncates to the minute and compares).
  - An unset timestamp maps to the zero time and is rejected, so the handler never uses unvalidated input.
- **Error codes match the doc comments:**
  - INVALID_ARGUMENT for a time that is not in the future, which depends on the clock, not stored state.
  - NOT_FOUND from `s.get` for an unknown or deleted task.
  - FAILED_PRECONDITION for a done task.
  - ABORTED when a `WatchReminders` watcher falls behind, with a message that leaks no internal detail.
  - All of these are covered by acceptance tests (AC-1, AC-3, AC-4 and the completed and completed-subtask cases).
- **No-op semantics:** setting the same time, or clearing a task that has no reminder, returns the current revision without an undo step, as documented.
- **Docs:** every new RPC, message and field has a doc comment (the `COMMENTS` lint passes), and there are no ADR numbers in proto comments.
- **Output-only field:** `Task.remind_at` is documented as output-only and `taskToProto` fills it from `rel.Reminder`. `DueReminder` sends the title only, never the notes.
- **Stream behaviour:** the opening empty message confirms the subscription, like the baseline-first pattern of `WatchChanges`. The 64-reminder buffer is bounded and documented.

## Learnings candidates
- conventions.md → Errors → Code split: say that a check against the server clock (e.g. "`remind_at` not after the current minute") counts as stateless and returns INVALID_ARGUMENT, not FAILED_PRECONDITION. `SetReminder` is the exemplar, so future time-based inputs (deadlines, snoozes) pick the same code.
