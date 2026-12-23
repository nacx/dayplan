# Round 1 verdict: FIX
No specialist reported a blocking or major finding. Security found nothing, and API and UX raised only minor items. Two of my own findings hold up on a second check: a generic acceptance helper copied into the feature folder (a confirmed "Do NOT imitate" convention), and an AC-6 test that doesn't reliably check "the latest query wins". Every AC is met in code and all checks are green; the full device suite was still running when `checks.md` was written, so its result still has to come in.

## Fix brief
### FX-1 (from CONS-1) Move `setStatusNote` to the acceptance harness
- **Where:** `test/acceptance/mobile-search/helpers_test.go:157-164`.
- **Problem:** this is a feature-local copy of a generic `SetStatusNote` wrapper. `test/acceptance/blocker-reason/helpers_test.go:97` already has one. `conventions.md` puts generic helpers in `test/acceptance/harness/helpers.go` ("Do NOT imitate": feature-local copies of generic helpers).
- **Expected outcome:**
  - `harness.SetStatusNote(t testing.TB, c, client, id, note string)` is appended at the end of `test/acceptance/harness/helpers.go`.
  - The mobile-search tests call it, and the local `setStatusNote` is gone.
  - Migrating blocker-reason's copy is optional.
  - `make test` stays green.

### FX-2 (from TEST-1) Make the AC-6 test send the stale queries and fail without `flatMapLatest`
- **Where:** `android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt`, `ac6_liveResultsLatestQueryWins`.
- **Problem:** "r", "re", "ren" and "rent" are set in one `onMain` block. `queryFlow` is a conflating `StateFlow` collected on IO, so the held prefixes may never reach the fake core. Nothing asserts that they were sent, so the test usually passes with `flatMapMerge` as well.
- **Expected outcome:**
  - The test sets each prefix and waits until the fake core has received it (held by its latch) before setting the next.
  - It asserts that "r", "re" and "ren" were requested.
  - It releases them only after "rent"'s results have shown, then checks as it does now that no stale state follows.
  - Swapping `flatMapLatest` for `flatMapMerge` in `SearchModel` makes the test fail. Check this once and record it in the implementation notes.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-2 | minor | Search field text comes from a collected `StateFlow` | Not shown to lose input; confirm with a real IME during the launch check; move it to local state if it does |
| CONS-3 | minor | Phase text uses long `statusName`, not the day view's `tagOf` | The status glyph and priority dot are shared; the user chose the design B meta line |
| CONS-4 | minor | Third private copy of `inTag` | A one-line test helper; extract when next touched |
| PRAC-1, UX-1 | minor | A failed first page leaves the previous query's results on screen | Same issue in both reports; needs a failure of the local core, which is rare |
| PRAC-2 | minor | A row beyond the day-view cap waits about 5 s and closes with no flash | Only on very full days |
| TEST-2 | minor | `SearchModelTest` checks state after a fixed `Thread.sleep(200)` | Weak but not flaky in a way that fails; fix when touched |
| API-1 | minor | `total_count` instead of AIP-158 `total_size` | First total field in the API and ADR 0046 names it; a later rename is wire-compatible. Fold in if the API file is touched again |
| UX-2 | minor | TalkBack doesn't announce the count or "no match" | Accessibility polish; announcements on every keystroke need a debounce decision |
| UX-3 | minor | User docs list the status twice; result row has no button role | Copy and a11y polish |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- A "latest query wins" test that sets several values on a `StateFlow` in one block may never send the intermediate values, because a `StateFlow` conflates. Such a test must wait for each stale request to reach the fake before setting the next, assert that they were sent, and fail with the cancellation removed.
- Promote `SetStatusNote` to the harness, and add `setStatusNote` (blocker-reason, mobile-search) to the "Feature-local copies of generic helpers" row of the "Do NOT imitate" table.
- The security risk trigger "added code uses chmod" fired on a diff with no `chmod` in it. The trigger's pattern needs tightening.
