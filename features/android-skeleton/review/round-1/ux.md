## Reviewer: UX
## Scope checked
I read the shell UI (ShellScreen.kt, ShellViewModel.kt, MainActivity.kt, strings.xml, AndroidManifest.xml). I also read the android-* Makefile targets and checked them against spec AC-15, AC-16 and AC-18 and against settled.md. I did not run the app or any make target. The Android UI has no existing screens to compare against. The only baseline is the tenets: never wait, minimal and polished.

## Findings
### UX-1 [minor] Core-failed screen gives no next step
- Where: android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt:57-70; android/app/src/main/res/values/strings.xml (core_failed)
- Rule: Review method, "errors say what went wrong, why, and how to fix it". settled.md says the failed state retries by reopening the app, with no retry button.
- Evidence: The screen shows "dayplan couldn't open its data" and the raw reason string. Nothing tells the user that closing and reopening the app is the recovery. Because settled.md rules out a retry button, a one-line hint is the only way the user learns this. AC-16 only requires the title and a non-empty reason, so the hint is allowed. Retry also happens only in `MainActivity.onCreate`, via `ensureOpen()`. If the process stays alive, a resume alone does not retry.
- Fix: Add a short string below the reason, for example "Close and reopen dayplan to try again". Keep the testTags as they are. If you want this confirmed first, check whether the failed state survives a background and foreground cycle on the AVD.

### UX-2 [minor] Count and failure text are not announced to TalkBack as they change
- Where: android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt:48-90
- Rule: Review method, Web UI accessibility ("ARIA only where needed"). The same idea applies to Android semantics.
- Evidence: The count changes live with no user action (AC-15), but its `Text` has no live-region semantics. The date `Text` is not marked as a heading. Both are small and cheap to fix.
- Fix: Add `Modifier.semantics { liveRegion = LiveRegionMode.Polite }` to the count text, and `heading()` to the date. Do this only if TalkBack support is in scope for the skeleton. Otherwise note it for feature 10.

### UX-3 [minor] Raw core error text is shown unmodified and cannot be selected or copied
- Where: android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt:65-69
- Rule: Review method, "errors say what went wrong".
- Evidence: `state.failure` is the Go error text (for example a SQLite or path error), rendered in a plain `Text`. A user reporting the problem cannot copy it. This is a minor polish point, since the reason is also logged to logcat under the "dayplan" tag.
- Fix: Wrap the failure texts in `SelectionContainer`. Optional.

## Learnings candidates
- none. The brain has no Android UI conventions yet (no counterpart to the web UI accessibility rules). Feature 10 may want to add a rule on live regions and recovery hints.
