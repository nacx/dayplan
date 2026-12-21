## Reviewer: security
## Scope checked
I read the diff for 7b52c38..a179776 and focused on the parts that touch a trust boundary: the `UndoRequest.step_revision` proto field and its protovalidate rule, the routing in `internal/adapter/connectapi/server.go`, `Service.undo`/`UndoAt`/`Redo`/`apply` in `internal/core/planner.go` and `undo.go`, the AndroidManifest change, the new `EditWriter`, the length caps in EntryBar and TaskSheet, the logging in `TodayViewModel.kt`, and the test-only `/states` endpoint in `test/androidpeer`. I also checked the design's Security considerations section, `settled.md`, and the Security section of `stacks/protobuf.md`. Commands used: `git diff` on the security-relevant paths and greps of the diff for logging, intents, `exported` and `chmod`. I ran no tests and contacted no services.

## Findings
None.

Notes on each boundary:
- **API caller to Undo (`step_revision`):**
  - The field is optional `uint64` with protovalidate `gt: 0`. The client ID is still checked by `validClient` before any lookup.
  - The revision guard is evaluated under `s.mu`, so the check and the undo are one atomic step.
  - On a mismatch the call returns `ErrPrecondition` before anything changes, and it creates no history entry, so a caller can't fill the 64-client LRU this way (`TestUndoAt` "no history fails" covers this).
  - Who may undo for a given `client_id` is unchanged from the existing Undo. Every authenticated client is the same user's device, so this adds no new object-level authorization gap.
  - The error message only repeats the revision the caller sent; nothing internal leaks.
- **Phone user input (title, note):** the UI turns newlines into spaces and truncates to `MAX_TITLE`/`MAX_NOTE`. The core's protovalidate limits still apply on the server side. Compose renders the text as plain text, so there is no injection surface.
- **Logs:** the new `Log.w` lines in `TodayViewModel.kt` (lines 153, 172, 322, 350) log task IDs and Connect codes only, never titles or notes. The perf `Log.i` lines are in androidTest only.
- **Manifest:** only `windowSoftInputMode="adjustResize"` was added. The activity's exported state and intent filters are unchanged.
- **The `chmod` risk trigger:** no `chmod` appears in any added line. `android/scripts/check-apk.sh` already had its executable mode and only its label string changed.
- **test/androidpeer `/states`:** this is a test-only harness that reads the peer's own snapshot. It is not in the shipped app.
- **Supply chain:** no new dependencies.

## Learnings candidates
- none
