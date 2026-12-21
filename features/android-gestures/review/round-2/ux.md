## Reviewer: UX
## Scope checked
I read the round-2 diff, the round-1 verdict and `settled.md`. I also checked `Color.kt` for the error and onError values. I recomputed the contrast ratios by hand. I did not run the app or any tests.
Round-1 UX-1 (swipe layer contrast) is fixed.
- Light Done: white on 0xFF2E7D4F is about 5.05:1.
- Dark Done: 0xFF141416 on 0xFF6CC08B is about 8.4:1.
- Light Delete: onError white on 0xFFC4322B is about 5.5:1.
- Dark Delete: onError 0xFF141416 on 0xFFFF6B61 passes. It is the theme's existing pair.
- The icon and the label use the same colour.

Round-1 UX-2 and UX-3 (day labels from resources, stray KDoc) are fixed. The header resolves Today, Yesterday and Tomorrow from string resources, and the KDoc is back above `reminderLabel`.

Round-1 PRAC-1 (the day reset on rotation or return from Sync) is fixed in behaviour. Only a real stop followed by a start resets the day. `MainActivity.onStop` skips the flag while the activity is changing configuration, and `onForeground` consumes it. The new device test and the JVM test cover the Sync round trip, recreate, and a real background and return.

## Findings
### UX-1 [minor] A background stop while on the Sync screen leaves the "stopped" flag set, so the day resets later
- Where: `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:361-376` and `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt:112-116`
- Rule: spec and settled: "Returning to the foreground shows today". A return from Sync must keep the day, per round-1 FX-1.
- Evidence: `onStop` sets `stopped = true` whatever screen is shown. `onForeground` is only called when `TodayScreen` enters composition. Take this sequence: show tomorrow, open Sync, background the app, return to the app, press back to Today. The ON_START replay then sees `stopped == true` and jumps to today. The user returned to the foreground while on Sync, and the reset appears later, after they navigate back. Today never gets that stop and start pair, so the reset is arguably wrong. I did not confirm it on a device. A device check would settle it: repeat the sequence on the AVD.
- Fix: if the day should be kept in this case, clear the flag when the activity starts (in `onStart`, after the Today screen has handled it). Or reset to today at `onStart` in the activity regardless of screen. If the current behaviour is intended, say so in a comment.

## Learnings candidates
- none (the round-1 candidates already cover both fixes)
