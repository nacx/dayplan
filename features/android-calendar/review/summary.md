# Review summary: android-calendar
Mode: lean (max 5 rounds) · 2 rounds · final verdict DONE

## Round 1 (5cade95)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 2 (PRAC-1 Week delete only on the shown day; PRAC-2 stale month-cell targets after paging) | 2 (PRAC-3 Day-mode header flash on week steps; SPEC-1 Week rows lack TalkBack moves) | 4 |
| api | 0 | 0 | 1 (task_id doc) |
| ux | 0 | 0 | 3 |
Verdict FIX: FX-1, FX-2, FX-3 fixed in 175b2e4 (with CalendarReviewTest + MonthTargetsTest); PRAC-3, PRAC-4, API-1 folded in.

## Round 2 (175b2e4)
| Reviewer | Blocking | Major | Minor |
|---|---|---|---|
| combined | 0 | 0 | 3 (TEST-1, PRAC-1, CONS-1) |
| api | 0 | 0 | 0 |
Verdict DONE.

## Deferred
- TEST-1: JVM test for delete/undo in a non-shown Week section (device test covers it).
- PRAC-1: test pinning "no Starting state on Day→Week" (now noted in implementation-notes).
- CONS-1: hoist Week rows' drop rows per section (O(n²) only while semantics are read).
- r1 PRAC-5: predict a move to a day outside the shown week (core answers in ms).
- r1 CONS-1: LocalDate.now()/Locale.getDefault() in screen/VM code.
- r1 UX-1 (×2): "+" glyph of the add row not tappable; Week add-line adds not announced; picker ring marks the shown day.
- r1 UX-2: day–month label order assembled by concatenation (English-only app, same as Day).
- AC-24 drag jank on the AVD: UiAutomation touches can't lift a row on this host's AVDs (origin/mobile's GesturesPerfTest.ac30 fails the same way) — human check on the Nord 4.

## Final checks (175b2e4)
make lint, make test, make breaking (origin/mobile), make check: all 0 · JVM 230/230 · device 47/47 calendar+gestures (full suite 152/152 at 5cade95, sync with the peer) · perf on dayplan-spike: Day↔Week 70, week step 77, grid open 97, month page 61, pick 83 ms; cross-day drop 12 ms in-app.
