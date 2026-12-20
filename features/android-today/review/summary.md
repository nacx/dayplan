# Review summary: android-today
Mode: lean (max 5 rounds). Rounds: 2. Final verdict: DONE (round 2).

## Round 1 (combined + security, api, ux)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 1 (SPEC-1 TalkBack didn't read the title) | 1 (PRAC-1 background return blanked the list and lost scroll) | 3 (CONS-1, API-minor, PRAC-2) |
| security | 0 | 0 | 0 |
| api | 0 | 0 | 2 (API-1, API-2) |
| ux | 0 | 0 | 3 (UX-1, UX-2, UX-3) |
Verdict FIX: FX-1, FX-2 fixed in 6d926bd. Everything else deferred.

## Round 2 (combined)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 0 | 1 (PRAC-1 r2) |
Verdict DONE.

## Deferred (all minor)
- UX-1 / CONS-1: done toggle under 48 dp and unlabeled (`show_completed` string unused)
- UX-2: debug seed gives no result on the adb side (logcat only)
- UX-3: dangling "·" in `counts_open`; date heading lacks heading semantics
- API-1: `WatchDayResponse.revision` doc overstates the guarantee (views aren't sent for unchanged content)
- API-2 / API-minor: `Task.notes` doc doesn't say day views leave notes empty; `DayTask.task` doc names a nonexistent GetTask
- PRAC-2 (r1): seed emptiness check covers 10 years back to 1 year ahead only
- PRAC-1 (r2): after midnight, yesterday's view shows for ~2 frames on return from background

## Final checks
make lint 0, make test 0, make check clean, make breaking (origin/mobile) 0, make android-test 0, android-test-device 29/29 (+21/21 Today after the fix), android-perf 5/5 (benchmark build), make test-e2e 412/413 (list-inline-add AC-4: pre-existing flake on the mobile base).

## Human checks pending
- TalkBack by ear on a device or the AVD (AC-20); semantics verified with uiautomator dump.
- Scroll smoothness on a real phone (≤ 1% dropped frames; AC-22, settled).
- Light/dark look (AC-23): checked on the AVD with seeded data.
