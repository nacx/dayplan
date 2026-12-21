# Round 2 verdict: DONE

## Rationale
All five fix items from round 1 are resolved in the code, and the checks gate is green.
- **FX-1:** the day now resets to today only after a real trip to the background. `MainActivity.onStop` sets the flag only when the activity is not changing configuration, and `onForeground` acts only on that flag. A JVM test and device tests cover coming back from Sync, a rotation (`recreate()`) and a real background and return.
- **FX-2:** the swipe layers use the theme's on-colours. I recomputed every ratio, and all are at least 5.05:1 in both themes.
- **FX-3:** "Today", "Yesterday" and "Tomorrow" come from string resources, and the `reminderLabel` KDoc is back in place.
- **FX-4:** the DropTask doc wording is fixed in the proto and in every regenerated copy. `buf lint`, `buf format` and `buf breaking` are clean.
- **FX-5:** the Starting header uses the ViewModel's clock.

Neither specialist found a blocking or major issue. The API review found nothing. The UX review has one minor point, rejected below. Every AC is met on the full feature range. AC-30 is met on the AVD; the Nord 4 drag is still a human check.

## Verification of blocking and major findings
- There are none, from me or from the specialists.

## Fix brief
- None.

## Deferred
- These deferrals from round 1 still stand, with the same reasons:
  - CONS-2: the LocalDate to proto Date conversion is still written inline in four places.
  - PRAC-2: the swipe-back overlap can jitter for one frame.
  - UX-4: the Today pill's touch target is 32dp.
  - The Starting header flashes briefly on a day change.

## Rejected
- **UX-1 (minor, ux): "a stop while on the Sync screen resets the day later."**
  - I checked the sequence in the code: show tomorrow, open Sync, background the app, return, go back to Today. The flag does survive until Today next starts, and the day then resets to today.
  - That is the spec's rule: after a real return to the foreground, the app shows today. The user did leave and come back. They just saw Sync first.
  - The UX reviewer's alternative, resetting at the activity's `onStart` whatever screen is shown, gives the user the same result.
  - FX-1 was only about returning from Sync without leaving the app, and that case keeps the day, as the device test shows.

## Checks gate
Green at HEAD 8470449:
- `make gen`, `make lint`, `make breaking` and `make check` (clean tree) pass.
- `make android-test` passes, including GesturesAcceptanceTest 27/27.
- The device run passes: 17 tests, 0 failures, including the new `ac9_syncAndRotationKeepTheDay`.
- `make test` (Go) passed in round 1; this round changed only generated doc comments on the Go side.

These human checks are still open:
- the drag on the Nord 4
- the phone gestures and the back edge
- Remove animations
- TalkBack
- the UX-4 and Starting-flash observations

## Learnings candidates
- A "the app came back" reset should not live only in a composable's lifecycle effect. A new observer is replayed the current lifecycle state, so the effect also fires on in-app screen switches and on recreation. Set a flag in `Activity.onStop` when `!isChangingConfigurations`, and let the next start consume it. Test it with `scenario.recreate()` and an in-app round trip, next to the real background and return test.
- Text and icons drawn on semantic fills (swipe layers, chips) use the theme's `on*` colours, never `Color.White`. Check their contrast in both themes and record the ratios next to the colour tokens.
