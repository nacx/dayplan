# Review summary: mobile-search

Mode: **lean** (combined reviewer + risk-triggered specialists), 2 rounds of at most 5.

## Round 1 (057fcc8..66ec5d6, large: 54 files) — FIX
Reviewers: combined, security, api, ux.

| Severity | Found | Fixed | Deferred | Rejected |
|---|---|---|---|---|
| blocking | 1 (CONS-1) | 1 | 0 | 0 |
| major | 1 (TEST-1) | 1 | 0 | 0 |
| minor | 10 | 0 | 10 | 0 |

- FX-1: `harness.SetStatusNote` replaces a feature-local copy.
- FX-2: AC-6 sends every stale prefix, asserts it was in flight, and fails with `flatMapMerge` (mutation check done).
- Security: no findings (the "chmod" trigger was a false positive).

## Round 2 (66ec5d6..9df8678, small: 4 test files) — DONE
Reviewers: combined. One minor (an orphaned KDoc), fixed anyway in 9ac9a20.

## Deferred (minor)
| ID | Title |
|---|---|
| CONS-2 | The search field's text comes from a collected StateFlow (confirm with a real IME in the launch check) |
| CONS-3 | The meta line uses the long statusName ("Waiting for feedback"), not the day view's short tag |
| CONS-4 | A third private copy of `inTag` in the device test support |
| PRAC-1 / UX-1 | A failed first page leaves the previous query's results on screen |
| PRAC-2 | A row beyond the day-view cap waits about 5 s and closes without a flash |
| TEST-2 | `SearchModelTest` checks state after a fixed sleep |
| API-1 | `total_count` vs AIP-158's `total_size` (unreleased; a rename is cheap now) |
| UX-2 | TalkBack doesn't announce the count or "no match" |
| UX-3 | The docs list the status twice; the result row has no button role |

## Final checks (9ac9a20)
- `make lint`, `make test`, `make check`, `make android-test`, `make docs-build`: green.
- Device: SearchTest 16/16 and RevealTest 3/3 on the dayplan-spike AVD; the full `make android-test-device` run: see the state log.

## Full device suite (`make android-test-device` at 66ec5d6; later commits touch JVM/Go tests only)
245 tests, 3 failed, none in search:
- `CalendarA11yTest.ac22_openRowsOfferMoveToDay` and `CalendarViewsTest.ac18_moveToDayFromTheSheet`: pass when rerun alone (flaky under full-suite load; not known flakes before).
- `CalendarA11yTest.ac23_withAnimationsOffChangesAreInstant`: fails alone too, and **fails the same way on the base commit 057fcc8** (main after #92 "month slide"), so it is a regression on main, not this feature.
SearchTest 16/16 and RevealTest 3/3 passed in the full run.
