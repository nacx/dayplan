## Reviewer: API
## Scope checked
I reviewed the diff a297123..HEAD of `api/dayplan/v1/planner.proto` (UpdateTask, CompleteTask, UncompleteTask, DeleteTask, Undo, Redo, GetSnapshot pagination, AddTask `task_id`/`after_task_id`, doc backfill), `api/buf.yaml` (COMMENTS), `internal/adapter/connectapi/{server,convert}.go`, `internal/core/{planner,page}.go`, and how the UI uses the client in `ui/src/lib/stores/tasks.svelte.ts` (generated types, paging). I traced UpdateTask end to end: validate interceptor, then `updateFromProto`, then `core.UpdateTask`, then `toConnectError`.

I ran these read-only in `api/` with `go tool -modfile=../tools/go.mod buf`. All three exited 0:
- `buf format -d --exit-code`
- `buf lint` (STANDARD + COMMENTS)
- `buf breaking --against '../.git#ref=a297123…,subdir=api'`

Generated code freshness relies on `make check` in checks.md, which is clean.

## Findings
### API-1 [major] The API says length limits are in characters, but the core counts bytes, so valid non-ASCII titles and notes are rejected
- Where: `internal/core/planner.go:431-437` (`validTitle`, `len(title) > domain.MaxTitleLen`), `internal/core/planner.go:161-162` (`len(*cmd.Notes) > domain.MaxNotesLen`), `internal/core/planner.go:440-444` (`validClient`), `internal/domain/task.go:43-47` ("in bytes"); contract at `api/dayplan/v1/planner.proto` Task.title ("1..1000 characters"), Task.notes ("at most 100000 characters"), AddTaskRequest.title, and the UpdateTaskRequest CEL rules ("1..1000 characters", `size(...)`).
- Rule: stack pack review checklist ("handlers enforce what the contract promises"); spec.md:67 ("title ≤ 1000 characters. The UI stops input at the limit"); the method's step 4.
- Evidence: There are three different units. protovalidate `max_len` and CEL `size()` count Unicode code points. The UI's `maxlength={MAX_TITLE_LEN}` (`TaskRow.svelte:208,241`, `TaskList.svelte:287,305`) counts UTF-16 code units. The core counts UTF-8 bytes. Failure case: a user types a 400-character title in Japanese (about 1200 bytes) or a 600-character title with accented letters or emoji. The UI allows it and protovalidate passes it, but the core returns INVALID_ARGUMENT "title must have 1..1000 bytes". The optimistic add then rolls back and the user loses the text. Notes behave the same way above about 33k CJK characters, and they are saved as you type, so every later keystroke fails too.
- Fix: Use one unit across all layers. The simplest option is to count runes in the core (`utf8.RuneCountInString`), rename the domain constants' doc to "characters", and keep the proto as written. The UI's `maxlength` counts UTF-16 units, which is stricter than code points, so it stays safe. Add a core test and an acceptance test with a multibyte title just under 1000 characters.

### API-2 [major] `google.type.Date` inputs are not validated, so impossible dates are silently changed to other days
- Where: `api/dayplan/v1/planner.proto` GetSnapshotRequest.from/to (only `required`), AddTaskRequest.day (no rules); `internal/adapter/connectapi/convert.go:29-34` (`dayFromProto` → `domain.NewDay` → `time.Date` normalisation).
- Rule: conventions.md › API/Protobuf "Validation: protovalidate on every input field, with sizes bounded"; conventions.md › Validation "two layers… the core never trusts the adapter"; stack pack Security ("protovalidate rules on every untrusted field").
- Evidence:
  - `AddTask{day:{year:2026,month:13,day:1}}` creates a task on 2027-01-01.
  - `{2026,2,30}` becomes 2026-03-02.
  - `{year:0,month:5,day:3}` is treated as "no day", so the task goes on today.
  - GetSnapshot accepts `from={2026,0,0}` and serves a different range from the one requested.
  
  These fields predate this feature, but the feature touched both messages (added fields and docs) and the convention applies to every input field. The core cannot detect these cases because it only receives the already-normalised `domain.Day`.
- Fix: Add a message-level or field-level CEL rule for each date field: `year` 1..9999, `month` 1..12, `day` 1..31, with `ignore = IGNORE_IF_ZERO_VALUE` on AddTaskRequest.day. In `dayFromProto`, reject dates that don't round-trip (`NewDay(y,m,d)` must give back y/m/d) with `core.ErrInvalid`, then add an acceptance test.

### API-3 [minor] Most RPC doc comments don't list their error codes, and the AddTask doc is out of date
- Where: `api/dayplan/v1/planner.proto` rpc comments for AddTask, UpdateTask, CompleteTask, UncompleteTask, DeleteTask, Undo, Redo.
- Rule: stack pack Design checklist ("document the codes each RPC returns"); conventions.md › Docs ("say meaning, defaults, units and limits").
- Evidence:
  - The AddTask rpc comment still says "creates a task at the end of its day's list", but `after_task_id` now places the task elsewhere.
  - UpdateTask, Complete, Uncomplete and Delete return NOT_FOUND for an unknown or deleted task (`s.get`, mapped in `server.go` `toConnectError`), but only the AddTask field comments say so.
  - DeleteTask on an already-deleted task returns NOT_FOUND rather than succeeding. Clients need to know this when retrying.
  - Undo and Redo can return NOT_FOUND or ALREADY_EXISTS when an inverse step fails, and this isn't documented either.
- Fix: Update the AddTask comment ("at the end of its day's list, or right after after_task_id"). Add one line per RPC listing its codes, e.g. "NOT_FOUND for an unknown or deleted task; INVALID_ARGUMENT for bad input".

### API-4 [minor] Raw internal error text reaches clients in INTERNAL and INVALID_ARGUMENT responses
- Where: `internal/adapter/connectapi/server.go` `toConnectError` (`connect.NewError(code, err)` with the full wrapped chain, e.g. "persist task: insert task …: <sqlite error>").
- Rule: stack pack Review checklist ("no internal error text leaked in INVALID_ARGUMENT/INTERNAL messages").
- Evidence: The pattern was already there before this feature, and the API is only served in-process through the Wails asset middleware (`main.go:66-80`), so the exposure is low. The new commands keep extending it.
- Fix: For CodeInternal, return a generic message and log the cause under `DAYPLAN_DEBUG`. Only do this once a non-local client exists, or if the approver chooses to do it now.

## Learnings candidates
- conventions.md › Validation / domain: state the unit for text limits. Use characters (code points) everywhere, matching protovalidate `max_len`/`size()`. The core's byte counts and the UI's UTF-16 `maxlength` currently disagree (API-1).
- conventions.md › API/Protobuf: `google.type.Date` inputs need explicit CEL range rules plus a round-trip check in the adapter, because protovalidate has no built-in Date validation and `time.Date` silently normalises (API-2).
