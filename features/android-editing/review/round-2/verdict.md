# Round 2 verdict: DONE
All three round-1 fix items are resolved, and I checked each against the code:
- FX-1: `RowCache` and `predictTask` are on the hot path, the cache is correct, and the timing was re-taken on this code.
- FX-2: the SDK guard is in place.
- FX-3: input is cleaned with the core's exact `LineBreaks`, and titles are truncated before trimming.

All checks are green at f051fc1. Every AC is met or settled; AC-21 and AC-22 still have their human checks pending. The round found two new items, both minor. One is a tap ignored during a millisecond window right after Undo. The other is where a helper lives. Neither warrants another round.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | `predictTask` misses subtasks that came back with a pending parent Restore | Only within one undo round-trip (ms) after Undo; the tap is ignored, never wrong; nothing is lost and a retap works |
| CONS-1 | minor | `singleLine` defined in a composable file and used by the VM | Tidy-up, joins r1's deferred CONS-1 |
| CONS-1 (r1) | minor | `NOTED` set defined twice; note limit apart from the title limit | Unchanged from r1 |
| PRAC-5 (r1) | minor | Restored row flashes before Can't-undo; repeated identical add not re-announced | Unchanged from r1 |
| API-1 (r1) | minor | `step_revision > 0` rule untested | Unchanged from r1 |
| UX-1 (r1) | minor | Failure reasons are hardcoded English | Unchanged from r1 |
| UX-2 (r1) | minor | One-line snackbar may cut off the failure reason | Unchanged from r1; check with the human checks |
| UX-3 (r1) | minor | Entry field `contentDescription` may hide typed text from TalkBack | Part of the pending AC-21 human check |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- A cheap single-entity predictor must cover its container's structural edits (a parent Restore/Delete) or fall back to the full prediction when the entity isn't found. (android-editing r2 PRAC-1)
- From r1, still worth filing:
  - When a perf slice adds helpers, its done check greps that production code calls them.
  - Platform calls newer than `minSdk` need Android lint (NewApi as an error) or a review pass, because `make lint` doesn't run Android lint.
  - Phone text fields clean input with the core's own rules: `LineBreaks`, then truncate, then trim.
