# Round 1 verdict: FIX
All checks pass (lint, unit/acceptance, e2e 33/33, breaking, build, check), and every AC is met. Three verified major defects remain, all introduced or extended by this feature: (1) the core counts title, notes and client lengths in bytes, while the spec, proto and UI count characters, so valid non-ASCII input gets rolled back; (2) the UI never recovers when the change stream ends, and under ADR 0014 that means pending ops pile up without limit; (3) the core doesn't validate the new client-chosen task ID or the edit session. Two cheap minor items ride along because they are observable or contract-level (the notice timer and the stale AddTask docs). Nothing points to a design or spec problem, so no escalation.

## Fix brief

### FX-1 (from API-1, PRAC-2, SPEC-1) Length limits must count characters in the core, not bytes
- **Where:**
  - `internal/core/planner.go`: `validTitle` (~431-437), the notes check in `UpdateTask` (~161-162), `validClient` (~440-444)
  - `internal/domain/task.go:43-47` (doc comments on `MaxTitleLen`/`MaxNotesLen`)
  - `internal/core/core.go:123` (`UpdateTask.Notes` doc says "bytes")
- **Problem:** The spec says "title ≤ 1000 characters" (spec.md:67). Proto `max_len` and CEL `size()` count code points, and the UI's `maxlength` counts UTF-16 units. The core uses `len()`, which counts UTF-8 bytes. Failure case: a 400-character CJK title, or about 40k CJK characters of notes, passes the UI and protovalidate. The core then returns INVALID_ARGUMENT, the UI rolls back, shows "Couldn't save — change reverted", and the user's text is lost. Every later debounced notes save fails the same way. `validClient` has the same mismatch against the proto's `client_id max_len: 64`.
- **Expected outcome:**
  - The core counts Unicode code points (runes) for title, notes and client ID. This matches the proto and the spec, so the proto and UI stay as they are; UTF-16 `maxlength` is at least as strict as code points.
  - Domain and core doc comments and error messages say "characters".
  - Core unit tests cover a multibyte title of exactly 1000 characters (accepted) and 1001 characters (rejected), plus a multibyte notes case.
  - An acceptance test in `test/acceptance/today-list/` (AC-11 area) shows a 1000-character multibyte title is accepted through the API.

### FX-2 (from PRAC-1) The UI must recover when the change stream ends
- **Where:** `ui/src/lib/stores/tasks.svelte.ts`: `#consume` (~198-207), and its interaction with `#settle`/`#render` (~351-365) and `start`.
- **Problem:** When `#consume` ends (the iterator returns done, or throws, e.g. CodeAborted after the core drops a subscriber that fell 256 events behind, or a broken stream), it only logs. `#settle` retires a confirmed op only when `this.revision`, which only stream events advance, reaches the op's revision. So after the stream dies:
  - every later op stays in `#pending` forever;
  - `#render` replays a growing list on each change;
  - changes from other clients never arrive;
  - the user gets no sign of any of this.
- **Expected outcome:**
  - When the stream ends without the store's own abort, the store resubscribes and reloads: watch, then baseline, then snapshot, in the same order as `start`. It rebuilds `#base`/`revision` while keeping `#pending`, and confirmed ops whose revision the fresh snapshot covers are retired.
  - Retries are bounded or backed off, so a stream that keeps failing doesn't hot-loop.
  - No modal or blocking UI (never-wait tenet).
  - A vitest case with a fake transport ends the stream, then shows that a later stream event or snapshot is applied and confirmed pending ops are dropped.

### FX-3 (from PRAC-3) The core must validate the client-chosen task ID and the edit session
- **Where:** `internal/core/planner.go` `AddTask` (~116-121, `cmd.ID`), `UpdateTask` (`cmd.Session`, ~180); related to `internal/core/page.go:44,61-62`.
- **Problem:** Both fields are new in this feature, and the core accepts them unchecked. That breaks conventions.md "Validation: two layers… the core never trusts the adapter". If an ID contains `|`, every page token for a page ending on that task fails to decode (`strings.Split` on `|`), and paging through that range fails with ErrInvalid every time. IDs and sessions of any length are also kept in the undo history, which undermines ADR 0013's memory bound.
- **Expected outcome:**
  - A non-empty `AddTask.ID` that isn't a UUID is rejected with wrapped `ErrInvalid` (`uuid` is already a core dependency).
  - `Session` is capped at 64 characters with `ErrInvalid`, matching the proto's `edit_session max_len: 64`.
  - Core unit tests cover both rejections.
  - Making the cursor encoding immune to the separator is optional.

### FX-4 (from PRAC-4, UX-1) A repeated identical failure notice must restart its timer and be announced again
- **Where:** `ui/src/lib/stores/tasks.svelte.ts:~295` (`this.notice = ROLLBACK_NOTICE`), `ui/src/lib/components/Notice.svelte` (`$effect` keyed on `message`).
- **Problem:** Writing the same string to `$state` again doesn't re-run the effect. If a second failure happens within 4 s of the first, its notice disappears at the first one's deadline, and the `role="status"` region doesn't announce it again. This is a defect against AC-23's self-dismissing notice.
- **Expected outcome:** Each failure produces a distinct notice value, e.g. `{ text, id }` or a counter, so every failure gets a full visible period and is announced. Add a vitest or component test for two consecutive identical failures.

