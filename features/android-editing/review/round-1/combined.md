## Reviewer: combined
## Scope checked
- Read context.md, spec.md (spec pass and AC table done before opening design.md), then settled.md, implementation-notes.md, checks.md, and design.md (only the parts I needed: the component table and the perf/threading rows).
- Read the full core diff (`internal/core/{planner,undo,core}.go`, `connectapi/server.go`, `planner.proto`) and every Android main file the feature adds or changes: `EditWriter.kt`, `Pending.kt`, `Predict.kt`, `TodayViewModel.kt`, `TodayRows.kt`, `TodayScreen.kt`, `TaskSheet.kt`, `EntryBar.kt`, `MainActivity.kt`, `TodayUiState.kt`, `CoreHolder.kt`, `strings.xml`.
- Commands: `git diff` on the feature range per file; `git show b49b9ac`; `git log` on every acceptance and device test file to check whether tests were weakened; `grep` for `RowCache`/`predictTask` uses, `push(`/undo-stack writes in the core, `LineBreaks`/`MaxStatusNoteLen`/`MaxTitleLen` in the domain, `minSdk`, `SDK_INT` guards, and the lint targets in the Makefile.
- Not re-run: checks.md reports everything green. Security, API and UX belong to this round's specialists. I only touched them in passing.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `TodayViewModel.kt:234-244` (trim, `LocalDate.now(clock)`, client UUID, no parent or priority); `Predict.kt:32` appends at the end; `TodayScreen.kt` onSubmit clears the field, scrolls via `LaunchedEffect(rows.size)` |
| AC-2 | met | `add` returns false on blank (`TodayViewModel.kt:236`); the screen keeps `entry` |
| AC-3 | met | `EntryBar.kt:77` caps at `take(MAX_TITLE)`, and `MAX_TITLE` matches `domain.MaxTitleLen` |
| AC-4 | met | serial `EditWriter.kt:42-63`; predicted appends in order |
| AC-5 | met | `tapCheck` `TodayViewModel.kt:252-273`; reopen uses `reopenPhase` |
| AC-6 | met | `CompleteTask` cascade comes from the core's view (`Predict.kt` predicts only the tapped task) |
| AC-7 | met | `startGrace`/`endGrace` (`TodayViewModel.kt:200-208`) plus `keep` in `rows()` (`TodayRows.kt:45`) |
| AC-8 | met | `combinedClickable` (`TodayScreen.kt` TaskRow); `TaskSheet.kt` holds 7 statuses, priority and Delete; `onDismiss` writes nothing |
| AC-9 | met | `setStatus` `TodayViewModel.kt:276-293`; `onStatus` closes the sheet |
| AC-10 | met | `NoteField` pre-filled; `SetPhase` with an explicit note ("" for none); dismissing sets nothing |
| AC-11 | met | `setPriority`; `PriorityChoice` |
| AC-12 | met | `delete`/`undoDelete` (`TodayViewModel.kt:306-356`) with `step_revision`; `planner.go` `undo` guard; `apply` stamps the revision |
| AC-13 | met | the guard fails after `history.drop` and shows `Notice.CantUndo` |
| AC-14 | met | `endOffer` in `edit()`, in `delete()`, and on `ON_STOP`; `say(…, DELETE_MS)` |
| AC-15 | met | only `delete` shows a Deleted notice |
| AC-16 | met | `sheetRow` comes from live rows; `LaunchedEffect(gone)` closes it |
| AC-17 | met | `Pending` keeps each edit until a view at or past its revision arrives (`Pending.kt:72-87`) |
| AC-18 | met | `shownTask` predicts pending edits, so the second tap sees In progress; the writer keeps order |
| AC-19 | met | `edit()` onFailure drops the edit and says Failed; a failed add emits `restore` and the screen restores the title only when the bar is empty |
| AC-20 | met (device test) | `EditSyncTest`; android-sync is unchanged |
| AC-21 | met except the human part | check: Role.Checkbox, `onClickLabel`, `stateDescription`; row: "Edit task"; live regions; `noticeTimeout`. Focus into the sheet and back is pending human check |
| AC-22 | met differently (settled), with a gap | the guard is 100 ms (settled), and the one-frame budget is a human check. But the perf code that claim rests on is not wired in (PRAC-1) |
| AC-23 | met | every core call goes through the writer on Default; `toggleShowCompleted` runs on `calls` |

