# Round 1 verdict: FIX
Two major problems I found hold up when I re-checked them against the code. First, the perf helpers behind the settled AC-22 timing are never called in production. Second, the snackbar timeout calls an API 29 method on a minSdk 26 app, which crashes on Android 8–9. None of the specialists raised a blocking or major finding: security found nothing, API raised one minor, UX raised three minors. All checks are green, and every AC is met or settled.

## Fix brief
### FX-1 (from PRAC-1) Connect the row cache and the single-task prediction, or remove them
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:129` (state combine) and `:221-228` (`shownTask`); `today/TodayRows.kt` (`RowCache`); `today/Predict.kt:44` (`predictTask`).
- **Problem:** Commit b49b9ac added `RowCache` and `predictTask`, and the slice-7 note says both are in use. A grep shows only their own unit tests call them. Today every emission rebuilds all ~500 rows. Each tap or sheet pick also runs a full `predict()` on the main thread, which copies and rebuilds the whole `WatchDayResponse`. settled.md's AC-22 timing ("tap → composed median 8 ms") therefore may not describe the committed code.
- **Expected outcome:**
  - Option A: the VM keeps one `RowCache`, calls `reset(view, now, zone)` with the unpredicted core view, and passes the cache to `rows(...)`. `shownTask` uses `predictTask(lastView, pending.edits.value, id)`.
  - Option B: delete both helpers and their tests.
  - Either way, correct the implementation notes, then re-take the in-app timing on the committed code and record it in the notes for the AC-22 human check. `make android-perf` still passes.

### FX-2 (from PRAC-2) Guard `getRecommendedTimeoutMillis` by SDK level
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt:99-108`.
- **Problem:** `AccessibilityManager.getRecommendedTimeoutMillis` exists only from API 29, and `minSdk` is 26. On API 26–28 with TalkBack off, the first notice throws `NoSuchMethodError`. That notice can be a delete (main thread) or a failed edit (the process-scoped writer's coroutine), so the app crashes either way. `make lint` doesn't run Android lint, so nothing catches it.
- **Expected outcome:** Below API 29 the notice keeps its own duration, and nothing crashes. Use an `SDK_INT >= Q` guard, following the pattern in `NsdBrowser.kt`.

### FX-3 (from PRAC-3, PRAC-4) Clean title and note input the way the core validates it
- **Where:**
  - `today/TaskSheet.kt`, `NoteField`'s `onValueChange`.
  - `today/EntryBar.kt:77`.
  - `TodayViewModel.kt:235`.
- **Problem:**
  - Line breaks: both fields replace only `'\n'`. The core refuses every character in `domain.LineBreaks` (`\r\n\v\f\u0085  `). A pasted `\r` or U+2028 in a note therefore fails with "Couldn't save: the planner refused it".
  - Title order: `add` trims and then truncates. Input longer than 1,000 characters can end in a space, which the core refuses as untrimmed.
- **Expected outcome:**
  - Every `LineBreaks` character becomes a space in both fields.
  - `add` uses `take(MAX_TITLE).trim()`.
  - A JVM test covers the note case.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | minor | `NOTED` set defined twice; note limit stored apart from the title limit | Tidy-up only, no behaviour change |
| PRAC-5 | minor | Restored row flashes before Can't-undo; a repeated identical add isn't re-announced | Rare path (needs a remote change inside the snackbar window); cosmetic |
| API-1 | minor | `step_revision > 0` rule untested | Fails closed anyway (no step has revision 0); add it with the next API change |
| UX-1 | minor | Failure reasons are hardcoded English | The app is English-only today; move them to resources when localizing |
| UX-2 | minor | One-line snackbar may cut off the failure reason | Unmeasured; check at large font scale together with the pending human checks |
| UX-3 | minor | `contentDescription` on the entry field may hide the typed text from TalkBack | Belongs to the AC-21 human TalkBack check already pending |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- When a perf slice adds helpers (caches, cheap predictors), its done check greps that production code calls them. Unit tests of a helper prove nothing about the hot path. (android-editing r1 PRAC-1)
- Android: `make lint` doesn't run Android lint, so platform calls newer than `minSdk` slip through. Either run `:app:lintDebug` with NewApi as an error, or review every platform API against `minSdk`. (android-editing r1 PRAC-2: `getRecommendedTimeoutMillis`, API 29, minSdk 26)
- Phone text fields clean input with the core's own rules (`domain.LineBreaks`; truncate, then trim), not just `'\n'`. (android-editing r1 PRAC-3/4)
