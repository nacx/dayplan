# Review summary: android-gestures

Mode: lean (combined reviewer + risk-triggered specialists), 2 rounds of at most 5.

## Round 1 (range 72283e5..04cc4a1, the whole feature) — FIX
Reviewers: combined, security, api, ux.

| Finding | Severity | Outcome |
|---|---|---|
| PRAC-1 ON_START "back to today" also fired on rotation and on returning from Sync | major | fixed (FX-1, 8470449) |
| UX-1 white text/icons on swipe fills below 4.5:1 | major | fixed (FX-2) |
| CONS-1 / UX-2 day labels hardcoded English; UX-3 stray KDoc | minor | fixed (FX-3) |
| API-1 DropTask doc "a completed task never changes day" inexact under a parent | minor | fixed (FX-4) |
| PRAC-2 Starting header used the system clock | minor | fixed (FX-5) |
| PRAC-2 overlapping swipe-back animations can jitter a frame | minor | deferred |
| CONS-2 LocalDate → proto Date built inline 4× | minor | deferred |
| UX-4 Today pill touch target 32 dp | minor | deferred (human check) |
| UX-note day change passes briefly through Starting (header drops counts/sync) | minor | deferred (human check) |
| Security | — | no findings |

## Round 2 (range 04cc4a1..8470449, the fixes) — DONE
Reviewers: combined, api, ux (added: the fixes changed the colours UX-1 flagged).

| Finding | Severity | Outcome |
|---|---|---|
| UX-1 (r2) a stop while on Sync resets the day when Today next shows | minor | rejected by the combined reviewer: it is the spec's rule (a real leave and return) |
| API, combined | — | no findings; all five fixes verified |

## Deferred
- CONS-2: `LocalDate.toProtoDate()` helper for the four inline conversions.
- PRAC-2: cancel the previous slide-back job when a new swipe starts.
- UX-4: a 48 dp touch target for the Today pill (if it proves hard to hit on the phone).
- The brief Starting header on a day change (judge on the phone).

## Final checks (HEAD 8470449)
make gen / lint / check / breaking (origin/mobile) / android-test green; Go make test and e2e (407) green at 04cc4a1 with no Go change since but generated docs; device: full suite 126 tests with 2 pre-existing failures (TodayA11yTest.ac20 time bomb, AccessTest.ac12 flake on the slice-0 build too), round-2 targeted run 17/17; @Perf on the benchmark AVD within budget (drops ~8 ms, swipes ~16 ms to composed; drag 0.1–0.2 % janky; day change ~60 ms).

## Human checks still open
The drag on the Nord 4 (≤ 1 % janky), gestures and back-edge swipes on the phone, Remove animations on the phone, TalkBack on the AVD/phone, and the UX-4 / Starting-flash observations.
