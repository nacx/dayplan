# Round 3 verdict: DONE
None of the three reviews (combined, UX, UI) has a blocking or major finding.

This round makes the user's post-review changes from 2026-12-24 (settled.md l.18–19), and the code matches them:
- **Strip hidden at start:** the mac filter strip starts hidden and the header's funnel icon toggles it.
- **Active filters shown with the strip hidden:** the icon is named "Filters: N on" and shows the count while a filter is on, open or not.
- **Digit keys:** they still filter with the strip hidden, because they are handled in `App.svelte`, not in the strip.
- **Clear:** it is always present and disabled while nothing is chosen.
- **"In progress":** the header always shows it, even at 0.
- **Android:** the count now sits in a small circle beside the funnel, inside the same 48 dp button.

The filter rules, `TaskFilters`, the grace period and added-task handling are untouched, so the round-2 verdicts for AC-1 to AC-25 still hold. AC-13 is met in its revised form, and a new e2e test covers it.

All checks pass:
- `make lint`, `make test`, `make check`, `make docs-build` and `make android-check`.
- `make test-e2e`: 432 passed.
- The Android device suites: 28/28.

Round 2 had no fix brief, so there is nothing to re-check.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | The calendar-drag test (dragging to a month's bottom edge) fails on Linux WebKit with the strip open. Hiding the strip by default hides the failure; it doesn't fix it (settled l.20) | The app is macOS-only and macOS WebKit passes (9/9). The failure only shows with the strip forced open on WebKitGTK, so no user is affected today. Root-cause it in a separate PR, per the flake rule. That PR should run the test with the strip open so the cause can't stay hidden. |
| TEST-1 | minor | No e2e test presses a digit key while the strip is hidden | The code path is App-level (`App.svelte:188`) and doesn't depend on the strip. It is a one-line addition to the new AC-13 test: press `3` before opening the strip and check the label reads "Filters: 1 on". Add it when convenient. |
| UX-1 | minor | Clear disables itself when clicked, which may drop keyboard focus (unconfirmed) | Not a regression: before this round, Clear was removed from the page when clicked, which lost focus the same way. If it's confirmed in the Wails WebKit webview, move focus to the header filter icon in `onclear`. |
| SPEC-1 | minor | spec.md (the Goals line saying status is one click away, and the "always-visible control" wording under Behavior → Indication) and the feature design.md (l.53–66) still describe an always-visible strip | Feature documents only. settled.md l.18 supersedes them, and the shipped docs (`docs/design.md`, the website) are correct. Align them at learn time. |
| CONS-1 | minor | `.factory/abstractions.md:265-266` still says the strip is "always rendered" and doesn't mention the icon toggle or the disabled Clear | Update the brain at learn time. |
| UI-1 | minor | The header comment in `FilterStrip.svelte:19` is one over-long line | Formatting only. Re-wrap it at the next edit. |
| (r2) TEST-2, TEST-1, CONS-1, PRAC-3 (r1), TEST-1 (r1), UI-1 (r1) | minor | Carried over from earlier rounds | Still deferred, for the reasons in the earlier verdicts. |

## Rejected
None. Every specialist finding was a valid minor one and is deferred above.

## Learnings candidates
- **Hidden-by-default UI:** when a control becomes hidden by default, the tests of the shortcuts that bypass it must also run in the hidden state. Otherwise the suite only tests the opened layout, which users no longer start from.
- **Layout changes that make a failure disappear:** a CI failure that goes away when a layout default changes is masked, not fixed. Keep a probe run with the old layout until the cause is found.
- **Revised ACs:** when the user revises one AC after review, search spec.md's Goals and Behavior and the feature design.md for the same claim. Here "always visible" and "one click from the header" survived in three places.
- **Self-disabling controls:** a control that disables itself when activated (Clear) needs an explicit rule for where focus goes.
