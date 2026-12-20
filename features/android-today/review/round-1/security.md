## Reviewer: security
## Scope checked
Diff 79ee9b3..c330d07 (from diff.patch and the worktree), read against the spec's "Security & privacy considerations", settled.md and checks.md. I mapped where each input comes from and checked: the debug seed receiver and its manifest (`android/app/src/debug/`), the check-apk.sh guard, the new `benchmark` build type in `android/app/build.gradle.kts`, `mobile/bridge/zone.go` and the `Open` signature change, the `WatchDay` RPC (`planner.proto`, `internal/adapter/connectapi/server.go`) and where PlannerService handlers are mounted, `SharedLocalPrefs.kt` and the manifest's backup flags, and every new log call in the Kotlin and Go code. Read-only source review: I ran nothing and touched no device or service.

## Findings
None.

What I checked and why each part holds:
- **Debug seed (spec: must not be reachable in release):** `SeedReceiver` exists only in the debug source set and debug manifest. It is exported, but `android:permission="android.permission.DUMP"` limits callers to the adb shell; third-party apps can't get that permission. `check-apk.sh` checks that the debug APK's receiver requires DUMP and that `app/src/main` never mentions the seed. The `benchmark` build type starts from `release` (`initWith`) and does not use the `debug` source set, so it doesn't get the receiver either. The seed writes through the same in-process API as the app and logs only counts.
- **WatchDay:** this adds no new network surface. `connectapi.NewHandler` is mounted only in `main.go` (the desktop app's local API), the in-process bridge, and the test harnesses. The sync worker's handler serves only SyncService. The response has a fixed shape: notes are left out (only `has_notes` is sent) and it holds at most 2000 tasks, with the rest counted in `omitted`. The request has no fields, so there is nothing to validate or inject.
- **Device time zone:** the value comes from the app's own device settings, not an outside caller. `time.LoadLocation` rejects path-style names, and an empty or unknown zone keeps UTC with a warning. `time/tzdata` is part of Go's standard library, not a third-party dependency.
- **Local preferences:** stored with `MODE_PRIVATE`. The manifest still has `allowBackup="false"` and the backup/extraction rules (still checked by check-apk.sh). The file holds one boolean.
- **Logging (spec: titles and notes are not logged):** the new log lines (`TodayViewModel.kt:138,189,200`, `Seed.kt:57,126`, `CoreHolder.kt:73,77`) log task IDs, error codes, retry counts and task counts, never titles or notes.
- **Supply chain:** no new Gradle or Go module dependencies. The Gradle change only adds a build type and a property that picks which build type the instrumented tests run against.

## Learnings candidates
- none
