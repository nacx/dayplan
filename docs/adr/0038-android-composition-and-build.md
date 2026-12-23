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

# 38. Android composition and build: the bridge wires sync, the app owns one core, make builds it

**Status:** accepted (2026-12-20); amends [0028](0028-android-shell.md) (what the bridge wires and
exports, its imports, the app identity), [0036](0036-hub-mode-and-sync-control.md) (where
`SyncControlService` is served) and [0012](0012-go-tool-modules.md) (a bind runtime in the app's
`go.mod`); amended by [0039](0039-android-day-views-and-zone.md): `Open` takes the device's time
zone and embeds `time/tzdata`; amended by [0040](0040-android-sync-triggers-and-discovery.md): `Open`
takes a Kotlin `NsdDiscoverer`, and the bridge adds `SyncNow` and `ParseLink`

**Context.** ADR 0028 put the Go core on the phone behind an in-process transport, and a spike proved
it. The spike opened only the store, the core and the planner handler. Since then the desktop's
composition grew:
- the store's hybrid clock (ADR 0029);
- the sync client (ADR 0035), bound to the core for the late-reminder hold (ADR 0037);
- the sync control (ADR 0036).

The Android features after this one need pairing, sync status and sync triggers. They should need no
Go change for that. The app also needs a build anyone can run, and CI.

**Decision.**
- **`mobile/bridge` wires what `main.go` wires, minus the Mac.**
  - `sqlite.Open` with `WithClock`, `core.New` with a logger, the planner handler;
  - a `syncclient.Client` bound with `UseSyncer`;
  - a `syncctl.Controller` whose `SyncControlService` is mounted beside the planner on the same mux.

  The app pairs from a link (`JoinWorker`), reads and watches the sync status and resets sync with the
  generated client, exactly as the Mac's sync panel does. The phone's ports (`mobile/bridge/wiring.go`)
  make it a device that joins but is never a hub:
  - opening a hub fails with `ErrRole`, so hub RPCs answer `FAILED_PRECONDITION`;
  - browsing is the app's (NsdManager, later);
  - the device name is the one the app passes to `Open` ("Android phone" when blank).

  This amends ADR 0036: the service is also served in-process to the Android app, still never on a
  network.
- **Three lifecycle methods, because no RPC covers them:** `StartSync`, `StopSync` and `SyncOnce`.
  `SyncOnce` reports "not paired", "already running" and "closed" as fixed messages the app matches.
- **`Close` gates every entry point.**
  - `Call`, `StartStream` and `SyncOnce` register in flight under the core's lock, and fail with
    "dayplan core is closed" once `Close` began.
  - `StartSync` after `Close` does nothing.
  - `Close` cancels one context that every request, stream and pass derives from, stops the sync
    client and the control, waits, then closes the store.
  - A handler panic is answered as a Connect `internal` error, so it never crashes the app.
- **Logs go to a `LogSink` the app implements.** gomobile sends stderr to logcat as "GoLog", every
  line at ERROR. The bridge formats each record as one logfmt line and calls `Log(level, line)`. The
  app writes it to logcat under the tag `dayplan` at the matching priority. There is no log file on
  the phone.
