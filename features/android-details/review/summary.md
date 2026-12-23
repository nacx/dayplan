# Review summary: android-details

Mode: **lean** (one combined reviewer per round; specialists when triggered). 2 rounds; verdict DONE at round 2.

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, api, ux | 1 (SPEC-1 snackbars under the page) | 5 (PRAC-2 title lost on leave, PRAC-1 closed-frame on follow/back, ARCH-1 eager stream, SPEC-2 prompt log, TEST-1) | 10 (SEC-1, API-1, UX-1, UX-2, PRAC-3, PRAC-4, CONS-1, combined polish ×3) | FX-1…FX-7 (incl. SEC-1 and the checks baseline) in 001886f | 7 minors | 0 |
| 2 | combined | 0 | 0 | 4 (PRAC-1, PRAC-2, TEST-1, two snackbars mid-slide) | — | 4 | 0 |

## Deferred
- r2 PRAC-1: a blank-reverted title leaves a stale typed entry a later flush can send (needs a concurrent remote rename).
- r2 PRAC-2: the notes autosave also flushes a half-typed title (≤ 300 ms window).
- r2 TEST-1: no test for a subtask rename's leave-flush; two misleading assertion messages; no direct push/pop assertion.
- r2: two snackbars render for ~300 ms during a page slide.
- r1 PRAC-3: the pure bridge calls toggleTaskLine/reminderPresets run on the main thread.
- r1 PRAC-4: the link picker shows the previous search's candidates until the new answer.
- r1 polish: disabled reminder Set has no TalkBack reason; no 2 s grace for a subtask completed in the detail; two notices when a parent is deleted under its subtask's detail.
- r1 CONS-1: `timestampOf` duplicated in `remind/`.
- r1 API-1: ambiguous doc comment on `WatchTaskResponse.subtasks`.
- r1 UX-1: no empty-results state in the link picker. UX-2: "Saved" blinks when notes editing starts.
- Pre-existing, not this feature: `ReminderSyncTest` flake (fails on c163f38 too), `CalendarA11yTest.ac22` intermittent, `CalendarViewsTest.ac9` date time bomb (fixed in side PR #84). Root-cause fixes go in separate PRs (user's rule).

## Final checks (head 001886f)
make lint 0 · make test 0 · make breaking (origin/mobile) 0 · make check clean · make android-test 0 · DetailsPerfTest (benchmark) green ×2 · device: DetailsTest/DetailsA11yTest/EditingTest affected set 30/30 after the fixes; full suite 205/211 before them (failures pre-existing/intermittent, see above) · real app checked on the AVD through the accessibility tree.

## To confirm with the user
- AC-25's end-to-end guard for the 100k-character open is 600 ms (the approved proposal said 400 ms): the test API's idle wait covers the notes composing over the frames after the page shows; in-app it opens in ~43 ms.
