## Reviewer: UX
## Scope checked
I read the round-2 diff, `cmd/dayplan-sync/main.go` and the Pair size-cap change and its test. I built `dayplan-sync` and ran `--help`, `revoke --help` and an unknown command. I did not run the Go tests. All of this was in the worktree, read-only.
## Findings
### UX-1 [minor] Unknown-command error doesn't point to the command list
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-service/cmd/dayplan-sync/main.go:107 (the `unknown command %q` return)
- Rule: CLI checklist: errors say what went wrong and how to fix it.
- Evidence: `dayplan-sync bogus` prints `dayplan-sync: unknown command "bogus"` and exits 1. It doesn't mention `--help`, which now lists every command.
- Fix: Append `; run "dayplan-sync --help" for the commands`. This is optional polish and does not block the round.

The round-1 fixes work as intended:
- `--help` now lists all five commands, shows the `(default ":7443")` flag default, and has no stray space in the header.
- `<command> --help` gives a per-command synopsis. It exits 0, and help goes to stderr, which is standard for Go's flag package.
- A real error exits 1 with a single-line message and no stack trace.
- The new RESOURCE_EXHAUSTED text for Pair is in the proto comment, the generated Go and the OpenAPI file, so all three agree.
## Learnings candidates
- none