### PRAC-1 [major] The perf work for "a tap rebuilds one row" was never connected to the app
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayRows.kt:67` (`RowCache`, plus the `cache` parameter at `:38`), `Predict.kt:44` (`predictTask`), `TodayViewModel.kt:129` and `:221-228`.
- **Rule:** No dead code. The implementation notes and settled.md must describe the code as committed. A perf claim used to settle a budget must be measured on that code.
- **Evidence:** commit b49b9ac adds `RowCache` and `predictTask`, and the slice-7 note says "Perf: `predictTask` (the tapped task only) for intents; `RowCache` … in `rows()`". `grep -rn "RowCache\|predictTask" android/app/src` finds them only in their own files and in `TodayRowsTest`/`PredictTest`. The VM still calls `rows(predict(view, edits), shown, keep, now, clock.zone)` with no cache, so all ~500 rows are rebuilt on every emission. `shownTask` still runs a full `predict()` on the main thread for each tap or sheet pick. That means a full copy and rebuild of a 500-entry `WatchDayResponse`, which is the work `predictTask` was meant to remove. settled.md accepts AC-22 partly on an in-app "tap → composed median 8 ms, state built < 0.6 ms". It's unclear whether that was measured with this code. The two unit tests pass against helpers production never calls.
- **Fix:** In `TodayViewModel`, keep one `RowCache`, call `cache.reset(view, now, zone)` (on the unpredicted view) before `rows(…, cache)` in the state combine, and use `predictTask(lastView, pending.edits.value, id)` in `shownTask`. Alternatively, delete both helpers and their tests and correct the notes. Either way, re-take the in-app timing for the AC-22 human check on the committed code.

### PRAC-2 [major] The app crashes on Android 8 to 9 (API 26 to 28) when any snackbar shows
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt:99-108` (`today.noticeTimeout`).
- **Rule:** Calls must work on every SDK the app declares (`minSdk = 26`, `android/app/build.gradle.kts:32`). An API added later needs an `SDK_INT` guard, as `NsdBrowser.kt:121` does.
- **Evidence:** `AccessibilityManager.getRecommendedTimeoutMillis` was added in API 29. On an API 26 to 28 device with TalkBack off, the first `say()` throws `NoSuchMethodError`. That happens on a delete (main thread) and on any failed edit (the writer's drain coroutine). On the drain coroutine, the error also kills the process-scoped writer or crashes the process. Android lint (NewApi) is not part of `make lint` or `make android-test`, so no check caught it. The AVD and the Nord 4 run newer APIs.
- **Fix:** Use `if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) am.getRecommendedTimeoutMillis(…) else ms`. Optionally add a JVM test of the timeout function that takes the SDK level as a parameter.

### PRAC-3 [minor] A status note with a pasted line break other than `\n` is refused
- **Where:** `TaskSheet.kt` `NoteField` `onValueChange`, which replaces only `'\n'`.
- **Evidence:** `domain.LineBreaks = "\r\n\v\f\u0085  "`, and `ValidStatusNote` rejects any of them. A paste containing `\r` or U+2028 gets INVALID_ARGUMENT and "Couldn't save: the planner refused it". The entry bar has the same gap for titles if the core rejects line breaks there.
- **Fix:** Replace every `LineBreaks` character with a space in both fields.

### PRAC-4 [minor] `add` trims before it truncates
- **Where:** `TodayViewModel.kt:235`, `title.trim().take(MAX_TITLE)`.
- **Evidence:** If the input is longer than 1,000 characters and character 1,000 is a space, the result ends in a space, and the core refuses untrimmed titles. The entry bar already caps the field at 1,000, so the UI path can't hit this. Only direct callers can.
- **Fix:** Use `take(MAX_TITLE).trim()`.

### CONS-1 [minor] The noted-status set and the note limit are defined twice
- **Where:** `NOTED` in `TodayViewModel.kt:409` and in `TaskSheet.kt:79`. `MAX_NOTE = 200` (`TaskSheet.kt`) sits apart from `MAX_TITLE` (`EntryBar.kt`).
- **Fix:** Keep one internal `NOTED` (next to `Status`) and put the two limits together.

### PRAC-5 [minor] A Can't-undo briefly shows the deleted task again (noted for the UX specialist)
- **Where:** `undoDelete` adds `Edit.Restore` before the core answers.
- **Evidence:** In AC-13, the row reappears until FAILED_PRECONDITION comes back, then disappears and the notice shows. Strictly, the core "changes nothing", but the screen flickers, which the "Pending edits" section of the spec rules out. A repeated identical add also doesn't re-announce "Added <title>", because the live region's text doesn't change. Both are left to UX.

## Learnings candidates
- When a perf slice adds helpers (caches, cheap predictors), its done check greps that production calls them. Unit tests of a helper prove nothing about the hot path (android-editing r1 PRAC-1).
- Android: `make lint` doesn't run Android lint, so NewApi calls below `minSdk` slip through. Either run `:app:lintDebug` with NewApi as an error, or review every platform call against `minSdk` (android-editing r1 PRAC-2: `getRecommendedTimeoutMillis`, API 29, with minSdk 26).

(Specialists running this round: security, api, ux. No verdict yet. I'll give it once I'm continued with their reports.)
