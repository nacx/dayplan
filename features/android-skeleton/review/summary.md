# Review summary: android-skeleton

Mode: **lean** (combined reviewer + risk-triggered specialists), 2 rounds of 5.

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, ux, infra | 0 | 1 (PRAC-1) | 7 (PRAC-2, SEC-1, INFRA-1, UX-1..3) | 3 (FX-1 PRAC-1, FX-2 SEC-1+INFRA-1 wrapper, FX-3 UX-1) | 4 (D-1..D-4) | 0 |
| 2 | combined, infra | 0 | 0 | 1 (TEST-1) | — | 1 (D-5) | 0 |

Verdicts: r1 FIX (fix commit 4f82b07), r2 DONE.

## Deferred
- D-1: Gradle `verification-metadata.xml` (sha256 for Maven artifacts) — decide with the Android/Gradle conventions at `/factory:onboard refresh`.
- D-2: TalkBack live region on the count, heading on the date — feature 10 (android-today) replaces this screen.
- D-3: selectable/copyable core error text — optional polish; the reason is in logcat.
- D-4: `BUF_TOKEN` secret for BSR remote plugins in CI — only if CI flakes.
- D-5: assert the retry line in `ShellTest.ac16` — when feature 10 touches the screen.

## Final checks (4f82b07)
make lint / test / check (without the Android env) / breaking vs origin/mobile: 0 · make android-test: 0 (AAR, APK, bridge Go tests, 15 JVM tests, check-apk) · 10 device tests on the dayplan-spike AVD: pass · android-perf: 59 ms / 26 ms medians · CI `android` job: first run on the PR.
