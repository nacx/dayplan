## Reviewer: practices (PRAC)
## Scope checked
I reviewed the round-2 diff c00cde2..HEAD: the core character-count limits, UUID and session validation, the error docs in the proto and core, the Notice id and key, and the store's `#consume`/`#resync`/`sleep`. I also read it against the surrounding store code (`start`, `cover`, `#loadRest`, `#settle`, `#render`, `#send`) and the round-1 FX-1..FX-5. I ran `make lint` in the worktree and it exited clean. I relied on checks.md for the test, e2e and breaking results.

FX-1..FX-4 are addressed correctly:
- **Resync ordering:** it watches, takes the baseline, buffers, then snapshots, so no change is lost in between.
- **Pending ops:** they are kept, and the reload's revision retires the confirmed ones through `#settle`.
- **Failed attempt:** it aborts its own stream, so `#consume` doesn't queue a second resync.
- **Stream dying during the reload:** a follow-up resync is queued on `#loading` after the current one.
- **`cover` during a resync:** it is serialized through `#loading`, and its range extension still loads.

I found no blocking or major issues.

## Findings
### PRAC-1 [minor] The resync backoff is not reset after a successful reconnect
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts:549, :572, :602
- Rule: FX-2 "Retries are bounded or backed off" (round-1 verdict.md); the never-wait tenet.
- Evidence: `#retries` returns to 0 only when a stream event arrives (`#consume`, line 549). A successful `#resync` returns at line 603 and leaves `#retries` at however many attempts it took.
  - Failure scenario: the core is unreachable for about a minute, so `#retries` climbs to 7 or more and the delay reaches the 30 s cap. The reconnect then succeeds, but the user makes no change, so no event arrives. Later the stream breaks again, for example the Mac wakes from sleep. The first reconnect now waits 30 s instead of 500 ms.
  - During that window, other clients' changes are not shown and confirmed ops stay pending.
  - The bounded cap limits the impact, so this is minor.
- Fix: set `this.#retries = 0` after a successful resync, just before `this.#settle(); return;`.

### PRAC-2 [minor] Each successful resync leaves an abort listener on the store's signal
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts:577, :602-603
- Rule: Review checklist: resource leaks.
- Evidence: the `stop` listener (and its `AbortController`) is removed only on the failure path (line 607). After each successful reconnect it stays on `this.#abort.signal` for the life of the store, even once that attempt's stream has ended. It grows by one per reconnect: small, but it never shrinks.
- Fix: when `#consume` for a resync stream returns, remove its `stop` listener. For example, pass a cleanup callback to `#consume`, or use `AbortSignal.any([this.#abort.signal, …])` where supported.

### PRAC-3 [minor] The core accepts non-canonical UUID spellings and stores them verbatim
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/internal/core/planner.go:112-116
- Rule: conventions.md Validation, "the core never trusts the adapter" (FX-3).
- Evidence: `uuid.Parse` also accepts `{…}`, `urn:uuid:…` and the 32-hex-digit form without dashes, and it ignores case. The core then stores `cmd.ID` unchanged. A non-API adapter can therefore create IDs the proto would reject. It can also create two distinct tasks for the same UUID (e.g. upper- and lower-case), which slips past the "ever used" uniqueness check. No `|` can get through, so the page-token problem FX-3 targeted is fixed.
- Fix: either require the canonical form (`p, err := uuid.Parse(id); err != nil || p.String() != string(id)` → ErrInvalid), or store `p.String()`.

## Learnings candidates
- conventions.md › UI/stores (the resubscribe rule proposed in round 1): add "reset the backoff counter after a successful resubscribe, not only when an event arrives".
- conventions.md › Validation: when the core validates a client-chosen UUID, it should require or normalize the canonical lowercase hyphenated form, because `uuid.Parse` is lenient.
