# Review summary: android-editing

Mode: lean (max 5 rounds). DONE in round 2.

## Round 1 (combined + security, api, ux)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 2 (PRAC-1 unwired perf helpers, PRAC-2 API 29 call on minSdk 26) | 4 |
| security | 0 | 0 | 0 |
| api | 0 | 0 | 1 |
| ux | 0 | 0 | 3 |
Verdict FIX: fixed FX-1 (wire RowCache/predictTask), FX-2 (SDK guard), FX-3 (line breaks, truncate then trim) in f051fc1. Deferred 6 minors, rejected none.

## Round 2 (combined)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 0 | 2 |
Verdict DONE.

## Deferred
- PRAC-1 (r2): predictTask misses a subtask of a parent with a pending Restore (one undo round-trip; tap ignored, never wrong).
- CONS-1 (r1+r2): NOTED defined twice; text limits and singleLine spread across UI files.
- PRAC-5 (r1): restored row flashes before Can't-undo; a repeated identical add isn't re-announced.
- API-1 (r1): `step_revision > 0` validation untested (fails closed anyway).
- UX-1 (r1): failure reasons hardcoded English.
- UX-2 (r1): one-line snackbar may cut a failure reason (check at large font).
- UX-3 (r1): entry field contentDescription vs typed text under TalkBack (AC-21 human check).

## Final checks (f051fc1)
make check 0, make android-test 0, make android-perf 7/7; round 1 (a179776): make lint/test/breaking 0, e2e 407 passed, android-test-device 79/79.
Human checks pending: AC-22 one-frame on the Nord 4 (AVD in-app median 7.5 ms), AC-21 TalkBack focus into/out of the sheet, AC-13/19 on-screen failure texts, UX-2/UX-3.
