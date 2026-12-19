## Reviewer: UX
## Scope checked
Read synccmd.go, internal/adapter/syncclient/command.go, the main.go wiring and settled.md. I compared against cmd/dayplan-sync/main.go. I built the binary and ran `dayplan sync` with no arguments, `sync bogus`, `sync pair` with a bad fingerprint, `sync status` and `sync pair -h`, all against a scratch DAYPLAN_DB. I did not run pair, unpair or the app against a live worker.
## Findings
### UX-1 [minor] Unknown subcommand gives no error line
- Where: internal/adapter/syncclient/command.go:~95 (the `default:` case in RunCommand)
- Rule: errors say what went wrong. Baseline: dayplan-sync prints `dayplan-sync: <err>`.
- Evidence: `dayplan sync bogus` printed only the usage block and exited 2, with no "unknown command "bogus"" line. A typo looks the same as bare `dayplan sync`.
- Fix: for a non-empty unknown command, print `dayplan sync: unknown command "bogus"` before the usage.
### UX-2 [minor] `status` reports "state: syncing" whether or not the app is running
- Where: internal/adapter/syncclient/command.go:persistedState
- Rule: the status must not mislead (the spec says the app syncs only while it runs).
- Evidence: the state is derived only from persisted fields. When dayplan is closed, a paired desktop still prints `state: syncing`. Nothing says that syncing happens only while the app runs.
- Fix: print `state: paired (syncs while dayplan runs)`, or add a hint line. The pair success message could carry the same hint.
### UX-3 [minor] Pair success has no next step. Reading the code from stdin gives no prompt.
- Where: command.go:runPair, the `paired as %s with %s` line and the stdin read
- Rule: next steps are explicit; an interactive read should say what it waits for.
- Evidence: `--code` omitted on a TTY blocks silently on stdin. The success line does not say that syncing starts within about 5 s while the app is open, or that `dayplan sync status` shows progress.
- Fix: when Stdin is a TTY, write "Code: " to stderr. Extend the success line with "syncing starts while dayplan is running; check with `dayplan sync status`".
## Learnings candidates
- none
