<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Android app skeleton: acceptance criteria

Every acceptance criterion of the android-skeleton feature and where it is tested. The bridge's
criteria (AC-1 to AC-12) are Go tests in this folder that drive `mobile/bridge` on the host, exactly
as the Android app does: `Open`, then `Call`/`StartStream` with Connect requests, plus the sync
methods; sync runs against a real worker (`harness.NewSyncStack`). The app's criteria are
instrumented tests in `android/app/src/androidTest` (run with `make android-test-device` on an
emulator) or checks on the built APK (`android/scripts/check-apk.sh`, run by `make android-test`).

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Open creates and reopens a replica | A task added through `Call` is in `GetSnapshot` after `Close` and `Open` again; an unwritable path fails `Open` with a reason | acceptance |
| AC-2 | Unary call round trip | `AddTask` through `Call` (proto and JSON) returns 200, a `Content-Type` and the task | acceptance |
| AC-3 | Connect errors cross as Connect errors | An empty title is `invalid_argument`; an unknown path is HTTP 404; no Go error or panic | acceptance |
| AC-4 | Headers cross as lines | Request header lines reach the handler (observed through Connect's encodings, content type and protocol version); response headers come back one line per value; a value containing `: ` is kept whole | acceptance + unit (`mobile/bridge` `TestHeaders`) |
| AC-5 | Server stream lifecycle | `WatchChanges`: headers, baseline, a live change; after `Cancel`, exactly one end and no data after it | acceptance |
| AC-6 | Copy what you keep | Overwriting the body slice right after `StartStream` doesn't affect the stream | acceptance |
| AC-7 | Concurrent use | 8 goroutines × 100 calls with 4 streams open then cancelled all succeed, under `-race` | acceptance |
| AC-8 | Writes are stamped by the replica's clock | An added task's outbox writes carry a hybrid-clock stamp at the system time (±5 s) and this replica's ID | acceptance |
| AC-9 | Sync is idle while unpaired | Status is unpaired and one pass now returns "not paired"; on a replica paired then reset, starting the loop makes no request | acceptance |
| AC-10 | Pair and sync through the bridge | Paired by link with a worker, a local task reaches it and a remote task arrives within 5 s; status is syncing with a last success | acceptance |
| AC-11 | The late-reminder hold is bound | Paired, worker unreachable, an overdue reminder: `WatchReminders` delivers it only after the first sync attempt ends, marked late | acceptance |
| AC-12 | Close ends everything cleanly | Open streams each end once, the sync loop stops, calls after `Close` fail without a panic, and the replica opens again | acceptance |
| AC-13 | One core per process | Recreating the activity doesn't reopen the core; a second core on the app's private path sees what the app's core wrote | instrumented |
| AC-14 | Generated client over the bridge | Unary and streaming calls of the generated client succeed; an empty title is `INVALID_ARGUMENT` | instrumented |
| AC-15 | Shell shows the live pending count | "No tasks today", then "3 tasks today", "2 tasks today" after a completion; tomorrow's task doesn't count; "1 task today" | instrumented |
| AC-16 | Core-failed state | A non-SQLite database file shows "dayplan couldn't open its data" and a reason, without a crash | instrumented |
| AC-17 | Never blocks the main thread | With StrictMode's thread policy (penalty death), launch and live updates raise no violation | instrumented |
| AC-18 | Theme follows the system | Dark and light schemes from `tokens.css`; switching restyles and keeps the count | instrumented |
| AC-19 | Backup excludes the replica | Backup and data-extraction rules exclude the database from cloud backup and device transfer | APK check |
| AC-20 | Identity and ABI | `dev.nacx.dayplan.debug`, label "dayplan", minSdk 26, adaptive icon, arm64-v8a only; release `dev.nacx.dayplan` | APK check |
| AC-21 | Performance budgets | 10,000 tasks: open ≤ 100 ms and the first 500-task page ≤ 50 ms (medians of 5), on the `dayplan-spike` AVD | instrumented (`make android-perf`, local) |
| AC-22 | One-command builds | make builds the AAR and APK and runs the Android tests with no global gomobile | CI (`android` job) |
| AC-23 | `make check` guards the generated Android code | A proto change without regenerated Android code fails `make check` | scripted check |
| AC-24 | Mac toolchain unaffected | Without a JDK, SDK or NDK, lint, test, check and build work as before | CI (existing jobs) |
| AC-25 | CI job | The `android` job is required by `ci-checks` | CI |
