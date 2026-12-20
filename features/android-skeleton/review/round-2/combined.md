## Reviewer: combined
## Scope checked
- **Round 2 range:** `9d1fe95..4f82b07`, one fix commit. I read the whole diff and the current `BridgeHttpClient.kt`. I checked each round-1 fix item against the code:
  - FX-1: the stream job.
  - FX-2: the CI wrapper-jar check.
  - FX-3: the retry line.
- **Spec and decisions:** `spec.md` (the AC-16 text and the amended "Behavior" line 100), `settled.md` (the r1 entry), `implementation-notes.md` (the r1 entry says the probe failed at `9d1fe95` and passes with the fix), and `checks.md`.
- **Also checked:**
  - `ShellTest.ac16`, to see whether it covers the new retry line. It doesn't.
  - The CI `android` job: it runs on `ubuntu-latest`, so `sha256sum` is available.
  - `gradle-wrapper.properties`: its `distributionUrl` matches the `sed` pattern and gives `9.9.4`.
- **Grep:** I searched for the `RETRY` tag and the retry text in all tests.
- **Gate:** `checks.md` is green. lint, check and android-test exit 0, the JVM tests passed 5 runs in a row, the 10 device tests pass, and the wrapper check passes locally.

## Findings
The AC table covers the full feature range. Nothing changed since round 1 except AC-14 and AC-16.

| AC | verdict | evidence |
|---|---|---|
| AC-1 to AC-13 | pass (AC-4, AC-9 and AC-13 as amended) | No change since r1 (no Go change in this range). `make test` green at `9d1fe95`. |
| AC-14 | pass | `BridgeHttpClient` and `Framer`. A cancel while messages are pending now releases the producer: per-stream `Job` plus `deliver`. Covered by `BridgeHttpClientTest.cancellingWithMessagesPendingReleasesTheProducer`. |
| AC-15 | pass | No change. `ShellTest.ac15`. |
| AC-16 | pass | `ShellScreen` shows the failure text, the reason, and the retry line that the spec now allows (spec line 100, settled r1). The date stays hidden. `ShellTest.ac16` passes on device. |
| AC-17 to AC-24 | pass | No change since r1 (checks.md). |
| AC-25 | pass (pending its first CI run) | The `android` job now also verifies the wrapper jar. |

**Round-1 fix items**
- **FX-1 is resolved.**
  - `onReceiveClose` cancels the stream's `job` inside the lock, before `h?.cancel()`.
  - Every delivery in `Framer` (`onHeaders`, each message, `onEnd`) goes through `deliver(job)`. So does the refused path in `onSendClose`.
  - `deliver` skips when the job is inactive and runs `runBlocking(job)`. Cancelling the parent job cancels the suspended send, and the `CancellationException` is caught, so it never reaches gomobile.
  - `Framer`'s job is the first parameter, with a default.
  - The probe test sends headers, 5 envelopes, the end-of-stream envelope and `onEnd` with no reads. It then calls `receiveClose` and waits up to 5 s for the producer to finish. The notes record that it fails without the fix.
  - Side effect: if `onResult` throws something other than a cancellation, `job` is cancelled too, because it is a plain `Job`. The exception still propagates exactly as it did before, so behavior is unchanged.
  - The `ShellViewModelTest` teardown fix (cancel the view models, drain Main, then `resetMain`) is sound.
- **FX-2 is resolved.** A first-party `run:` step reads the version from `gradle-wrapper.properties` and fetches Gradle's published `.sha256`. It then runs `sha256sum --check` on the committed jar.
  - An empty version or a 404 makes `curl -f` fail the step, so the check fails closed.
  - settled.md records the choice of a first-party step over a third-party action.
  - The infra specialist owns the rest of this step.
- **FX-3 is resolved.** The new string `core_failed_retry` sits under the reason, with test tag `failure-retry`. The date stays hidden and the existing tags are unchanged.

### TEST-1 [minor] The new retry line has no test
- **Where:** `android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt`, `ac16_aCorruptDatabaseShowsTheCoreFailedState`.
- **Rule:** checklist §3. A behavior the spec states is covered by a test.
  - Spec line 100 now says "Nothing else is shown except one line on how to retry ('Close and reopen dayplan to try again.')".
  - The text of AC-16 itself doesn't mention the line, so this is not an AC gap.
- **Evidence:** No test refers to `ShellTags.RETRY` or the retry text. `ac16` asserts the failure text, the reason, no count line and no date. It would still pass if the retry line were removed.
- **Fix:** Add `assertTrue(text.contains("Close and reopen dayplan to try again."))` to `ac16`. It only runs on a device, so it is cheap to add the next time this file is touched.

No ARCH, CONS or PRAC findings.
- The fix stays inside `BridgeHttpClient` and adds no new abstraction.
- `deliver` is the only helper of its kind in the codebase. I searched for other `runBlocking` bridges in `android/app/src/main` and found only the ones it replaced.

## Learnings candidates
- None new. The r1 candidate "A blocking callback bridged into a Kotlin channel needs a cancellable delivery" is confirmed by this fix. It should land as worded in the r1 verdict.

(Specialists this round: infra. My verdict follows once their report is available.)
