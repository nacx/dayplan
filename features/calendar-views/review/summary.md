# Review summary: calendar-views

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 1 | 5 | 19 | 4 briefs (ARCH-1/CONS-2, UX-1/UI-1, TEST-1/CONS-3/TEST-2, PRAC-1) | 14 + 1 approver note | 1 (UX-3) | FIX → b7ca2f4 |
| 2 | consistency, practices, architecture, test, ux, ui, spec (full range) | 0 | 0 | 3 | 0 | 2 (UX-1, SPEC-1) | 1 (CONS-1) | DONE |

## Deferred
- CONS-1 (major): CalendarGrid duplicates TaskList's key table, Alt-move run, FLIP scaffolding and drop tail. Follow-up: one shared row-key table that drives keys and footer hints (also covers r2 UX-1: grid hints omit s, ⇧↵, l).
- UI-2 raw px in DayCell/CalendarGrid; ARCH-2 dragfix import-first not in an ADR; ARCH-3 savePrefChoice repeats savePref; API-1 MoveTask doc should name WatchChanges for moved subtasks; PRAC-2 WindowFit sets #last before success / overlapping fits; PRAC-3 drop on a task's own echo ignored; CONS-4 inflight e2e helper; CONS-5 #carry/carriedBy filter; TEST-3 real setTimeout in a negative assertion; UX-2 grid period label not an h1; UX-4 empty-area add has no hover hint.
- SPEC-1: the list focuses the bar on an empty day only on first mount (deliberate; report to user).
- Notes: `l` (links) doesn't work on a grid row (by design); expanded week reads "Show less".

## Final checks (b7ca2f4)
make lint, make test, make build: 0. make test-e2e: 117/117. @perf AC-6: pass (worst ~35–40 ms).
Human checks left: mouse drag in the installed app (incl. a drag after a cancelled one) and how each view looks at its fitted size.

## Post-review addition: AC-29 scroll regions (rounds 3–4)
| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 3 | practices, consistency, test, ux, ui, spec (full range) | 0 | 1 | 4 | 2 (UX-1 sticky row, CONS-1 drag helpers) | 2 (PRAC-1, PRAC-2) | 1 (CONS-2) | FIX → 0f62e0f |
| 4 | ux, consistency, practices, test | 0 | 0 | 6 (4 merged) | 0 | 3 | 0 | DONE |

Deferred: 17px --sticky-top relies on default line-height (set line-height 13px); ScrollRegion comment wrap; press/moveTo not yet in fixtures.ts for the list drag specs; edge-scroll loop runs frames when the region can't scroll; no perf case for a drag held at the edge.
Final checks (0f62e0f): lint, test, build 0; e2e 125/125; perf specs pass locally.
