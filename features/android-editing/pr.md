## Summary

The Android Today screen was read-only: you could see the day's plan on the phone but not change it. This makes it editable in place: add a task, tick or change a status (with a note), set a priority, and delete with an Undo, while every rule stays in the Go core.

**How:**
- Kotlin keeps only an ordered list of pending edits (ADR 0039's overlay, generalized from collapse), predicts the edited task until a day view at the write's revision confirms it, and sends edits one at a time in tap order from a process-scoped writer. Cascades, order and counts come from the core's view.
- The core gains one API addition: `UndoRequest.step_revision`. Each undo step records its commit revision, so the phone's delete snackbar undoes exactly that delete and gets FAILED_PRECONDITION (nothing changed) when a synced change dropped it. Recorded in ADR 0041 (amends 0013, refines 0039).
- UI is the chosen "Docked bar" design: a "New task" bar above the keyboard, a 48 dp tappable check, a Material bottom sheet (statuses, optional note, priority, Delete), and a snackbar for deletes and failures only. Sync is unchanged: local writes are pushed by the existing loop.
- Also fixes the APK check, which still expected the old "dayplan" label after the rename to "Dayplan" (CI's android job was red on `mobile`).

## Review

2 review rounds; 12 findings raised, 4 fixed, 8 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (architecture, consistency, practices, tests, spec) | Opus 5.5 | 1, 2 | Every AC traced through the core undo guard and the Kotlin overlay, writer, view model, sheet and entry bar; perf wiring; minSdk calls; input cleaning | 4 / 4 / 0 |
| Security | Opus 5.5 | 1 | The `step_revision` guard and its validation, input caps, logs, manifest change, test peer endpoint | 0 / 0 / 0 |
| API | Opus 5.5 | 1 | `UndoRequest.step_revision`: naming, presence, validation, error codes, docs, buf lint/breaking | 0 / 1 / 0 |
| UX | Sonnet 5.5 | 1 | Copy, snackbar notices, entry bar and TalkBack labels | 0 / 3 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All three round-1 fixes verified against the code (the row cache and single-task prediction wired into the hot path, an SDK guard for an Android 10 call, input cleaned with the core's line-break rules); all checks green; every AC met or settled, with two human checks pending.

<details><summary>Deferred items (8)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Single-task prediction misses a subtask brought back by a pending parent Undo | Only within one undo round-trip; the tap is ignored, never wrong |
| minor | The line-break helper lives in a UI file but the view model uses it | Tidy-up |
| minor | The noted-status set is defined twice; the note limit sits apart from the title limit | Tidy-up |
| minor | A restored row flashes before "Can't undo"; a repeated identical add isn't re-announced | Rare path; cosmetic |
| minor | `step_revision > 0` validation has no test | Fails closed anyway (no step has revision 0) |
| minor | Failure reasons are hardcoded English | The app is English-only today |
| minor | One-line snackbar may cut a long failure reason | To check at large font scale |
| minor | Entry field label vs typed text under TalkBack | Part of the TalkBack human check |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L85) | "New task" adds a trimmed top-level task at the end of today; the field clears and keeps focus |
| [AC-2](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L117) | A blank title adds nothing and the field keeps its text |
| [AC-3](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L134) | A pasted 1,200-character title is cut to 1,000 and added |
| [AC-4](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L151) | Quick repeated adds keep their order on screen and in the core |
| [AC-5](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L166) | A check tap cycles To do → In progress → Done → the completed-from status; waiting/Blocked start |
| [AC-6](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L193) | Completing a parent completes its open subtasks, as the core stores them |
| [AC-7](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L213) | With completed hidden, a ticked task stays 2 s; a second tap reopens and keeps it |
| [AC-8](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L255) | A tap or long-press opens the sheet (statuses, priority, Delete); back/outside/swipe close it with nothing written |
| [AC-9](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L316) | Picking a status in the sheet closes it and stores the status |
| [AC-10](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L340) | Waiting statuses and Blocked take an optional, pre-filled note; dismissing sets nothing |
| [AC-11](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L391) | Picking a priority shows the dot and stores it; None clears it |
| [AC-12](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/test/acceptance/android-editing/undo_test.go#L29) | Delete, then Undo restores exactly that task with its subtasks and reverts nothing else |
| [AC-13](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/test/acceptance/android-editing/undo_test.go#L116) | After a synced change to the deleted task, Undo changes nothing and says it can't |
| [AC-14](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L452) | The delete snackbar ends after 8 s, on another edit, in the background, or when a newer delete replaces it |
| [AC-15](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L526) | No other edit shows a snackbar or offers undo |
| [AC-16](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L549) | An open sheet follows changes from other devices and closes if its task is deleted |
| [AC-17](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt#L707) | With a slow core, an edit shows at once and never flickers back before it's confirmed |
| [AC-18](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt#L766) | Two quick taps apply in order (To do → In progress → Done) |
| [AC-19](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt#L793) | A rejected edit reverts with "Couldn't save: …"; a failed add gives its title back |
| [AC-20](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/sync/EditSyncTest.kt#L85) | Adds, completions, priorities and deletes reach the hub within seconds |
| [AC-21](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingA11yTest.kt#L84) | TalkBack: check, row action, sheet, entry bar and snackbar are labelled and announced |
| [AC-22](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingPerfTest.kt#L111) | A check tap or priority is drawn quickly on the AVD with 10k tasks; Today's budgets still pass |
| [AC-23](https://github.com/nacx/dayplan/blob/f051fc1061b09f23d76d605985d9d94cd731b2cc/android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt#L595) | Under StrictMode, every edit runs with no core call on the main thread |

Human checks: the one-frame budget for AC-22 (in-app timing on the emulator: tap to composed frame, median 7.5 ms; the automated test guards 100 ms because the test API itself adds ~50 ms), TalkBack focus into and out of the sheet (AC-21), and the on-screen failure texts the device can't force (AC-13, AC-19).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
