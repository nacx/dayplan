# Review summary: android-sync (lean mode)

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, ux | 0 | 4 (PRAC-1 driver start race, PRAC-2 camera bind race, PRAC-3 NSD resolves <API 34, UX-1 Allow after a failed scan) | 12 | 4 majors (FX-1..4) + SEC-1, SEC-2 (partly), PRAC-5 | rest of the minors | 0 |
| 2 | combined, ux | 0 | 0 | 2 | — | PRAC-1 (r2) | TEST-1 (r2, done) |

Verdict: round 2 DONE.

## Deferred
- r2 PRAC-1: below Android 14 a resolve running at the deadline can make the next discovery's first resolve fail (rare; next trigger recovers).
- r1 PRAC-4: the "pairing succeeded" log has no device ID (the Go client logs it when the loop starts).
- r1 combined UX-1: a tapped link doesn't ask for local network access before Pair (recoverable via Allow).
- r1 combined UX-2: no feedback for a link opened while removed; edited text keeps the old link's addresses.
- r1 SEC-2 remainder: keyboard personalized learning not turned off (Compose exposes no flag).
- r1 ux UX-2: choices stay tappable while a scanned link joins.
- r1 ux UX-3: unpair confirmation not announced to TalkBack.
- r1 ux UX-4: viewfinder has no TalkBack description.
- r1 TEST-1: AC-29 perf run paired to a hanging peer not recorded (manual cold start measured).

## Final checks (HEAD c91dba4)
make lint 0 · make test 0 · androidpeer test 0 · make android-test 0 · sync instrumented 23/23 · make check 0; round 1 (unchanged scope): e2e 407 passed, android-test-device 49/50 (pre-existing time-bound TodayA11yTest.ac20), android-perf 5/5.
