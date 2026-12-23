## Reviewer: combined
## Scope checked
- Round-2 range 66ec5d6..9df8678 (one commit, "fix(mobile-search): review round 1", 4 test-only files). I read diff.patch, context.md, the round-1 verdict, round-2 checks.md and the FX-1/FX-2 lines in implementation-notes.md.
- I re-read `SearchCore.call` and `ac6_liveResultsLatestQueryWins` in the worktree (`android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt:160-175, 281-293, 359-402`).
- I grepped `test/` for remaining `setStatusNote` / `SetStatusNote` uses.
- I looked at the full instrumented suite still running (`make android-test-device`, pid 18030, log `/private/tmp/claude-501/-Users-nacx-src-git-worktrees-dayplan-mobile-search/f2256cbf-4253-40db-a61c-975975ea88d9/scratchpad/full.log`). After about 690 s it had no FAILED lines and had not finished.
- No production code changed in this round, so the AC verdicts from round 1 still stand on the full range.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1..AC-n (all) | met | Round 1 traced every AC in code. This round touches only JVM and Go tests. |
| AC-6 | met, now really tested | Each of "r", "re" and "ren" is set and seen at the fake (`awaitRequested`) before "rent". The test asserts that all four were requested in order. The fake counts an interrupted held call as finished. The mutation `flatMapLatest` → `flatMapMerge` fails the test (checks.md, implementation notes). |
| AC-4 | met | `match_test.go:70` now calls `harness.SetStatusNote(t, c, seed, noted, "dentist")`. |

FX-1 is resolved. `harness.SetStatusNote(t testing.TB, c, client, id, note)` is at the end of `test/acceptance/harness/helpers.go:955-963`, and the local copy is gone. blocker-reason's copy was left in place, which the brief allowed. `make lint` and `make test` pass.

FX-2 is resolved:
- `awaitAnswered(before + 4)` matches four calls: three stale calls, each answered or interrupted, plus "rent".
- The counter is incremented exactly once on each path: the catch block rethrows, so it never also reaches the success increment.
- The "requested" assertion uses `drop(before)`, so it only looks at requests made after the stale prefixes were held.

### TEST-1 [minor] The new helper split the KDoc of `results`, leaving one doc comment orphaned
- **Where:** `SearchAcceptanceTest.kt:281-282`.
- **Evidence:** `/** Waits for the results of [query] satisfying [ok]. */` now sits directly above `awaitRequested`'s own KDoc. `SearchModel.results` (line 291) has lost its doc, and the first comment documents nothing.
- **Fix:** move that line back above `private suspend fun SearchModel.results`.

## Learnings candidates
- When a helper is inserted between a KDoc and its function, the KDoc stays behind. Review the lines around inserted declarations in test files too.
