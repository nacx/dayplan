## Summary

dayplan gets an Android app that runs the Go core on the phone, behind the same Connect API as the desktop and with no network port (ADR 0028). This turns the earlier spike into the foundation every later Android feature builds on. It wires the core exactly as the desktop does now, including the hybrid clock, the sync client and the sync control. Builds, tests and CI are reproducible.

**How:**
- **`mobile/bridge` is a second composition root.** It is bound with gomobile into an AAR, and it wires the store, the core, the planner handler, the sync client (with the late-reminder hold) and `SyncControlService` with phone ports that refuse hub actions. It serves them in process through `Call` and `StartStream`, and adds `StartSync`, `StopSync` and `SyncOnce`. `Close` gates every entry point. Logs go to logcat through a sink the app implements.
- **`android/` is a Kotlin and Compose app (`dev.nacx.dayplan`).** It opens one core per process, off the main thread. The generated connect-kotlin clients run over an in-process `BridgeHttpClient`. One screen shows today's date and the live pending count, using the desktop's tokens in light and dark. The database is excluded from backup and device transfer.
- **Toolchain and CI.** gomobile and gobind are pinned in `tools/go.mod`. The generated Kotlin and Java is committed, and `make check` guards it. `make android-aar`, `android-apk`, `android-test`, `android-test-device` and `android-perf` build and test the app. A required `android` CI job runs the build and tests and verifies the Gradle wrapper jar. ADR 0038 records the decisions and amends ADRs 0028, 0036 and 0012.

## Review

2 review rounds; 8 findings raised, 4 fixed, 4 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC against the bridge, the Kotlin core and the shell; a JVM probe of stream cancellation in connect-kotlin | 1 / 2 / 0 |
| Security | Opus 5.5 | 1 | Bridge trust boundaries, logcat contents, backup exclusion, the exported activity, supply-chain pins | 1 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | Shell states (ready, empty, starting, failed), strings, accessibility | 1 / 2 / 0 |
| Infra | Opus 5.5, Sonnet 5.5 | 1, 2 | The `android` CI job, the `ci-checks` wiring, the buf cache, the Gradle wrapper, version pins | 1 / 0 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All round-1 fixes are resolved in code. Streams cancelled with messages pending no longer block the core, CI checks the wrapper jar, and the failed screen says how to retry. The checks gate is green, and every AC passes. The CI job gets its first run on this PR.

<details><summary>Deferred items (5)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Gradle `verification-metadata.xml` for Maven artifacts | Defense in depth, with upkeep on every bump; decide with the Android conventions |
| minor | TalkBack live region on the count, heading on the date | The Today view (next feature) replaces this screen |
| minor | Copyable core error text | Optional polish; the reason is in logcat |
| minor | `BUF_TOKEN` for the remote codegen plugins in CI | Only if CI flakes |
| minor | Assert the retry line in the core-failed device test | Added when the Today view touches the screen |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L43) | A replica opens, keeps a task across close and reopen, and an unwritable path fails with a reason |
| [AC-2](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L95) | A unary `AddTask` through the bridge returns 200 with the task (proto and JSON) |
| [AC-3](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L139) | Connect errors come back as Connect errors; an unknown path is a 404; nothing panics |
| [AC-4](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L167) | Request and response headers cross as lines (the `: ` value case is a bridge unit test) |
| [AC-5](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L226) | A `WatchChanges` stream delivers its baseline and a live change, and ends once on cancel |
| [AC-6](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L262) | Overwriting the request buffer after `StartStream` doesn't affect the stream |
| [AC-7](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L293) | 800 concurrent calls with 4 open streams all succeed under `-race` |
| [AC-8](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/bridge_test.go#L363) | Writes carry a hybrid-clock stamp at system time with this replica's ID |
| [AC-9](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/sync_test.go#L39) | Unpaired: the status says so, a pass returns "not paired", and the loop makes no request |
| [AC-10](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/sync_test.go#L85) | Paired by link with a real worker: local and remote tasks sync both ways within 5 s |
| [AC-11](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/sync_test.go#L128) | An overdue reminder is delivered only after the first sync attempt fails, marked late |
| [AC-12](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/test/acceptance/android-skeleton/sync_test.go#L192) | `Close` ends each stream once, stops sync, refuses later calls, and the replica reopens |
| [AC-13](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/OneCoreTest.kt#L43) | Recreating the activity doesn't reopen the core, and the data persists at its private path |
| [AC-14](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/GeneratedClientTest.kt#L41) | The generated client works over the bridge for unary calls, streams and errors |
| [AC-15](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt#L58) | The screen follows the live count: "No tasks today", "3 tasks today", "2 tasks today" |
| [AC-16](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt#L115) | A corrupt database shows "dayplan couldn't open its data" and a reason, without crashing |
| [AC-17](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt#L83) | Launch and live updates cause no StrictMode violation on the main thread |
| [AC-18](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt#L61) | The theme follows the system dark setting and restyles live |
| [AC-19](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/scripts/check-apk.sh#L52) | Backup and data-extraction rules exclude everything from cloud backup and device transfer |
| [AC-20](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/scripts/check-apk.sh#L41) | The APK is `dev.nacx.dayplan.debug`, minSdk 26, labelled "dayplan", with an adaptive icon, arm64 only |
| [AC-21](https://github.com/nacx/dayplan/blob/4f82b0743b474c024a9e08475cc806e8a4c7769c/android/app/src/androidTest/java/dev/nacx/dayplan/CorePerfTest.kt#L99) | With 10k tasks, the core opens in ≤ 100 ms and the first 500-task page loads in ≤ 50 ms (59 / 26 ms measured) |

AC-22 to AC-25 cover the toolchain and CI: one-command builds, `make check` guarding the generated Android code, the Mac toolchain needing no Android tools, and the required CI job. They are checked by `make android-test`, a scripted proto-change probe, the existing CI jobs and this PR's `android` job. The instrumented tests (AC-13 to AC-18, AC-21) run on an emulator through `make android-test-device` / `make android-perf`, not in CI.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
