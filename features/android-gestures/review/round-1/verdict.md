# Round 1 verdict: FIX

## Rationale
Two major findings both check out against the code, and both are cheap to fix:
- **PRAC-1 (mine):** the Today screen jumps back to today when the phone rotates or the user comes back from the Sync screen. The spec only allows that on a return to the foreground.
- **UX-1 (UX reviewer):** the swipe layer's white text and icon are hard to read on its green and red fills.

All automated checks pass. The two device-test failures were there before this feature, and the AVD perf budgets hold. The security review found nothing. The API review has one minor doc wording point, worth fixing alongside since the proto is being touched anyway. I fold in the minor points that are one-line, low-risk fixes in files these fixes already touch. The rest are deferred with reasons below. This is round 1 of 5, so there is no escalation.

## Verification of blocking and major findings
- **PRAC-1, confirmed.**
  - The reset is wired in `TodayScreen.kt:241` as `LifecycleEventEffect(Lifecycle.Event.ON_START) { actions.foreground() }`, and `foreground` is `today::onForeground`, which calls `goToday()`.
  - `MainActivity` swaps `Screen.TODAY` and `Screen.SYNC` with `when (screen)`. So coming back from Sync puts TodayScreen back into composition and re-registers the observer. `LifecycleRegistry.addObserver` then replays ON_START, because the activity is already started.
  - The manifest's `MainActivity` declares no `configChanges`, so rotation or a light/dark switch recreates the activity, and the new composition fires ON_START again. The ViewModel's `shownDay` survives that and is then reset.
  - No test covers either path. The AC-9 device tests only send the app to the background and back.
- **UX-1, confirmed.**
  - `TodayScreen.kt:829` and `:832` hardcode `Color.White` for the icon and the 14sp label.
  - The fills come from `ui/theme/Color.kt`: dark `error` 0xFFFF6B61 (whose `onError` is 0xFF141416), dark `syncOk` 0xFF6CC08B, light `syncOk` 0xFF3F8F5A.
  - I recomputed the contrast of white on each fill: about 2.8:1 on dark red, 2.2:1 on dark green and 4.0:1 on light green. All are below 4.5:1 for 14sp text.

## Fix brief
- **FX-1 (PRAC-1, major): reset to today only after a real stop.**
  - Record a real backgrounding: in `MainActivity.onStop`, when `!isChangingConfigurations`, tell the ViewModel (or use `ProcessLifecycleOwner` ON_STOP).
  - `TodayViewModel.onForeground()` calls `goToday()` only when that flag is set, then clears it. A replayed ON_START after a screen switch or a rotation must leave `shownDay` alone.
  - Keep the reminder-tap path as it is (`revealOnToday` → `goToday`).
  - Add device tests:
    - With tomorrow shown, open Sync and come back: still tomorrow.
    - With tomorrow shown, `scenario.recreate()`: still tomorrow.
    - The existing ac9 background/return test still shows today.
- **FX-2 (UX-1, major): readable swipe-layer content in both themes.**
  - In `SwipeBackground`, use `MaterialTheme.colorScheme.onError` for the Delete layer's icon and label.
  - For the Done layer, add an `onSyncOk` colour to the theme extras (dark text in dark theme, white in light theme), or darken the light `syncOk` fill used here, so that both themes reach at least 4.5:1. Use the same colour for the icon and the label.
  - Note the contrast ratios in the commit or the implementation notes.
- **FX-3 (CONS-1, UX-2, UX-3, minor): day labels from resources, and the stray KDoc.**
  - Add `yesterday` and `tomorrow` string resources and resolve "Today", "Yesterday" and "Tomorrow" from resources (reusing `R.string.today`). For example, `Header` maps the case to a `stringResource`, or `dayLabel` takes the resolved labels. Keep `LabelsTest` green.
  - Move the orphaned `reminderLabel` KDoc back above `reminderLabel` in `Labels.kt`.
- **FX-4 (API-1, minor): DropTask doc wording.**
  - In the `planner.proto` DropTask comment, change "a completed task never changes day" to say this holds at the top level, and that under a parent the task takes the parent's day.
  - Regenerate with `make gen` and keep `buf lint`, `buf format` and `buf breaking` clean.
- **FX-5 (PRAC-2, part, minor): the Starting header uses the ViewModel's clock.**
  - Add `today` to `TodayUiState.Starting`, filled from `LocalDate.now(clock)`, and pass it to `Header` instead of `LocalDate.now()`.

## Deferred
- **CONS-2:** the LocalDate → `google.type.Date` conversion is written inline four times. It is a small tidy-up with no behaviour change; do it when this code is next touched.
- **PRAC-2, swipe-back overlap:** a second swipe started within 160 ms of the first can jitter for a frame. It is cosmetic, recovers on the next move event, and needs a check on a real device before changing it.
- **UX-4:** the Today pill's touch target is 32dp next to 48dp buttons. Check it during the pending human phone check and fix it then if it is hard to hit. No AC depends on it.
- **UX-note:** a day change passes briefly through the Starting header, which drops the counts and sync glyph. The day-change budget is met, and whether the flash is visible on the phone should be judged in the pending human check.

## Rejected
- None.

## Checks gate
Green: `make lint`, `make test`, `make check`, `make breaking`, `make android-test`, `lintDebug` and e2e all pass. The two device failures (TodayA11yTest.ac20 after 14:30, AccessTest.ac12) also fail on the slice-0 build and are not caused by this feature. The human checks are still open: the drag on the Nord 4, the phone gestures and back edge, Remove animations, and TalkBack.

## Learnings candidates
- A Compose `LifecycleEventEffect(ON_START/ON_RESUME)` fires every time the composable enters composition, because the lifecycle replays its events to a new observer. In-app screen switches and configuration changes therefore trigger it too. "The app came back" behaviour belongs to a real stop and start: check `!isChangingConfigurations` in the activity, or use `ProcessLifecycleOwner`. Test it with `recreate()` and an in-app round trip.
- Text and icons drawn on semantic fills (swipe layers, chips) use the theme's `on*` colours, never `Color.White`, and their contrast is checked in both themes.
