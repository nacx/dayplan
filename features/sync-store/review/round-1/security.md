## Reviewer: security (SEC)
## Scope checked
I read the diff for 186dc017..aa628b7: `internal/store/sqlite/{sync.go,seed0007.go,store.go,migrations/0007_sync.sql}`, `internal/domain/{sync.go,groups.go}`, the `core.Store` port changes in `internal/core/core.go`, `main.go` and `test/e2e/server/server.go`. Against that I checked the spec's security section, settled.md, checks.md and the ADR 0030 encryption and AAD rules. I used grep to find every SQL construction in the diff and every caller of `HLC.Receive`, and to see what the tests cover. I executed nothing beyond reading and grepping.

Trust boundaries:
- **Local API caller (UI or connect).** Their input reaches the SQLite writes. Every value is bound with `?`. The strings concatenated into SQL are compile-time constants only (`taskColumns`, `seriesColumns`, `pairIs`), so there is no injection.
- **Outbox and AckOutbox.** They are only on the `core.Store` port. No API handler exposes them; the connectapi diff touches only a bench test.
- **Replica ID.** It comes from `uuid.NewString()`, which is v4 and uses crypto/rand. It is not tied to the hardware or the user, as the spec requires. `github.com/google/uuid v1.6.0` was already in go.mod, and go.mod/go.sum did not change, so there is no new dependency.
- **Outbox data at rest.** It sits as plaintext in the same database as the data it copies. This matches the spec, which accepts it; transport encryption is ADR 0030's job.
- **Remote peer (paired device).** It reaches the code only through `HLC.Receive`, which has no production caller yet. See SEC-1.

## Findings
### SEC-1 [minor] HLC counter wraps: a remote stamp with Counter = MaxUint32 makes the next local Tick lower than that stamp
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-store/internal/domain/sync.go:62-66 (Tick), 73-84 (Receive)
- Rule: Receive's own contract in its doc comment ("The clock's next Tick is greater than the returned stamp") and the settled entry "The HLC is complete in this feature: local tick, receive-remote-stamp, and the 24h clamp".
- Evidence: `Receive` copies `remote.Counter` straight into `c.last.Counter`. `Tick` then computes `c.last.Counter+1` as a uint32 with no overflow check. Concrete case:
  - A paired device sends a stamp with Wall = W (W ≤ now + 24h, so the clamp does not apply) and Counter = 4294967295. This can come from a bug or from a compromised device. ADR 0030 puts the stamp in the AEAD associated data, so the relay worker cannot forge it, but a paired device can.
  - Each local Tick while now ≤ W returns (W, 0). That is lower than the remote (W, MaxUint32), so last-writer-wins resolves every local edit to those groups against the remote's value for up to 24h.
  - The clock also stops being monotonic: the persisted `sync_replica.counter` goes back to 0.

  No test covers this boundary: there is no MaxUint32 case in `internal/domain/sync_test.go`. It is not exploitable today because `Receive` has no production caller. It becomes reachable in the feature that wires sync, which is why this is minor.
- Fix: in `Receive`, reject or clamp a remote counter near the limit. Either drop the record as invalid, or treat Counter = MaxUint32 like a far-future wall and clamp it. In `Tick`, when `c.last.Counter == math.MaxUint32`, move to `Wall = c.last.Wall + 1` with Counter 0 instead of wrapping. Add unit tests for both edges.

## Learnings candidates
- none
