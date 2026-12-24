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

# 28. Android shell: the Go core on the phone behind an in-process Connect transport

**Status:** accepted (2026-12-18); refined by [0047](0047-unified-task-filters.md) through 0039 (in-memory presentation filters in Kotlin); extends [0001](0001-wails-as-shell.md),
[0003](0003-headless-core-and-seams.md) and [0004](0004-protobuf-connect-api.md); amended by
[0038](0038-android-composition-and-build.md): the bridge also wires the sync client and serves the
sync control, logs through a `LogSink`, its imports are narrower than main's, and the app is
`dev.nacx.dayplan`; refined by [0039](0039-android-day-views-and-zone.md): screens read core views
(`WatchDay`), so the Kotlin store holds only pending writes

**Context.** dayplan gets an Android app. It must work fully offline (every read and write with no
network) and must not drain the battery. All product rules live in the Go core: undo, ranks,
subtasks, links, recurring series, reminders. A phone client that only talked to a server would have
to guess those rules while offline, and a second implementation in Kotlin would have to agree with
the Go one exactly for sync to converge (ADR 0029). The API contract is Protobuf + Connect (ADR
0004), and connect-kotlin generates clients for it. A spike (branch `spike/android`) built the core
with gomobile and drove it from the generated Kotlin client on an arm64 Android 17 emulator.

**Decision.**
- **The core runs on the phone.** `gomobile bind` builds the core, the pure-Go SQLite store and the
  Connect handler into an Android library (AAR), **arm64-v8a only**, minimum API 26. Each install
  is a full replica with its own SQLite file in the app's private storage. There is no server-side
  core.
- **The bridge is an HTTP transport, not an API.** `mobile/bridge` exposes the Connect handler
  in-process with gomobile-friendly types: `Open(dbPath)`, `Core.Call(method, path, headers, body)`
  for unary calls, and `Core.StartStream(…, listener)` with a `Cancel` for server streams. Headers
  cross as `Name: value` lines. The bridge knows nothing about individual RPCs, so new RPCs need no
  bridge change. No TCP port is opened.
- **Kotlin uses the generated client unchanged.** `BridgeHttpClient` implements connect-kotlin's
  `HTTPClientInterface` over the bridge. It never calls the core on the caller's thread and
  re-frames the stream's chunks into one Connect envelope per message. Messages are Java lite,
  generated with buf from `api/` (`android/buf.gen.yaml`, remote plugins pinned by version).
- **`mobile/bridge` is a composition root**, like `main.go`: the only Go code that wires the core,
  the store and adapters for Android. depguard allows it the same imports as `main`.
- **Kotlin owns only the platform.** Jetpack Compose UI, the optimistic overlay store (a port of ADR
  0014's), and Android integration: exact alarms, WorkManager, notifications, the widget. No
  product rule is written in Kotlin.
- **One core per process.** The `Application` opens the core once and every component (activities,
  WorkManager jobs, alarm receivers) shares it. This keeps ADR 0009's single owner of the database.
- **Toolchain.** `gomobile` and `gobind` are pinned in `tools/go.mod` (ADR 0012). The Android
  project uses the Gradle wrapper, AGP 9.5 and the Kotlin Gradle plugin pinned to 2.4 (connect-kotlin
  0.10 is compiled with Kotlin 2.4; AGP's built-in Kotlin is 2.2). The JDK and SDK come from Android
  Studio, plus NDK r30. `make` targets build the AAR, generate the Kotlin code and run the tests.
- **Bridge rule: copy what you keep.** gomobile passes `[]byte` by reference, valid only during the
  call. Any byte slice the Go side uses after returning (a stream's request body, served on a
  goroutine) is copied first. The spike's intermittent stream failures on a multi-core emulator
  came from exactly this.

**Spike results (2026-12-18, Android 17 emulator, arm64, 4 cores, on an M4 Pro).** The AAR is
6.3 MB compressed, with an 18 MB native library. With 10k tasks: the core opens and loads in about
26 ms, and the first 500-task snapshot page takes about 10 ms. `AddTask` takes 0.11 ms calling the
bridge directly and 0.64 ms through connect-kotlin. Instrumented tests cover unary calls, the
`WatchChanges` stream (baseline, live change, cancel) and Connect errors; they passed in 5 of 5
runs. A single-core emulator is 10–20× slower and is not representative. **Battery use was not
measured** (no device available).

**Alternatives.**
- *Core in the cloud, phone as a thin client:* fails the offline requirement.
- *Rewrite the core in Kotlin:* two implementations of the rules must agree for sync to converge.
- *Svelte UI in a WebView:* still needs the core on the phone, and the UI is built for keyboard and
  mouse.
- *A localhost HTTP server in the app:* adds a port, its security and a lifecycle to manage, for
  nothing the in-process transport lacks.
- *A typed gomobile API per RPC:* duplicates the contract and needs bridge changes for every RPC.

**Consequences.**
- The app grows by about 7 MB to download and 18 MB installed. 32-bit and x86 devices are not
  supported.
- The core's startup and memory budget now apply to phones. The 10k-task benchmarks should also
  run on a real device before release.
- **Battery is an open gate.** Before release, measure idle and active drain on a real phone with
  Android Studio's Power Profiler.
- CI needs an Android job (NDK, gomobile bind, Gradle build, unit tests). Instrumented tests need
  an emulator, which is slow on hosted runners, so they may run only on demand.
- Kotlin and AGP upgrades are coupled to connect-kotlin's Kotlin version.