### FX-5 (from ARCH-1, API-3) Stale AddTask contract docs; document error codes per RPC
- **Where:**
  - `internal/core/core.go:42` (`Planner.AddTask` comment)
  - `api/dayplan/v1/planner.proto:46` (`rpc AddTask`), plus the rpc comments for UpdateTask, CompleteTask, UncompleteTask, DeleteTask, Undo, Redo
- **Problem:** Both AddTask summaries still say "at the end of its day's list", although `after_task_id`/`After` now place the task elsewhere. The other RPC comments don't list the codes they return: NOT_FOUND for an unknown or deleted task (including DeleteTask on an already-deleted task), INVALID_ARGUMENT, and ALREADY_EXISTS/NOT_FOUND from a failed undo or redo step.
- **Expected outcome:**
  - The AddTask summaries read along the lines of "right after after_task_id when given (first of the day if that task is carried over), otherwise at the end of the day's list".
  - Each RPC comment has one line listing its error codes.
  - `make gen` is rerun and the regenerated code committed; `make check` stays clean.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| API-2 | major | `google.type.Date` inputs not validated; impossible dates silently normalised | Real, but it predates this feature (same fields and `dayFromProto` at base a297123), and only a non-UI caller can hit it because the UI always sends valid dates. Recommend a follow-up: CEL range rules plus a round-trip check in `dayFromProto`. |
| API-4 | minor | Internal error text reaches clients in INTERNAL responses | Predates this feature; the only caller is the in-process UI. Revisit when a non-local client exists. |
| CONS-1 | minor | CompleteTask/UncompleteTask near-copies | Only two copies; extract a helper if a third transition arrives. |
| INFRA-1 | minor | e2e control endpoints have no Origin check | Test-only binary, loopback-bound, throwaway temp DB. |
| INFRA-2 | minor | CI downloads WebKit on every run | Costs time only. |
| INFRA-3 | minor | `reuseExistingServer` may reuse a stale local server | Local dev convenience; no failure confirmed. |
| PRAC-5 | minor | e2e server closes the old store while requests may be in flight | Test-only; no flake observed. |
| TEST-1 | minor | Wall-clock and fixed sleeps in the grace-period e2e tests | Suite is green; convert to `page.clock.runFor` or polling if it flakes. |
| TEST-2 | minor | e2e AC-23 covers only a failed add | AC is met at the design's chosen levels (vitest covers the other ops). |
| UI-1 | minor | Row and new-task-line markup/styles duplicated | Polish; extract `NewTaskLine` later. |
| UX-2 | minor | Low contrast on the show-completed toggle and the notice (light mode) | Quiet by design (tenet 4); a token tweak worth doing in a polish pass. Flag to the human in the final report. |

## Rejected
None. Every finding held up against the code. Security reported no findings.

## Re-review scope for next round
- **practices** (FX-2, FX-3, FX-4)
- **api** (FX-1, FX-5)
- **spec** (FX-1; confirm AC-11/AC-23 behaviour)
- **test** (new core, acceptance and vitest cases)
- **consistency** (always)

## Learnings candidates
- **conventions.md › Validation:** state the unit for every text limit and use it in all layers. Use characters (code points): proto `max_len`/`size()` count code points, Go must use `utf8.RuneCountInString` (not `len`), and UI `maxlength` counts UTF-16 units, which is safe as a stricter cap. (API-1, PRAC-2, SPEC-1)
- **conventions.md › API/Protobuf:** `google.type.Date` inputs need explicit CEL range rules plus a round-trip check in the adapter, because protovalidate has no built-in Date validation and `time.Date` silently normalises. (API-2)
- **conventions.md › UI/stores:** any UI consumer of WatchChanges must resubscribe and re-snapshot when the stream ends (Aborted means it fell behind). The optimistic overlay (ADR 0014) depends on the stream to retire pending ops. (PRAC-1)
- **conventions.md › Validation:** client-chosen identifiers and free-form tokens that the core stores or encodes (task IDs, sessions) are validated in the core, not only in proto. (PRAC-3)
- **conventions.md › UI:** transient notices are distinct values (id or counter), so repeating one restarts its timer and is announced again. (PRAC-4, UX-1)
- **New brain rule:** the UI keeps prediction-only TS mirrors of core rules: `rank.ts` ↔ `domain.RankBetween`, `inDay` ↔ `Task.InRange`, `UndoMirror` ↔ `core.history.push`. Any change to the Go rule updates its mirror and cross-checked tests in the same change. (ARCH, CONS)
- **abstractions.md is stale; update in the learn phase:**
  - `Service.apply` (the single write path), `undo.go` step/history/histories, the `page.go` cursor, `ErrNotFound`/`ErrConflict`
  - `harness.NewClient`/`Now`/`Today` (replacing `newClient(t)`)
  - `TaskRow`, `Notice`, `prefs.ts`, `keys.ts`, `today.svelte.ts`, `rank.ts`
  - the e2e fixtures plus `faultStore`/`testClock`
  - remove the "Do NOT imitate" rows for the await-first `add` and the unpaginated `GetSnapshot`; update the `fixedClock` copies note
- **architecture.md:** the runtime model still says "Undo (ADR 0005, not built yet)". Point it to ADR 0013/`Service.apply`, and update extension recipe step 4 to "build a `change(...)` step and call `s.apply`".
- **Test-only servers with control endpoints:** bind loopback only (as `loopbackOnly` does) and consider an Origin check. (INFRA-1)
