# Round 1 verdict: FIX

## Rationale
One major bug blocks DONE: PRAC-1, a stream that never finishes when it is cancelled with a message pending. I reproduced it on the JVM with the real connect-kotlin client and a fake transport sending three envelopes. The producer was still blocked in `onData` 3 s after `receiveClose()`. In a scratch copy, the fix sketched below makes all 15 JVM tests pass, the probe included.

None of the three specialists found anything blocking or major. All their findings are minor and I checked each against the code:
- **SEC-1 and INFRA-1** are the same finding: nothing checks the committed Gradle wrapper jar. It's true: `distributionSha256Sum` covers only the downloaded distribution.
  - The wrapper check is one CI step, so I put it in the brief.
  - Maven verification metadata is a bigger change with ongoing upkeep, so I deferred it.
- **UX-1** is true. The failed screen never says that reopening the app is how to retry, which is the only recovery the settled design allows. It costs one string, so I put it in the brief.
- **UX-2, UX-3 and PRAC-2** are deferred: they are polish, or belong to a later feature.

Every acceptance criterion has passing evidence (24 pass, AC-25 waits for its first CI run on the PR). The checks gate is green: lint, test, check and breaking all exit 0, `make android-test` passes, the device tests pass and the perf budgets hold. This is round 1 of 5, so nothing oscillates.

## Items
| ID | Source | Severity | Decision | Reason |
|---|---|---|---|---|
| FX-1 | PRAC-1 (combined) | major | fix | Reproduced. A stream cancelled while a message is waiting leaves the Go stream goroutine blocked in `OnData` forever. Its `inflight` entry never ends, so `Core.Close` hangs. This transport is what features 10–16 build on. |
| FX-2 | SEC-1 and INFRA-1 (merged) | minor | fix (wrapper part only) | Checked: CI runs `./gradlew` with the committed jar and nothing verifies it. One step fixes it. |
| FX-3 | UX-1 | minor | fix | Checked: `ShellScreen.kt` failure branch and `strings.xml`. The settled spec says the retry is reopening the app, and the screen never says so. |
| D-1 | SEC-1 (Gradle `verification-metadata.xml`) | minor | defer | Defense in depth, and the metadata needs regenerating on every dependency bump. Better decided together with the brain's Android/Gradle conventions after `/factory:onboard refresh`. |
| D-2 | UX-2 (TalkBack live region, date heading) | minor | defer | Belongs with feature 10 (android-today), which replaces this placeholder screen. |
| D-3 | UX-3 (copyable error text) | minor | defer | Optional polish; the reason is already logged to logcat under `dayplan`. |
| D-4 | PRAC-2 (BSR remote plugins in CI `make check`) | minor | defer | The user chose remote plugins at design. Add a `BUF_TOKEN` secret only if CI flakes. |

## Fix brief
1. **FX-1: release a stream's producer when the consumer cancels** (`android/app/src/main/java/dev/nacx/dayplan/core/BridgeHttpClient.kt`)
   - In `stream(...)`, create one `kotlinx.coroutines.Job` per stream. Pass it to `Framer`. In `onReceiveClose`, cancel it inside the `lock` block, before `h?.cancel()`.
   - In `Framer`, run every delivery (`onHeaders`, each message in `onData`, `onEnd`) as `runBlocking(job) { if (job.isActive) onResult(r) }`. Catch `CancellationException` so nothing is thrown back into the gomobile callback.
   - Keep `Framer(...) { ... }` usable with a trailing lambda: make the job the first parameter, with a default.
   - Add a unit test to `BridgeHttpClientTest`. A `FakeTransport` stream starts a thread that sends headers and then three `WatchPendingCountResponse` envelopes without the consumer reading. The test calls `sendAndClose`, waits briefly, then calls `receiveClose()`. It asserts that the producer thread returns from `onData` within a few seconds.
   - Confirm in the notes that this test fails without the job cancel.
2. **FX-2: verify the Gradle wrapper jar in CI** (`.github/workflows/ci.yml`, `android` job)
   - Before `make android-test`, add `gradle/actions/wrapper-validation`, pinned to a commit SHA because it is a third-party action.
   - Alternatively, add a `run:` step that compares `sha256sum android/gradle/wrapper/gradle-wrapper.jar` with Gradle's published `gradle-9.9.4-wrapper.jar.sha256`.
3. **FX-3: tell the user how to retry** (`android/app/src/main/res/values/strings.xml`, `android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt`)
   - In the core-failed branch, show one line below the reason, such as "Close and reopen dayplan to try again", in a new string resource.
   - Keep the existing test tags, and keep the date hidden.

## Learnings candidates
- **A blocking callback bridged into a Kotlin channel needs a cancellable delivery.** This applies to any in-process transport where a blocking foreign callback (gomobile, JNI) delivers stream data into a coroutine channel with `runBlocking { channel.send }`.
  - `Channel.close`, which connect-kotlin's `receiveClose` uses, does not abort a send that is already suspended. The producer thread blocks forever, and on the Go side `Close` waits for it forever.
  - Bind each delivery to a per-stream `Job` that is cancelled when the consumer closes, and catch the `CancellationException` before it reaches the foreign callback.
  - Test it with a consumer that stops reading while two or more messages are waiting.
  - Source: android-skeleton r1 PRAC-1.
- **Gradle builds verify the wrapper jar in CI.** A pinned version is not an integrity check, and `distributionSha256Sum` does not cover the committed jar. Whether to commit `verification-metadata.xml` is a stack convention to record at onboarding. Source: android-skeleton r1 SEC-1 and INFRA-1.
- **CI action pinning convention.** GitHub-owned `actions/*` are pinned by major tag. Third-party actions are pinned by commit SHA. Write this into `conventions.md` so reviewers don't raise it every round. Source: android-skeleton r1 infra.
