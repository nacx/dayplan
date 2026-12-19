## Reviewer: UX
## Scope checked
I read `cmd/dayplan-sync/main.go` and `spec.md`. I built the binary and ran `--help`, `devices --help`, `devices`, `revoke`, `setup-code`, `fingerprint`, an unknown subcommand and a missing data directory against a scratch data dir. I did not start the server, and I did not read `main_test.go` or the other commands' behaviour. The repo has no other CLI to use as a baseline.

## Findings
### UX-1 [major] `--help` exits 1 and never lists the subcommands
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-service/cmd/dayplan-sync/main.go:55-58,71-79`
- Rule: CLI baseline in the review brief ("`--help` is accurate and has examples", "meaningful exit codes"). Spec "Standalone dayplan-sync" lists four subcommands that users must find.
- Evidence: `dayplan-sync --help` printed only the flag list and returned `rc=1`:
  ```
  Usage of dayplan-sync :
    -data string ...
    -debug ...
    -listen string ...
  ```
  - It lists `devices`, `revoke`, `setup-code` and `fingerprint` nowhere, so a user running `--help` cannot discover them. The doc comment in `main.go` is the only place they appear.
  - The header has a stray space before the colon, "dayplan-sync :", because `cmd` is empty.
  - `main` skips the error message for `flag.ErrHelp` but still calls `os.Exit(1)`. A successful help request therefore fails scripts and `set -e` pipelines.
- Fix:
  - Set `fs.Usage` to print a synopsis: the command list, one line per subcommand, and an example such as `dayplan-sync revoke <id>`.
  - Build the flag set name with `strings.TrimSpace`.
  - Return exit 0 when `errors.Is(err, flag.ErrHelp)`.

### UX-2 [minor] Error messages and empty results give no next step
- Where: `main.go:192-195` (`openWorker`), `main.go:209-213` (`devices`), `main.go:224` (`revoke`), `main.go:238` (`setupCode`)
- Rule: CLI baseline in the review brief ("Errors say what went wrong, why, and how to fix it").
- Evidence:
  - A missing directory gives `dayplan-sync: data directory: stat /…/nonexist: no such file or directory`. It does not say that subcommands never create the directory, nor that `--data` should point at the directory the server uses.
  - `revoke abc` gives `device "abc": not found` with no pointer to `dayplan-sync devices`.
  - `devices` on an empty worker prints nothing and exits 0, which is indistinguishable from a silent failure. The same applies to a successful `revoke`.
  - `setup-code` while a server runs silently invalidates the code that server printed at start. The output does not say so, which matters when the operator is about to pair.
- Fix:
  - Append hints: "(subcommands use an existing data directory; pass --data)" and "(see `dayplan-sync devices`)".
  - Print "no devices paired" to stderr for an empty list.
  - Make `setup-code` print one line saying it replaces any earlier code.

### UX-3 [minor] No pairing next step after the setup code or fingerprint
- Where: `main.go:155-158`, `main.go:242`, `main.go:253`
- Evidence: the server prints `setup code: …` to stdout and logs the fingerprint to stderr (`log.Info("sync worker started", …, "fingerprint", …)`). A person pairing a first device needs both. Nothing says "enter this code and pin this fingerprint on the device".
- Fix: print `fingerprint: <hex>` next to the setup code on stdout. This is optional. Record it as a follow-up if the client UI (features 6 and 7) will carry that guidance.

## Learnings candidates
- A hand-rolled `flag`-based CLI with subcommands needs a custom `fs.Usage` and exit 0 for `flag.ErrHelp`. Add this as a convention if more standalone binaries are planned.
