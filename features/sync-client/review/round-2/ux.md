## Reviewer: UX
## Scope checked
I read the round-2 diff, built the real `dayplan` binary, and ran `dayplan sync pair` with bad `--url` values (`https://u:secret@h`, `home:7443`). I didn't test the log lines or the `status` output at runtime. I read them in the diff only.
## Findings
### UX-1 [minor] A rejected worker URL echoes its embedded password back
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-client/internal/core/syncstate.go:368 (`%q` of the full URL)
- Rule: Errors say what went wrong without leaking secrets (ADR 0035 treats credentials as sensitive).
- Evidence: `dayplan sync pair --url "https://u:secret@h" ...` prints `invalid value "https://u:secret@h" for flag -url: ... got "https://u:secret@h"`. The password goes to stderr, where terminal scrollback, CI logs and shell history capture it. The same message is also created in the store validator (`validPairing`), so it could reach logs from there too.
- Fix: When `p.User != nil`, say "must not contain user info" without printing the URL. Otherwise redact it, for example with `p.Redacted()` when the parse succeeds.
### UX-2 [minor] The pair usage error is printed twice, and the message carries a jargon prefix
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/command.go, the flag-set error path for `pair`
- Rule: Errors should be concise and actionable.
- Evidence: The real output shows the error and the whole usage block twice. The first copy comes from the flag package. The second comes from `dayplan sync pair: ...` followed by the usage again, with exit 2. The text also reads `invalid value ... : invalid argument: a worker URL must be https://host[:port][/path]`. The `invalid argument:` prefix comes from wrapping `ErrInvalid`. I did not check whether other flag errors in this command duplicate output the same way. If they do, this is existing behaviour and low priority.
- Fix: Set `fs.SetOutput(io.Discard)` and print once, or strip the `ErrInvalid` prefix for flag errors. Mention that `https://` is required in `--url`'s help text. The usage line currently says only `--url URL`.
## Learnings candidates
- none
