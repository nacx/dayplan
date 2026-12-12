## Reviewer: practices (PRAC)
## Scope checked
I reviewed the diff a2971237..HEAD (c00cde2). Go: internal/core (planner.go, undo.go, page.go, core.go), internal/domain/task.go, internal/store/sqlite/store.go, the connectapi adapter, and the e2e server in test/e2e/server. UI: ui/src/lib/stores/tasks.svelte.ts, TaskList.svelte, TaskRow.svelte, Notice.svelte, today.svelte.ts, prefs.ts, rank.ts, App.svelte. I also read planner.proto validation, ADRs 0013 and 0014, settled.md, conventions.md, and the Go and TypeScript checklists. I did not re-run lint: /Users/nacx/src/dayplan/.factory/features/today-list/review/round-1/checks.md records `make lint`, `make test`, `make test-e2e` and `make check` all exiting 0 at HEAD c00cde2, so there are no new lint or vet violations in the changed files.

## Findings
### PRAC-1 [major] The UI never recovers when the change stream ends, and the optimistic overlay now depends on that stream
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts:198-207 (`#consume`), :351-356 (`#settle`)
- Rule: Planner.Subscribe contract (internal/core/core.go:64-65: "closed … when the subscriber falls behind; it should then reload with Snapshot"). The adapter returns CodeAborted "reload and watch again" (server.go WatchChanges). Go/TS checklist: async errors handled.
- Evidence: `#consume` only logs when the stream ends (`console.error`) or stops quietly (`r.done`). It never subscribes again or reloads. Under ADR 0014, `#settle` drops a confirmed op only once `this.revision` (advanced only by stream events) reaches the op's revision.
  - Failure scenario: the core drops the subscriber after 256 unread events (subscriberBuffer), for example during a burst while the webview is throttled, or the HTTP stream breaks.
  - Every later op then stays in `#pending` forever, and `#render` replays all of them on every change, so the work per render grows without bound.
  - The base is frozen, so changes from other clients (and the core's real ranks) never arrive.
  - The user gets no notice.
  - The old code had no reconnect either, but before this diff a dead stream only meant stale data. Now it also means pending ops pile up without limit.
- Fix: when `#consume` ends without an abort, subscribe again (watch, then baseline, then snapshot, as in `start`) and rebuild `#base`/`revision`, keeping `#pending`. At minimum, drop confirmed ops once a fresh snapshot covers their revision. Add a store test with a fake transport that ends the stream.

### PRAC-2 [major] Notes (and titles) are limited in characters by the API and UI but in bytes by the core, so valid input is rejected and rolled back
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/internal/core/planner.go:161 (`len(*cmd.Notes) > domain.MaxNotesLen`), planner.go:434 (title), api/dayplan/v1/planner.proto:231-240 (CEL `size(...)` counts code points), ui/src/lib/components/TaskRow.svelte `maxlength={MAX_NOTES_LEN}` / `MAX_TITLE_LEN` (UTF-16 units)
- Rule: conventions.md "Validation: two layers": both layers enforce the same rule. Every request that passes protovalidate should mean the same thing to the core.
- Evidence: the user pastes 40,000 CJK characters into notes. That is 40,000 code points, so the textarea's maxlength and the proto rule `size(this.task.notes) <= 100000` both accept it. It is 120,000 bytes, so the core returns ErrInvalid, which reaches the client as INVALID_ARGUMENT. The UI then shows "Couldn't save — change reverted", and every later debounced save in that session fails the same way. Titles have the same mismatch (1000 chars vs 1000 bytes; for example 400 CJK characters). The title mismatch predates this diff, but this diff adds the notes path and the UI maxlength values that copy it.
- Fix: choose one unit and use it everywhere. Either have the core count runes (`utf8.RuneCountInString`) to match the proto's "characters", or use `max_bytes` in the proto and enforce bytes in the UI (e.g. a TextEncoder check). Add a multi-byte test case in the core and in acceptance.

### PRAC-3 [major] The core trusts the adapter for a client-chosen task ID and the edit session
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/internal/core/planner.go:116-121 (AddTask.ID), :180 (Session); internal/core/page.go:44,61-62
- Rule: conventions.md "Validation: Two layers … The core never trusts the adapter."
- Evidence:
  - `AddTask.ID` takes any non-empty string. Only the proto checks that it is a UUID; the core checks neither format nor length.
  - Failure scenario: a non-API consumer (any future adapter, or a test) adds a task with an ID containing `|`. Page tokens are `"v1|day|rank|id|from|to"` split on `|` (page.go:61-62), so any page that ends on that task produces a token that `decodeCursor` rejects with ErrInvalid. Paging through that range then fails every time.
  - Unbounded IDs and `UpdateTask.Session` strings are also kept in the in-memory undo history (100 steps × 64 clients), which works against ADR 0013's "memory stays bounded whatever client IDs are sent".
- Fix: in AddTask, validate a non-empty `cmd.ID` as a UUID in the core (`uuid.Parse`, already a dependency) and wrap ErrInvalid. Cap `Session` at 64 bytes the way `validClient` does. Optionally, make the cursor encoding immune to the separator (e.g. encode the ID's length or base64 each field).

### PRAC-4 [minor] A second identical notice neither restarts its timer nor is announced again
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts:295, ui/src/lib/components/Notice.svelte:24-28
- Rule: Spec "quiet, self-dismissing inline notice" (settled). TS checklist: effects and timers are correct.
- Evidence: `this.notice = ROLLBACK_NOTICE` while the notice already holds the same string is an equal-value `$state` write, so the `$effect` in Notice does not run again. If a second change fails 3.9 s after the first, its notice disappears about 0.1 s later and the `role="status"` region does not announce it again.
- Fix: store a notice object or counter (e.g. `{ text, id }`) so each failure is a new value, or have the store clear and set the notice.

### PRAC-5 [minor] The e2e server closes the old store while in-flight requests may still use it
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/test/e2e/server/server.go:100-104 and serveAPI
- Rule: Go checklist, Resources/Concurrency.
- Evidence: `reset` swaps `s.api` and then closes the old store at once. A delayed request (`/__e2e/delay`) that has already loaded the old handler, or a still-open WatchChanges stream from the previous test's page, then hits a closed DB and gets CodeInternal. This could make a test that resets during a delay or with a lingering page flaky. This is test-only and has not been seen failing.
- Fix: drain old handlers before closing (a `sync.WaitGroup` around `serveAPI` per generation), or close the old store on the next reset.

## Learnings candidates
- A brain rule is missing: "Size limits are stated in one unit across proto (`max_len` = code points, `max_bytes` = bytes), core and UI (`maxlength` = UTF-16 units)". This review found the title and notes limits mismatched across all three layers.
- A brain rule is missing: "Any UI path that consumes WatchChanges must resubscribe and resnapshot when the stream ends (Aborted means fell behind)". The optimistic overlay (ADR 0014) depends on the stream to retire pending ops.