- **The bridge's depguard rule is narrower than main's** (amends 0028's "same imports as main").
  `mobile/` may not import:
  - Wails, `mdns`, `dockbadge`, `notify`, `apphttp`: desktop only;
  - `synchub` and `syncworker`: a phone reaches sync control only through `syncctl`.
- **One core per process, opened off the main thread.** The `Application` holds a `CoreHolder`. It
  opens the core on the IO dispatcher and exposes Starting, Ready (the generated clients and the
  lifecycle handle) or Failed (the reason). It reopens only from Failed, and the activity also asks
  for it, so reopening the app retries a failed open: a cached process doesn't run
  `Application.onCreate` again.
  - The generated clients are never called on the main thread. connect-kotlin's javalite codec loads
    kotlin-reflect on the calling thread on first use, and that is disk I/O.
  - Debug builds install a StrictMode thread policy with `penaltyDeath`, first thing in
    `Application.onCreate`.
- **The replica is never backed up.** It lives in `noBackupFilesDir`. The manifest sets
  `allowBackup="false"`, and the backup and data-extraction rules exclude every domain from cloud
  backup and device transfer. The database holds the sync device token.
- **Identity.**
  - applicationId `dev.nacx.dayplan` (debug builds add `.debug`), permanent on Google Play;
  - generated Java package prefix `dev.nacx.dayplan.proto`;
  - the gomobile Java package `dev.nacx.dayplan.bridge`;
  - label "dayplan", and an adaptive icon drawn from the macOS icon.
- **Generated Kotlin/Java is committed.** `make gen` runs a second buf template
  (`android/buf.gen.yaml`) with remote plugins pinned by version and revision: `protocolbuffers/java`
  (lite) and `connectrpc/kotlin`. So `make check` catches stale Android code, and `make gen` still
  needs only buf. The Java gencode version stays at or below the protobuf-javalite runtime. The AAR is
  built, never committed.
- **The build.**
  - `make android-aar` builds `bin/tools/gobind` from `tools/go.mod` and puts it first on `PATH`,
    because gomobile finds gobind only on `PATH`, never through `go tool`. It then runs `gomobile
    bind` with the Makefile's macOS CGO flags removed, since they would reach the NDK's clang.
  - `android-apk`, `android-test` (the bridge's Go tests, the Android unit tests and the APK checks),
    `android-test-device` and `android-perf` build on it.
  - Only these targets need a JDK, the Android SDK and NDK r30. compileSdk is 37.2, which Compose
    1.13 needs; targetSdk is 37.
  - `android-release` and `android-install` build and sideload the release (`dev.nacx.dayplan`),
    signed with a local keystore whose password is in the macOS Keychain. Without that password the
    release build stays unsigned, so CI needs no key. versionCode is the HEAD commit's time in
    minutes: it rises with every commit and needs no tags. R8 stays off.
- **x/mobile is an app dependency** (amends ADR 0012). `gomobile bind` requires
  `golang.org/x/mobile` in the bound module, because its `bind/seq` runtime is linked into the AAR. A
  `tools`-tagged blank import in `mobile/bridge` keeps it in `go.mod`, without building it into
  anything else.
- **CI.** A required `android` job on Linux installs the NDK and platform with the runner's
  `sdkmanager` and runs `make android-test`. Instrumented tests need an emulator and run locally.

**Alternatives.**
- *Sync controls as gomobile methods (pair, status, unpair).* This would duplicate `syncctl`'s link
  parsing, setup-key generation, device naming and status reasons, and a status screen would need new
  Go.
- *A cgo logcat writer (`__android_log_write`).* This would put cgo outside package main and the
  darwin adapters, and it can't be tested on the host.
- *A shared "open the replica stack" helper for `main.go` and the bridge.* This would need a new kind
  of package allowed to import everything, to save a short explicit sequence.
- *Local codegen plugins (a pinned protoc and the connect-kotlin jar on a JVM).* `make gen` and `make
  check` would then need a JDK and a native binary.
- *`mobile/` as its own Go module.* This would keep x/mobile out of the app's `go.mod` at the cost of a
  second module in lint and tests, for a dependency the AAR really links.

**Consequences.**
- The AAR now links the sync client, the control and, through syncctl, the hub and worker code it
  never runs.
- The bridge's sync API and the generated `SyncControlServiceClient` are ready for the pairing, NSD
  discovery and sync triggers. NSD will add one more Kotlin-implemented callback (a `Discoverer`) to
  the bridge.
- syncctl's wording still says "this Mac" in errors the phone gets only for hub RPCs it refuses.
- `StopSync` and `Close` can take up to about a second (the sync client's stop bound).
