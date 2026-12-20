# Round 2 verdict: DONE
All four round-1 fix items are resolved. I checked each against the code:
- **FX-1 (AC-18):** `live` is now set before `startSync`, and the call runs under `NonCancellable`. The new test `SyncDriverTest.backgroundDuringStartStillStops` would fail on the old code.
- **FX-2 (AC-7):** a `closed` flag on the main thread stops CameraX from binding the camera after the scan has closed. Whichever order the close and the bind run in, the camera ends up released.
- **FX-3 (AC-12/13/14):** below Android 14, found services queue and resolve one at a time, guarded by a stop flag. That flag also fixes the deferred PRAC-5 leak.
- **FX-4 (AC-28):** the choices screen now shows Allow when the error offers it. The UI test for it passed on the AVD.

The UX specialist found nothing. Neither report has a blocking or major finding.

The checks gate passes. Every check in the round-2 `checks.md` exits 0:
- `make lint`
- `make test`
- the androidpeer test
- `make android-test`
- the sync instrumented tests on the AVD with the peer on loopback (23/23)
- `make check`

Three suites were not re-run because nothing in their scope changed since round 1, where they were green:
- e2e (407 passed)
- the full device suite (49/50, with only the known failure in `TodayA11yTest.ac20`)
- the perf suite (5/5)

Every AC on the full feature range is met. Nothing oscillated between rounds.

Two deferred items from round 1 were fixed along the way:
- **SEC-1:** the androidpeer now listens only on 127.0.0.1.
- **SEC-2, partly:** autocorrect and capitalization are off on the paste field, and it uses the URI keyboard.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| combined PRAC-1 (r2) | minor | Below Android 14, a resolve still running at the deadline can make the next discovery's first resolve fail (FAILURE_ALREADY_ACTIVE, no retry) | Rare: it needs a resolve about as long as the deadline, then an immediate second discovery. The next trigger recovers. If it's fixed later, re-queue the service once on that error code. |
| PRAC-4 (r1) | minor | The "pairing succeeded" log line has no device ID | Observability polish |
| combined UX-1 (r1) | minor | A tapped link doesn't ask for local network access first | Recoverable: the join failure offers Allow |
| combined UX-2 (r1) | minor | No feedback for a link opened while removed; edited text keeps the old link's addresses | Edge-case polish |
| SEC-2 (r1, remainder) | minor | Keyboard personalized learning isn't explicitly turned off | Autocorrect and capitalization are off. The no-learning IME flag would need `PlatformImeOptions` |
| ux UX-2 (r1) | minor | Choices stay tappable while a scanned link joins | Unconfirmed; existing guards cover part of it |
| ux UX-3 (r1) | minor | The unpair confirmation isn't announced to TalkBack | Accessibility polish |
| ux UX-4 (r1) | minor | The viewfinder has no TalkBack description | Optional |
| TEST-1 (r1) | minor | The AC-29 perf run paired to a hanging peer isn't recorded | The off-main-thread design and StrictMode cover the risk |

## Rejected
| ID | Reason |
|---|---|
| combined TEST-1 (r2) | Done: the coordinator has since recorded the round-2 checks, including the sync instrumented tests run on the AVD and `make lint` / `make test`. |

## Learnings candidates
- **Record a handle before starting it, under NonCancellable:** record the handle of a long-lived resource before the start call, and make the start non-cancellable. Then the teardown that `collectLatest` runs after the cancelled block finishes always finds the handle. The test: a fake start blocks, the trigger flips, the fake is released, then assert that stop was called.
- **NsdManager before Android 14:** it allows one resolve per client and has no way to cancel one. Resolve one service at a time within a search, and remember that a resolve still running at the deadline can collide with the next search.
- **Dev peers bind to loopback:** the emulator still reaches them at 10.0.2.2. This confirms the round-1 candidate.
