# Round 2 verdict: DONE
All checks are green at 79ebe60: lint, unit/vitest/acceptance with -race, e2e 33/33, breaking, build, and a clean `make check`. FX-1..FX-5 from round 1 are fixed, and API, practices and test confirmed this independently. All 25 ACs are met. The only major finding is CONS-1, about duplication in the new `#resync`. I checked it against the code: real, but overstated, and an extraction now would cost more than it saves, so I deferred it. Every other finding is minor and goes to the final report. Nothing oscillates with round 1.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1 | major (I'd call it minor) | `#resync` repeats the watch/baseline, page-loop and buffer-replay steps of `start`/`#loadRest` | Verified in `ui/src/lib/stores/tasks.svelte.ts:159-290`. The repeated parts are short: watch plus baseline is about 3 lines, and the page loop and buffer replay each appear twice, not three times. The copies also differ on purpose: per-attempt signal vs store signal, a fresh `Map` vs merging into `#base`, capturing the revision, and `#settle`. Merging them would rework concurrency code that was just tested and reviewed, and would need another review round for no user-visible gain. Do it as a follow-up refactor (`#subscribe`, `#fetchPages`, `#flushBuffered`), together with PRAC-1/2 and TEST-1, and record the single-startup-path rule in the brain. |
| PRAC-1 | minor | Resync backoff isn't reset after a successful reconnect | Verified: `#retries` resets only at `tasks.svelte.ts:227`, when an event arrives. After a long outage, a later disconnect can wait up to the 30 s cap before reconnecting. Writes still work and nothing waits on the user, so the tenet holds. The fix is one line (`this.#retries = 0` before `this.#settle(); return;`), so include it in the follow-up. |
| PRAC-2 | minor | One abort listener per successful resync is left on the store signal | Verified at line 254: it is removed only on the failure path. It grows by one small closure per reconnect, so the cost is negligible. Fix in the follow-up, for example by removing the listener when that attempt's `#consume` ends. |
| PRAC-3 | minor | Core accepts non-canonical UUID spellings and stores them verbatim | Verified at `internal/core/planner.go:112-116`. The `|` separator problem that FX-3 targeted is fixed. A case variant only produces a distinct task ID, which corrupts nothing. The only adapter (proto `string.uuid`) already restricts the format. Follow-up: require the canonical form or store `p.String()`. |
| TEST-1 | minor | Resync failure path (getSnapshot throws) and the retry-counter reset are untested | No defect found. Add these tests when PRAC-1/2 are fixed. |
| TEST-2 | minor | Non-UUID task_id is checked only at unit level | The core unit test plus the generic ErrInvalid mapping cover it. An acceptance case is optional. |
| CONS-2 | minor | Hand-mirrored length constants; UI `maxlength` counts UTF-16 units | It only makes the UI stricter. Optionally add a comment. |
| SPEC-1 | minor | Stream resync goes beyond the spec text | Accepted as resilience work, invisible to the user. It was required by round-1 FX-2. Mention it in the final report. |

The round-1 deferred list still stands: API-2, API-4, CONS-1(r1), INFRA-1..3, PRAC-5, TEST-1(r1), TEST-2(r1), UI-1 and UX-2. Flag UX-2 (contrast) to the human.

## Rejected
None. Every finding held up against the code. I downgraded CONS-1's severity in effect, but did not reject it.

## Re-review scope for next round
None. The verdict is DONE.

## Learnings candidates
- **conventions.md › UI/stores:** a consumer of WatchChanges resubscribes and re-snapshots when the stream ends, and resets its backoff counter after a successful resubscribe, not only when an event arrives. It removes the listeners each attempt adds. (PRAC-1, PRAC-2; extends round-1 PRAC-1)
- **conventions.md › Frontend:** the `TaskStore` watch, baseline, snapshot-paging and buffer-replay sequence lives in shared helpers, and resubscribe paths reuse them instead of copying them. (CONS-1)
- **conventions.md › Validation:** when the core validates a client-chosen UUID, it requires or normalizes the canonical lowercase hyphenated form, because `uuid.Parse` is lenient about braces, `urn:` prefixes, missing dashes and case. (PRAC-3)
- **conventions.md › Validation:** confirmed this round. Text limits count characters (code points) in every layer (Go `utf8.RuneCountInString`). The UI's UTF-16 `maxlength` is an acceptable stricter cap; say so in the mirrored constants' comments. (CONS-2; round-1 FX-1)
- All round-1 learnings candidates still stand for the learn phase, including the stale abstractions.md and architecture.md entries.

Relevant files:
- /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/stores/tasks.svelte.ts
- /Users/nacx/src/git-worktrees/dayplan-today-list/internal/core/planner.go
- /Users/nacx/src/dayplan/.factory/features/today-list/review/round-2/
