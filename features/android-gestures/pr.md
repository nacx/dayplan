## Summary

The Android Today screen only showed today, and tasks couldn't be reordered, nested or completed without opening the action sheet. This adds the gestures the Mac has: drag to reorder, nest and un-nest; swipe right for Done and left to delete (with Undo); and day navigation from the header, with every day live and editable.

**How:**
- New `DropTask` RPC: the phone sends the Mac's own drop point (the visible rows around it and the subtask list), and the core lands it with a literal Go port of the Mac's landing rule (`order.ts` `planMove`), reusing the move path (one undo step). One fixture file drives the TypeScript, Go and Kotlin tests so the copies stay in step. ADR 0043 (amends 0017, 0039, 0041).
- `WatchDayRequest.day` (optional, additive): a fixed day's live view; unfinished tasks carry over only into today, as on the Mac.
- Android: one gesture detector over the list (long-press drag with a still list and an insertion line, horizontal swipes), a header with ‹ › / Today / a one-day swipe, next-frame predictions of drops, and TalkBack actions for every gesture (Move up/down via `DropTask`, nest/unnest via the existing `NestTask`/`UnnestTask`).

## Review

2 review rounds; 12 findings raised, 7 fixed, 4 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (architecture, consistency, practices, tests, spec) | Opus 5.5 | 1, 2 | Every AC traced through `DropTask`/`resolveDrop`, `WatchDay(day)`/`ShownOn`, the Kotlin ports, gesture detector, drag layer, swipes, view-model day handling and lifecycle | 3 / 3 / 0 |
| Security | Opus 5.5 | 1 | `DropTask` and `WatchDay.day` validation (proto + core), index guards in the landing port, logs, dependencies | 0 / 0 / 0 |
| API | Opus 5.5 | 1, 2 | `DropTask` and `WatchDayRequest.day`: modeling, REST binding, validation, error codes vs docs, buf lint/format/breaking | 1 / 0 / 0 |
| UX | Sonnet 5.5 | 1, 2 | Header labels and controls, swipe layers' contrast in both themes, touch targets, strings | 3 / 1 / 1 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All five round-1 fixes are resolved in the code (the day resets to today only after a real trip to the background, readable swipe colours in both themes, day labels from resources, an exact `DropTask` doc, the loading header on the app's clock), the checks are green, and every AC is met; the Nord 4 drag and the phone checks are still human checks.

<details><summary>Deferred items (4)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | `LocalDate` → proto `Date` built inline four times | Tidy-up, no behaviour change |
| minor | A second swipe within 160 ms of the first can jitter for a frame | Cosmetic; to judge on a real device |
| minor | The Today pill's touch target is 32 dp | To judge in the phone check |
| minor | A day change briefly shows the loading header (no counts or sync glyph) | Within the day-change budget; to judge on the phone |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L108) | On today the header reads "Today" with Previous day and Next day, and no Today control |
| [AC-2](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L123) | Next and Previous day show tomorrow's and yesterday's tasks, with a Today control |
| [AC-3](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L153) | Today returns to today's list, carried-over tasks included |
| [AC-4](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L178) | A swipe on the date row pages exactly one day, however long or fast |
| [AC-5](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L203) | Sideways swipes on the list don't change the day; vertical swipes scroll |
| [AC-6](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/day_test.go#L66) | Unfinished tasks carry over only into today, never into other days |
| [AC-7](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/day_test.go#L95) | Another day's view updates live when another client adds to it |
| [AC-8](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/day_test.go#L112) | Other days are editable; New task adds to the day shown |
| [AC-9](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L275) | Coming back to the app (or tapping a reminder) shows today; rotation and Sync keep the day |
| [AC-10](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L340) | A long-press released without moving opens the action sheet |
| [AC-11](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L356) | A drag reorders at once, and the order survives a restart |
| [AC-12](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L373) | Dropping on a row's right part makes the task its subtask |
| [AC-13](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L86) | Nesting is refused where the Mac refuses it |
| [AC-14](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L388) | A subtask dropped in a top-level gap leaves its parent |
| [AC-15](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L129) | Subtasks reorder among their siblings |
| [AC-16](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L141) | A parent moves as one block with its subtasks |
| [AC-17](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L154) | A carried-over task dropped among today's takes today; today's task into the carried block lands first |
| [AC-18](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L218) | A completed task keeps its day when dragged |
| [AC-19](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L239) | Hidden completed tasks keep their relative order |
| [AC-20](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L405) | Releasing outside the list or in place changes nothing |
| [AC-21](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/test/acceptance/android-gestures/drop_test.go#L289) | A drop the list no longer fits is refused; the phone shows the core's order and a notice |
| [AC-22](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L433) | Swipe right toggles Done (with the 2 s grace) and back to To do |
| [AC-23](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/test/java/dev/nacx/dayplan/today/GesturesAcceptanceTest.kt#L697) | Swipe right on a parent completes its subtasks, like the check |
| [AC-24](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L459) | Swipe left deletes with the 8 s Undo |
| [AC-25](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L485) | A short swipe snaps back with no change |
| [AC-26](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesTest.kt#L506) | A vertical gesture on a row scrolls instead of swiping |
| [AC-27](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesA11yTest.kt#L137) | TalkBack row actions (move, nest, unnest, done, delete) do what the gestures do |
| [AC-28](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesA11yTest.kt#L176) | Header controls are named and a day change is announced |
| [AC-29](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesA11yTest.kt#L210) | With animations off, days, drops and swipes change at once |
| [AC-30](https://github.com/nacx/dayplan/blob/8470449bfa0800c3301a2a15ee95a441b32c700d/android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesPerfTest.kt#L194) | Drops and swipes show in the next frame; day change ≤ 100 ms; drag ≤ 3 % janky |

Rejection tests carry a control request that must succeed. Device tests run on an emulator; the drag on a real phone (≤ 1 % janky), back-edge swipes, Remove animations and TalkBack are checked by hand.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
