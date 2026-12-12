## Reviewer: security
## Scope checked
Diff 2a69f65...HEAD in /Users/nacx/src/git-worktrees/dayplan-blocker-reason. I read the proto changes (planner.proto: SetPhase note, SetStatusNote, Task.status_note/reopen_phase), the connectapi adapter (server.go, convert.go), core (planner.go validStatusNote, complete, SetPhase, SetStatusNote), domain/task.go, the sqlite store and migration 0006, and the UI components TaskRow.svelte and StatusMenu.svelte. I also grepped the UI diff for `@html`, `innerHTML`, `href` and `eval`. I used git diff and grep only and executed nothing.

Trust boundaries: the only new input is a free-text status note from the API caller. That caller is the local Wails webview or a generated Connect client. The note is persisted to SQLite and rendered as row text and a tooltip in the UI. Also new is reopen_phase, an output-only field read back from the DB file.

## Findings
No findings.

What I checked:
- **Validation.** The note is checked at two layers:
  - API: protovalidate `max_len = 200` plus a CEL rule against line breaks; `required` on SetStatusNote.
  - Core: `validStatusNote` (internal/core/planner.go:1187) re-checks the 200 code point limit and the line-break set, then trims. Callers that skip the API layer are therefore still bounded.
  - `statusNoteFromProto` rejects an omitted note rather than treating it as a clear.
- **Injection.** All SQL uses `?` placeholders (store.go Insert/Upsert, taskArgs). The migration is static DDL. On the UI side the note goes only through Svelte text interpolation and the `title` attribute (`noteTip`, TaskRow.svelte). The diff adds no `{@html}`, innerHTML or URL sinks.
- **DB integrity.** scanTask range-checks reopen_phase and rejects values that are negative, Done, or out of range (store.go). A tampered DB file therefore can't inject an invalid phase into the domain.
- **Authz.** The app is single-user and local, with no object-level authorization model. The new RPCs follow the existing client-ID and task-UUID validation pattern.
- **Secrets, error leaks, dependencies.** No secrets are handled. Error messages are generic ("status note must be a single line"). There are no new runtime dependencies.

## Learnings candidates
- none
