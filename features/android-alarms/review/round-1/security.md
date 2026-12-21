## Reviewer: security
## Scope checked
I read the round-1 context pack, the diff (focusing on the manifest, all of `remind/`, `DayplanApp.kt`, `MainActivity.kt`, `mobile/bridge/snooze.go` and `test/androidpeer/main.go`), the design's Security considerations and `settled.md`. I also grepped every new `Log.*` call in the main sources. The spec has no Security section; the design has one. Kotlin has no stack file; I applied the Security section of `/Users/nacx/src/software-factory/stacks/go.md`. Nothing was executed.

Trust boundaries I mapped:
- **Exported components:** `MainActivity` (already exported, now reads `EXTRA_REVEAL`) and `RearmReceiver` (exported for system broadcasts).
- **Non-exported receivers:** `WakeReceiver` and `SnoozeReceiver`, reached through the app's own `PendingIntent`s.
- **Lock screen:** what the notification shows there.
- **Logs:** whether titles reach logcat (AC-16).
- **Bridge:** `SnoozeAt` input.
- **Test peer:** the control API in `test/androidpeer`.

What holds:
- **Receivers:** `WakeReceiver` and `SnoozeReceiver` are `exported=false`. Every `PendingIntent` is explicit and `FLAG_IMMUTABLE`, with the component set (`DayplanApp.kt` `openTask`, `SystemNotifications.snoozeIntent`, `AlarmWakeUps`). `SnoozeReceiver` checks the action against `Snooze.entries` and requires a canonical UUID (`isTaskId`).
- **`EXTRA_REVEAL`:** it is only a lookup key for `revealIndex`. It is never logged or used to act on data. An outside app could already launch `MainActivity`, so it adds no capability.
- **Lock screen:** the notification is `VISIBILITY_PRIVATE` with a public version that shows only "Reminder". `PendingIntent`s carry task IDs, never titles.
- **Logs:** the new log lines carry task IDs, instants and error classes/codes. None carry a title.
- **`bridge.SnoozeAt`:** it whitelists the snooze choice. The zone comes from the device's `Clock`, and an unknown zone falls back to local.
- **Test peer:** it is test-only and binds `127.0.0.1` (`test/androidpeer/main.go:91,100`).
- **Dependencies:** none added.
- **Permissions:** `USE_EXACT_ALARM` and its Play distribution limit are already settled.

## Findings
### SEC-1 [minor] The exported `RearmReceiver` accepts any app's explicit broadcast with no action
- Where: /Users/nacx/src/git-worktrees/dayplan-android-alarms/android/app/src/main/java/dev/nacx/dayplan/remind/RearmReceiver.kt:25, /Users/nacx/src/git-worktrees/dayplan-android-alarms/android/app/src/main/AndroidManifest.xml (the `RearmReceiver` `exported="true"` entry)
- Rule: least exposure for exported components (design.md "Security considerations": "`RearmReceiver` is exported for system broadcasts")
- Evidence: `if (intent.action != null && intent.action !in ACTIONS) return` lets a null action through. The three listed actions are protected broadcasts, so a third-party app cannot send them. An explicit `Intent()` with no action can come from any installed app, though. Each one starts the dayplan process in the background, opens the Go core (`onCore` → `ensureOpen`) and runs `rearm`. The only sender of a null-action broadcast is the instrumentation test (`androidTest/.../AlarmsTest.kt:201`); no production code needs it. Impact is limited: a sender can't consume, snooze or post anything. But a looping app can keep the process and core waking invisibly, which costs battery and I/O. With this one change, only the system could reach the receiver.
- Fix: drop the null-action branch (`if (intent.action !in ACTIONS) return`). Have the test send one of the listed actions through instrumentation (for example `MY_PACKAGE_REPLACED`), or call `app.rearm` directly. Another option is to guard the null-action path with a debug-only check.

## Learnings candidates
- none
