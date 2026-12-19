## Reviewer: combined
## Scope checked
- **Round range** `ebeaf11..c942bd6` (8 files, +145 −18). I read the context pack, the diff, `checks.md`, the round-1 verdict and the round-1 combined AC table. I also checked the spec, `settled.md`, `design.md` and ADR 0034 for every statement about the Pair cap.
- **Code read:** `cmd/dayplan-sync/main.go` in full, plus `internal/syncworker/handler.go`, `handler_test.go` and `devices_test.go`.
- **connect-go v1.21.1 source:** `compression.go:83-112` (`Decompress` limits decoded size with `io.LimitReader(readMaxBytes+1)`) and `envelope.go:238-371` (`readMaxBytes` is enforced on unary/envelope reads and `wrapIfMaxBytesError` maps a `MaxBytesReader` error).
- **Commands:**
  - `go test -count=1 -run 'TestPairRequestSizeCap|TestRequireToken' ./internal/syncworker/ -v`: all subtests PASS.
  - `go test -count=1 -run TestHelp ./cmd/dayplan-sync/`: PASS.
  - `go run ./cmd/dayplan-sync revoke --help`: prints the per-command synopsis and flags, exit 0.
- **Checks (`checks.md`):** `make lint`, `make test` and `make check` are all exit 0.

**Earlier fix items**
- **FX-1 is resolved.**
  - The Pair path goes to a second `NewSyncServiceHandler` built with `connect.WithReadMaxBytes(maxPairBytes)`, so the decoded size is bounded, and the wire body still has `http.MaxBytesReader`.
  - The test covers all four cases: plain under, plain over, gzip under on the wire but over once decoded (256 KiB of `x` compresses well below 4 KiB), and gzip under.
  - The proto `Errors:` line lists RESOURCE_EXHAUSTED, and the generated Connect code and OpenAPI were regenerated.
- **FX-2 is resolved.**
  - `--help` and `-h` list every subcommand with its arguments and show `(default ":7443")`.
  - `main` exits 0 on `flag.ErrHelp`.
  - Each subcommand has its own usage text.
  - The header no longer has a stray space (`strings.TrimSpace`).
  - `TestHelpListsEveryCommand` checks that `run` returns `flag.ErrHelp` and that the output contains each subcommand.

## Findings
| AC | verdict | evidence |
|---|---|---|
| 1-11 | met | Unchanged since round 1 (records/handler push and pull logic, compaction, limits, concurrency); this round's diff doesn't touch them |
| 12 | met | `WithReadMaxBytes(MaxReadBytes)` on the main handler is unchanged |
| 13-15 | met | Unchanged |
| 16 | met | `requireToken` still checks the Bearer token before the body is read on every non-Pair path (`handler.go:83-95`); `TestRequireToken` passes with the new two-handler signature |
| 17-21 | met | Pair still runs through the same `server` (shared `srv`) and validate interceptor; the under-the-cap cases still reach Pair and get PERMISSION_DENIED for an unknown code |
| 22-27 | met | Unchanged |
| 28 | met | Default `:7443` is still shown in `--help` (asserted in `TestHelpListsEveryCommand`); `dataDir` is unchanged |
| 29-31 | met | Unchanged; `revoke` usage error and exit 1 are unchanged |
| settled: Pair > 4 KiB → RESOURCE_EXHAUSTED | met | `TestPairRequestSizeCap`, plain and gzip |

Scope: no scope creep this round. The diff only does what FX-1 and FX-2 asked for.

### TEST-1 [minor] The wire cap (`http.MaxBytesReader`) is not tested on its own
- **Where:** `internal/syncworker/handler.go:87`, `handler_test.go` case "over the cap".
- **Rule:** checklist §3: each guard has a test that fails when that guard is removed.
- **Evidence:**
  - For an uncompressed unary body, connect's own `readMaxBytes` check (`envelope.go:346`) refuses an oversized message with RESOURCE_EXHAUSTED whether or not `MaxBytesReader` is there.
  - So deleting line 87 alone leaves the suite green. `checks.md` says the test "fails without either cap", which means the test fails only when both caps are removed.
  - `MaxBytesReader` is now a redundant extra layer: connect's limit already bounds what is read.
- **Fix:** none needed now. Either keep it as an untested second layer, or drop it and note in the comment that connect's read limit bounds the wire body too. I'd defer this.

### SEC-adjacent [minor] An over-limit gzip body is still fully decompressed (streamed, not buffered) before the refusal
- **Where:** connect-go `compression.go:101-107`. When the limit is exceeded, it runs `io.Copy(io.Discard, decompressor)` so it can report the full size.
- **Evidence:**
  - Memory stays bounded at 4 KiB plus a copy buffer.
  - CPU is bounded by the 4 KiB wire cap: at most about 4 MiB of inflate, which takes milliseconds.
  - The comment at `handler.go:58-61` says an unauthenticated caller can't make the worker "decode more than this", which is slightly too strong.
- **Fix:** optional wording change ("buffer" instead of "decode"). The security specialist owns this; it does not block. This is also the reason the `MaxBytesReader` wire cap is worth keeping, which argues against dropping it under TEST-1.

### ARCH-1 [minor] ADR 0034 and design.md still describe the cap as only an `http.MaxBytesReader` on the body
- **Where:** `docs/adr/0034-sync-worker.md:66` ("with its body capped at 4 KiB"); `design.md:294` and `design.md:603`.
- **Rule:** learning "A build deviation from a mechanism an ADR states updates the ADR in the same slice".
- **Evidence:**
  - The ADR sentence is still true, because the body is capped. It just doesn't say that the decoded size is capped too.
  - `design.md` names `MaxBytesReader` as the whole mechanism.
- **Fix:** add "compressed or decoded, via a Pair handler with its own read limit" to ADR 0034:66. This is a one-line doc edit. It is minor because the ADR doesn't state anything false.

No blocking or major findings. CONS: the two `NewSyncServiceHandler` calls repeat the interceptor option, which is acceptable for two lines. PRAC: `main`'s switch with an empty first case is correct; `usage[cmd]` only ever gets known keys, since unknown first args fall through to `cmd == ""`.

## Learnings candidates
- In connect-go, a procedure-specific read limit is enforced most cleanly by building a second handler from the same implementation with its own `WithReadMaxBytes` and routing that one procedure's path to it in the HTTP wrapper. An `http.MaxBytesReader` in front is then only defense in depth for the wire body. connect still streams an over-limit gzip body to the end to report its size, so the wire cap is what bounds CPU. Say this in the comment rather than claiming decode is bounded. (Stacks: go, protobuf; applies to design, build, review.)
- A mutation note in `checks.md` should name each guard it removed separately ("fails without cap A; fails without cap B"), not "either", so a redundant guard isn't mistaken for a tested one. (Applies to: build, review.)
