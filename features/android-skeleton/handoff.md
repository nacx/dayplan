# Handoff: android-skeleton

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 9 of the mobile/sync roadmap, the first Android feature. Turn the spike into the real foundation of the
Android app, per ADR 0028 (accepted). No product screens yet beyond a minimal shell (Today view is feature 10).

- **Start from the spike:** local branch `spike/android` (commits e96d83f, 5f12475; NOT pushed, not on mobile).
  It has `mobile/bridge` (Open, Core.Call, StartStream/Cancel, StreamListener, headers as "K: v" lines, the
  copy-what-you-keep fix), `mobile/bridge/bridge_test.go`, `mobile/cmd/corebench`, the `android/` Gradle project
  (AGP 9.5.3, KGP 2.4.21, compileSdk 37, minSdk 26, arm64-v8a, connect-kotlin 0.10.0 + javalite ext, protobuf-javalite
  4.37.0, coroutines), `android/buf.gen.yaml` (remote plugins java lite v32.1, connectrpc/kotlin v0.10.0,
  java_package_prefix app.dayplan.proto, out ../android/app/gen), `BridgeHttpClient.kt`, instrumented tests, and
  gomobile/gobind pinned in tools/go.mod. Cherry-pick or port it; it predates 8 features of core changes, so
  re-run everything. The bridge must also open the sync client/hub-aware wiring as `main` does now (composition
  root rule: `mobile/bridge` wires like main.go; depguard allows it main's imports).
- **Composition on Android:** one core per process, opened by the `Application`; shared by activities,
  WorkManager jobs, alarm receivers (ADR 0028). DB in app-private storage.
- **Compose shell:** an app that opens the core and shows something trivially real (e.g. task count for today /
  a placeholder list from the snapshot) to prove the full path; Material 3, dark/light. No editing.
- **Toolchain:** `make` targets: build the AAR (gomobile bind, arm64 only, NDK r30), generate Kotlin/Java from
  `api/` with buf, assemble the APK, run unit + host bridge tests; instrumented tests on demand (emulator AVD
  `dayplan-spike` exists locally: 4 cores, 4 GB). Generated code (`android/app/gen`, AAR in libs) — decide
  committed vs generated in the build (ADR 0012-style pinning, no `go run pkg@version`; use `go tool -modfile`).
- **CI:** an Android job (NDK, gomobile bind, Gradle build, unit tests); instrumented tests optional/on demand
  (hosted emulators are slow). CI runs on `mobile` (ci.yml push branches [main, mobile]).
- **Sync on Android** is NOT here (pairing by QR scan, WorkManager triggers come with later Android features or a
  dedicated one — spec should state where), but the bridge should expose the sync client's gomobile-friendly
  API surface (SyncOnce/Start/Stop/Status from #71) if trivial, so later features don't touch Go.

## Context
- Untracked `android/` leftovers exist in the MAIN checkout only (ignored/generated); the worktree is clean.
- Toolchain on this Mac: Android Studio JBR as JDK, SDK at ~/Library/Android/sdk, NDK 30.0.16248370,
  cmdline-tools latest. No physical phone (battery measurement deferred, ADR 0028 "open gate").
- Spike numbers: AAR 6.3 MB, .so 18 MB, 10k tasks open ~26 ms, first 500-task page ~10 ms on the 4-core AVD.
- After this feature merges, run `/factory:onboard refresh` so the brain learns Kotlin/Android conventions
  (the conductor in the main checkout does that, not this feature).

## UI design rule (user preference)
UI-visible features present 3 visual design options in an interactive HTML prototype before the design gate.
This skeleton's UI is a placeholder — spec decides whether the rule applies (probably minimal: app theme/colors
direction only); the real screens get options in feature 10+.

## Out of scope
Today view (10), editing (11), alarms/notifications (12), gestures (13), calendar (14), details (15), widget (16).

First step: Run the spec phase.
