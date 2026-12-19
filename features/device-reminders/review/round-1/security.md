## Reviewer: security
## Scope checked
Read the round-1 context pack, `settled.md`, `checks.md`, the findings format, and the Security sections of the go and protobuf stack files. Reviewed the non-test diff: `planner.proto`, `connectapi/server.go`, `syncclient/{attempt,client,loop}.go`, `core/{core,next,planner,reminders,remote}.go` and `main.go`. I used grep to check where the PlannerService handler is mounted (`main.go:100,137` mounts it only on the in-process Wails asset handler, and `synchub` serves only the sync service). Nothing was executed.

## Findings
No findings.

What I checked at each trust boundary:
- **WatchNextReminder (new RPC).** The only caller is the local UI or shell, through the in-process handler. The RPC is not served on the hub's network listener. It takes no input and returns only an instant, the same data `Task.remind_at` already exposes. Each subscription adds one goroutine and one map entry, and both are freed when the context ends. This matches the existing `WatchPendingCount`, and no remote principal can open subscriptions.
- **Reminder data from paired peers (via ApplyRemote).** A peer can only move, clear or consume a reminder. This ends the hold, which is the intended behavior (ADR 0031/0037). `settleHeld` and `earliestReminder` work only on stored instants, with no unchecked arithmetic beyond `since.Add(HoldMax)` on the local clock. Late reminders found in one scheduler pass share one `Attempt`. A held reminder is released after at most 10 s and then consumed, so a peer that plants past-due reminders can't make the client loop on sync attempts.
- **Attempt ending a backoff wait (`loop.go:189`).** Each late reminder can trigger at most one extra sync pass. `Attempt` returns at once without a pass when the device is unauthorized or unpaired (`attempt.go:140`), so a revoked credential isn't retried.
- **Secrets and logs.** The new debug lines log task IDs, reasons and lateness only, with no titles (this matches settled.md). No tokens or pairing material reach the core logger, and `Paired` returns only a bool.
- **Supply chain.** The diff adds no dependencies.

## Learnings candidates
- none
