## Reviewer: security (SEC)
## Scope checked
I read the spec's "Security & privacy considerations", settled.md, checks.md, the Go stack's Security section, the bridge (`mobile/bridge/{bridge,transport,wiring,log}.go`), the Kotlin core and shell (`android/app/src/main/java/dev/nacx/dayplan/**`), the manifest, the backup and data-extraction rules, the Gradle build files, the Gradle wrapper properties, `android/buf.gen.yaml`, `check-apk.sh`, the CI and Makefile diffs, and the go.mod and tools/go.mod changes. I also grepped the syncctl, syncclient and core log calls that now reach logcat. This was a source-only review; I built and ran nothing. I skipped the generated `android/app/gen/**`, which `make check` covers.

Trust boundaries:
- **Kotlin to Go bridge.** It runs in-process only. There's no TCP listener: `origin` is never dialled, and the mux serves only PlannerService and SyncControlService. The app's own code is the only caller.
- **Go sync client to the remote worker.** This code is unchanged, and its TLS pinning still applies.
- **The DB on disk.** It's opened from `noBackupFilesDir` (`DayplanApp.kt:46`). `allowBackup="false"`, and both rule files exclude every domain from cloud backup and device transfer. `check-apk.sh` checks both for AC-19.
- **Logcat.** Log lines name the worker URL, the device ID, the key fingerprint, counts and the DB path. No task titles, notes, tokens or pairing secrets reach a log call.
- **Launcher activity.** It's the only exported component, and it reads no intent data.
- **Hub RPCs.** They fail closed on the phone (`openNoHub` returns `ErrRole`), and the lint rules keep `synchub` and `syncworker` out of `mobile/`.

Supply chain:
- go.mod and tools/go.mod pin gomobile and gobind, and go.sum checks them.
- The buf remote plugins are pinned by version and revision, and their output is committed and checked.
- The Gradle distribution has `distributionSha256Sum` and `validateDistributionUrl=true`.
- CI downloads the SDK and NDK through the official `sdkmanager`.

## Findings
### SEC-1 [minor] Nothing verifies the integrity of the committed Gradle wrapper JAR or the Maven artifacts
- Where: `android/gradle/wrapper/gradle-wrapper.jar`, `.github/workflows/ci.yml` (the `android` job), `android/settings.gradle.kts`, `android/app/build.gradle.kts`
- Rule: spec "Security & privacy considerations > Supply chain" ("new dependencies are pinned … the Gradle wrapper (with its checksum)"); review method step 3 (supply chain).
- Evidence:
  - `distributionSha256Sum` checks only the Gradle distribution that the wrapper downloads. The wrapper JAR is a committed binary that `./gradlew` runs on every developer machine and in CI. Nothing validates it: CI has no `gradle/actions/wrapper-validation` step, and the README and ADR don't record its checksum.
  - Every Maven dependency (AGP, KGP, connect-kotlin, protobuf-javalite, coroutines, the Compose BOM and its transitive artifacts) is pinned by version only. There's no `gradle/verification-metadata.xml` and no dependency lock file.
  - Go's go.sum and the UI's npm lockfile both give integrity checks. Here, a substituted artifact or a modified wrapper JAR in a later PR would build without any warning.
  - This is a defense-in-depth gap, not an exploitable issue in this diff.
- Fix: add `gradle/actions/wrapper-validation@v4` (or the `setup-gradle` validation) to the `android` job. Generate `android/gradle/verification-metadata.xml` with `./gradlew --write-verification-metadata sha256 help :app:assembleDebug :app:testDebugUnitTest` so Gradle checks artifact hashes, and mention it in `android/README.md`.

No exploitable issues found.

## Learnings candidates
- A stack note for Android and Gradle: "Gradle builds commit `verification-metadata.xml` (sha256) and validate the wrapper JAR in CI; a pinned version is not an integrity check." This is the Gradle counterpart of go.sum and package-lock. No `stacks/kotlin.md` or `stacks/android.md` Security section exists for this review to check against.
