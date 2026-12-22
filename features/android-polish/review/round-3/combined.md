## Reviewer: combined
## Scope checked
- Round 3 range 181058f..486e74c, which is one file: `android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt`, +4 lines (the TEST-3 hardening).
- Read the round-1 and round-2 verdicts, round-2 checks.md (the FX-3 cause write-up), round-3 checks.md and spec.md.
- Checked the FX-3 cause against the code: `EditingTest.kt:255-291` (the ac8 closer loop) and `EditingSupport.kt:159` (`tapOutsideSheet`, which injects `input tap` with no wait).
- Read `PolishTest.ac8_oneIndicatorWhileAutoscrollingUnderTheGrid` in full at HEAD. The tree is clean at 486e74c.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1–4 | met | Unchanged since r1. Header tests pass in the 123-test device run at 486e74c. |
| AC-5–7, AC-9, AC-10 | met | Unchanged since r1. PolishTest per-frame indicator checks pass at HEAD. |
| AC-8 | met | FX-2 has held since r2. The one-indicator test now also asserts that the setup reaches a hovered cell (`sawCell`), and it passes at 486e74c. |
| AC-11 | met | FX-1 has held since r2 (the collapsed-parent case). |
| AC-12–16 | met | Unchanged since r1. Device package run is green. |
| AC-17 | met (AVD part) | Budgets met per checks. The AVD drag-jank harness failure is pre-existing on base and deferred. The Nord 4 check is a human check. |

**Earlier fix items**
- **r2 FX-3 is resolved.** checks.md gives a logcat timeline. The failing step is the closer loop's reopen-by-tap (`EditingTest.kt:280`, `openSheet` without `longPress`) followed at once by `tapOutsideSheet()`. That step runs before the long-press step at :286, so it doesn't go through this feature's drag path. The injected tap was dropped about 80 ms after the dialog window appeared, before the window accepted input.
  - This fits the code: `tapOutsideSheet` shells `input tap` with no wait for the dialog's window focus.
  - The cause is recorded as a pre-existing test-helper race, to be fixed at its cause in a separate PR on mobile.
  - A full `dev.nacx.dayplan.today` (non-@Perf) run at 486e74c passed: 123 tests, 0 failed.
- **TEST-3 (r2, deferred minor) is addressed.** `sawCell` stops the test from passing vacuously when the probe never reaches the grid's slack.

No new blocking, major or minor findings. The diff is a test-only assertion that is correct and fits the test's stated intent.

## Learnings candidates
- A test-helper outside tap (`input tap`) injected right after a dialog's semantics appear can be dropped before the dialog window takes input. Helpers that inject OS-level input into a new window wait for that window to have focus, not only for its semantics node.
